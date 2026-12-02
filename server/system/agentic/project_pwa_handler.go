package agentic

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_pwa_tools.go, in
// the same order. Updates merge the way the record tools do (see
// project_record_handler.go).

// pwaService is the service the progressive web app tools call; a variable
// so tests can stand in for it.
var pwaService = func() sysService.ProjectPwaService {
	return sysService.DefaultProjectPwa
}

var (
	pwaAccesses    = []string{sysTypes.ExternalAccessSignIn, sysTypes.ExternalAccessPublic}
	pwaMaintainers = []string{sysTypes.ExternalMaintainerPerson, sysTypes.ExternalMaintainerAI, sysTypes.ExternalMaintainerOrg}
)

// pwaDetail is one PWA as the tools return it, keyed by the same
// names the create and update tools take where they are flat.
type pwaDetail struct {
	src              toolkit.Resource
	PwaID            string                                `json:"pwaID"`
	ProjectID        string                                `json:"projectID"`
	Name             string                                `json:"name"`
	URL              string                                `json:"startURL,omitempty"`
	Access           string                                `json:"access"`
	ClientID         string                                `json:"clientID,omitempty"`
	Description      string                                `json:"description,omitempty"`
	Controls         []string                              `json:"controls"`
	RequiredControls []string                              `json:"requiredControls"`
	Stores           []sysTypes.ProjectPwaStore            `json:"stores"`
	Maintainer       sysTypes.ProjectExternalMaintainer    `json:"maintainer"`
	Source           sysTypes.ProjectExternalSource        `json:"source"`
	Requirements     []sysTypes.ProjectExternalRequirement `json:"requirements"`
	Open             []string                              `json:"open"`
	CreatedAt        time.Time                             `json:"createdAt"`
	UpdatedAt        *time.Time                            `json:"updatedAt,omitempty"`
}

// pwaItem is a PWA in list mode.
type pwaItem struct {
	src      toolkit.Resource
	PwaID    string   `json:"pwaID"`
	Name     string   `json:"name"`
	URL      string   `json:"startURL,omitempty"`
	Access   string   `json:"access"`
	ClientID string   `json:"clientID,omitempty"`
	Open     []string `json:"open"`
}

func (h *projectHandler) pwaLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "pwaID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		f, err := pwaInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return pwaResult(ctx, f)
	}

	flt := sysTypes.ProjectPwaFilter{
		ProjectID: projectID,
		Query:     toolkit.Str(args, "query"),
	}
	if err = setEnum(args, "access", pwaAccesses, true, &flt.Access); err != nil {
		return nil, err
	}
	if flt.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := pwaService().Search(ctx, flt)
	if err != nil {
		return nil, toolkit.Errf("progressive web app list", err)
	}

	items := make([]pwaItem, 0, len(set))
	for _, f := range set {
		if f.ProjectID != projectID || f.DeletedAt != nil {
			continue
		}
		rr, err := pwaService().Requirements(ctx, f)
		if err != nil {
			return nil, toolkit.Errf("progressive web app requirements", err)
		}
		items = append(items, pwaItem{
			src:      f,
			PwaID:    idStr(f.ID),
			Name:     f.Name,
			URL:      f.URL,
			Access:   f.Access,
			ClientID: optIDStr(f.ClientID),
			Open:     openRequirements(rr),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"pwas":           items,
		"nextPageCursor": out.NextPage,
	}, pwaLinks(projectID))
}

func (h *projectHandler) pwaCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "name"); err != nil {
		return nil, err
	}
	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	f := &sysTypes.ProjectPwa{ProjectID: projectID}
	if err = applyPwaArgs(ctx, p, f, args); err != nil {
		return nil, err
	}

	if f, err = pwaService().Create(ctx, f); err != nil {
		return nil, toolkit.Errf("progressive web app creation", err)
	}
	return pwaResult(ctx, f)
}

func (h *projectHandler) pwaUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "pwaID")
	if err != nil {
		return nil, err
	}
	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	f, err := pwaInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	f = f.Clone()
	if err = applyPwaArgs(ctx, p, f, args); err != nil {
		return nil, err
	}

	if f.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if f, err = pwaService().Update(ctx, f); err != nil {
		return nil, toolkit.Errf("progressive web app update", err)
	}
	return pwaResult(ctx, f)
}

func (h *projectHandler) pwaDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "pwaID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	f, err := pwaInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = pwaService().DeleteByID(ctx, f.ID); err != nil {
		return nil, toolkit.Errf("progressive web app delete", err)
	}
	return toolkit.Done("progressive web app %d (%q) deleted from project %d", f.ID, f.Name, projectID), nil
}

func pwaInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectPwa, error) {
	f, err := pwaService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("progressive web app", id, projectID, "progressive web app lookup", err)
	}
	return f, liveInProject("progressive web app", id, f.ProjectID, projectID, f.DeletedAt)
}

// pwaResult is the PWA in full, with its requirements.
func pwaResult(ctx context.Context, f *sysTypes.ProjectPwa) (*mcp.CallToolResult, error) {
	req, err := pwaService().Requirements(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("progressive web app requirements", err)
	}
	return toolkit.JSONResultWith(pwaDetail{
		src:              f,
		PwaID:            idStr(f.ID),
		ProjectID:        idStr(f.ProjectID),
		Name:             f.Name,
		URL:              f.URL,
		Access:           f.Access,
		ClientID:         optIDStr(f.ClientID),
		Description:      f.Meta.Description,
		Controls:         nonNil(f.Meta.Controls),
		RequiredControls: f.RequiredControls(),
		Stores:           nonNil(f.Meta.Stores),
		Maintainer:       f.Meta.Maintainer,
		Source:           f.Meta.Source,
		Requirements:     nonNil(req),
		Open:             openRequirements(req),
		CreatedAt:        f.CreatedAt,
		UpdatedAt:        f.UpdatedAt,
	}, pwaLinks(f.ProjectID))
}

// applyPwaArgs lays the arguments the caller sent over f; the auth client
// is resolved among the project's own.
func applyPwaArgs(ctx context.Context, p *sysTypes.Project, f *sysTypes.ProjectPwa, args map[string]any) (err error) {
	if err = setName(args, "name", &f.Name); err != nil {
		return
	}
	setText(args, "url", &f.URL)
	if err = setEnum(args, "access", pwaAccesses, false, &f.Access); err != nil {
		return
	}

	if ref, ok := toolkit.OptStr(args, "clientID"); ok {
		f.ClientID = 0
		if ref = strings.TrimSpace(ref); ref != "" {
			client, err := projectAuthClient(ctx, p, ref)
			if err != nil {
				return err
			}
			f.ClientID = client.ID
		}
	}

	m := &f.Meta
	setText(args, "description", &m.Description)
	if err = setExternalControls(args, sysTypes.PwaControls, &m.Controls); err != nil {
		return
	}
	if err = setPwaStores(args, &m.Stores); err != nil {
		return
	}

	mt := &m.Maintainer
	if err = setEnum(args, "maintainerType", pwaMaintainers, true, &mt.Type); err != nil {
		return
	}
	if err = setID(args, "maintainerUserID", &mt.UserID); err != nil {
		return
	}
	setText(args, "maintainerName", &mt.Name)
	setText(args, "maintainerContact", &mt.Contact)

	src := &m.Source
	setText(args, "sourceVersion", &src.Version)
	setText(args, "sourceRepo", &src.Repo)
	setText(args, "sourceRef", &src.Ref)
	setText(args, "sourceNote", &src.Note)
	return nil
}

// setPwaStores overlays the stores, sent as a JSON array of {name, kind,
// encryption}; the list is replaced whole.
func setPwaStores(args map[string]any, dst *[]sysTypes.ProjectPwaStore) error {
	if raw, ok := args["stores"]; !ok || raw == nil {
		return nil
	}

	var vv []sysTypes.ProjectPwaStore
	if _, err := decodeJSONArg(args, "stores", `a JSON array of {"name", "kind", "encryption"}`, &vv); err != nil {
		return err
	}
	for i := range vv {
		vv[i].Kind = strings.ToLower(strings.TrimSpace(vv[i].Kind))
		vv[i].Encryption = strings.ToLower(strings.TrimSpace(vv[i].Encryption))
		if !slices.Contains(sysTypes.PwaStoreKinds, vv[i].Kind) {
			return fmt.Errorf("a store's kind must be one of %s; got %q", strings.Join(sysTypes.PwaStoreKinds, ", "), vv[i].Kind)
		}
		if !slices.Contains(sysTypes.PwaEncryptions, vv[i].Encryption) {
			return fmt.Errorf("a store's encryption must be one of %s; got %q", strings.Join(sysTypes.PwaEncryptions, ", "), vv[i].Encryption)
		}
	}
	*dst = vv
	return nil
}

func pwaLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectPwas(projectID)}
}

func (i pwaDetail) ItemSource() toolkit.Resource { return i.src }

func (i pwaItem) ItemSource() toolkit.Resource { return i.src }
