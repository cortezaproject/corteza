package rest

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectRequest struct {
		projectRequest projectRequestService
		ac             projectRequestAccessController
	}

	projectRequestPayload struct {
		*types.ProjectRequest

		// Ref is how the request is referred to, e.g. "INC-0001".
		Ref string `json:"ref"`

		// Versions it is tagged with, oldest first; Archived when the
		// Current version is not one of them, which leaves it read-only.
		Versions []string `json:"versions"`
		Archived bool     `json:"archived"`

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectRequestSetPayload struct {
		Filter types.ProjectRequestFilter `json:"filter"`
		Set    []*projectRequestPayload   `json:"set"`
	}

	projectRequestService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectRequest, error)
		Search(ctx context.Context, f types.ProjectRequestFilter) (types.ProjectRequestSet, types.ProjectRequestFilter, error)
		Create(ctx context.Context, r *types.ProjectRequest) (*types.ProjectRequest, error)
		Update(ctx context.Context, r *types.ProjectRequest) (*types.ProjectRequest, error)
		DeleteByID(ctx context.Context, id uint64) error
		RootOf(ctx context.Context, projectID uint64) uint64
		VersionTagger(ctx context.Context, rootID uint64) func(*types.ProjectRequest) ([]uint64, bool)
		Timeline(ctx context.Context, id uint64) (*service.RequestTimeline, error)
		Assign(ctx context.Context, projectID uint64, ids []uint64, assigneeID uint64, triaged bool) (types.ProjectRequestSet, error)
		Triage(ctx context.Context, projectID uint64, ids []uint64, accept bool) (types.ProjectRequestSet, error)
		Advise(ctx context.Context, id uint64) (*types.ProjectRequest, error)
		People(ctx context.Context, id uint64) (*service.RequestPeople, error)
		AddPerson(ctx context.Context, id, userID uint64, kind string) (*service.RequestPeople, error)
		RemovePerson(ctx context.Context, id, userID uint64) (*service.RequestPeople, error)
		Messages(ctx context.Context, id uint64) (types.ProjectRequestMessageSet, error)
		PostMessage(ctx context.Context, id uint64, body string) (*types.ProjectRequestMessage, error)
		EditMessage(ctx context.Context, id, messageID uint64, body string) (*types.ProjectRequestMessage, error)
	}

	projectRequestAccessController interface {
		CanUpdateProjectRequest(context.Context, *types.ProjectRequest) bool
		CanDeleteProjectRequest(context.Context, *types.ProjectRequest) bool
	}
)

func (ProjectRequest) New() *ProjectRequest {
	return &ProjectRequest{
		projectRequest: service.DefaultProjectRequest,
		ac:             service.DefaultAccessControl,
	}
}

func (ctrl *ProjectRequest) List(ctx context.Context, r *request.ProjectRequestList) (interface{}, error) {
	var (
		err error
		f   = types.ProjectRequestFilter{
			ProjectID:  r.ProjectID,
			Query:      r.Query,
			Type:       r.Type,
			RevisionID: r.RevisionID,
			VersionID:  r.VersionID,
			Status:     r.Status,
			Queue:      r.Queue,
			Channel:    r.Channel,
			AssigneeID: r.AssigneeID,
			WorkerID:   r.WorkerID,
			WatcherID:  r.WatcherID,
			SLAHot:     r.SlaHot,
			Untriaged:  r.Untriaged,
			RuleID:     r.RuleID,
			FiringID:   r.FiringID,
			ParentID:   r.ParentID,
			Deleted:    filter.State(r.Deleted),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return nil, err
	}
	f.IncTotal = r.IncTotal
	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return nil, err
	}

	set, f, err := ctrl.projectRequest.Search(ctx, f)
	if err != nil {
		return nil, err
	}

	out := &projectRequestSetPayload{Filter: f, Set: make([]*projectRequestPayload, len(set))}
	tag := ctrl.projectRequest.VersionTagger(ctx, f.ProjectID)
	for i, res := range set {
		out.Set[i] = ctrl.payloadWith(ctx, res, tag)
	}
	return out, nil
}

