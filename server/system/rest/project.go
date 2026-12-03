package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	Project struct {
		svc      projectService
		graphSvc projectGraphService
		ac       projectAccessController
	}

	projectPayload struct {
		*types.Project

		CanGrant          bool `json:"canGrant"`
		CanUpdateProject  bool `json:"canUpdateProject"`
		CanExportProject  bool `json:"canExportProject"`
		CanDeleteProject  bool `json:"canDeleteProject"`
		CanManageMembers  bool `json:"canManageMembers"`
		CanReviseProject  bool `json:"canReviseProject"`
		CanPublishProject bool `json:"canPublishProject"`

		// Members and LastActionAt are the chain's, listed when asked for.
		Members      types.ProjectMemberSet `json:"members,omitempty"`
		LastActionAt *time.Time             `json:"lastActionAt,omitempty"`

		// Viewer is what the caller may do from the project's menu, listed
		// when asked for.
		Viewer *projectViewer `json:"viewer,omitempty"`
	}

	// projectViewer is what a project's menu offers the caller. Deletes is
	// "project" when the version is its chain's only one, "version" for a
	// draft with an earlier version, else empty; ReadsAll, or the Reads
	// areas ("manage.eventLog"), are the sections they read.
	projectViewer struct {
		Deletes  string   `json:"deletes,omitempty"`
		ReadsAll bool     `json:"readsAll,omitempty"`
		Reads    []string `json:"reads,omitempty"`
	}

	projectSetPayload struct {
		Filter types.ProjectFilter `json:"filter"`
		Set    []*projectPayload   `json:"set"`
	}

	projectMemberSetPayload struct {
		Filter types.ProjectMemberFilter `json:"filter"`
		Set    types.ProjectMemberSet    `json:"set"`
	}

	projectRoleSetPayload struct {
		Set types.ProjectRoleSet `json:"set"`
	}

	projectPrivacyNoticeSetPayload struct {
		Set types.ProjectPrivacyNoticeSet `json:"set"`
	}

	projectService interface {
		FindByID(ctx context.Context, ID uint64) (*types.Project, error)
		Create(ctx context.Context, new *types.Project) (*types.Project, error)
		Update(ctx context.Context, upd *types.Project) (*types.Project, error)
		DeleteByID(ctx context.Context, ID uint64) error
		UndeleteByID(ctx context.Context, ID uint64) error
		Search(ctx context.Context, filter types.ProjectFilter) (types.ProjectSet, types.ProjectFilter, error)

		SearchMembers(ctx context.Context, filter types.ProjectMemberFilter) (types.ProjectMemberSet, types.ProjectMemberFilter, error)
		MembersOf(ctx context.Context, pp types.ProjectSet) (map[uint64]types.ProjectMemberSet, error)
		LastActionsOf(ctx context.Context, pp types.ProjectSet) (actionlog.LastActions, error)
		ChainHeads(ctx context.Context, pp types.ProjectSet) (map[uint64]bool, error)
		AddMember(ctx context.Context, m *types.ProjectMember) (*types.ProjectMember, error)
		RemoveMember(ctx context.Context, projectID, userID uint64, role types.ProjectMemberRole) error

		ListRoles(ctx context.Context, projectID uint64) (types.ProjectRoleSet, error)
		UpdateRole(ctx context.Context, projectID uint64, role types.ProjectMemberRole, matrix types.ProjectRoleMatrix, updatedAt *time.Time) (*types.ProjectRole, error)
		ResetRole(ctx context.Context, projectID uint64, role types.ProjectMemberRole) (*types.ProjectRole, error)

		ListConnections(ctx context.Context, projectID uint64) (types.ProjectConnectorSet, error)
		SetConnections(ctx context.Context, projectID uint64, connectionIDs []string) (types.ProjectConnectorSet, error)
		ListAiProviders(ctx context.Context, projectID uint64) (types.ProjectAIProviderSet, error)
		SetAiProviders(ctx context.Context, projectID uint64, providerIDs []string, dflt string) (types.ProjectAIProviderSet, error)
		GetInfrastructure(ctx context.Context, projectID uint64) (*types.ProjectInfrastructure, error)
		SetInfrastructure(ctx context.Context, projectID uint64, entries types.ProjectInfrastructureEntrySet, backup bool, backupAt []string) (*types.ProjectInfrastructure, error)

		ListPrivacyNotices(ctx context.Context, projectID uint64) (types.ProjectPrivacyNoticeSet, error)
		SetPrivacyNotice(ctx context.Context, projectID, userID uint64, accepted bool, note string, versionID uint64) (*types.ProjectPrivacyNotice, error)
		PrivacyNotice(ctx context.Context, projectID uint64) (*types.ProjectPrivacyNoticeState, error)
		SavePrivacyNoticeDraft(ctx context.Context, projectID uint64, title, body string, checklist []string, updatedAt *time.Time) (*types.ProjectPrivacyNoticeVersion, error)
		PublishPrivacyNotice(ctx context.Context, projectID uint64) (*types.ProjectPrivacyNoticeVersion, error)
		PrivacyNoticeGate(ctx context.Context, projectID uint64) (*types.ProjectPrivacyNoticeGate, error)
		AcceptPrivacyNotice(ctx context.Context, projectID, versionID uint64) (*types.ProjectPrivacyNotice, error)
		CreateEndUser(ctx context.Context, projectID uint64, name, email string, roleIDs []uint64, privacyAccepted bool) (*types.User, error)
		ListEndUsers(ctx context.Context, projectID uint64) (types.ProjectEndUserSet, error)
		AddEndUser(ctx context.Context, projectID, userID uint64) (*types.ProjectEndUser, error)
		RemoveEndUser(ctx context.Context, projectID, userID uint64) error

		Gates(ctx context.Context, projectID uint64) (*types.ProjectGateView, error)
		Approvals(ctx context.Context, projectID uint64, allVersions bool) ([]*types.ProjectApprovalItem, error)
		Changelog(ctx context.Context, projectID, beforeActionID uint64, limit uint) ([]*service.ProjectChangelogEntry, error)
		EventLogPage(ctx context.Context, projectID uint64, f service.ProjectEventLogFilter) ([]*service.ProjectEventLogEntry, uint64, error)
		McpSessions(ctx context.Context, projectID uint64, f service.McpHistoryFilter) ([]*service.McpSessionSummary, error)
		McpSessionCount(ctx context.Context, projectID uint64, f service.McpHistoryFilter) (uint, error)
		McpSessionFacets(ctx context.Context, projectID uint64) (*service.McpHistoryFacets, error)
		McpSession(ctx context.Context, projectID, sessionID uint64) (*service.McpSessionDetail, error)
		EventLogCounts(ctx context.Context, projectID uint64, f service.ProjectEventLogFilter) (*service.ProjectEventLogCounts, error)
		EventChain(ctx context.Context, projectID, actionID uint64) (*service.ProjectEventChain, error)
		UpdateGates(ctx context.Context, projectID uint64, g types.ProjectGates) (*types.ProjectGateView, error)
		RaiseGateRequest(ctx context.Context, projectID uint64, gate, note, changeType string) (*types.ProjectGateView, error)
		SignGateRequest(ctx context.Context, projectID uint64, requestID, note string) (*types.ProjectGateView, error)
		SendBackGateRequest(ctx context.Context, projectID uint64, requestID, note string) (*types.ProjectGateView, error)

		Archive(ctx context.Context, projectID uint64) (*types.Project, error)
		Unarchive(ctx context.Context, projectID uint64) (*types.Project, error)

		CreateRevision(ctx context.Context, projectID uint64) (*types.Project, error)
		DeleteVersion(ctx context.Context, projectID uint64) (*types.Project, error)
		ExportPackage(ctx context.Context, projectID uint64) (*service.ProjectPackage, error)
		WritePackage(ctx context.Context, w *bundle.Writer, dir string, pkg *service.ProjectPackage) (bundle.Part, error)
		CheckPackage(ctx context.Context, in service.ProjectPackageInstall) (*service.ProjectPackageCheck, error)
		InstallPackage(ctx context.Context, in service.ProjectPackageInstall) (*service.ProjectPackageResult, error)
		ListRevisions(ctx context.Context, projectID uint64) (types.ProjectSet, error)
		DeploymentPlan(ctx context.Context, projectID uint64) (*types.ProjectDeploymentPlan, error)
		Publish(ctx context.Context, projectID uint64, req types.PublishRequest) (*types.Project, error)
	}

	projectGraphService interface {
		Graph(ctx context.Context, projectID uint64) (*types.ProjectGraph, error)
	}

	projectAccessController interface {
		CanGrant(context.Context) bool
		CanReadActionLog(context.Context) bool

		CanCreateProject(context.Context) bool
		CanUpdateProject(context.Context, *types.Project) bool
		CanExportProject(context.Context, *types.Project) bool
		CanImportProjects(context.Context) bool
		CanDeleteProject(context.Context, *types.Project) bool
		CanManageMembersOnProject(context.Context, *types.Project) bool
		CanReviseProject(context.Context, *types.Project) bool
		CanPublishProject(context.Context, *types.Project) bool
	}
)

