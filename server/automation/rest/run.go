package rest

import (
	"context"

	"github.com/crusttech/human/server/automation/rest/request"
	"github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	Run struct {
		svc runService
	}

	runService interface {
		Search(ctx context.Context, f types.RunFilter) (types.RunSet, types.RunFilter, error)
		LookupByID(ctx context.Context, runID uint64) (*types.Run, error)
	}

	runSetPayload struct {
		Filter types.RunFilter `json:"filter"`
		Set    types.RunSet    `json:"set"`
	}
)

func (Run) New() *Run {
	return &Run{svc: service.DefaultRun}
}

func (ctrl Run) List(ctx context.Context, r *request.RunList) (interface{}, error) {
	var (
		err error
		f   = types.RunFilter{
			Kind:         r.Kind,
			Status:       r.Status,
			AutomationID: r.AutomationID,
			Script:       r.Script,
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return nil, err
	}

	f.IncTotal = r.IncTotal

	set, f, err := ctrl.svc.Search(ctx, f)
	if err != nil {
		return nil, err
	}

	return runSetPayload{Filter: f, Set: set}, nil
}

func (ctrl Run) Read(ctx context.Context, r *request.RunRead) (interface{}, error) {
	return ctrl.svc.LookupByID(ctx, r.RunID)
}
