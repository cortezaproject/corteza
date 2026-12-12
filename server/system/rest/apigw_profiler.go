package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/apigw/profiler"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	profilerService interface {
		Hits(context.Context, types.ApigwProfilerFilter) (types.ApigwProfilerHitSet, types.ApigwProfilerFilter, error)
		HitsAggregated(context.Context, types.ApigwProfilerFilter) (types.ApigwProfilerAggregationSet, types.ApigwProfilerFilter, error)
		Purge(context.Context, *profiler.PurgeFilter) error
	}

	ApigwProfiler struct {
		svc profilerService
	}

	profilerRoutePayload struct {
		*types.ApigwProfilerHit
	}

	profilerHitPayload struct {
		*types.ApigwProfilerAggregation
	}

	profilerRouteSetPayload struct {
		Filter types.ApigwProfilerFilter `json:"filter"`
		Set    []*profilerRoutePayload   `json:"set"`
	}

	profilerHitSetPayload struct {
		Filter types.ApigwProfilerFilter `json:"filter"`
		Set    []*profilerHitPayload     `json:"set"`
	}
)

func (ApigwProfiler) New() *ApigwProfiler {
	return &ApigwProfiler{
		svc: service.DefaultApigwProfiler,
	}
}

// List displays the the aggregated list of routes
func (ctrl *ApigwProfiler) Aggregation(ctx context.Context, r *request.ApigwProfilerAggregation) (interface{}, error) {
	var (
		err error
		f   = types.ApigwProfilerFilter{
			Path:   r.Path,
			Before: r.Before,
		}
	)

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return nil, err
	}

	if f.Paging, err = filter.NewPaging(r.Limit, ""); err != nil {
		return nil, err
	}

	set, f, err := ctrl.svc.HitsAggregated(ctx, f)

	return ctrl.makeFilterPayload(ctx, set, f, err)
}

// Route displays the list of hits per-route
func (ctrl *ApigwProfiler) Route(ctx context.Context, r *request.ApigwProfilerRoute) (interface{}, error) {
	var (
		err error
		f   = types.ApigwProfilerFilter{
			Path:   r.RouteID,
			Before: r.Before,
		}
	)

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return nil, err
	}

	if f.Paging, err = filter.NewPaging(r.Limit, ""); err != nil {
		return nil, err
	}

	set, f, err := ctrl.svc.Hits(ctx, f)

	return ctrl.makeRouteFilterPayload(ctx, set, f, err)
}

// Hit displays the details of a certain hit on a route
func (ctrl *ApigwProfiler) Hit(ctx context.Context, r *request.ApigwProfilerHit) (interface{}, error) {
	var (
		f = types.ApigwProfilerFilter{
			Hit: r.HitID,
		}
	)

	set, f, err := ctrl.svc.Hits(ctx, f)

	if err != nil || len(set) != 1 {
		return nil, err
	}

	return ctrl.makeRoutePayload(ctx, set[0], nil)
}

func (ctrl *ApigwProfiler) PurgeAll(ctx context.Context, r *request.ApigwProfilerPurgeAll) (interface{}, error) {
	var (
		f = &profiler.PurgeFilter{}
	)

	return nil, ctrl.svc.Purge(ctx, f)
}

func (ctrl *ApigwProfiler) Purge(ctx context.Context, r *request.ApigwProfilerPurge) (interface{}, error) {
	// a missing or invalid route ID parses to 0, which would purge all hits
	if r.RouteID == 0 {
		return nil, service.ApigwRouteErrInvalidID()
	}

	var (
		f = &profiler.PurgeFilter{
			RouteID: r.RouteID,
		}
	)

	return nil, ctrl.svc.Purge(ctx, f)
}

func (ctrl *ApigwProfiler) PurgePath(ctx context.Context, r *request.ApigwProfilerPurgePath) (interface{}, error) {
	// an empty path would purge all hits
	if r.Path == "" {
		return nil, service.ApigwRouteErrInvalidEndpoint()
	}

	return nil, ctrl.svc.Purge(ctx, &profiler.PurgeFilter{Path: r.Path})
}

func (ctrl *ApigwProfiler) makePayload(ctx context.Context, q *types.ApigwProfilerAggregation, err error) (*profilerHitPayload, error) {
	if err != nil || q == nil {
		return nil, err
	}

	qq := &profilerHitPayload{
		ApigwProfilerAggregation: q,
	}

	return qq, nil
}

func (ctrl *ApigwProfiler) makeFilterPayload(ctx context.Context, nn types.ApigwProfilerAggregationSet, f types.ApigwProfilerFilter, err error) (*profilerHitSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &profilerHitSetPayload{Filter: f, Set: make([]*profilerHitPayload, len(nn))}

	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}

func (ctrl *ApigwProfiler) makeRoutePayload(ctx context.Context, q *types.ApigwProfilerHit, err error) (*profilerRoutePayload, error) {
	if err != nil || q == nil {
		return nil, err
	}

	return &profilerRoutePayload{q}, nil
}

func (ctrl *ApigwProfiler) makeRouteFilterPayload(ctx context.Context, nn types.ApigwProfilerHitSet, f types.ApigwProfilerFilter, err error) (*profilerRouteSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &profilerRouteSetPayload{Filter: f, Set: make([]*profilerRoutePayload, len(nn))}

	for i := range nn {
		msp.Set[i], _ = ctrl.makeRoutePayload(ctx, nn[i], nil)
	}

	return msp, nil
}
