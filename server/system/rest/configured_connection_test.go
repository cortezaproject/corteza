package rest

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/system/rest/request"
	"github.com/stretchr/testify/require"
)

// A list asked for its total is searched with the total switched on.
func TestConfiguredConnectionFilterKeepsIncTotal(t *testing.T) {
	f, err := ConfiguredConnection{}.makeFilter(context.Background(), &request.ConfiguredConnectionList{IncTotal: true, Limit: 5})
	require.NoError(t, err)
	require.True(t, f.IncTotal)
	require.Equal(t, uint(5), f.Limit)
}