func (Project) New() *Project {
	return &Project{
		svc:      service.DefaultProject,
		graphSvc: service.DefaultProjectGraph,
		ac:       service.DefaultAccessControl,
	}
}

// makeFilter builds the search filter for the generated List controller.
func (ctrl *Project) makeFilter(ctx context.Context, r *request.ProjectList) (types.ProjectFilter, error) {
	var (
		err error
		f   = types.ProjectFilter{
			Query:      r.Query,
			Handle:     r.Handle,
			Status:     types.ProjectStatus(r.Status),
			HeadsOnly:  r.HeadsOnly,
			LiveOrHead: r.LiveOrHead,
			Labels:     r.Labels,
			Deleted:    filter.State(r.Deleted),
			Archived:   filter.State(r.Archived),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal
	f.IncMembers = r.IncMembers
	f.IncLastAction = r.IncLastAction
	f.IncViewer = r.IncViewer

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

// beforeCreate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Create controller
// already mapped the plain-value params.
func (ctrl *Project) beforeCreate(ctx context.Context, res *types.Project, r *request.ProjectCreate) error {
	// Status is not carried over: the service owns it (create always writes
	// draft, publish and revision move it from there).
	res.Config = r.Config
	res.Meta = r.Meta
	res.Labels = r.Labels
	return nil
}

// beforeUpdate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Update controller
// already mapped the plain-value params (and ID/UpdatedAt).
func (ctrl *Project) beforeUpdate(ctx context.Context, res *types.Project, r *request.ProjectUpdate) error {
	// Status deliberately not copied — see beforeCreate.
	res.Config = r.Config
	res.Meta = r.Meta
	res.Labels = r.Labels
	return nil
}

func (ctrl *Project) ListMembers(ctx context.Context, r *request.ProjectListMembers) (interface{}, error) {
	set, f, err := ctrl.svc.SearchMembers(ctx, types.ProjectMemberFilter{
		ProjectID: r.ProjectID,
	})
	if err != nil {
		return nil, err
	}
	if set == nil {
		set = types.ProjectMemberSet{}
	}
	return &projectMemberSetPayload{Filter: f, Set: set}, nil
}

func (ctrl *Project) AddMember(ctx context.Context, r *request.ProjectAddMember) (interface{}, error) {
	return ctrl.svc.AddMember(ctx, &types.ProjectMember{
		ProjectID: r.ProjectID,
		UserID:    r.UserID,
		Role:      types.ProjectMemberRole(r.Role),
	})
}

func (ctrl *Project) RemoveMember(ctx context.Context, r *request.ProjectRemoveMember) (interface{}, error) {
	return api.OK(), ctrl.svc.RemoveMember(ctx, r.ProjectID, r.UserID, types.ProjectMemberRole(r.Role))
}

func (ctrl *Project) ListRoles(ctx context.Context, r *request.ProjectListRoles) (interface{}, error) {
	set, err := ctrl.svc.ListRoles(ctx, r.ProjectID)
	if err != nil {
		return nil, err
	}
	return &projectRoleSetPayload{Set: set}, nil
}

func (ctrl *Project) UpdateRole(ctx context.Context, r *request.ProjectUpdateRole) (interface{}, error) {
	return ctrl.svc.UpdateRole(ctx, r.ProjectID, types.ProjectMemberRole(r.Role), r.Capabilities, r.UpdatedAt)
}

func (ctrl *Project) ResetRole(ctx context.Context, r *request.ProjectResetRole) (interface{}, error) {
	return ctrl.svc.ResetRole(ctx, r.ProjectID, types.ProjectMemberRole(r.Role))
}

func (ctrl *Project) ListPrivacyNotices(ctx context.Context, r *request.ProjectListPrivacyNotices) (interface{}, error) {
	set, err := ctrl.svc.ListPrivacyNotices(ctx, r.ProjectID)
	if err != nil {
		return nil, err
	}
	if set == nil {
		set = types.ProjectPrivacyNoticeSet{}
	}
	return &projectPrivacyNoticeSetPayload{Set: set}, nil
}

func (ctrl *Project) ListConnections(ctx context.Context, r *request.ProjectListConnections) (interface{}, error) {
	set, err := ctrl.svc.ListConnections(ctx, r.ProjectID)
	return projectConnectorSetPayload{Set: set}, err
}

func (ctrl *Project) SetConnections(ctx context.Context, r *request.ProjectSetConnections) (interface{}, error) {
	set, err := ctrl.svc.SetConnections(ctx, r.ProjectID, r.ConnectionIDs)
	return projectConnectorSetPayload{Set: set}, err
}

func (ctrl *Project) ListAiProviders(ctx context.Context, r *request.ProjectListAiProviders) (interface{}, error) {
	set, err := ctrl.svc.ListAiProviders(ctx, r.ProjectID)
	return projectAiProviderSetPayload{Set: set}, err
}

func (ctrl *Project) SetAiProviders(ctx context.Context, r *request.ProjectSetAiProviders) (interface{}, error) {
	set, err := ctrl.svc.SetAiProviders(ctx, r.ProjectID, r.Providers, r.DefaultProvider)
	return projectAiProviderSetPayload{Set: set}, err
}

type projectAiProviderSetPayload struct {
	Set types.ProjectAIProviderSet `json:"set"`
}

func (ctrl *Project) GetInfrastructure(ctx context.Context, r *request.ProjectGetInfrastructure) (interface{}, error) {
	return ctrl.svc.GetInfrastructure(ctx, r.ProjectID)
}

func (ctrl *Project) SetInfrastructure(ctx context.Context, r *request.ProjectSetInfrastructure) (interface{}, error) {
	return ctrl.svc.SetInfrastructure(ctx, r.ProjectID, r.Entries, r.Backup, r.BackupAt)
}

type projectConnectorSetPayload struct {
	Set types.ProjectConnectorSet `json:"set"`
}

func (ctrl *Project) SetPrivacyNotice(ctx context.Context, r *request.ProjectSetPrivacyNotice) (interface{}, error) {
	n, err := ctrl.svc.SetPrivacyNotice(ctx, r.ProjectID, r.UserID, r.Accepted, r.Note, r.VersionID)
	if err != nil || n != nil {
		return n, err
	}
	return api.OK(), nil
}

func (ctrl *Project) PrivacyNotice(ctx context.Context, r *request.ProjectPrivacyNotice) (interface{}, error) {
	return ctrl.svc.PrivacyNotice(ctx, r.ProjectID)
}

func (ctrl *Project) SavePrivacyNoticeDraft(ctx context.Context, r *request.ProjectSavePrivacyNoticeDraft) (interface{}, error) {
	return ctrl.svc.SavePrivacyNoticeDraft(ctx, r.ProjectID, r.Title, r.Body, r.Checklist, r.UpdatedAt)
}

func (ctrl *Project) PublishPrivacyNotice(ctx context.Context, r *request.ProjectPublishPrivacyNotice) (interface{}, error) {
	return ctrl.svc.PublishPrivacyNotice(ctx, r.ProjectID)
}

func (ctrl *Project) PrivacyNoticeSelf(ctx context.Context, r *request.ProjectPrivacyNoticeSelf) (interface{}, error) {
	return ctrl.svc.PrivacyNoticeGate(ctx, r.ProjectID)
}

func (ctrl *Project) AcceptPrivacyNotice(ctx context.Context, r *request.ProjectAcceptPrivacyNotice) (interface{}, error) {
	return ctrl.svc.AcceptPrivacyNotice(ctx, r.ProjectID, r.VersionID)
}

func (ctrl *Project) CreateEndUser(ctx context.Context, r *request.ProjectCreateEndUser) (interface{}, error) {
	return ctrl.svc.CreateEndUser(ctx, r.ProjectID, r.Name, r.Email, payload.ParseUint64s(r.RoleIDs), r.PrivacyNoticeAccepted)
}

func (ctrl *Project) ListEndUsers(ctx context.Context, r *request.ProjectListEndUsers) (interface{}, error) {
	set, err := ctrl.svc.ListEndUsers(ctx, r.ProjectID)
	if err != nil {
		return nil, err
	}
	if set == nil {
		set = types.ProjectEndUserSet{}
	}
	return &projectEndUserSetPayload{Set: set}, nil
}

type projectEndUserSetPayload struct {
	Set types.ProjectEndUserSet `json:"set"`
}

func (ctrl *Project) AddEndUser(ctx context.Context, r *request.ProjectAddEndUser) (interface{}, error) {
	return ctrl.svc.AddEndUser(ctx, r.ProjectID, r.UserID)
}

func (ctrl *Project) RemoveEndUser(ctx context.Context, r *request.ProjectRemoveEndUser) (interface{}, error) {
	return api.OK(), ctrl.svc.RemoveEndUser(ctx, r.ProjectID, r.UserID)
}

func (ctrl *Project) Archive(ctx context.Context, r *request.ProjectArchive) (interface{}, error) {
	p, err := ctrl.svc.Archive(ctx, r.ProjectID)
	return ctrl.makePayload(ctx, p, err)
}

func (ctrl *Project) Unarchive(ctx context.Context, r *request.ProjectUnarchive) (interface{}, error) {
	p, err := ctrl.svc.Unarchive(ctx, r.ProjectID)
	return ctrl.makePayload(ctx, p, err)
}

func (ctrl *Project) Graph(ctx context.Context, r *request.ProjectGraph) (interface{}, error) {
	return ctrl.graphSvc.Graph(ctx, r.ProjectID)
}

func (ctrl *Project) CreateRevision(ctx context.Context, r *request.ProjectCreateRevision) (interface{}, error) {
	p, err := ctrl.svc.CreateRevision(ctx, r.ProjectID)
	return ctrl.makePayload(ctx, p, err)
}

// DeleteVersion answers with the version that opens next, or OK when the
// project itself was deleted.
func (ctrl *Project) DeleteVersion(ctx context.Context, r *request.ProjectDeleteVersion) (interface{}, error) {
	next, err := ctrl.svc.DeleteVersion(ctx, r.ProjectID)
	if err != nil || next == nil {
		return api.OK(), err
	}
	return ctrl.makePayload(ctx, next, nil)
}

func (ctrl *Project) ExportPackage(ctx context.Context, r *request.ProjectExportPackage) (interface{}, error) {
	return ctrl.svc.ExportPackage(ctx, r.ProjectID)
}

func (ctrl *Project) CheckPackage(ctx context.Context, r *request.ProjectCheckPackage) (interface{}, error) {
	if !ctrl.ac.CanImportProjects(ctx) {
		return nil, service.ProjectErrNotAllowedToImport()
	}
	in, err := projectPackageInstall(r.Pkg, 0, "", r.LlmProviders)
	if err != nil {
		return nil, err
	}
	return ctrl.svc.CheckPackage(ctx, in)
}

func (ctrl *Project) InstallPackage(ctx context.Context, r *request.ProjectInstallPackage) (interface{}, error) {
	if !ctrl.ac.CanImportProjects(ctx) {
		return nil, service.ProjectErrNotAllowedToImport()
	}
	in, err := projectPackageInstall(r.Pkg, r.ProjectID, r.Name, r.LlmProviders)
	if err != nil {
		return nil, err
	}
	return ctrl.svc.InstallPackage(ctx, in)
}

// projectPackageInstall reads a package and the choices made for it out of a
// request.
func projectPackageInstall(raw json.RawMessage, projectID uint64, name string, llmProviders map[string]string) (in service.ProjectPackageInstall, err error) {
	if len(raw) == 0 {
		return in, errors.InvalidData("no project package given")
	}
	pkg := &service.ProjectPackage{}
	if err = json.Unmarshal(raw, pkg); err != nil {
		return in, errors.InvalidData("not a project package: %v", err)
	}
	return projectPackageChoices(pkg, projectID, name, llmProviders)
}

// projectPackageChoices is the install of a package with the choices a
// request made for it
func projectPackageChoices(pkg *service.ProjectPackage, projectID uint64, name string, llmProviders map[string]string) (in service.ProjectPackageInstall, err error) {
	in = service.ProjectPackageInstall{
		Package:      pkg,
		ProjectID:    projectID,
		Name:         name,
		LLMProviders: make(map[uint64]uint64, len(llmProviders)),
	}

	for ref, id := range llmProviders {
		r, _ := strconv.ParseUint(ref, 10, 64)
		i, _ := strconv.ParseUint(id, 10, 64)
		if r == 0 || i == 0 {
			return in, errors.InvalidData("LLM providers are chosen as package ref to provider ID")
		}
		in.LLMProviders[r] = i
	}
	return in, nil
}

func (ctrl *Project) ListRevisions(ctx context.Context, r *request.ProjectListRevisions) (interface{}, error) {
	set, err := ctrl.svc.ListRevisions(ctx, r.ProjectID)
	if err != nil {
		return nil, err
	}
	return ctrl.makeFilterPayload(ctx, set, types.ProjectFilter{}, nil)
}

func (ctrl *Project) Gates(ctx context.Context, r *request.ProjectGates) (interface{}, error) {
	return ctrl.svc.Gates(ctx, r.ProjectID)
}

func (ctrl *Project) Changelog(ctx context.Context, r *request.ProjectChangelog) (interface{}, error) {
	set, err := ctrl.svc.Changelog(ctx, r.ProjectID, r.BeforeActionID, r.Limit)
	if err != nil {
		return nil, err
	}
	return map[string]any{"set": set}, nil
}

func (ctrl *Project) EventLog(ctx context.Context, r *request.ProjectEventLog) (interface{}, error) {
	f, err := eventLogFilter(r.From, r.To, r.Stage, r.Outcome, r.ActorID, r.TraceID)
	if err != nil {
		return nil, err
	}
	f.BeforeActionID, f.Limit, f.Search = r.BeforeActionID, r.Limit, r.Query
	set, next, err := ctrl.svc.EventLogPage(ctx, r.ProjectID, f)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"set": set}
	if next > 0 {
		out["next"] = strconv.FormatUint(next, 10)
	}
	return out, nil
}

func (ctrl *Project) EventLogCounts(ctx context.Context, r *request.ProjectEventLogCounts) (interface{}, error) {
	f, err := eventLogFilter(r.From, r.To, r.Stage, r.Outcome, r.ActorID, r.TraceID)
	if err != nil {
		return nil, err
	}
	f.Search = r.Query
	return ctrl.svc.EventLogCounts(ctx, r.ProjectID, f)
}

func (ctrl *Project) EventChain(ctx context.Context, r *request.ProjectEventChain) (interface{}, error) {
	return ctrl.svc.EventChain(ctx, r.ProjectID, r.ActionID)
}

// eventLogFilter reads the event log's query; outcome is "failed",
// "succeeded" or empty for both.
func eventLogFilter(from, to *time.Time, stage, outcome string, actorID uint64, traceID string) (service.ProjectEventLogFilter, error) {
	f := service.ProjectEventLogFilter{From: from, To: to, Stage: stage, ActorID: actorID, TraceID: traceID}
	switch outcome {
	case "":
	case "failed", "succeeded":
		failed := outcome == "failed"
		f.Failed = &failed
	default:
		return f, fmt.Errorf("unknown outcome %q (failed or succeeded)", outcome)
	}
	return f, nil
}

func (ctrl *Project) McpSessions(ctx context.Context, r *request.ProjectMcpSessions) (interface{}, error) {
	f, err := mcpHistoryFilter(r.Status, r.UserID, r.Client, nil, r.From)
	if err != nil {
		return nil, err
	}
	f.BeforeSessionID, f.Limit, f.Search = r.BeforeSessionID, r.Limit, r.Query
	set, err := ctrl.svc.McpSessions(ctx, r.ProjectID, f)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"set": set}
	if r.BeforeSessionID == 0 {
		if out["total"], err = ctrl.svc.McpSessionCount(ctx, r.ProjectID, f); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (ctrl *Project) McpSessionFacets(ctx context.Context, r *request.ProjectMcpSessionFacets) (interface{}, error) {
	return ctrl.svc.McpSessionFacets(ctx, r.ProjectID)
}

func (ctrl *Project) McpSession(ctx context.Context, r *request.ProjectMcpSession) (interface{}, error) {
	return ctrl.svc.McpSession(ctx, r.ProjectID, r.SessionID)
}

func (ctrl *Project) Approvals(ctx context.Context, r *request.ProjectApprovals) (interface{}, error) {
	set, err := ctrl.svc.Approvals(ctx, r.ProjectID, r.AllVersions)
	if err != nil {
		return nil, err
	}
	return map[string]any{"set": set}, nil
}

func (ctrl *Project) UpdateGates(ctx context.Context, r *request.ProjectUpdateGates) (interface{}, error) {
	return ctrl.svc.UpdateGates(ctx, r.ProjectID, types.ProjectGates{
		Keys:      r.Keys,
		Signatory: types.ProjectMemberRole(r.Signatory),
		Quorum:    r.Quorum,
		Requester: types.ProjectMemberRole(r.Requester),
		Evidence:  r.Evidence,
		Lapse:     r.Lapse,
	})
}

func (ctrl *Project) RaiseGateRequest(ctx context.Context, r *request.ProjectRaiseGateRequest) (interface{}, error) {
	return ctrl.svc.RaiseGateRequest(ctx, r.ProjectID, r.Gate, r.Note, r.ChangeType)
}

func (ctrl *Project) SignGateRequest(ctx context.Context, r *request.ProjectSignGateRequest) (interface{}, error) {
	return ctrl.svc.SignGateRequest(ctx, r.ProjectID, r.RequestID, r.Note)
}

func (ctrl *Project) SendBackGateRequest(ctx context.Context, r *request.ProjectSendBackGateRequest) (interface{}, error) {
	return ctrl.svc.SendBackGateRequest(ctx, r.ProjectID, r.RequestID, r.Note)
}

func (ctrl *Project) GetDeploymentPlan(ctx context.Context, r *request.ProjectGetDeploymentPlan) (interface{}, error) {
	return ctrl.svc.DeploymentPlan(ctx, r.ProjectID)
}

func (ctrl *Project) Publish(ctx context.Context, r *request.ProjectPublish) (interface{}, error) {
	p, err := ctrl.svc.Publish(ctx, r.ProjectID, types.PublishRequest{
		Confirm:        r.Confirm,
		Mappings:       r.Mappings,
		DiscardRecords: r.DiscardRecords,
	})
	return ctrl.makePayload(ctx, p, err)
}

func (ctrl *Project) makePayload(ctx context.Context, p *types.Project, err error) (*projectPayload, error) {
	if err != nil || p == nil {
		return nil, err
	}

	return &projectPayload{
		Project: service.ProjectAsRead(ctx, p),

		CanGrant:          ctrl.ac.CanGrant(ctx),
		CanUpdateProject:  ctrl.ac.CanUpdateProject(ctx, p),
		CanExportProject:  ctrl.ac.CanExportProject(ctx, p),
		CanDeleteProject:  ctrl.ac.CanDeleteProject(ctx, p),
		CanManageMembers:  ctrl.ac.CanManageMembersOnProject(ctx, p),
		CanReviseProject:  ctrl.ac.CanReviseProject(ctx, p),
		CanPublishProject: ctrl.ac.CanPublishProject(ctx, p),
	}, nil
}

func (ctrl *Project) makeFilterPayload(ctx context.Context, nn types.ProjectSet, f types.ProjectFilter, err error) (*projectSetPayload, error) {
	if err != nil {
		return nil, err
	}

	var (
		members map[uint64]types.ProjectMemberSet
		last    actionlog.LastActions
	)

	if f.IncMembers {
		if members, err = ctrl.svc.MembersOf(ctx, nn); err != nil {
			return nil, err
		}
	}

	// A caller who cannot read the action log gets no times rather than an error.
	if f.IncLastAction && ctrl.ac.CanReadActionLog(ctx) {
		if last, err = ctrl.svc.LastActionsOf(ctx, nn); err != nil {
			return nil, err
		}
	}

	var heads map[uint64]bool
	if f.IncViewer {
		if heads, err = ctrl.svc.ChainHeads(ctx, nn); err != nil {
			return nil, err
		}
	}

	msp := &projectSetPayload{Filter: f, Set: make([]*projectPayload, len(nn))}
	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)

		if f.IncViewer {
			msp.Set[i].Viewer = viewerOf(ctx, msp.Set[i], heads[nn[i].ID])
		}

		root := nn[i].RootProjectID()
		if f.IncMembers {
			msp.Set[i].Members = members[root]
			if msp.Set[i].Members == nil {
				msp.Set[i].Members = types.ProjectMemberSet{}
			}
		}

		if at, ok := last[root]; ok {
			msp.Set[i].LastActionAt = &at
		}
	}

	return msp, nil
}

// viewerOf is what the project's menu offers the caller; head says whether
// the version heads its chain.
func viewerOf(ctx context.Context, p *projectPayload, head bool) *projectViewer {
	v := &projectViewer{}
	if p.CanDeleteProject {
		switch {
		case p.ParentRevisionID == 0 && head:
			v.Deletes = "project"
		case p.Status == types.ProjectStatusDraft && p.ParentRevisionID != 0:
			v.Deletes = "version"
		}
	}
	v.ReadsAll, v.Reads = service.ProjectSectionsRead(ctx, p.ID)
	return v
}
