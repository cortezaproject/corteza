package rest

import (
	"context"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	automationService "github.com/crusttech/human/server/automation/service"
	composeService "github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	// BundleImport is the import of anything an export wrote, as a session:
	// upload, plan, apply
	BundleImport struct{}

	bundleImportSession struct {
		id      uint64
		userID  uint64
		dir     string
		path    string
		name    string
		created time.Time
	}

	bundleImportSessionPayload struct {
		SessionID uint64          `json:"sessionID,string"`
		Name      string          `json:"name"`
		Manifest  bundle.Manifest `json:"manifest"`
	}

	bundleImportPlanPayload struct {
		// Resources names the resources the import holds; empty when it
		// holds only projects
		Resources string                `json:"resources"`
		Items     []commands.ImportItem `json:"items"`
		// Refusals is everything that stops the import; empty when it can run
		Refusals []string `json:"refusals"`
		// Leftovers is what the updated namespaces hold beyond the import
		Leftovers []string `json:"leftovers"`
		// Requires and UsedBy are those of the parts holding chosen resources
		Requires []bundle.Item `json:"requires"`
		UsedBy   []bundle.Item `json:"usedBy"`
	}

	bundleImportResultPayload struct {
		Resources string                          `json:"resources"`
		Items     []commands.ImportItem           `json:"items"`
		Leftovers []string                        `json:"leftovers"`
		Pruned    bool                            `json:"pruned"`
		Installed []*service.ProjectPackageResult `json:"installed"`
	}

	// callerPromoter plans and installs project packages as the caller
	callerPromoter struct{}
)

// bundleImportTTL is how long an upload waits to be planned and applied
const bundleImportTTL = time.Hour

var (
	bundleImportSessions = map[uint64]*bundleImportSession{}
	bundleImportLock     sync.Mutex

	// what an upload may be, by its extension
	bundleImportExts = map[string]bool{".zip": true, ".json": true, ".yaml": true, ".yml": true}
)

func (BundleImport) New() *BundleImport {
	return &BundleImport{}
}

func (callerPromoter) PlanPromotion(ctx context.Context, in service.ProjectPackageInstall) (*service.PackagePromotion, error) {
	// a project this instance does not have is one the caller creates
	if h := in.Package.Source.Handle; h != "" && !service.DefaultAccessControl.CanCreateProject(ctx) {
		if _, err := store.LookupProjectByHandle(ctx, service.DefaultStore, h); errors.IsNotFound(err) {
			return &service.PackagePromotion{Handle: h, Name: in.Package.Name, Refusal: "not allowed to create projects"}, nil
		} else if err != nil {
			return nil, err
		}
	}
	return service.DefaultProject.PlanPromotion(ctx, in)
}

func (callerPromoter) Promote(ctx context.Context, in service.ProjectPackageInstall) (*service.ProjectPackageResult, error) {
	return service.DefaultProject.Promote(ctx, in)
}

func (ctrl *BundleImport) Upload(ctx context.Context, r *request.BundleImportUpload) (interface{}, error) {
	if err := scope.RequireCapability(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	if r.Upload == nil {
		return nil, errors.InvalidData("no file given")
	}
	ext := strings.ToLower(filepath.Ext(r.Upload.Filename))
	if !bundleImportExts[ext] {
		return nil, errors.InvalidData("an import is a .zip, .json or .yaml file")
	}

	src, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()
	return openBundleImportSession(ctx, filepath.Base(r.Upload.Filename), ext, src)
}

// Fetch opens an import session on an export link of another instance
func (ctrl *BundleImport) Fetch(ctx context.Context, r *request.BundleImportFetch) (interface{}, error) {
	if err := signedInTo(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	u, err := fetchableExportLink(r.Url, service.CurrentSettings.Promotion.FetchHosts)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	rsp, err := exportLinkClient.Do(req)
	if err != nil {
		return nil, errors.InvalidData("could not fetch the export from %s: %s", u.Host, err.Error())
	}
	defer rsp.Body.Close()
	if rsp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(rsp.Body, 512))
		return nil, errors.InvalidData("%s answered %d: %s", u.Host, rsp.StatusCode, strings.TrimSpace(string(msg)))
	}

	name := "export.zip"
	if _, params, err := mime.ParseMediaType(rsp.Header.Get("Content-Disposition")); err == nil && params["filename"] != "" {
		name = filepath.Base(params["filename"])
	}
	ext := strings.ToLower(filepath.Ext(name))
	if !bundleImportExts[ext] {
		return nil, errors.InvalidData("%s gave %s, which is not an export", u.Host, name)
	}
	return openBundleImportSession(ctx, name, ext, &limitedBody{r: io.LimitReader(rsp.Body, exportLinkMaxSize+1)})
}

