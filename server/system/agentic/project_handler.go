package agentic

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_tools.go, in the same order.
type projectHandler struct {
	reg toolRegistrar
}

func ProjectHandler(reg toolRegistrar) *projectHandler {
	h := &projectHandler{reg: reg}
	h.register()
	return h
}

// findProject loads a project by ID; a variable so the draft guard can be
// tested without a store.
var findProject = func(ctx context.Context, projectID uint64) (*sysTypes.Project, error) {
	return sysService.DefaultProject.FindByID(ctx, projectID)
}

// requireDraftProject loads a project and refuses it unless it is a draft.
// Every tool that writes to a project, or to a record belonging to one, goes
// through it first.
func requireDraftProject(ctx context.Context, projectID uint64) (*sysTypes.Project, error) {
	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}
	if err = draftOnly(p); err != nil {
		return nil, err
	}
	return p, nil
}

// draftOnly is the draft rule on an already loaded project.
func draftOnly(p *sysTypes.Project) error {
	if p.Status == sysTypes.ProjectStatusDraft {
		return nil
	}
	return fmt.Errorf(
		"project %s (%s) is not a draft; Claude may only change drafts — ask the owner to create a new revision in the console",
		projectName(p), p.Status,
	)
}

// projectName is the project's display name, falling back to its handle and
// then its ID, the way the console shows it.
func projectName(p *sysTypes.Project) string {
	switch {
	case strings.TrimSpace(p.Meta.Short) != "":
		return fmt.Sprintf("%q", p.Meta.Short)
	case p.Handle != "":
		return fmt.Sprintf("%q", p.Handle)
	default:
		return fmt.Sprintf("%d", p.ID)
	}
}

// projectDetail is a single project as the tools return it: identity, place in
// its revision chain, and the namespace its build lives in.
type projectDetail struct {
	ProjectID        string     `json:"projectID"`
	Handle           string     `json:"handle,omitempty"`
	Name             string     `json:"name"`
	Description      string     `json:"description,omitempty"`
	Status           string     `json:"status"`
	Revision         int        `json:"revision"`
	RootProjectID    string     `json:"rootProjectID"`
	ParentRevisionID string     `json:"parentRevisionID,omitempty"`
	NamespaceID      string     `json:"namespaceID"`
	ApprovalStatus   string     `json:"approvalStatus"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        *time.Time `json:"updatedAt,omitempty"`
}

func newProjectDetail(p *sysTypes.Project) projectDetail {
	d := projectDetail{
		ProjectID:      fmt.Sprintf("%d", p.ID),
		Handle:         p.Handle,
		Name:           p.Meta.Short,
		Description:    p.Meta.Description,
		Status:         string(p.Status),
		Revision:       p.Revision,
		RootProjectID:  fmt.Sprintf("%d", p.RootProjectID()),
		NamespaceID:    fmt.Sprintf("%d", p.Config.NamespaceID),
		ApprovalStatus: string(p.ApprovalStatus),
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
	if p.ParentRevisionID != 0 {
		d.ParentRevisionID = fmt.Sprintf("%d", p.ParentRevisionID)
	}
	return d
}

// projectItem is the compact projection returned by list mode.
type projectItem struct {
	ProjectID     string `json:"projectID"`
	Handle        string `json:"handle,omitempty"`
	Name          string `json:"name"`
	Status        string `json:"status"`
	Revision      int    `json:"revision"`
	RootProjectID string `json:"rootProjectID"`
	NamespaceID   string `json:"namespaceID"`
}

func projectLinks(p *sysTypes.Project) map[string]string {
	if p == nil {
		return nil
	}
	return map[string]string{"url": weburl.Project(p.ID)}
}

func (h *projectHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// Neither reference is Required, so both empty means "list".
	id, err := toolkit.ID(args, "projectID")
	if err != nil {
		return nil, err
	}
	hnd := strings.TrimSpace(toolkit.Str(args, "handle"))

	if id > 0 || hnd != "" {
		var p *sysTypes.Project
		if id > 0 {
			p, err = sysService.DefaultProject.FindByID(ctx, id)
		} else {
			p, err = sysService.DefaultProject.FindByHandle(ctx, hnd)
		}
		if err != nil {
			return nil, toolkit.Errf("project lookup", err)
		}
		return toolkit.JSONResultWith(newProjectDetail(p), projectLinks(p))
	}

	f := sysTypes.ProjectFilter{
		Query:     toolkit.Str(args, "query"),
		Status:    sysTypes.ProjectStatus(strings.TrimSpace(toolkit.Str(args, "status"))),
		HeadsOnly: toolkit.Bool(args, "headsOnly"),
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := sysService.DefaultProject.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("project list", err)
	}

	items := make([]projectItem, 0, len(set))
	for _, p := range set {
		items = append(items, projectItem{
			ProjectID:     fmt.Sprintf("%d", p.ID),
			Handle:        p.Handle,
			Name:          p.Meta.Short,
			Status:        string(p.Status),
			Revision:      p.Revision,
			RootProjectID: fmt.Sprintf("%d", p.RootProjectID()),
			NamespaceID:   fmt.Sprintf("%d", p.Config.NamespaceID),
		})
	}

	return toolkit.JSONResult(map[string]any{
		"projects":       items,
		"nextPageCursor": out.NextPage,
	})
}

func (h *projectHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}

	p := &sysTypes.Project{
		Handle: strings.TrimSpace(toolkit.Str(args, "handle")),
		Meta: sysTypes.ProjectMeta{
			Short:       strings.TrimSpace(name),
			Description: strings.TrimSpace(toolkit.Str(args, "description")),
		},
	}

	if p, err = sysService.DefaultProject.Create(ctx, p); err != nil {
		return nil, toolkit.Errf("project creation", err)
	}

	extra := projectLinks(p)
	extra["next"] = fmt.Sprintf(
		"build inside namespace %d — every compose, automation, agent and chatbot call for this project targets it; "+
			"Policies and Risk records go through system_project_policy_*, system_project_sensitive_data_*, "+
			"system_project_risk_framework_* and system_project_risk_scenario_* with projectID %d; "+
			"owners come from system_project_member_lookup",
		p.Config.NamespaceID, p.ID,
	)
	return toolkit.JSONResultWith(newProjectDetail(p), extra)
}

func (h *projectHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ReqID(args, "projectID")
	if err != nil {
		return nil, err
	}

	p, err := requireDraftProject(ctx, id)
	if err != nil {
		return nil, err
	}

	// Absent leaves the field alone; present-and-empty clears the description.
	// The name cannot be emptied: the console would show a nameless project.
	if v, ok := toolkit.OptStr(args, "name"); ok {
		if strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("name cannot be empty; omit it to leave the name unchanged")
		}
		p.Meta.Short = strings.TrimSpace(v)
	}
	if v, ok := toolkit.OptStr(args, "description"); ok {
		p.Meta.Description = strings.TrimSpace(v)
	}

	if p, err = sysService.DefaultProject.Update(ctx, p); err != nil {
		return nil, toolkit.Errf("project update", err)
	}
	return toolkit.JSONResultWith(newProjectDetail(p), projectLinks(p))
}
