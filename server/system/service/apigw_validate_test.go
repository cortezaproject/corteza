package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/apigw"
	agtypes "github.com/crusttech/human/server/pkg/apigw/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

type apigwAllowAll struct{}

func (apigwAllowAll) CanGrant(context.Context) bool                               { return true }
func (apigwAllowAll) CanSearchApigwRoutes(context.Context) bool                   { return true }
func (apigwAllowAll) CanCreateApigwRoute(context.Context) bool                    { return true }
func (apigwAllowAll) CanReadApigwRoute(context.Context, *types.ApigwRoute) bool   { return true }
func (apigwAllowAll) CanUpdateApigwRoute(context.Context, *types.ApigwRoute) bool { return true }
func (apigwAllowAll) CanDeleteApigwRoute(context.Context, *types.ApigwRoute) bool { return true }

func newTestApigw(t *testing.T) (*apigwRoute, *apigwFilter, store.Storer) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	require.NoError(t, store.TruncateApigwFilters(ctx, s))
	require.NoError(t, store.TruncateApigwRoutes(ctx, s))

	apigw.Setup(agtypes.Config{Enabled: true}, zap.NewNop(), s)

	route := &apigwRoute{store: s, ac: apigwAllowAll{}}
	flt := &apigwFilter{store: s, ac: apigwAllowAll{}, services: &apigwFilterServices{route: route}}
	return route, flt, s
}

func storedRoutes(t *testing.T, s store.Storer) types.ApigwRouteSet {
	rr, _, err := store.SearchApigwRoutes(context.Background(), s, types.ApigwRouteFilter{Deleted: filter.StateInclusive, Disabled: filter.StateInclusive})
	require.NoError(t, err)
	return rr
}

// A route chi cannot register is refused on save and never stored.
func TestApigwRouteSaveRefusesUnroutableEndpoint(t *testing.T) {
	var (
		ctx          = context.Background()
		route, _, s  = newTestApigw(t)
		req          = require.New(t)
		invalidRoute = []types.ApigwRoute{
			{Endpoint: "api/hook", Method: "POST"},
			{Endpoint: "/a/{id", Method: "GET"},
			{Endpoint: "/a/*/b", Method: "GET"},
			{Endpoint: "/r/{id:[}", Method: "GET"},
			{Endpoint: "/foo", Method: "FOO"},
			{Endpoint: "/foo", Method: ""},
		}
	)

	for _, r := range invalidRoute {
		r := r
		r.Enabled = true
		_, err := route.Create(ctx, &r)
		req.Error(err, "%s %s", r.Method, r.Endpoint)
		req.Equal("invalidEndpoint", errType(err), "%s %s", r.Method, r.Endpoint)
	}
	req.Empty(storedRoutes(t, s))

	ok, err := route.Create(ctx, &types.ApigwRoute{Endpoint: "/hook/{id}", Method: "post", Enabled: true})
	req.NoError(err)

	for _, r := range invalidRoute {
		upd := ok.Clone()
		upd.Endpoint, upd.Method = r.Endpoint, r.Method
		_, err = route.Update(ctx, upd)
		req.Equal("invalidEndpoint", errType(err), "%s %s", r.Method, r.Endpoint)
	}

	stored := storedRoutes(t, s)
	req.Len(stored, 1)
	req.Equal("/hook/{id}", stored[0].Endpoint)
}

// A filter whose params would not load is refused on save and never stored.
func TestApigwFilterSaveRefusesParamsThatDoNotLoad(t *testing.T) {
	var (
		ctx            = context.Background()
		route, flt, s  = newTestApigw(t)
		req            = require.New(t)
		invalidFilters = []types.ApigwFilter{
			{Ref: "webhookAuth", Kind: string(agtypes.PreFilter), Params: types.ApigwFilterParams{"type": "bearer", "bearer": map[string]any{"secret": "s"}}},
			{Ref: "header", Kind: string(agtypes.PreFilter), Params: types.ApigwFilterParams{"expr": `headers["X-Key"] == ("s"`}},
			{Ref: "queryParam", Kind: string(agtypes.PreFilter), Params: types.ApigwFilterParams{"expr": `query.key ==`}},
			{Ref: "proxy", Kind: string(agtypes.Processer), Params: types.ApigwFilterParams{
				"location": "https://example.com",
				"auth":     map[string]any{"type": "oauth2", "params": map[string]any{"client": "c", "secret": "s"}},
			}},
			{Ref: "noSuchFilter", Kind: string(agtypes.PreFilter)},
		}
	)

	r, err := route.Create(ctx, &types.ApigwRoute{Endpoint: "/guarded", Method: "GET", Enabled: true})
	req.NoError(err)

	for _, f := range invalidFilters {
		f := f
		f.Route, f.Enabled = r.ID, true
		_, err = flt.Create(ctx, &f)
		req.Error(err, f.Ref)
		req.Contains(err.Error(), "invalid params for filter", f.Ref)
	}

	ff, _, err := store.SearchApigwFilters(ctx, s, types.ApigwFilterFilter{RouteID: r.ID, Deleted: filter.StateInclusive, Disabled: filter.StateInclusive})
	req.NoError(err)
	req.Empty(ff)

	good, err := flt.Create(ctx, &types.ApigwFilter{Route: r.ID, Enabled: true, Ref: "header", Kind: string(agtypes.PreFilter), Params: types.ApigwFilterParams{"expr": `headers["X-Key"] == "s"`}})
	req.NoError(err)

	for _, f := range invalidFilters {
		upd := good.Clone()
		upd.Ref, upd.Kind, upd.Params = f.Ref, f.Kind, f.Params
		_, err = flt.Update(ctx, upd)
		req.Error(err, f.Ref)
		req.Contains(err.Error(), "invalid params for filter", f.Ref)
	}

	stored, err := store.LookupApigwFilterByID(ctx, s, good.ID)
	req.NoError(err)
	req.Equal("header", stored.Ref)
	req.Equal(`headers["X-Key"] == "s"`, stored.Params["expr"])

	// a filter stored with broken params can still be switched off
	broken := good.Clone()
	broken.Params = types.ApigwFilterParams{"expr": `headers["X-Key"] == ("s"`}
	req.NoError(store.UpdateApigwFilter(ctx, s, broken))

	broken.Enabled = false
	_, err = flt.Update(ctx, broken)
	req.NoError(err)
}