// openBundleImportSession keeps what is to be imported and opens a session
// on it
func openBundleImportSession(ctx context.Context, name, ext string, src io.Reader) (interface{}, error) {
	dir, err := os.MkdirTemp("", "human-import-session-")
	if err != nil {
		return nil, err
	}
	ses := &bundleImportSession{
		id:      id.Next(),
		userID:  auth.GetIdentityFromContext(ctx).Identity(),
		dir:     dir,
		path:    filepath.Join(dir, "upload"+ext),
		name:    name,
		created: time.Now(),
	}

	dst, err := os.OpenFile(ses.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		_, err = io.Copy(dst, src)
		if cerr := dst.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		ses.discard()
		return nil, err
	}

	ex, err := commands.OpenImport(ses.path)
	if err != nil {
		ses.discard()
		return nil, errors.InvalidData("%s: %s", ses.name, strings.ReplaceAll(err.Error(), ses.path, ses.name))
	}
	manifest := ex.Manifest()
	ex.Close()

	bundleImportLock.Lock()
	for k, old := range bundleImportSessions {
		if time.Since(old.created) > bundleImportTTL {
			old.discard()
			delete(bundleImportSessions, k)
		}
	}
	bundleImportSessions[ses.id] = ses
	bundleImportLock.Unlock()

	return &bundleImportSessionPayload{SessionID: ses.id, Name: ses.name, Manifest: manifest}, nil
}

