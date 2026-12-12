package proxy

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	agctx "github.com/crusttech/human/server/pkg/apigw/ctx"
	"github.com/crusttech/human/server/pkg/apigw/types"
	pkgHttp "github.com/crusttech/human/server/pkg/http"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func Test_proxy(t *testing.T) {
	type (
		exp struct {
			Status int
			Header http.Header
			Body   *bytes.Buffer
		}

		tf struct {
			name   string
			err    string
			params string
			exp    exp
			rq     *http.Request
			fn     func(*require.Assertions) types.MockRoundTripper
		}
	)

	var (
		tcc = []tf{
			{
				name: "proxy processer with auth headers",
				fn: func(req *require.Assertions) types.MockRoundTripper {
					return func(r *http.Request) (rs *http.Response, err error) {
						rs = &http.Response{
							StatusCode: http.StatusOK,
							Body:       io.NopCloser(strings.NewReader("default response")),
						}

						return
					}
				},
				params: `{"location": "/foo", "auth": {"type": "header", "params": {"access-token": "123", "client": "456"}}}`,
				exp: exp{
					Status: http.StatusOK,
					Header: http.Header{},
					Body:   bytes.NewBufferString("default response"),
				},
			},
			{
				name: "proxy processer with auth query params",
				fn: func(req *require.Assertions) types.MockRoundTripper {
					return func(r *http.Request) (rs *http.Response, err error) {
						rs = &http.Response{StatusCode: http.StatusOK}
						req.Equal("access-param=123%2B456", r.URL.RawQuery)
						return
					}
				},
				params: `{"location": "/foo", "auth": {"type": "query", "params": {"access-param": "123+456"}}}`,
				exp: exp{
					Status: http.StatusOK,
					Header: http.Header{},
					Body:   bytes.NewBuffer(nil),
				},
			},
			{
				name: "proxy processer with auth headers unauthorized",
				fn: func(req *require.Assertions) types.MockRoundTripper {
					return func(r *http.Request) (rs *http.Response, err error) {
						rs = &http.Response{
							StatusCode: http.StatusUnauthorized,
							Body:       io.NopCloser(strings.NewReader("unauthorized response")),
						}

						return
					}
				},
				params: `{"location": "/foo", "auth": {"type": "header", "params": {"access-token": "123", "client": "456"}}}`,
				exp: exp{
					Status: http.StatusUnauthorized,
					Header: http.Header{},
					Body:   bytes.NewBufferString("unauthorized response"),
				},
			},
			{
				name:   "proxy processer params parse error",
				params: `{"location": "invalid url", "auth": {"type": "header", "params": {}}}`,
				err:    `could not parse destination location for proxying: (parse "invalid url": invalid URI for request)`,
			},
			{
				name: "proxy processer params request error",
				fn: func(req *require.Assertions) types.MockRoundTripper {
					return func(r *http.Request) (rs *http.Response, err error) {
						err = fmt.Errorf("error on client.Do")
						return
					}
				},
				params: `{"location": "https://example.com", "auth": {"type": "header", "params": {}}}`,
				err:    `could not proxy request: (Post "https://example.com": error on client.Do)`,
			},
			{
				name: "proxy processer hop headers removed",
				fn: func(req *require.Assertions) types.MockRoundTripper {
					return func(r *http.Request) (rs *http.Response, err error) {
						rs = &http.Response{
							Header: http.Header{
								"Proxy-Authenticate": []string{`Basic realm="Access to the internal site"`},
								"Content-Type":       []string{"application/json; charset=utf-8"},
							},
							StatusCode: http.StatusOK,
							Body:       io.NopCloser(strings.NewReader("default response")),
						}

						return
					}
				},
				params: `{"location": "https://example.com", "auth": {"type": "header", "params": {}}}`,
				exp: exp{
					Status: http.StatusOK,
					Header: http.Header{"Content-Type": []string{"application/json; charset=utf-8"}},
					Body:   bytes.NewBufferString("default response"),
				},
			},
			{
				name: "proxy processer query parameters merged",
				fn: func(req *require.Assertions) types.MockRoundTripper {
					return func(r *http.Request) (rs *http.Response, err error) {
						rs = &http.Response{StatusCode: http.StatusOK}
						req.Equal("access-param=123%2B456&addedCustomQueryParam=true", r.URL.RawQuery)
						return
					}
				},
				params: `{"location": "https://example.com", "auth": {"type": "query", "params": {"access-param": "123+456"}}}`,
				exp: exp{
					Status: http.StatusOK,
					Header: http.Header{},
					Body:   bytes.NewBuffer(nil),
				},
				rq: &http.Request{
					Header: http.Header{},
					URL:    &url.URL{Path: "/foo", RawQuery: "addedCustomQueryParam=true"},
					Body:   http.NoBody,
					Method: "POST",
				},
			},
		}
	)

	for _, tc := range tcc {

		t.Run(tc.name, func(t *testing.T) {
			var (
				rc  = httptest.NewRecorder()
				req = require.New(t)
				c   = http.DefaultClient
				rq  = tc.rq
				cfg = types.Config{}
			)

			if tc.fn != nil {
				c.Transport = types.MockRoundTripper(tc.fn(req))
			}

			if rq == nil {
				rq = httptest.NewRequest("POST", "/foo", strings.NewReader(`custom request body`))
			}

			proxy := New(cfg, zap.NewNop(), c, struct{}{})
			_, err := proxy.Merge([]byte(tc.params), cfg)
			req.NoError(err)

			scope := &types.Scp{
				"opts": options.Apigw(),
			}

			ctx := agctx.ScopeToContext(context.Background(), scope)
			rq = rq.WithContext(ctx)

			hn := proxy.Handler()
			err = hn(rc, rq)

			if tc.err != "" {
				req.EqualError(err, tc.err)
			} else {
				req.NoError(err)
				req.Equal(tc.exp.Status, rc.Code)
				req.Equal(tc.exp.Header, rc.Header())
				req.Equal(tc.exp.Body, rc.Body)
			}
		})
	}
}

