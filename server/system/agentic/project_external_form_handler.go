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

// Declarations for these handlers are in project_external_form_tools.go, in
// the same order. Updates merge the way the record tools do (see
// project_record_handler.go).

// externalFormService is the service the external form tools call; a variable
// so tests can stand in for it.
var externalFormService = func() sysService.ProjectExternalFormService {
	return sysService.DefaultProjectExternalForm
}

var (
	externalFormAccesses    = []string{sysTypes.ExternalAccessPublic, sysTypes.ExternalAccessSignIn}
	externalFormMaintainers = []string{sysTypes.ExternalMaintainerPerson, sysTypes.ExternalMaintainerAI, sysTypes.ExternalMaintainerOrg}
)

// externalFormDetail is one form as the tools return it, keyed by the same
// names the create and update tools take where they are flat.
type externalFormDetail struct {
	src              toolkit.Resource
	ExternalFormID   string                                `json:"externalFormID"`
	ProjectID        string                                `json:"projectID"`
	Name             string                                `json:"name"`
	URL              string                                `json:"formURL,omitempty"`
	Access           string                                `json:"access"`
	ClientID         string                                `json:"clientID,omitempty"`
	Description      string                                `json:"description,omitempty"`
	Controls         []string                              `json:"controls"`
	RequiredControls []string                              `json:"requiredControls"`
	Maintainer       sysTypes.ProjectExternalMaintainer    `json:"maintainer"`
	Source           sysTypes.ProjectExternalSource        `json:"source"`
	Requirements     []sysTypes.ProjectExternalRequirement `json:"requirements"`
	Open             []string                              `json:"open"`
	CreatedAt        time.Time                             `json:"createdAt"`
	UpdatedAt        *time.Time                            `json:"updatedAt,omitempty"`
}

// externalFormItem is a form in list mode.
type externalFormItem struct {
	src            toolkit.Resource
	ExternalFormID string   `json:"externalFormID"`
	Name           string   `json:"name"`
	URL            string   `json:"formURL,omitempty"`
	Access         string   `json:"access"`
	ClientID       string   `json:"clientID,omitempty"`
	Open           []string `json:"open"`
}

func (h *projectHandler) externalFormLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "externalFormID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		f, err := externalFormInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return externalFormResult(ctx, f)
	}

	flt := sysTypes.ProjectExternalFormFilter{
		ProjectID: projectID,
		Query:     toolkit.Str(args, "query"),
	}
	if err = setEnum(args, "access", externalFormAccesses, true, &flt.Access); err != nil {
		return nil, err
	}
	if flt.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := externalFormService().Search(ctx, flt)
	if err != nil {
		return nil, toolkit.Errf("external form list", err)
	}

	items := make([]externalFormItem, 0, len(set))
	for _, f := range set {
		if f.ProjectID != projectID || f.DeletedAt != nil {
			continue
		}
		rr, err := externalFormService().Requirements(ctx, f)
		if err != nil {
			return nil, toolkit.Errf("external form requirements", err)
		}
		items = append(items, externalFormItem{
			src:            f,
			ExternalFormID: idStr(f.ID),
			Name:           f.Name,
			URL:            f.URL,
			Access:         f.Access,
			ClientID:       optIDStr(f.ClientID),
			Open:           openRequirements(rr),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"externalForms":  items,
		"nextPageCursor": out.NextPage,
	}, externalFormLinks(projectID))
}

func (h *projectHandler) externalFormCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	f := &sysTypes.ProjectExternalForm{ProjectID: projectID}
	if err = applyExternalFormArgs(ctx, p, f, args); err != nil {
		return nil, err
	}

	if f, err = externalFormService().Create(ctx, f); err != nil {
		return nil, toolkit.Errf("external form creation", err)
	}
	return externalFormResult(ctx, f)
}

func (h *projectHandler) externalFormUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "externalFormID")
	if err != nil {
		return nil, err
	}
	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	f, err := externalFormInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	f = f.Clone()
	if err = applyExternalFormArgs(ctx, p, f, args); err != nil {
		return nil, err
	}

	if f.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if f, err = externalFormService().Update(ctx, f); err != nil {
		return nil, toolkit.Errf("external form update", err)
	}
	return externalFormResult(ctx, f)
}