func (ctrl *ProjectRequest) Create(ctx context.Context, r *request.ProjectRequestCreate) (interface{}, error) {
	res, err := ctrl.projectRequest.Create(ctx, &types.ProjectRequest{
		ProjectID:        r.ProjectID,
		RevisionID:       r.RevisionID,
		Type:             r.Type,
		Title:            r.Title,
		Description:      r.Description,
		Status:           r.Status,
		Priority:         r.Priority,
		Queue:            r.Queue,
		Source:           r.Source,
		Channel:          r.Channel,
		RequesterID:      r.RequesterID,
		RequesterName:    r.RequesterName,
		RequesterContact: r.RequesterContact,
		AssigneeID:       r.AssigneeID,
		RiskScenarioID:   r.RiskScenarioID,
		AiSystemID:       r.AiSystemID,
		DueAt:            r.DueAt,
		ParentID:         r.ParentID,
		Untriaged:        !r.Triaged,
		Meta:             types.ProjectRequestMeta{Impact: r.Impact, Urgency: r.Urgency, Tags: r.Tags, Fields: r.Fields, Resolution: r.Resolution},
	})
	if err != nil {
		return nil, err
	}
	return ctrl.payload(ctx, res), nil
}

func (ctrl *ProjectRequest) Read(ctx context.Context, r *request.ProjectRequestRead) (interface{}, error) {
	res, err := ctrl.load(ctx, r.ProjectID, r.RequestID)
	if err != nil {
		return nil, err
	}
	return ctrl.payload(ctx, res), nil
}

func (ctrl *ProjectRequest) Update(ctx context.Context, r *request.ProjectRequestUpdate) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}

	res, err := ctrl.projectRequest.Update(ctx, &types.ProjectRequest{
		ID:               r.RequestID,
		Title:            r.Title,
		Description:      r.Description,
		Status:           r.Status,
		Priority:         r.Priority,
		Queue:            r.Queue,
		Source:           r.Source,
		Channel:          r.Channel,
		RequesterID:      r.RequesterID,
		RequesterName:    r.RequesterName,
		RequesterContact: r.RequesterContact,
		AssigneeID:       r.AssigneeID,
		RiskScenarioID:   r.RiskScenarioID,
		AiSystemID:       r.AiSystemID,
		DueAt:            r.DueAt,
		Untriaged:        !r.Triaged,
		Meta:             types.ProjectRequestMeta{Impact: r.Impact, Urgency: r.Urgency, Tags: r.Tags, Fields: r.Fields, Resolution: r.Resolution, TriageReason: r.TriageReason},
		UpdatedAt:        r.UpdatedAt,
	})
	if err != nil {
		return nil, err
	}
	return ctrl.payload(ctx, res), nil
}

func (ctrl *ProjectRequest) Delete(ctx context.Context, r *request.ProjectRequestDelete) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}
	return api.OK(), ctrl.projectRequest.DeleteByID(ctx, r.RequestID)
}

func (ctrl *ProjectRequest) Timeline(ctx context.Context, r *request.ProjectRequestTimeline) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}
	return ctrl.projectRequest.Timeline(ctx, r.RequestID)
}

func (ctrl *ProjectRequest) People(ctx context.Context, r *request.ProjectRequestPeople) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}
	return ctrl.projectRequest.People(ctx, r.RequestID)
}

func (ctrl *ProjectRequest) AddPerson(ctx context.Context, r *request.ProjectRequestAddPerson) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}
	return ctrl.projectRequest.AddPerson(ctx, r.RequestID, r.UserID, r.Kind)
}

func (ctrl *ProjectRequest) RemovePerson(ctx context.Context, r *request.ProjectRequestRemovePerson) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}
	return ctrl.projectRequest.RemovePerson(ctx, r.RequestID, r.UserID)
}

func (ctrl *ProjectRequest) Messages(ctx context.Context, r *request.ProjectRequestMessages) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}
	return ctrl.projectRequest.Messages(ctx, r.RequestID)
}