func Test_proxyFollowRedirects(t *testing.T) {
	upstream := http.NewServeMux()
	upstream.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/final")
		w.Header().Set("X-Upstream", "redirect")
		w.WriteHeader(http.StatusFound)
		w.Write([]byte("moved"))
	})
	upstream.HandleFunc("/final", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Upstream", "final")
		w.Write([]byte("final response"))
	})

	srv := httptest.NewServer(upstream)
	defer srv.Close()

	call := func(t *testing.T, follow bool) *httptest.ResponseRecorder {
		var (
			req = require.New(t)
			rc  = httptest.NewRecorder()
			cfg = types.Config{}
			c   = pkgHttp.RestrictedClient()
		)

		proxy := New(cfg, zap.NewNop(), c, struct{}{})
		_, err := proxy.Merge([]byte(`{"location": "`+srv.URL+`/start", "auth": {"type": "header", "params": {}}}`), cfg)
		req.NoError(err)

		opts := options.Apigw()
		opts.ProxyFollowRedirects = follow

		rq := httptest.NewRequest("GET", "/foo", nil)
		rq = rq.WithContext(agctx.ScopeToContext(context.Background(), &types.Scp{"opts": opts}))

		req.NoError(proxy.Handler()(rc, rq))
		req.Nil(c.CheckRedirect, "shared client must stay untouched")

		return rc
	}

	t.Run("follow redirects off returns the redirect", func(t *testing.T) {
		rc := call(t, false)

		require.Equal(t, http.StatusFound, rc.Code)
		require.Equal(t, "/final", rc.Header().Get("Location"))
		require.Equal(t, "redirect", rc.Header().Get("X-Upstream"))
		require.Equal(t, "moved", rc.Body.String())
	})

	t.Run("follow redirects on follows the redirect", func(t *testing.T) {
		rc := call(t, true)

		require.Equal(t, http.StatusOK, rc.Code)
		require.Empty(t, rc.Header().Get("Location"))
		require.Equal(t, "final", rc.Header().Get("X-Upstream"))
		require.Equal(t, "final response", rc.Body.String())
	})
}