func (h *projectHandler) externalFormDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "externalFormID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	f, err := externalFormInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = externalFormService().DeleteByID(ctx, f.ID); err != nil {
		return nil, toolkit.Errf("external form delete", err)
	}
	return toolkit.Done("external form %d (%q) deleted from project %d", f.ID, f.Name, projectID), nil
}

func externalFormInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectExternalForm, error) {
	f, err := externalFormService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("external form", id, projectID, "external form lookup", err)
	}
	return f, liveInProject("external form", id, f.ProjectID, projectID, f.DeletedAt)
}

// externalFormResult is the form in full, with its requirements.
func externalFormResult(ctx context.Context, f *sysTypes.ProjectExternalForm) (*mcp.CallToolResult, error) {
	req, err := externalFormService().Requirements(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("external form requirements", err)
	}
	return toolkit.JSONResultWith(externalFormDetail{
		src:              f,
		ExternalFormID:   idStr(f.ID),
		ProjectID:        idStr(f.ProjectID),
		Name:             f.Name,
		URL:              f.URL,
		Access:           f.Access,
		ClientID:         optIDStr(f.ClientID),
		Description:      f.Meta.Description,
		Controls:         nonNil(f.Meta.Controls),
		RequiredControls: f.RequiredControls(),
		Maintainer:       f.Meta.Maintainer,
		Source:           f.Meta.Source,
		Requirements:     nonNil(req),
		Open:             openRequirements(req),
		CreatedAt:        f.CreatedAt,
		UpdatedAt:        f.UpdatedAt,
	}, externalFormLinks(f.ProjectID))
}

// openRequirements are the keys of the requirements not met.
func openRequirements(req []sysTypes.ProjectExternalRequirement) []string {
	out := []string{}
	for _, r := range req {
		if !r.Met {
			out = append(out, r.Key)
		}
	}
	return out
}

// applyExternalFormArgs lays the arguments the caller sent over f; the auth
// client is resolved among the project's own.
func applyExternalFormArgs(ctx context.Context, p *sysTypes.Project, f *sysTypes.ProjectExternalForm, args map[string]any) (err error) {
	if err = setName(args, "name", &f.Name); err != nil {
		return
	}
	setText(args, "url", &f.URL)
	if err = setEnum(args, "access", externalFormAccesses, false, &f.Access); err != nil {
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
	if err = setExternalControls(args, sysTypes.ExternalFormControls, &m.Controls); err != nil {
		return
	}

	mt := &m.Maintainer
	if err = setEnum(args, "maintainerType", externalFormMaintainers, true, &mt.Type); err != nil {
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

// setExternalControls overlays the controls, sent as a JSON array or a
// comma-separated list; each must be one of cc and is kept once.
func setExternalControls(args map[string]any, cc []sysTypes.ExternalControl, dst *[]string) error {
	raw, ok := args["controls"]
	if !ok || raw == nil {
		return nil
	}

	var vv []string
	if s, isStr := raw.(string); isStr && !strings.HasPrefix(strings.TrimSpace(s), "[") {
		for _, v := range strings.Split(s, ",") {
			if v = strings.TrimSpace(v); v != "" {
				vv = append(vv, v)
			}
		}
	} else if _, err := decodeJSONArg(args, "controls", "a JSON array or a comma-separated list", &vv); err != nil {
		return err
	}

	allowed := make([]string, 0, len(cc))
	for _, c := range cc {
		allowed = append(allowed, c.Key)
	}

	out := make([]string, 0, len(vv))
	for _, v := range vv {
		k := strings.ToLower(strings.TrimSpace(v))
		if !slices.Contains(allowed, k) {
			return fmt.Errorf("controls must hold only %s; got %q", strings.Join(allowed, ", "), v)
		}
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	*dst = out
	return nil
}

func externalFormLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectExternalForms(projectID)}
}

func (i externalFormDetail) ItemSource() toolkit.Resource { return i.src }

func (i externalFormItem) ItemSource() toolkit.Resource { return i.src }
