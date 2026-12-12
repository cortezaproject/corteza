package service

import (
	"cmp"
	"context"
	"encoding/base64"
	"fmt"
	"io/ioutil"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/apigw"
	"github.com/crusttech/human/server/pkg/apigw/profiler"
	pkgHttp "github.com/crusttech/human/server/pkg/http"
	"github.com/crusttech/human/server/system/types"
)

var (
	// request headers masked in profiler hits so captured
	// credentials are not exposed to whoever can read the profiler
	profilerMaskedHeaders = []string{"Authorization", "Proxy-Authorization", "Cookie"}

	sortAggFields   = []string{"path", "count", "size_min", "size_max", "size_avg", "time_min", "time_max", "time_avg"}
	sortRouteFields = []string{"time_start", "time_finish", "time_duration", "content_length", "http_status_code", "http_method"}
)

const (
	// default fallback on amount of items
	FILTER_NUM_ITEMS = 20
)

type (
	apigwProfiler struct {
		ac profilerAccessController
	}

	profilerAccessController interface {
		CanSearchApigwRoutes(context.Context) bool
		CanReadApigwRoute(context.Context, *types.ApigwRoute) bool
		CanUpdateApigwRoute(context.Context, *types.ApigwRoute) bool
	}
)

func Profiler() *apigwProfiler {
	return &apigwProfiler{
		ac: DefaultAccessControl,
	}
}

// HitsAggregated fetches a list of hits from integration gateway profiler
func (svc *apigwProfiler) Hits(ctx context.Context, filter types.ApigwProfilerFilter) (r types.ApigwProfilerHitSet, f types.ApigwProfilerFilter, err error) {

	f = filter
	r = make(types.ApigwProfilerHitSet, 0)

	if !svc.ac.CanSearchApigwRoutes(ctx) {
		err = ApigwRouteErrNotAllowedToSearch()
		return
	}

	uDec, err := base64.URLEncoding.DecodeString(filter.Path)

	if err != nil {
		return
	}

	filter.Path = string(uDec)

	if filter.Path == "" && filter.Hit == "" {
		err = fmt.Errorf("fetching all hits (no route and hit specified) not supported")
		return
	}

	var sorting = profiler.Sort{
		Hit:  filter.Hit,
		Path: filter.Path,
	}

	var (
		list = apigw.Service().Profiler().Hits(sorting)
	)

	var pp = ""

	for k, _ := range list {
		if filter.Hit != "" {
			pp = k
			break
		}

		if filter.Path != "" && k == filter.Path {
			pp = k
			break
		}
	}

	if pp == "" {
		return
	}

	canRead := svc.hitReadChecker(ctx)

	for _, h := range list[pp] {
		if !canRead(h) {
			continue
		}

		hh := &types.ApigwProfilerHit{
			ID: h.ID,

			Route:   h.Route,
			Status:  h.Status,
			Request: maskProfilerRequest(h.R),

			Ts: h.Ts,
			Tf: h.Tf,
			D:  h.D,
			Dr: float64(h.D.Microseconds()) / 1000,
		}

		// fetch body only on hit details
		if filter.Hit != "" {
			hh.Body, _ = ioutil.ReadAll(hh.Request.Body)
		}

		r = append(r, hh)
	}

	// sort
	sortHits(&r, &f)

	// filter sorted
	filterHits(&r, &f)

	return
}

// HitsAggregated fetches a list of hits from integration gateway profiler
// and aggregates them with assigned filters
func (svc *apigwProfiler) HitsAggregated(ctx context.Context, filter types.ApigwProfilerFilter) (r types.ApigwProfilerAggregationSet, f types.ApigwProfilerFilter, err error) {
	f = filter
	r = make(types.ApigwProfilerAggregationSet, 0)

	if !svc.ac.CanSearchApigwRoutes(ctx) {
		err = ApigwRouteErrNotAllowedToSearch()
		return
	}

	uDec, err := base64.URLEncoding.DecodeString(filter.Path)

	if err != nil {
		return
	}

	filter.Path = string(uDec)

	var (
		list = apigw.Service().Profiler().Hits(profiler.Sort{
			Path: filter.Path,
		})

		tsum, tmin, tmax time.Duration
		ssum, smin, smax int64
		i                uint64 = 1

		canRead = svc.hitReadChecker(ctx)
	)

	for p, v := range list {
		tmin, tmax, tsum = time.Hour, 0, 0
		smin, smax, ssum = math.MaxInt64, 0, 0

		i = 0

		for _, vv := range v {
			if !canRead(vv) {
				continue
			}

			var (
				d = *vv.D
				s = vv.R.ContentLength
			)

			if d < tmin {
				tmin = d
			}

			if d > tmax {
				tmax = d
			}

			if s < smin {
				smin = s
			}

			if s > smax {
				smax = s
			}

			tsum += d
			ssum += s
			i++
		}

		if i == 0 {
			continue
		}

		r = append(r, &types.ApigwProfilerAggregation{
			Path:  p,
			Count: i,
			Tmin:  float64(tmin.Microseconds()) / 1000,
			Tmax:  float64(tmax.Microseconds()) / 1000,
			Tavg:  float64(tsum.Microseconds()) / float64(i) / 1000,
			Smin:  smin,
			Smax:  smax,
			Savg:  float64(ssum) / float64(i),
		})
	}

	// sort first, by primary and secondary fields
	// primary is the one chosen
	// secondary is path
	sortAggregation(&r, &f)

	// filter
	filterAggregation(&r, &f)

	return
}

