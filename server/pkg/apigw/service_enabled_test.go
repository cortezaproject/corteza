package apigw

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crusttech/human/server/pkg/apigw/types"
	st "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestDisabledGatewayServesNothing(t *testing.T) {
	ctx := context.Background()
	storer := &types.MockStorer{
		R: func(context.Context, st.ApigwRouteFilter) (st.ApigwRouteSet, st.ApigwRouteFilter, error) {
			return st.ApigwRouteSet{{ID: 1, Endpoint: "/ping", Method: "GET", Enabled: true}}, st.ApigwRouteFilter{}, nil
		},
		F: func(context.Context, st.ApigwFilterFilter) (st.ApigwFilterSet, st.ApigwFilterFilter, error) {
			return nil, st.ApigwFilterFilter{}, nil
		},
	}

	serve := func(s *apigw) int {
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping", nil))
		return rec.Code
	}

	s := New(types.Config{Enabled: true}, zap.NewNop(), storer)
	require.NoError(t, s.Reload(ctx))
	require.NotEqual(t, http.StatusNotFound, serve(s), "an enabled gateway serves its routes")

	s.UpdateSettings(ctx, types.Config{Enabled: false})
	require.Equal(t, http.StatusNotFound, serve(s), "a disabled gateway serves no route")

	s.UpdateSettings(ctx, types.Config{Enabled: true})
	require.NotEqual(t, http.StatusNotFound, serve(s), "re-enabling takes effect without a restart")
}
