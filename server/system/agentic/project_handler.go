package agentic

import (
	"context"
	stdErrors "errors"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"strings"
	"time"

	autService "github.com/crusttech/human/server/automation/service"
	autTypes "github.com/crusttech/human/server/automation/types"
	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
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

// fetchProject loads a project by ID, deleted ones included; a variable so the
// draft guard can be tested without a store.
var fetchProject = func(ctx context.Context, projectID uint64) (*sysTypes.Project, error) {
	return sysService.DefaultProject.FindByID(ctx, projectID)
}

// fetchRecordsProject loads a project by ID without checking that the person
// may read it, for a record tool to find the namespace its records are in.
var fetchRecordsProject = func(ctx context.Context, projectID uint64) (*sysTypes.Project, error) {
	return store.LookupProjectByID(ctx, sysService.DefaultStore, projectID)
}

// findRecordsProject is findProject for a record tool: the project is found
// whether or not the person may read it, and what they reach is decided by
// their module and record permissions.
func findRecordsProject(ctx context.Context, projectID uint64) (*sysTypes.Project, error) {
	p, err := fetchRecordsProject(ctx, projectID)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil, toolkit.NotFoundf("no project with projectID %d; projectID is the numeric ID system_project_lookup returns", projectID)
		}
		return nil, err
	}
	return p, notDeleted(p)
}

// findProject loads a project by ID and refuses a deleted one. Every project
// tool reaches its project through it.
func findProject(ctx context.Context, projectID uint64) (*sysTypes.Project, error) {
	p, err := fetchProject(ctx, projectID)
	if err != nil {
		return nil, projectLoadErr(projectID, err)
	}
	return p, notDeleted(p)
}

// projectLoadErr names the projectID a failed load was given when the project
// does not exist; the service reports that as a bare "invalid ID".
func projectLoadErr(projectID uint64, err error) error {
	if !stdErrors.Is(err, sysService.ProjectErrNotFound()) {
		return err
	}
	return toolkit.NotFoundf(
		"no project with projectID %d, or you may not read it; projectID is the numeric ID system_project_lookup returns",
		projectID,
	)
}

// notDeleted refuses a deleted project: its namespace and build go with it,
// so nothing can be read from or written to it.
func notDeleted(p *sysTypes.Project) error {
	if p.DeletedAt == nil {
		return nil
	}
	return toolkit.WithCode(fmt.Errorf(
		"project %s (%d) was deleted on %s; nothing can be read from or built in it",
		projectName(p), p.ID, p.DeletedAt.Format(time.DateOnly),
	), toolkit.CodeNotFound, "work on a project that exists (system_project_lookup lists them); no tool restores a deleted project")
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

// requireDataProject loads a project whose records may be written: the draft
// or the live version. A retired version's namespace is gone with it.
func requireDataProject(ctx context.Context, projectID uint64) (*sysTypes.Project, error) {
	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}
	return p, dataVersion(p)
}

// dataVersion refuses record writes to a retired version.
func dataVersion(p *sysTypes.Project) error {
	switch p.Status {
	case sysTypes.ProjectStatusDraft, sysTypes.ProjectStatusActive:
		return nil
	}
	return fmt.Errorf(
		"project %s (%s) is a retired version; write records on the live (active) version or the draft — system_project_lookup with chain=true lists them",
		projectName(p), p.Status,
	)
}

// runVersion refuses a run on a retired version.
func runVersion(p *sysTypes.Project) error {
	switch p.Status {
	case sysTypes.ProjectStatusDraft, sysTypes.ProjectStatusActive:
		return nil
	}
	return fmt.Errorf(
		"project %s (%s) is a retired version; run on the live (active) version or the draft — system_project_lookup with chain=true lists them",
		projectName(p), p.Status,
	)
}

