package rest

import (
	"context"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// ProjectRequestDesk lists Manage requests and gate requests across projects:
// the service desk.
type ProjectRequestDesk struct {
	ProjectRequest
	projects interface {
		DeskApprovals(ctx context.Context) ([]*types.ProjectApprovalItem, error)
	}
	settings interface {
		Update(context.Context, service.DeskSettingsUpdate) (*types.DeskChange, error)
	}
	overview interface {
		DeskOverview(context.Context, time.Time) (map[string]*service.DeskQueueOverview, error)
	}
}

func (ProjectRequestDesk) New() *ProjectRequestDesk {
	return &ProjectRequestDesk{
		ProjectRequest: *ProjectRequest{}.New(),
		projects:       service.DefaultProject,
		settings:       service.DefaultDeskSettings,
		overview:       service.DefaultProjectRequest,
	}
}

func (ctrl *ProjectRequestDesk) Approvals(ctx context.Context, _ *request.ProjectRequestDeskApprovals) (interface{}, error) {
	set, err := ctrl.projects.DeskApprovals(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"set": set}, nil
}

// Settings saves the desk's service levels and queues and returns the change
// log entry the save made.
func (ctrl *ProjectRequestDesk) Settings(ctx context.Context, r *request.ProjectRequestDeskSettings) (interface{}, error) {
	return ctrl.settings.Update(ctx, service.DeskSettingsUpdate{SLA: r.Sla, Queues: r.Queues, Advisor: r.Advisor, Approvals: r.Approvals, Intake: r.Intake, Reason: r.Reason})
}

// Overview counts each queue's requests the caller reads, by the queue.
func (ctrl *ProjectRequestDesk) Overview(ctx context.Context, _ *request.ProjectRequestDeskOverview) (interface{}, error) {
	queues, err := ctrl.overview.DeskOverview(ctx, time.Now())
	if err != nil {
		return nil, err
	}
	return map[string]any{"queues": queues}, nil
}

func (ctrl *ProjectRequestDesk) List(ctx context.Context, r *request.ProjectRequestDeskList) (interface{}, error) {
	var (
		err error
		f   = types.ProjectRequestFilter{
			ProjectID:     r.ProjectID,
			VersionID:     r.VersionID,
			Query:         r.Query,
			Type:          r.Type,
			Status:        r.Status,
			Priority:      r.Priority,
			Queue:         r.Queue,
			Channel:       r.Channel,
			AssigneeID:    r.AssigneeID,
			WorkerID:      r.WorkerID,
			WatcherID:     r.WatcherID,
			SLAHot:        r.SlaHot,
			Untriaged:     r.Untriaged,
			ResolvedAfter: r.ResolvedAfter,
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

	// Each chain's versions are read once, whichever of its requests come first.
	taggers := map[uint64]func(*types.ProjectRequest) ([]uint64, bool){}
	out := &projectRequestSetPayload{Filter: f, Set: make([]*projectRequestPayload, len(set))}
	for i, res := range set {
		tag, ok := taggers[res.ProjectID]
		if !ok {
			tag = ctrl.projectRequest.VersionTagger(ctx, res.ProjectID)
			taggers[res.ProjectID] = tag
		}
		out.Set[i] = ctrl.payloadWith(ctx, res, tag)
	}
	return out, nil
}
