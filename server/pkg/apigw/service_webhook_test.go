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

// recordingHandler is a filter that notes it ran.
type recordingHandler struct{ ran *bool }

func (h recordingHandler) New(types.Config) types.Handler { return h }
func (h recordingHandler) Enabled() bool                  { return true }
func (h recordingHandler) String() string                 { return "recordingHandler" }
func (h recordingHandler) Meta() types.FilterMeta         { return types.FilterMeta{} }
func (h recordingHandler) Merge([]byte, types.Config) (types.Handler, error) {
	return h, nil
}
func (h recordingHandler) Handler() types.HandlerFunc {
	return func(http.ResponseWriter, *http.Request) error {
		*h.ran = true
		return nil
	}
}

// A webhook route without a webhookAuth filter answers 401 and runs none of
// its other filters.
func Test_webhookRouteWithoutAuthStopsBeforeProcesser(t *testing.T) {
	var (
		req        = require.New(t)
		ctx        = context.Background()
		dispatched = false
	)

	reg := registry.NewRegistry(types.Config{})
	reg.Add("testDispatch", recordingHandler{ran: &dispatched})

	service := &apigw{
		log: zap.NewNop(),
		reg: reg,
		storer: types.MockStorer{
			R: func(context.Context, st.ApigwRouteFilter) (s st.ApigwRouteSet, f st.ApigwRouteFilter, err error) {
				s = st.ApigwRouteSet{{
					ID: 1, Endpoint: "/gmail-v1/1/42/emailReceived", Method: "POST", Enabled: true,
					Meta: st.ApigwRouteMeta{Labels: map[string]labelTypes.LabelValue{
						"human.webhookEvent": {Val: "emailReceived"},
					}},
				}}
				return
			},
			F: func(context.Context, st.ApigwFilterFilter) (s st.ApigwFilterSet, f st.ApigwFilterFilter, err error) {
				s = st.ApigwFilterSet{{ID: 1, Route: 1, Ref: "testDispatch", Kind: string(types.Processer), Weight: 100}}
				return
			},
		},
	}

	rr, err := service.loadRoutes(ctx)
	req.NoError(err)
	service.Init(ctx, rr...)
	req.Len(service.routes, 1)

	rec := httptest.NewRecorder()
	service.routes[0].ServeHTTP(rec, httptest.NewRequest("POST", "/gmail-v1/1/42/emailReceived", strings.NewReader(`{"message":{"id":"x"}}`)))

	req.Equal(http.StatusUnauthorized, rec.Code)
	req.False(dispatched, "the processer ran on a blocked webhook route")
}
