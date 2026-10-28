package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/types"
)

// ProjectRequestDesk lists Manage requests across projects: the service desk.
type ProjectRequestDesk struct {
	ProjectRequest
}

func (ProjectRequestDesk) New() *ProjectRequestDesk {
	return &ProjectRequestDesk{ProjectRequest: *ProjectRequest{}.New()}
}

func (ctrl *ProjectRequestDesk) List(ctx context.Context, r *request.ProjectRequestDeskList) (interface{}, error) {
	var (
		err error
		f   = types.ProjectRequestFilter{
			ProjectID:  r.ProjectID,
			VersionID:  r.VersionID,
			Query:      r.Query,
			Type:       r.Type,
			Status:     r.Status,
			Priority:   r.Priority,
			AssigneeID: r.AssigneeID,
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
