package agentic

import (
	"context"
	"strings"
	"testing"

	fedService "github.com/crusttech/human/server/federation/service"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/stretchr/testify/require"
)

// On a server without FEDERATION_ENABLED the federation tools are not listed,
// and a call by name answers that federation is off instead of failing on a
// missing service.
func TestFederationToolsWhenFederationIsOff(t *testing.T) {
	require.Nil(t, fedService.DefaultNode, "this package's tests run without the federation services")

	reg := hmcp.NewRegistry()
	FederationHandler(reg)

	defs, err := reg.Select(nil)
	require.NoError(t, err)
	for _, d := range defs {
		require.False(t, strings.HasPrefix(d.Name, "system_federation_"), "%s is listed with federation off", d.Name)
	}

	names := []string{}
	for _, tool := range reg.Tools() {
		names = append(names, tool.Name)
	}
	require.Len(t, names, 16)

	for _, name := range names {
		_, err := reg.ExecuteTool(context.Background(), name, map[string]any{"nodeID": "1"})
		require.ErrorContains(t, err, "federation is off on this server", name)
	}
}
