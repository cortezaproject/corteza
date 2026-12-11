package apigw

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/apigw/registry"
	"github.com/crusttech/human/server/pkg/apigw/types"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	st "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// brokenRouteService serves the given routes and filters from a mock store,
// with the preloaded filters plus testDispatch, which notes that it ran
func brokenRouteService(ran *bool, routes st.ApigwRouteSet, filters st.ApigwFilterSet) *apigw {
	cfg := types.Config{Enabled: true}
	reg := registry.NewRegistry(cfg)
	reg.Preload()
	reg.Add("testDispatch", recordingHandler{ran: ran})

	return &apigw{
		log: zap.NewNop(),
		reg: reg,
		cfg: cfg,
		storer: types.MockStorer{
			R: func(context.Context, st.ApigwRouteFilter) (st.ApigwRouteSet, st.ApigwRouteFilter, error) {
				return routes, st.ApigwRouteFilter{}, nil
			},
			F: func(_ context.Context, f st.ApigwFilterFilter) (out st.ApigwFilterSet, _ st.ApigwFilterFilter, _ error) {
				for _, flt := range filters {
					if flt.Route == f.RouteID {
						out = append(out, flt)
					}
				}
				return out, f, nil
			},
		},
	}
}

func serve(s *apigw, method, path, body string, hdr map[string]string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	s.ServeHTTP(rec, r)
	return rec
}

// A webhook route whose webhookAuth params do not load refuses every call
// and runs none of its processers.
func Test_webhookRouteWithBrokenAuthFailsClosed(t *testing.T) {
	var (
		req = require.New(t)
		ran = false
	)

	s := brokenRouteService(&ran,
		st.ApigwRouteSet{{
			ID: 1, Endpoint: "/hook", Method: "POST", Enabled: true,
			Meta: st.ApigwRouteMeta{Labels: map[string]labelTypes.LabelValue{
				"human.webhookEvent": {Val: "emailReceived"},
			}},
		}},
		st.ApigwFilterSet{
			{ID: 1, Route: 1, Ref: "webhookAuth", Kind: string(types.PreFilter), Params: st.ApigwFilterParams{"type": "bearer", "bearer": map[string]any{"secret": "s"}}},
			{ID: 2, Route: 1, Ref: "testDispatch", Kind: string(types.Processer), Weight: 100},
		},
	)

	req.NoError(s.Reload(context.Background()))

	rec := serve(s, "POST", "/hook", `{}`, nil)
	req.NotEqual(http.StatusOK, rec.Code)
	req.False(ran, "the processer ran on a webhook route whose auth did not load")
}

// A route guarded by a header prefilter whose expression does not parse
// refuses every call.
func Test_headerRouteWithBrokenExprFailsClosed(t *testing.T) {
	var (
		req = require.New(t)
		ran = false
	)

	s := brokenRouteService(&ran,
		st.ApigwRouteSet{{ID: 1, Endpoint: "/guarded", Method: "GET", Enabled: true}},
		st.ApigwFilterSet{
			{ID: 1, Route: 1, Ref: "header", Kind: string(types.PreFilter), Params: st.ApigwFilterParams{"expr": `headers["X-Key"] == ("s"`}},
			{ID: 2, Route: 1, Ref: "testDispatch", Kind: string(types.Processer), Weight: 100},
		},
	)

	req.NoError(s.Reload(context.Background()))

	rec := serve(s, "GET", "/guarded", "", map[string]string{"X-Key": "s"})
	req.NotEqual(http.StatusOK, rec.Code)
	req.False(ran, "the processer ran on a route whose header check did not load")
}

// A stored route chi cannot register, or a proxy filter whose oauth2 auth has
// no token_url, does not take Reload down; the bad route is skipped and the
// good one next to it still serves.
func Test_reloadSkipsRoutesChiRejects(t *testing.T) {
	cases := []struct {
		name     string
		method   string
		endpoint string
	}{
		{"no leading slash", "POST", "api/hook"},
		{"unclosed param", "GET", "/a/{id"},
		{"mid-path wildcard", "GET", "/a/*/b"},
		{"unknown method", "FOO", "/foo"},
		{"bad param regexp", "GET", "/r/{id:[}"},
		{"duplicate param", "GET", "/d/{id}/{id}"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var (
				req = require.New(t)
				ran = false
			)

			s := brokenRouteService(&ran,
				st.ApigwRouteSet{
					{ID: 1, Endpoint: c.endpoint, Method: c.method, Enabled: true},
					{ID: 2, Endpoint: "/ok", Method: "GET", Enabled: true},
				},
				st.ApigwFilterSet{
					{ID: 1, Route: 2, Ref: "testDispatch", Kind: string(types.Processer), Weight: 100},
				},
			)

			req.NotPanics(func() { req.NoError(s.Reload(context.Background())) })

			rec := serve(s, "GET", "/ok", "", nil)
			req.Equal(http.StatusOK, rec.Code)
			req.True(ran, "the good route next to a bad one did not serve")
		})
	}

	t.Run("proxy oauth2 without token_url", func(t *testing.T) {
		var (
			req = require.New(t)
			ran = false
		)

		s := brokenRouteService(&ran,
			st.ApigwRouteSet{{ID: 1, Endpoint: "/proxied", Method: "GET", Enabled: true}},
			st.ApigwFilterSet{{
				ID: 1, Route: 1, Ref: "proxy", Kind: string(types.Processer),
				Params: st.ApigwFilterParams{
					"location": "https://example.com",
					"auth": map[string]any{
						"type":   "oauth2",
						"params": map[string]any{"client": "c", "secret": "s"},
					},
				},
			}},
		)

		req.NotPanics(func() { req.NoError(s.Reload(context.Background())) })

		rec := serve(s, "GET", "/proxied", "", nil)
		req.NotEqual(http.StatusOK, rec.Code)
	})
}

// ReloadEndpoint and NotFound on a stored route chi cannot register do not
// panic either.
func Test_reloadEndpointAndNotFoundSkipBadRoute(t *testing.T) {
	var (
		req = require.New(t)
		ran = false
		ctx = context.Background()
	)

	s := brokenRouteService(&ran,
		st.ApigwRouteSet{{ID: 1, Endpoint: "api/hook", Method: "POST", Enabled: true}},
		nil,
	)

	req.NotPanics(func() { req.NoError(s.ReloadEndpoint(ctx, "POST", "api/hook")) })
	req.NotPanics(func() { s.NotFound(ctx, "POST", "api/hook") })
}
