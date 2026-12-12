package apigw

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/apigw/filter"
	"github.com/crusttech/human/server/pkg/apigw/pipeline"
	"github.com/crusttech/human/server/pkg/apigw/pipeline/chain"
	"github.com/crusttech/human/server/pkg/apigw/profiler"
	"github.com/crusttech/human/server/pkg/apigw/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func Test_routeProfilerStatus(t *testing.T) {
	type (
		tf struct {
			name      string
			handler   func(rw http.ResponseWriter, r *http.Request) error
			expStatus int
		}
	)

	var (
		tcc = []tf{
			{
				name: "filter fails as unauthorized",
				handler: func(rw http.ResponseWriter, r *http.Request) error {
					return errors.Unauthorized("no token")
				},
				expStatus: http.StatusUnauthorized,
			},
			{
				name: "filter fails as internal",
				handler: func(rw http.ResponseWriter, r *http.Request) error {
					return errors.Internal("broken")
				},
				expStatus: http.StatusInternalServerError,
			},
			{
				name: "route answers accepted",
				handler: func(rw http.ResponseWriter, r *http.Request) error {
					rw.WriteHeader(http.StatusAccepted)
					return nil
				},
				expStatus: http.StatusAccepted,
			},
			{
				name: "body without a status",
				handler: func(rw http.ResponseWriter, r *http.Request) error {
					_, err := rw.Write([]byte("ok"))
					return err
				},
				expStatus: http.StatusOK,
			},
		}

		modes = map[string]bool{"filter": false, "every request": true}
	)

	for mode, global := range modes {
		for _, tc := range tcc {
			t.Run(mode+": "+tc.name, func(t *testing.T) {
				var (
					req  = require.New(t)
					rr   = httptest.NewRecorder()
					pr   = profiler.New()
					pipe = pipeline.NewPipeline(zap.NewNop(), chain.NewDefault())
					cfg  = types.Config{}
				)

				cfg.Profiler.Enabled = true
				cfg.Profiler.Global = global

				pipe.Add(&pipeline.Worker{
					Handler: filter.NewProfiler(cfg).Handler(),
					Type:    types.PreFilter,
					Weight:  0,
				})

				pipe.Add(&pipeline.Worker{
					Handler: tc.handler,
					Type:    types.PreFilter,
					Weight:  1,
				})

				route := &route{
					ID:         42,
					method:     "POST",
					endpoint:   "/foo",
					cfg:        cfg,
					pr:         pr,
					log:        zap.NewNop(),
					handler:    pipe.Handler(),
					errHandler: pipe.Error(),
				}

				route.ServeHTTP(rr, httptest.NewRequest("POST", "/foo", strings.NewReader("{}")))

				req.Equal(tc.expStatus, rr.Result().StatusCode)

				hits := pr.Hits(profiler.Sort{})["/foo"]
				req.Len(hits, 1)
				req.Equal(tc.expStatus, hits[0].Status)
				req.Equal(uint64(42), hits[0].Route)
			})
		}
	}
}

func Test_statusWriterFlushes(t *testing.T) {
	var (
		req = require.New(t)
		rr  = httptest.NewRecorder()
		sw  = newStatusWriter(rr)
	)

	http.NewResponseController(sw).Flush()

	req.True(rr.Flushed)
	req.Equal(http.StatusOK, sw.Status())
}