func (ctrl *BundleImport) Plan(ctx context.Context, r *request.BundleImportPlan) (interface{}, error) {
	if err := scope.RequireCapability(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	ses, err := bundleImportSessionOf(ctx, r.SessionID)
	if err != nil {
		return nil, err
	}
	ex, err := commands.OpenImport(ses.path)
	if err != nil {
		return nil, err
	}
	defer ex.Close()

	opt, err := bundleImportOptions(ctx, r.OnExisting, r.Prune, r.AllowUnresolved, r.Diff, r.NameMatches, r.LlmProviders)
	if err != nil {
		return nil, err
	}
	plan, err := ex.Plan(ctx, service.DefaultStore, dal.Service(), envoyx.Global(), callerPromoter{}, opt)
	if err != nil {
		return nil, err
	}

	out := &bundleImportPlanPayload{
		Resources: strings.ReplaceAll(plan.Label, ses.path, ses.name),
		Items:     plan.Items(),
		Refusals:  plan.Refusals(),
		Leftovers: []string{},
		Requires:  []bundle.Item{},
		UsedBy:    []bundle.Item{},
	}
	for i := range out.Refusals {
		out.Refusals[i] = ses.worded(out.Refusals[i])
	}
	if out.Items == nil {
		out.Items = []commands.ImportItem{}
	}
	if out.Refusals == nil {
		out.Refusals = []string{}
	}
	for _, l := range plan.File.Leftovers {
		out.Leftovers = append(out.Leftovers, l.Label())
	}
	for _, p := range plan.Manifest.PartsOf(bundle.PartResources) {
		if p.Partial {
			out.Requires = append(out.Requires, p.Requires...)
			out.UsedBy = append(out.UsedBy, p.UsedBy...)
		}
	}
	return out, nil
}

func (ctrl *BundleImport) Apply(ctx context.Context, r *request.BundleImportApply) (interface{}, error) {
	if err := scope.RequireCapability(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	ses, err := bundleImportSessionOf(ctx, r.SessionID)
	if err != nil {
		return nil, err
	}
	ex, err := commands.OpenImport(ses.path)
	if err != nil {
		return nil, err
	}
	defer ex.Close()

	opt, err := bundleImportOptions(ctx, r.OnExisting, r.Prune, r.AllowUnresolved, r.Diff, r.NameMatches, r.LlmProviders)
	if err != nil {
		return nil, err
	}
	res, err := ex.Run(ctx, service.DefaultStore, dal.Service(), envoyx.Global(), callerPromoter{}, opt)
	if err != nil {
		return nil, errors.InvalidData("%s", ses.worded(err.Error()))
	}

	syncImportedAutomations(ctx, res.File)

	bundleImportLock.Lock()
	delete(bundleImportSessions, ses.id)
	bundleImportLock.Unlock()
	ses.discard()

	out := &bundleImportResultPayload{
		Resources: strings.ReplaceAll(res.Label, ses.path, ses.name),
		Items:     res.File.Items,
		Leftovers: []string{},
		Pruned:    res.File.Pruned,
		Installed: res.Installed,
	}
	if out.Items == nil {
		out.Items = []commands.ImportItem{}
	}
	if out.Installed == nil {
		out.Installed = []*service.ProjectPackageResult{}
	}
	for _, l := range res.File.Leftovers {
		out.Leftovers = append(out.Leftovers, l.Label())
	}
	return out, nil
}

func (ctrl *BundleImport) Discard(ctx context.Context, r *request.BundleImportDiscard) (interface{}, error) {
	ses, err := bundleImportSessionOf(ctx, r.SessionID)
	if err != nil {
		return nil, err
	}

	bundleImportLock.Lock()
	delete(bundleImportSessions, ses.id)
	bundleImportLock.Unlock()
	ses.discard()
	return api.OK(), nil
}

// bundleImportOptions are the choices of a plan or an apply, with the
// caller's rights held on every resource
func bundleImportOptions(ctx context.Context, onExisting string, prune, allowUnresolved, diff bool, nameMatches, llmProviders []string) (commands.InstanceImportOptions, error) {
	opt := commands.InstanceImportOptions{
		OnExisting:      onExisting,
		Prune:           prune,
		AllowUnresolved: allowUnresolved,
		Diff:            diff,
		Authorize:       composeService.DefaultNamespace.AuthorizeImport,
		NameMatches:     make(map[string]string, len(nameMatches)),
		LLMProviders:    make(map[uint64]uint64, len(llmProviders)),
	}
	// each is a plan line's ref, = and the answer
	for _, m := range nameMatches {
		if i := strings.LastIndex(m, "="); i > 0 {
			opt.NameMatches[m[:i]] = m[i+1:]
		}
	}
	// each is a package's ref, = and a provider of this instance
	for _, p := range llmProviders {
		ref, here, _ := strings.Cut(p, "=")
		r, err := strconv.ParseUint(strings.TrimPrefix(strings.TrimSpace(ref), "llmProvider:"), 10, 64)
		if err != nil || here == "" {
			return opt, errors.InvalidData("%q names no stand-in: write it as the package's ref, = and a provider's handle or ID", p)
		}
		lp, err := llmProviderHere(ctx, strings.TrimSpace(here))
		if err != nil {
			return opt, err
		}
		opt.LLMProviders[r] = lp.ID
	}
	return opt, nil
}

// llmProviderHere is an active provider of this instance outside projects,
// by its ID or handle
func llmProviderHere(ctx context.Context, ref string) (lp *types.LlmProvider, err error) {
	if n, e := strconv.ParseUint(ref, 10, 64); e == nil {
		lp, err = store.LookupLlmProviderByID(ctx, service.DefaultStore, n)
	} else {
		lp, err = store.LookupLlmProviderByHandle(ctx, service.DefaultStore, ref)
	}
	if errors.IsNotFound(err) || (err == nil && (lp.DeletedAt != nil || lp.ProjectID != 0)) {
		return nil, errors.InvalidData("no LLM provider %q here to stand in", ref)
	}
	return lp, err
}

// signedInTo refuses a caller who is not signed in, or whose token does not
// allow the capability
func signedInTo(ctx context.Context, c scope.Capability) error {
	if !auth.GetIdentityFromContext(ctx).Valid() {
		return errors.Unauthorized("sign in first")
	}
	return scope.RequireCapability(ctx, c)
}

// bundleImportSessionOf is the caller's own session
func bundleImportSessionOf(ctx context.Context, sessionID uint64) (*bundleImportSession, error) {
	bundleImportLock.Lock()
	defer bundleImportLock.Unlock()

	ses := bundleImportSessions[sessionID]
	if ses == nil || ses.userID != auth.GetIdentityFromContext(ctx).Identity() || time.Since(ses.created) > bundleImportTTL {
		return nil, errors.NotFound("import session not found; upload the file again")
	}
	return ses, nil
}

// worded is a refusal as the API gives it: the upload by its own name, and
// without the hint meant for the command line
func (ses *bundleImportSession) worded(msg string) string {
	msg = strings.ReplaceAll(msg, ses.path, ses.name)
	msg = strings.ReplaceAll(msg, commands.NameMatchHint, "")
	return strings.ReplaceAll(msg, commands.UnresolvedHint, "")
}

func (ses *bundleImportSession) discard() {
	_ = os.RemoveAll(ses.dir)
}

// syncImportedAutomations puts the workflows and TAQs an import wrote on the
// running server, so their triggers fire as the store now holds them. A
// failure is logged: the import it follows is already written.
func syncImportedAutomations(ctx context.Context, rep commands.ImportReport) {
	var wfs, taqs []uint64
	for _, set := range [][]automationEnvoy.WorkflowImportItem{rep.Workflows.Created, rep.Workflows.Updated, rep.Workflows.Copied} {
		for _, w := range set {
			if w.WorkflowID != 0 {
				wfs = append(wfs, w.WorkflowID)
			}
		}
	}
	for _, t := range rep.TAQs {
		if t.ID != 0 && t.Action != "skip" {
			taqs = append(taqs, t.ID)
		}
	}

	warn := func(kind string, err error) {
		if err != nil && service.DefaultLogger != nil {
			service.DefaultLogger.Warn("could not register imported automations", zap.String("kind", kind), zap.Error(err))
		}
	}
	if svc := automationService.DefaultWorkflow; svc != nil {
		warn("workflow", svc.SyncWorkflows(ctx, wfs...))
	}
	if svc := automationService.DefaultNgAutomation; svc != nil {
		warn("taq", svc.SyncAutomations(ctx, taqs...))
	}
}