func (ctrl *ProjectRequest) PostMessage(ctx context.Context, r *request.ProjectRequestPostMessage) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}
	return ctrl.projectRequest.PostMessage(ctx, r.RequestID, r.Body)
}

func (ctrl *ProjectRequest) EditMessage(ctx context.Context, r *request.ProjectRequestEditMessage) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}
	return ctrl.projectRequest.EditMessage(ctx, r.RequestID, r.MessageID, r.Body)
}

func (ctrl *ProjectRequest) Assign(ctx context.Context, r *request.ProjectRequestAssign) (interface{}, error) {
	ids, err := requestIDs(r.RequestID)
	if err != nil {
		return nil, err
	}
	set, err := ctrl.projectRequest.Assign(ctx, r.ProjectID, ids, r.AssigneeID, r.Triaged)
	if err != nil {
		return nil, err
	}
	return ctrl.setPayload(ctx, r.ProjectID, set), nil
}

func (ctrl *ProjectRequest) Triage(ctx context.Context, r *request.ProjectRequestTriage) (interface{}, error) {
	ids, err := requestIDs(r.RequestID)
	if err != nil {
		return nil, err
	}
	set, err := ctrl.projectRequest.Triage(ctx, r.ProjectID, ids, r.Accept)
	if err != nil {
		return nil, err
	}
	return ctrl.setPayload(ctx, r.ProjectID, set), nil
}

func (ctrl *ProjectRequest) Advise(ctx context.Context, r *request.ProjectRequestAdvise) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.RequestID); err != nil {
		return nil, err
	}
	res, err := ctrl.projectRequest.Advise(ctx, r.RequestID)
	if err != nil {
		return nil, err
	}
	return ctrl.payload(ctx, res), nil
}

// requestIDs is a list of request IDs as numbers.
func requestIDs(ss []string) ([]uint64, error) {
	ids := make([]uint64, 0, len(ss))
	for _, s := range ss {
		id, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, service.ProjectRequestErrInvalidID()
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// setPayload is set as a list, each request tagged with its versions.
func (ctrl *ProjectRequest) setPayload(ctx context.Context, projectID uint64, set types.ProjectRequestSet) *projectRequestSetPayload {
	out := &projectRequestSetPayload{Set: make([]*projectRequestPayload, len(set))}
	tag := ctrl.projectRequest.VersionTagger(ctx, ctrl.projectRequest.RootOf(ctx, projectID))
	for i, res := range set {
		out.Set[i] = ctrl.payloadWith(ctx, res, tag)
	}
	return out
}

// load reads a request of the chain projectID belongs to.
func (ctrl *ProjectRequest) load(ctx context.Context, projectID, requestID uint64) (*types.ProjectRequest, error) {
	res, err := ctrl.projectRequest.FindByID(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if res.ProjectID != ctrl.projectRequest.RootOf(ctx, projectID) {
		return nil, service.ProjectRequestErrNotFound()
	}
	return res, nil
}

func (ctrl *ProjectRequest) payload(ctx context.Context, res *types.ProjectRequest) *projectRequestPayload {
	return ctrl.payloadWith(ctx, res, ctrl.projectRequest.VersionTagger(ctx, res.ProjectID))
}

func (ctrl *ProjectRequest) payloadWith(ctx context.Context, res *types.ProjectRequest, tag func(*types.ProjectRequest) ([]uint64, bool)) *projectRequestPayload {
	tags, archived := tag(res)
	versions := make([]string, len(tags))
	for i, id := range tags {
		versions[i] = strconv.FormatUint(id, 10)
	}
	return &projectRequestPayload{
		ProjectRequest: res,
		Ref:            res.Ref(),
		Versions:       versions,
		Archived:       archived,
		CanUpdate:      !archived && ctrl.ac.CanUpdateProjectRequest(ctx, res),
		CanDelete:      ctrl.ac.CanDeleteProjectRequest(ctx, res),
	}
}