func (svc *apigwProfiler) Purge(ctx context.Context, f *profiler.PurgeFilter) error {
	if f.Path != "" {
		if err := svc.canPurgePath(ctx, f.Path); err != nil {
			return err
		}
	} else if f.RouteID == 0 {
		if !svc.ac.CanSearchApigwRoutes(ctx) {
			return ApigwRouteErrNotAllowedToSearch()
		}

		// purging all hits takes update permission on every profiled route
		for routeID := range profiledRoutes() {
			if !svc.ac.CanUpdateApigwRoute(ctx, &types.ApigwRoute{ID: routeID}) {
				return ApigwRouteErrNotAllowedToUpdate()
			}
		}
	} else if !svc.ac.CanUpdateApigwRoute(ctx, &types.ApigwRoute{ID: f.RouteID}) {
		return ApigwRouteErrNotAllowedToUpdate()
	}

	apigw.Service().Profiler().Purge(f)
	return nil
}

// canPurgePath checks the rights to purge the hits on a request path:
// update on every route among them, and routes search for hits not
// bound to a route
func (svc *apigwProfiler) canPurgePath(ctx context.Context, path string) error {
	checked := make(map[uint64]bool)

	for _, h := range apigw.Service().Profiler().Hits(profiler.Sort{Path: path})[path] {
		if checked[h.Route] {
			continue
		}

		checked[h.Route] = true

		if h.Route == 0 {
			if !svc.ac.CanSearchApigwRoutes(ctx) {
				return ApigwRouteErrNotAllowedToSearch()
			}
		} else if !svc.ac.CanUpdateApigwRoute(ctx, &types.ApigwRoute{ID: h.Route}) {
			return ApigwRouteErrNotAllowedToUpdate()
		}
	}

	return nil
}

// profiledRoutes returns IDs of routes with captured hits
func profiledRoutes() map[uint64]bool {
	routes := make(map[uint64]bool)

	for _, hh := range apigw.Service().Profiler().Hits(profiler.Sort{}) {
		for _, h := range hh {
			if h.Route != 0 {
				routes[h.Route] = true
			}
		}
	}

	return routes
}

// maskProfilerRequest returns a copy of the captured request
// with credential headers masked
func maskProfilerRequest(r *pkgHttp.Request) pkgHttp.Request {
	rr := *r

	if r.Request == nil || r.Header == nil {
		return rr
	}

	rr.Request = r.Request.Clone(r.Context())

	for _, k := range profilerMaskedHeaders {
		if len(rr.Header.Values(k)) > 0 {
			rr.Header.Set(k, "[masked]")
		}
	}

	return rr
}

// hitReadChecker returns a function that checks if the current user
// can read hits captured on a route; results are cached per route
//
// Hits not bound to a route (captured by the global profiler)
// are covered by the routes search check
func (svc *apigwProfiler) hitReadChecker(ctx context.Context) func(*profiler.Hit) bool {
	cache := make(map[uint64]bool)

	return func(h *profiler.Hit) bool {
		if h.Route == 0 {
			return true
		}

		if can, ok := cache[h.Route]; ok {
			return can
		}

		cache[h.Route] = svc.ac.CanReadApigwRoute(ctx, &types.ApigwRoute{ID: h.Route})
		return cache[h.Route]
	}
}