// draftOnly is the draft rule on an already loaded project.
func draftOnly(p *sysTypes.Project) error {
	if p.Status == sysTypes.ProjectStatusDraft {
		return nil
	}
	return fmt.Errorf(
		"project %s (%s) is not a draft; only a draft can be changed — ask the owner to create a new revision in the console",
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
	src              toolkit.Resource
	ProjectID        string     `json:"projectID"`
	Handle           string     `json:"handle,omitempty"`
	Name             string     `json:"name"`
	Description      string     `json:"description,omitempty"`
	Icon             string     `json:"icon,omitempty"`
	Color            string     `json:"color,omitempty"`
	Status           string     `json:"status"`
	Revision         int        `json:"revision"`
	RootProjectID    string     `json:"rootProjectID"`
	ParentRevisionID string     `json:"parentRevisionID,omitempty"`
	NamespaceID      string     `json:"namespaceID"`
	Labels           []string   `json:"labels,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        *time.Time `json:"updatedAt,omitempty"`
}

func newProjectDetail(p *sysTypes.Project) projectDetail {
	d := projectDetail{
		src:           p,
		ProjectID:     fmt.Sprintf("%d", p.ID),
		Handle:        p.Handle,
		Name:          p.Meta.Short,
		Description:   p.Meta.Description,
		Icon:          p.Meta.Icon,
		Color:         p.Meta.Color,
		Status:        string(p.Status),
		Revision:      p.Revision,
		RootProjectID: fmt.Sprintf("%d", p.RootProjectID()),
		NamespaceID:   fmt.Sprintf("%d", p.Config.NamespaceID),
		Labels:        labelargs.Keys(p.Labels),
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	}
	if p.ParentRevisionID != 0 {
		d.ParentRevisionID = fmt.Sprintf("%d", p.ParentRevisionID)
	}
	return d
}

// projectItem is the compact projection returned by list mode.
type projectItem struct {
	src           toolkit.Resource
	ProjectID     string   `json:"projectID"`
	Handle        string   `json:"handle,omitempty"`
	Name          string   `json:"name"`
	Status        string   `json:"status"`
	Revision      int      `json:"revision"`
	RootProjectID string   `json:"rootProjectID"`
	NamespaceID   string   `json:"namespaceID"`
	Labels        []string `json:"labels,omitempty"`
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
			if p, err = sysService.DefaultProject.FindByID(ctx, id); err != nil {
				err = projectLoadErr(id, err)
			}
		} else {
			p, err = sysService.DefaultProject.FindByHandle(ctx, hnd)
		}
		if err != nil {
			return nil, toolkit.Errf("project lookup", err)
		}
		if err = notDeleted(p); err != nil {
			return nil, err
		}
		if toolkit.Bool(args, "chain") {
			return projectChain(ctx, p)
		}
		return toolkit.JSONResultWith(newProjectDetail(p), projectLinks(p))
	}
	if toolkit.Bool(args, "chain") {
		return nil, toolkit.Requiredf("chain lists one project's versions: pass 'projectID' or 'handle' with it")
	}

	f := sysTypes.ProjectFilter{
		Query:     toolkit.Str(args, "query"),
		Status:    sysTypes.ProjectStatus(strings.TrimSpace(toolkit.Str(args, "status"))),
		HeadsOnly: toolkit.Bool(args, "headsOnly"),
	}
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, err
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := sysService.DefaultProject.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("project list", err)
	}

	return toolkit.JSONResult(projectList(set, out.NextPage))
}

// projectList is a page of projects with how many it holds, so a reply that
// gives the number reads it rather than counts the list.
func projectList(set sysTypes.ProjectSet, next *filter.PagingCursor) map[string]any {
	items := make([]projectItem, 0, len(set))
	for _, p := range set {
		items = append(items, newProjectItem(p))
	}
	return map[string]any{
		"projects":       items,
		"count":          len(items),
		"nextPageCursor": next,
	}
}

func newProjectItem(p *sysTypes.Project) projectItem {
	return projectItem{
		src:           p,
		ProjectID:     fmt.Sprintf("%d", p.ID),
		Handle:        p.Handle,
		Name:          p.Meta.Short,
		Status:        string(p.Status),
		Revision:      p.Revision,
		RootProjectID: fmt.Sprintf("%d", p.RootProjectID()),
		NamespaceID:   fmt.Sprintf("%d", p.Config.NamespaceID),
		Labels:        labelargs.Keys(p.Labels),
	}
}

// listRevisions is the project's version chain; a variable so tests can stand
// in for the service.
var listRevisions = func(ctx context.Context, projectID uint64) (sysTypes.ProjectSet, error) {
	return sysService.DefaultProject.ListRevisions(ctx, projectID)
}

// projectChain lists every version of p's chain, oldest first.
func projectChain(ctx context.Context, p *sysTypes.Project) (*mcp.CallToolResult, error) {
	set, err := listRevisions(ctx, p.ID)
	if err != nil {
		return nil, toolkit.Errf("project version list", err)
	}

	type version struct {
		projectItem
		Archived bool `json:"archived,omitempty"`
	}

	out := make([]version, 0, len(set))
	draft := ""
	for _, v := range set {
		out = append(out, version{projectItem: newProjectItem(v), Archived: v.ArchivedAt != nil})
		if v.Status == sysTypes.ProjectStatusDraft && v.ArchivedAt == nil {
			draft = idStr(v.ID)
		}
	}

	res := map[string]any{
		"rootProjectID": idStr(p.RootProjectID()),
		"versions":      out,
	}
	if draft != "" {
		res["draftProjectID"] = draft
	}
	return toolkit.JSONResult(res)
}

// tileArgs reads the icon and colour of a project tile; an absent one is
// left alone.
func tileArgs(args map[string]any, meta *sysTypes.ProjectMeta) error {
	if err := setEnum(args, "icon", iconargs.Icons, false, &meta.Icon); err != nil {
		return err
	}
	return setEnum(args, "color", iconargs.Colors, false, &meta.Color)
}

// projectCreateNext tells the caller of a new project which tools build it.
func projectCreateNext(projectID uint64) string {
	return fmt.Sprintf(
		"everything for this project takes projectID %d: members through system_project_member_*, "+
			"Policies and Risk records through system_project_policy_*, system_project_sensitive_data_*, "+
			"system_project_risk_framework_* and system_project_risk_scenario_*, Govern › Knowledge Bases' "+
			"knowledge register through system_project_knowledge_register_*, Govern › DPIA's processes through "+
			"system_project_dpia_*, Govern › AI Systems through system_project_ai_system_*, Setup › Content "+
			"Delivery Networks through system_project_cdn_* and system_project_cdnjs_set, Setup › Connections' "+
			"permitted connectors through system_project_connection_*, Govern › Runtime "+
			"Enforcement through system_project_runtime_enforcement_*, Govern › Monitoring Rules through "+
			"system_project_monitoring_rule_*, Manage's incidents, feature requests, tasks and the like through "+
			"system_project_request_* (a request's team discussion through system_project_request_message_*), Comply's "+
			"regulatory submissions (the EU AI Act's Annex IV documentation, serious incident reports and the like) through "+
			"system_project_submission_*, and the build through "+
			"system_project_<kind>_* (module, page, chart, record, knowledge_base, knowledge_source, agent, chatbot, taq, workflow, "+
			"trigger, configured_connection, application, role, end_user, auth_client, external_form, pwa, permission) — never the generic compose, agent, chatbot, role "+
			"or automation tools; system_project_status says what is missing",
		projectID,
	)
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
	if err = tileArgs(args, &p.Meta); err != nil {
		return nil, err
	}
	if p.Labels, err = labelargs.Apply(ctx, args, 0, p); err != nil {
		return nil, err
	}

	if p, err = sysService.DefaultProject.Create(ctx, p); err != nil {
		return nil, toolkit.Errf("project creation", err)
	}

	extra := projectLinks(p)
	extra["next"] = projectCreateNext(p.ID)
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
	if err = tileArgs(args, &p.Meta); err != nil {
		return nil, err
	}
	if p.Labels, err = labelargs.Apply(ctx, args, 0, p); err != nil {
		return nil, err
	}

	if p.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if p, err = sysService.DefaultProject.Update(ctx, p); err != nil {
		return nil, toolkit.Errf("project update", err)
	}
	extra := projectLinks(p)
	extra["impactReview"] = impactReviewNote
	return toolkit.JSONResultWith(newProjectDetail(p), extra)
}

// --- status ---

// statusScanLimit bounds the policy and scenario reads the status tool buckets
// by category and kind; a project holds a handful of each.
const statusScanLimit = 500

// statusReads answers whether the caller reads a section of the project
// version, or of its chain, by the matrices of the project roles they hold; a
// variable so tests can stand in for the roles.
var statusReads = struct {
	section func(ctx context.Context, projectID uint64, areas ...string) bool
	chain   func(ctx context.Context, projectID uint64, areas ...string) bool
}{sysService.ReadsProjectSection, sysService.ReadsProjectChainSection}

// statusCounts are the single-query counters system_project_status reads; a
// variable so tests can stand in for the services.
var statusCounts = struct {
	members        func(ctx context.Context, projectID uint64) (uint, error)
	modules        func(ctx context.Context, namespaceID uint64) (uint, error)
	pages          func(ctx context.Context, namespaceID uint64) (uint, error)
	charts         func(ctx context.Context, namespaceID uint64) (uint, error)
	automations    func(ctx context.Context, projectID uint64) (uint, error)
	workflows      func(ctx context.Context, projectID uint64) (uint, error)
	agents         func(ctx context.Context, projectID uint64) (uint, error)
	chatbots       func(ctx context.Context, projectID uint64) (uint, error)
	customApps     func(ctx context.Context, projectID uint64) (uint, error)
	knowledgeBases func(ctx context.Context, projectID uint64) (uint, error)
	endUserRoles   func(ctx context.Context, projectID uint64) (uint, error)
	endUsers       func(ctx context.Context, projectID uint64) (uint, error)
	aiSystems      func(ctx context.Context, projectID uint64) (uint, error)
	open           func(ctx context.Context, projectID uint64, typ string) (uint, error)
}{
	members: func(ctx context.Context, id uint64) (uint, error) {
		set, f, err := searchProjectMembers(ctx, sysTypes.ProjectMemberFilter{ProjectID: id, Paging: countPaging()})
		return total(len(set), f.Total), err
	},
	modules: func(ctx context.Context, ns uint64) (uint, error) {
		set, f, err := cmpService.DefaultModule.Find(ctx, cmpTypes.ModuleFilter{NamespaceID: ns, Paging: countPaging()})
		return total(len(set), f.Total), err
	},
	pages: func(ctx context.Context, ns uint64) (uint, error) {
		set, f, err := cmpService.DefaultPage.Find(ctx, cmpTypes.PageFilter{NamespaceID: ns, Paging: countPaging()})
		return total(len(set), f.Total), err
	},
	charts: func(ctx context.Context, ns uint64) (uint, error) {
		set, f, err := cmpService.DefaultChart.Find(ctx, cmpTypes.ChartFilter{NamespaceID: ns, Paging: countPaging()})
		return total(len(set), f.Total), err
	},
	automations: func(ctx context.Context, id uint64) (uint, error) {
		set, f, err := autService.DefaultNgAutomation.Search(ctx, projectTAQCountFilter(id))
		return total(len(set), f.Total), err
	},
	workflows: func(ctx context.Context, id uint64) (uint, error) {
		set, f, err := autService.DefaultWorkflow.Search(ctx, projectWorkflowCountFilter(id))
		return total(len(set), f.Total), err
	},
	agents: func(ctx context.Context, id uint64) (uint, error) {
		set, f, err := sysService.DefaultAgent.Search(ctx, sysTypes.AgentFilter{ProjectID: id, Paging: countPaging()})
		return total(len(set), f.Total), err
	},
	chatbots: func(ctx context.Context, id uint64) (uint, error) {
		set, f, err := sysService.DefaultChatbot.Search(ctx, sysTypes.ChatbotFilter{ProjectID: id, Paging: countPaging()})
		return total(len(set), f.Total), err
	},
	customApps: func(ctx context.Context, id uint64) (uint, error) {
		set, f, err := sysService.DefaultApplication.Search(ctx, sysTypes.ApplicationFilter{ProjectID: id, Paging: countPaging()})
		return total(len(set), f.Total), err
	},
	knowledgeBases: func(ctx context.Context, id uint64) (uint, error) {
		set, f, err := sysService.DefaultKnowledgeBase.Search(ctx, sysTypes.KnowledgeBaseFilter{ProjectID: id, Paging: countPaging()})
		return total(len(set), f.Total), err
	},
	endUserRoles: func(ctx context.Context, id uint64) (uint, error) {
		set, _, err := sysService.DefaultRole.Find(ctx, sysTypes.RoleFilter{ProjectID: id, Paging: filter.Paging{Limit: 1000}})
		return uint(len(sysService.WithoutOwnerRoles(set))), err
	},
	endUsers: func(ctx context.Context, id uint64) (uint, error) {
		st, err := loadEndUsers(ctx, id)
		if err != nil {
			return 0, err
		}
		return uint(len(st.order)), nil
	},
	aiSystems: func(ctx context.Context, id uint64) (uint, error) {
		set, f, err := sysService.DefaultProjectAiSystem.Search(ctx, sysTypes.ProjectAiSystemFilter{ProjectID: id, Paging: countPaging()})
		return total(len(set), f.Total), err
	},
	open: func(ctx context.Context, id uint64, typ string) (uint, error) {
		set, f, err := sysService.DefaultProjectRequest.Search(ctx, sysTypes.ProjectRequestFilter{
			ProjectID: id, Type: typ, Status: sysTypes.ProjectRequestOpenStatuses, Paging: countPaging(),
		})
		return total(len(set), f.Total), err
	},
}

// projectTAQCountFilter selects every TAQ of a project, the disabled ones
// included.
func projectTAQCountFilter(projectID uint64) autTypes.NgAutomationFilter {
	return autTypes.NgAutomationFilter{
		ProjectID: projectID,
		Disabled:  filter.StateInclusive,
		Paging:    countPaging(),
	}
}

// projectWorkflowCountFilter selects every workflow of a project, the disabled
// ones and sub-workflows included.
func projectWorkflowCountFilter(projectID uint64) autTypes.WorkflowFilter {
	return autTypes.WorkflowFilter{
		ProjectID:   projectID,
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
		Paging:      countPaging(),
	}
}

// countPaging asks the store for one row and the total.
func countPaging() filter.Paging {
	return filter.Paging{Limit: 1, IncTotal: true}
}

// total is the store's count, or the rows returned when it gave none.
func total(rows int, t uint) uint {
	if uint(rows) > t {
		return uint(rows)
	}
	return t
}

// statusStages are the console's six stages, in order, with their labels.
var statusStages = []struct{ key, label string }{
	{"setup", "Setup"},
	{"context", "Policies and Risk"},
	{"build", "Build"},
	{"govern", "Govern"},
	{"manage", "Manage"},
	{"comply", "Comply"},
}

// policyCategoryLabels are the policy categories as the console names them.
var policyCategoryLabels = map[string]string{
	"use-conduct": "Use & conduct",
	"data":        "Data",
	"oversight":   "Oversight",
	"assessments": "Assessments",
	"security":    "Security",
	"procurement": "Procurement",
}

// openItemCategories are the Manage request types, as the status tool
// reports them.
var openItemCategories = []struct {
	typ, key string
}{
	{sysTypes.ProjectRequestIncident, "incidents"},
	{sysTypes.ProjectRequestFeature, "features"},
	{sysTypes.ProjectRequestPrivacy, "privacy"},
	{sysTypes.ProjectRequestTask, "tasks"},
	{sysTypes.ProjectRequestReview, "reviews"},
	{sysTypes.ProjectRequestBacklog, "backlogItems"},
}

// stageStatus is one stage of a project as the status tool reports it.
type stageStatus struct {
	Stage      string            `json:"stage"`
	Label      string            `json:"label"`
	URL        string            `json:"url"`
	Available  bool              `json:"available"`
	Items      map[string]uint   `json:"items,omitempty"`
	Unreadable map[string]string `json:"unreadable,omitempty"`
	Missing    []string          `json:"missing"`
	Next       string            `json:"next,omitempty"`

	// Optional lists what the stage could still hold but does not need: a
	// policy category that may not apply. It never sets next.
	Optional []string `json:"optional,omitempty"`

	// Gate is the state of the stage's own approval gate and SectionGates
	// those of the gates on one of its sections; both are left out when the
	// stage has none the caller may read.
	Gate         string        `json:"gate,omitempty"`
	SectionGates []sectionGate `json:"sectionGates,omitempty"`

	// nexts holds the step for each missing entry, in the same order.
	nexts []string
}

func (s *stageStatus) gap(missing, next string) {
	s.Missing = append(s.Missing, missing)
	s.nexts = append(s.nexts, next)
}

// count runs one counter into Items, or records why it could not.
func (s *stageStatus) count(key string, fn func() (uint, error)) uint {
	n, err := fn()
	if err != nil {
		if s.Unreadable == nil {
			s.Unreadable = map[string]string{}
		}
		s.Unreadable[key] = err.Error()
		return 0
	}
	s.Items[key] = n
	return n
}

// countIn is count for a register shown in sections the caller may not read:
// one their project roles hide is reported restricted, never counted.
func (s *stageStatus) countIn(reads bool, key string, fn func() (uint, error)) uint {
	if !reads {
		if s.Unreadable == nil {
			s.Unreadable = map[string]string{}
		}
		s.Unreadable[key] = "restricted for your project role"
		return 0
	}
	return s.count(key, fn)
}

// readable reports whether a counter ran; a count that could not be read is
// not a gap.
func (s *stageStatus) readable(key string) bool {
	_, ok := s.Items[key]
	return ok
}

// sectionGate is a gate on one section of a stage, as the status reports it.
type sectionGate struct {
	Section string `json:"section"`
	State   string `json:"state"`
}

// statusGates tallies the version's approval gates the caller may read, and
// whether every gate is signed, which publishing requires.
type statusGates struct {
	Ready  bool `json:"ready"`
	Signed int  `json:"signed"`
	Total  int  `json:"total"`
}

// projectStatusView is the view data of a status result. The chat draws the
// status from the result itself, so it carries nothing more.
type projectStatusView struct{}

type projectStatusHead struct {
	ProjectID   string `json:"projectID"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	Revision    int    `json:"revision"`
	Version     int    `json:"version"`
	NamespaceID string `json:"namespaceID"`
	Draft       bool   `json:"draft"`
	Icon        string `json:"icon,omitempty"`
	Color       string `json:"color,omitempty"`
}

// statusGateStates puts each gate's state on its stage and returns the
// tally; nil when the caller may read none of the gates.
func statusGateStates(ctx context.Context, projectID uint64, stages []*stageStatus) *statusGates {
	view, err := projectGates(ctx, projectID)
	if err != nil || view == nil || len(view.Gates) == 0 {
		return nil
	}

	tally := &statusGates{Ready: view.Ready, Total: len(view.Gates)}
	for _, g := range view.Gates {
		if g.State == sysTypes.GateStateSigned {
			tally.Signed++
		}
		for _, s := range stages {
			if s.Stage != g.Stage {
				continue
			}
			if g.Section == "" {
				s.Gate = g.State
			} else {
				s.SectionGates = append(s.SectionGates, sectionGate{Section: g.Section, State: g.State})
			}
		}
	}
	return tally
}

func (h *projectHandler) status(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ReqID(args, "projectID")
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	stages := make([]*stageStatus, 0, len(statusStages))
	for _, st := range statusStages {
		s := &stageStatus{
			Stage: st.key, Label: st.label, URL: weburl.ProjectStage(p.ID, st.key),
			Available: true, Items: map[string]uint{}, Missing: []string{},
		}
		switch st.key {
		case "setup":
			s.count("members", func() (uint, error) { return statusCounts.members(ctx, p.ID) })
		case "context":
			statusContext(ctx, s, p.ID)
		case "build":
			statusBuild(ctx, s, p)
		case "govern":
			reads := statusReads.section(ctx, p.ID, sysTypes.ProjectAiSystemSections...)
			if s.countIn(reads, "aiSystems", func() (uint, error) { return statusCounts.aiSystems(ctx, p.ID) }) == 0 && s.readable("aiSystems") {
				s.gap("No AI system registered", "record the project's AI systems with system_project_ai_system_create; the project_setup skill gives what to ask")
			}
			reads = statusReads.section(ctx, p.ID, sysTypes.ProjectKnowledgeRegisterSections...)
			s.countIn(reads, "knowledgeRegister", func() (uint, error) {
				set, f, err := knowledgeRegisterService().Search(ctx, sysTypes.ProjectKnowledgeRegisterFilter{ProjectID: p.ID, Paging: countPaging()})
				return total(len(set), f.Total), err
			})
			reads = statusReads.section(ctx, p.ID, sysTypes.ProjectRuntimeEnforcementSections...)
			s.countIn(reads, "runtimeEnforcements", func() (uint, error) {
				set, f, err := runtimeEnforcementService().Search(ctx, sysTypes.ProjectRuntimeEnforcementFilter{ProjectID: p.ID, Paging: countPaging()})
				return total(len(set), f.Total), err
			})
			reads = statusReads.section(ctx, p.ID, sysTypes.ProjectMonitoringRuleSections...)
			s.countIn(reads, "monitoringRules", func() (uint, error) {
				set, f, err := monitoringRuleService().Search(ctx, sysTypes.ProjectMonitoringRuleFilter{ProjectID: p.ID, Paging: countPaging()})
				return total(len(set), f.Total), err
			})
			if s.readable("monitoringRules") && s.readable("runtimeEnforcements") && statusReads.section(ctx, p.ID, sysTypes.ProjectRiskSections...) {
				statusMonitoringCoverage(ctx, s, p.ID)
			}
		case "manage":
			var open uint
			for _, c := range openItemCategories {
				reads := statusReads.chain(ctx, p.ID, sysTypes.ProjectRequestTypes[c.typ].Section)
				open += s.countIn(reads, c.key, func() (uint, error) { return statusCounts.open(ctx, p.ID, c.typ) })
			}
			if open > 0 {
				s.Next = fmt.Sprintf("%d open items across every revision; they are worked in the console's Manage stage", open)
			}
		case "comply":
			// Nothing is stored for compliance yet.
			s.Available, s.Items = false, nil
		}
		if len(s.nexts) > 0 {
			s.Next = s.nexts[0]
		}
		stages = append(stages, s)
	}

	out := map[string]any{
		"project": projectStatusHead{
			ProjectID:   fmt.Sprintf("%d", p.ID),
			Name:        p.Meta.Short,
			Status:      string(p.Status),
			Revision:    p.Revision,
			Version:     p.Revision + 1,
			NamespaceID: fmt.Sprintf("%d", p.Config.NamespaceID),
			Draft:       p.Status == sysTypes.ProjectStatusDraft,
			Icon:        p.Meta.Icon,
			Color:       p.Meta.Color,
		},
		"stages": stages,
		"next":   statusNext(p, stages),
	}
	if gates := statusGateStates(ctx, p.ID, stages); gates != nil {
		out["gates"] = gates
	}

	res, err := toolkit.JSONResultWith(out, projectLinks(p))
	if err != nil {
		return nil, err
	}
	return hmcp.WithViewShown(hmcp.WithViewData(res, projectStatusView{}), "a card of the project's six stages with their counts, gaps and gate states, and the next step in the console's words; under it, say only that this is where the project stands"), nil
}

// statusContext counts the Policies and Risk records, reading policies and
// scenarios whole to bucket them by category and kind.
// statusMonitoringCoverage names, as gaps, the harm scenarios no monitoring
// rule is attached to and the runtime enforcements no rule watches.
func statusMonitoringCoverage(ctx context.Context, s *stageStatus, projectID uint64) {
	scenarios, enforcements, err := monitoringCoverage(ctx, projectID)
	if err != nil {
		return
	}
	const next = "add a rule with system_project_monitoring_rule_create; system_project_monitoring_rule_lookup names them under uncoveredScenarios and unwatchedEnforcements"
	if n := len(scenarios); n == 1 {
		s.gap("1 harm scenario has no active monitoring rule", next)
	} else if n > 1 {
		s.gap(fmt.Sprintf("%d harm scenarios have no active monitoring rule", n), next)
	}
	if n := len(enforcements); n == 1 {
		s.gap("1 runtime enforcement has no active monitoring rule watching it", next)
	} else if n > 1 {
		s.gap(fmt.Sprintf("%d runtime enforcements have no active monitoring rule watching them", n), next)
	}
}

func statusContext(ctx context.Context, s *stageStatus, projectID uint64) {
	reads := func(areas []string) bool { return statusReads.section(ctx, projectID, areas...) }
	policies := map[string]uint{}
	s.countIn(reads(sysTypes.ProjectPolicySections), "policies", func() (uint, error) {
		set, _, err := policyService().Search(ctx, sysTypes.ProjectPolicyFilter{ProjectID: projectID, Paging: filter.Paging{Limit: statusScanLimit}})
		for _, p := range set {
			policies[p.Category]++
		}
		return uint(len(set)), err
	})
	s.countIn(reads(sysTypes.ProjectSensitiveDataSections), "sensitiveData", func() (uint, error) {
		set, f, err := sensitiveDataService().Search(ctx, sysTypes.ProjectSensitiveDataFilter{ProjectID: projectID, Paging: countPaging()})
		return total(len(set), f.Total), err
	})
	s.countIn(reads(sysTypes.ProjectRiskSections), "customRiskFrameworks", func() (uint, error) {
		set, f, err := riskFrameworkService().Search(ctx, sysTypes.ProjectRiskFrameworkFilter{ProjectID: projectID, Paging: countPaging()})
		return total(len(set), f.Total), err
	})
	kinds := map[string]uint{}
	s.countIn(reads(sysTypes.ProjectRiskSections), "riskScenarios", func() (uint, error) {
		set, _, err := riskScenarioService().Search(ctx, sysTypes.ProjectFriaScenarioFilter{ProjectID: projectID, Paging: filter.Paging{Limit: statusScanLimit}})
		for _, sc := range set {
			kinds[scenarioKind(sc)]++
		}
		return uint(len(set)), err
	})
	if s.readable("riskScenarios") {
		s.Items["harmScenarios"], s.Items["benefitScenarios"] = kinds["harm"], kinds["benefit"]
	}

	if s.readable("policies") {
		if s.Items["policies"] == 0 {
			s.gap("No policy yet", "write the project's policies with system_project_policy_create; the project_setup skill gives the order")
		} else {
			for _, c := range policyCategories {
				if policies[c] == 0 {
					s.Optional = append(s.Optional, fmt.Sprintf(
						"No policy in the %s category: add one with system_project_policy_create, category %q, only if it applies to this project",
						strings.ToLower(policyCategoryLabels[c]), c,
					))
				}
			}
		}
	}
	if s.readable("sensitiveData") && s.Items["sensitiveData"] == 0 {
		s.gap("No sensitive data registered", "register the data the project handles with system_project_sensitive_data_create")
	}
	if s.readable("riskScenarios") {
		switch {
		case s.Items["riskScenarios"] == 0:
			s.gap("No risk scenario yet", "write harm and benefit scenarios with system_project_risk_scenario_create")
		case kinds["harm"] == 0:
			s.gap("No harm scenario yet", "write a harm scenario with system_project_risk_scenario_create, kind \"harm\"")
		case kinds["benefit"] == 0:
			s.gap("No benefit scenario yet", "write a benefit scenario with system_project_risk_scenario_create, kind \"benefit\"")
		}
	}
}

// statusBuild counts what is built in the namespace and linked to the revision.
func statusBuild(ctx context.Context, s *stageStatus, p *sysTypes.Project) {
	ns := p.Config.NamespaceID
	if ns == 0 {
		s.gap("No namespace linked to the project", "the project has no namespace to build in; ask the owner to check it in the console")
	} else {
		s.count("modules", func() (uint, error) { return statusCounts.modules(ctx, ns) })
		s.count("pages", func() (uint, error) { return statusCounts.pages(ctx, ns) })
		s.count("charts", func() (uint, error) { return statusCounts.charts(ctx, ns) })
	}
	reads := func(areas []string) bool { return statusReads.section(ctx, p.ID, areas...) }
	s.countIn(reads(sysTypes.AutomationSections), "automations", func() (uint, error) { return statusCounts.automations(ctx, p.ID) })
	s.countIn(reads(sysTypes.AutomationSections), "workflows", func() (uint, error) { return statusCounts.workflows(ctx, p.ID) })
	s.countIn(reads(sysTypes.KnowledgeBaseSections), "knowledgeBases", func() (uint, error) { return statusCounts.knowledgeBases(ctx, p.ID) })
	s.countIn(reads(sysTypes.AgentSections), "agents", func() (uint, error) { return statusCounts.agents(ctx, p.ID) })
	s.countIn(reads(sysTypes.ChatbotSections), "chatbots", func() (uint, error) { return statusCounts.chatbots(ctx, p.ID) })
	s.count("customApps", func() (uint, error) { return statusCounts.customApps(ctx, p.ID) })
	s.countIn(reads(sysTypes.RoleSections), "endUserRoles", func() (uint, error) { return statusCounts.endUserRoles(ctx, p.ID) })
	s.countIn(reads(sysTypes.RoleSections), "endUsers", func() (uint, error) { return statusCounts.endUsers(ctx, p.ID) })

	if s.readable("modules") && s.Items["modules"] == 0 {
		s.gap("No module built", fmt.Sprintf("build the data layer: create the project's modules with system_project_module_create, projectID %d", p.ID))
	}
	if s.readable("pages") && s.Items["pages"] == 0 {
		s.gap("No page built", fmt.Sprintf("create pages over the modules with system_project_page_create, projectID %d", p.ID))
	}
	if s.readable("endUserRoles") && s.Items["endUserRoles"] == 0 {
		s.gap("No end-user role", fmt.Sprintf("create the roles end-users hold with system_project_role_create, then give them access with system_project_permission_allow, projectID %d", p.ID))
	} else if s.readable("endUsers") && s.Items["endUsers"] == 0 {
		s.gap("No end-user", fmt.Sprintf("add the people who use the application with system_project_end_user_create or system_project_end_user_add, then put them in a user group that gives the roles (system_user_group_member_add), projectID %d", p.ID))
	}
}

// statusNext is the one step to take now: nothing for a revision that is not a
// draft, otherwise the first gap in stage order.
func statusNext(p *sysTypes.Project, stages []*stageStatus) string {
	if p.Status != sysTypes.ProjectStatusDraft {
		return fmt.Sprintf(
			"this revision is %s and read-only; ask the owner to create a new revision in the console, then build on that draft",
			p.Status,
		)
	}
	for _, s := range stages {
		if len(s.nexts) > 0 {
			return fmt.Sprintf("%s: %s", s.Label, s.nexts[0])
		}
	}
	return "everything the tools can build is in place; approval and publishing are done by a person in the console"
}

func (i projectDetail) ItemSource() toolkit.Resource { return i.src }

func (i projectItem) ItemSource() toolkit.Resource { return i.src }
