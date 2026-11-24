package rest

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	automationService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	composeService "github.com/crusttech/human/server/compose/service"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/system/commands"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	// BundleExport writes an export another instance fetches by a link
	BundleExport struct{}

	// exportLink is an export waiting to be fetched once
	exportLink struct {
		dir     string
		path    string
		name    string
		userID  uint64
		expires time.Time
	}

	exportLinkPayload struct {
		URL       string          `json:"url"`
		Name      string          `json:"name"`
		ExpiresAt time.Time       `json:"expiresAt"`
		Manifest  bundle.Manifest `json:"manifest"`
	}
)

// exportLinkTTL is how long a link waits to be fetched
const exportLinkTTL = 15 * time.Minute

// ExportLinkPath is where a link is fetched, below the system API
const ExportLinkPath = "/export/link/{token}.zip"

var (
	exportLinks    = map[string]*exportLink{}
	exportLinkLock sync.Mutex
)

func (BundleExport) New() *BundleExport {
	return &BundleExport{}
}

func (ctrl *BundleExport) Link(ctx context.Context, r *request.BundleExportLink) (interface{}, error) {
	if err := signedInTo(ctx, scope.CapRead); err != nil {
		return nil, err
	}

	dir, err := os.MkdirTemp("", "human-export-link-")
	if err != nil {
		return nil, err
	}
	l := &exportLink{dir: dir, path: filepath.Join(dir, "export.zip"), userID: auth.GetIdentityFromContext(ctx).Identity(), expires: time.Now().Add(exportLinkTTL)}

	var m bundle.Manifest
	if len(r.Select) == 0 {
		m, err = writeInstanceLink(ctx, l.path)
		l.name = "instance-export.zip"
	} else {
		m, l.name, err = writeSelectionLink(ctx, l.path, r.Select, r.Depth, r.Without)
	}
	if err != nil {
		l.discard()
		return nil, err
	}

	token, err := exportLinkToken()
	if err != nil {
		l.discard()
		return nil, err
	}

	exportLinkLock.Lock()
	for k, old := range exportLinks {
		if time.Now().After(old.expires) {
			old.discard()
			delete(exportLinks, k)
		}
	}
	exportLinks[token] = l
	exportLinkLock.Unlock()

	return &exportLinkPayload{
		URL:       options.FullURL(options.EnvString("HTTP_API_BASE_URL", "/"), "system", strings.ReplaceAll(ExportLinkPath, "{token}", token)),
		Name:      l.name,
		ExpiresAt: l.expires.UTC().Truncate(time.Second),
		Manifest:  m,
	}, nil
}

// ExportLinkDownload serves the export a link names, once, to whoever holds
// the link
func ExportLinkDownload(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")

	exportLinkLock.Lock()
	l := exportLinks[token]
	delete(exportLinks, token)
	exportLinkLock.Unlock()

	if l == nil || time.Now().After(l.expires) {
		if l != nil {
			l.discard()
		}
		http.Error(w, "this export link was used already, has expired or never existed; ask for a new one", http.StatusNotFound)
		return
	}
	defer l.discard()

	f, err := os.Open(l.path)
	if err != nil {
		http.Error(w, "the export is gone; ask for a new link", http.StatusGone)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", l.name))
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, l.name, time.Time{}, f)
}

func (l *exportLink) discard() {
	_ = os.RemoveAll(l.dir)
}

func exportLinkToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// callerExportAccess is what the caller may take into an export
func callerExportAccess(ctx context.Context) commands.ExportAccess {
	sys := service.DefaultAccessControl
	return commands.ExportAccess{
		Namespace: func(ns *composeTypes.Namespace) bool {
			return composeService.DefaultAccessControl.CanExportNamespace(ctx, ns)
		},
		Workflow: func(wf *automationTypes.Workflow) bool {
			return automationService.DefaultAccessControl.CanReadWorkflow(ctx, wf)
		},
		TAQ: func(a *automationTypes.NgAutomation) bool {
			return automationService.DefaultAccessControl.CanReadNgAutomation(ctx, a)
		},
		Role:          func(r *types.Role) bool { return sys.CanReadRole(ctx, r) },
		Application:   func(a *types.Application) bool { return sys.CanReadApplication(ctx, a) },
		Template:      func(t *types.Template) bool { return sys.CanReadTemplate(ctx, t) },
		NoRules:       !composeService.DefaultAccessControl.CanGrant(ctx),
		NoSystemRules: !sys.CanGrant(ctx),
		NoSettings:    !sys.CanReadSettings(ctx),
	}
}

// writeInstanceLink writes what the instance holds outside its projects and
// every live project, refusing what the caller may not read
func writeInstanceLink(ctx context.Context, path string) (m bundle.Manifest, err error) {
	var file bytes.Buffer
	part, err := commands.ExportInstanceFileAs(ctx, service.DefaultStore, dal.Service(), envoyx.Global(), callerExportAccess(ctx), &file)
	if err != nil {
		return m, errors.Unauthorized("%s", err.Error())
	}

	pkgs, skipped, err := service.DefaultProject.ExportLivePackages(ctx)
	if err != nil {
		return
	}
	var denied []string
	for _, sk := range skipped {
		if sk.Status == types.ProjectStatusActive {
			denied = append(denied, fmt.Sprintf("project %s: %s", sk.Handle, sk.Reason))
		}
	}
	if len(denied) > 0 {
		return m, errors.Unauthorized("you may not export every live project:\n  %s", strings.Join(denied, "\n  "))
	}

	return commands.WriteInstanceExport(ctx, path, file.Bytes(), part, service.DefaultProject, pkgs, skipped)
}

// writeSelectionLink writes the chosen resources as the namespace bundle
// export does
func writeSelectionLink(ctx context.Context, path string, sel []string, depth string, without []string) (m bundle.Manifest, name string, err error) {
	req := commands.ExportRequest{Depth: depth}
	if req.Select, err = commands.ParseExportSelections(sel); err != nil {
		return m, "", errors.InvalidData("%s", err.Error())
	}
	if req.Without, err = commands.ParseExportSelections(without); err != nil {
		return m, "", errors.InvalidData("%s", err.Error())
	}

	var file bytes.Buffer
	part, err := commands.ExportSelectionFile(ctx, service.DefaultStore, dal.Service(), envoyx.Global(), req, callerExportAccess(ctx), &file)
	if err != nil {
		return m, "", errors.InvalidData("%s", err.Error())
	}
	m, err = commands.WriteSelectionExport(path, file.Bytes(), part)
	return m, commands.SelectionExportName(part), err
}