// sortAggregation sorts by the first sort field given, path when none,
// with path breaking ties
func sortAggregation(list *types.ApigwProfilerAggregationSet, filter *types.ApigwProfilerFilter) {
	field, desc := sortField(filter, sortAggFields, "path", false)

	slices.SortStableFunc(*list, func(a, b *types.ApigwProfilerAggregation) int {
		c := compareAggregation(field, a, b)
		if desc {
			c = -c
		}

		if c == 0 {
			c = strings.Compare(a.Path, b.Path)
		}

		return c
	})
}

// sortHits sorts by the first sort field given, newest first when none,
// with the newer hit first on ties
func sortHits(list *types.ApigwProfilerHitSet, filter *types.ApigwProfilerFilter) {
	field, desc := sortField(filter, sortRouteFields, "time_start", true)

	slices.SortStableFunc(*list, func(a, b *types.ApigwProfilerHit) int {
		c := compareHit(field, a, b)
		if desc {
			c = -c
		}

		if c == 0 {
			c = b.Ts.Compare(*a.Ts)
		}

		return c
	})
}

// sortField returns the first of the accepted fields the filter sorts by
func sortField(filter *types.ApigwProfilerFilter, accepted []string, def string, defDesc bool) (string, bool) {
	for _, ff := range accepted {
		if fe := filter.Sort.Get(ff); fe != nil {
			return ff, fe.Descending
		}
	}

	return def, defDesc
}

func compareAggregation(field string, a, b *types.ApigwProfilerAggregation) int {
	switch field {
	case "count":
		return cmp.Compare(a.Count, b.Count)
	case "size_min":
		return cmp.Compare(a.Smin, b.Smin)
	case "size_max":
		return cmp.Compare(a.Smax, b.Smax)
	case "size_avg":
		return cmp.Compare(a.Savg, b.Savg)
	case "time_min":
		return cmp.Compare(a.Tmin, b.Tmin)
	case "time_max":
		return cmp.Compare(a.Tmax, b.Tmax)
	case "time_avg":
		return cmp.Compare(a.Tavg, b.Tavg)
	default:
		return strings.Compare(a.Path, b.Path)
	}
}

func compareHit(field string, a, b *types.ApigwProfilerHit) int {
	switch field {
	case "time_finish":
		return a.Tf.Compare(*b.Tf)
	case "time_duration":
		return cmp.Compare(*a.D, *b.D)
	case "content_length":
		return cmp.Compare(a.Request.ContentLength, b.Request.ContentLength)
	case "http_status_code":
		return cmp.Compare(a.Status, b.Status)
	case "http_method":
		return strings.Compare(a.Request.Method, b.Request.Method)
	default:
		return a.Ts.Compare(*b.Ts)
	}
}

func filterAggregation(list *types.ApigwProfilerAggregationSet, filter *types.ApigwProfilerFilter) {
	var (
		dec   string = ""
		i     uint   = 0
		start        = filter.Before == ""
	)

	// without a limit every path is listed
	limit := filter.Limit
	if limit == 0 {
		limit = math.MaxUint
	}

	dec, _ = decodeRoutePath(filter.Before)

	*list, _ = list.Filter(func(apa *types.ApigwProfilerAggregation) (bool, error) {
		if start {
			if i < limit {
				i++
				return true, nil
			}

			if i == limit {
				filter.Next = encodeRoutePath(apa.Path)
				i++
				return false, nil
			}
		}

		if !start {
			start = apa.Path == dec

			if start {
				i = 1
				return true, nil
			}
		}

		return false, nil
	})
}

func filterHits(list *types.ApigwProfilerHitSet, filter *types.ApigwProfilerFilter) {
	var (
		i     uint = 0
		start      = filter.Before == ""
	)

	if filter.Limit == 0 {
		filter.Limit = FILTER_NUM_ITEMS
	}

	*list, _ = list.Filter(func(aph *types.ApigwProfilerHit) (bool, error) {

		if start {
			if i < filter.Limit {
				i++
				return true, nil
			}

			if i == filter.Limit {
				filter.Next = aph.ID
				i++
				return false, nil
			}
		}

		if !start {
			start = aph.ID == filter.Before

			if start {
				i = 1
				return true, nil
			}
		}

		return false, nil
	})
}

func encodeRoutePath(p string) string {
	return base64.URLEncoding.EncodeToString([]byte(p))
}

func decodeRoutePath(p string) (s string, err error) {
	b, err := base64.URLEncoding.DecodeString(p)
	s = string(b)

	return
}
