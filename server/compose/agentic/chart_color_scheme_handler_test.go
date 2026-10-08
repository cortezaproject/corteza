package agentic

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
)

// A scheme shared by every namespace and one tied to project 10.
type fakeSchemes struct{}

func (fakeSchemes) List(_ context.Context, f sysService.ChartColorSchemeFilter) ([]sysTypes.ChartColorScheme, error) {
	out := []sysTypes.ChartColorScheme{{ID: "custom-1", Name: "Brand", Colors: []string{"#09344E"}}}
	if f.ProjectID == 10 {
		out = append(out, sysTypes.ChartColorScheme{ID: "custom-2", Name: "Alpha", Colors: []string{"#123456"}, ProjectID: 10})
	}
	return out, nil
}
func (fakeSchemes) Create(_ context.Context, s sysTypes.ChartColorScheme) (*sysTypes.ChartColorScheme, error) {
	s.ID = "custom-3"
	return &s, nil
}
func (fakeSchemes) Update(_ context.Context, s sysTypes.ChartColorScheme) (*sysTypes.ChartColorScheme, error) {
	return &s, nil
}
func (fakeSchemes) Delete(context.Context, string) error { return nil }

func withFakeSchemes(t *testing.T, projects map[uint64]uint64) {
	prevSvc, prevNs := chartColorSchemeOverride, namespaceProject
	chartColorSchemeOverride = fakeSchemes{}
	namespaceProject = func(_ context.Context, nsID uint64) (uint64, error) { return projects[nsID], nil }
	t.Cleanup(func() { chartColorSchemeOverride, namespaceProject = prevSvc, prevNs })
}

func TestChartColorSchemeInNamespace(t *testing.T) {
	// Namespace 1 is project 10's, namespace 2 is outside any project.
	withFakeSchemes(t, map[uint64]uint64{1: 10})
	ctx := context.Background()

	require.NoError(t, checkChartColorSchemeIn(ctx, 1, "custom-2"), "a project's chart uses its own scheme")
	require.NoError(t, checkChartColorSchemeIn(ctx, 2, "custom-1"), "every namespace uses a shared scheme")
	require.NoError(t, checkChartColorSchemeIn(ctx, 2, "tableau.Tableau10"), "built-ins are not this check's")
	require.NoError(t, checkChartColorSchemeIn(ctx, 2, ""))

	err := checkChartColorSchemeIn(ctx, 2, "custom-2")
	require.ErrorContains(t, err, "belongs to another project")
	require.ErrorContains(t, err, `"custom-1" (Brand)`, "the refusal names what the chart may use")

	require.ErrorContains(t, checkChartColorSchemeIn(ctx, 1, "custom-gone"), "is not a scheme this chart may use")
}

func TestChartColorSchemeLookupListsAFamilyWithColours(t *testing.T) {
	withFakeSchemes(t, nil)
	h := &chartHandler{}

	call := func(args map[string]any) map[string]any {
		req := mcp.CallToolRequest{}
		req.Params.Arguments = args
		res, err := h.colorSchemeLookup(context.Background(), req)
		require.NoError(t, err)
		var out map[string]any
		require.NoError(t, json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &out))
		return out
	}

	plain := call(map[string]any{})
	require.NotContains(t, plain, "builtin", "built-ins are listed only for a family")
	require.Equal(t, float64(80), plain["builtinFamilies"].(map[string]any)["tableau"])

	tableau := call(map[string]any{"family": "Tableau"})["builtin"].([]any)
	require.Len(t, tableau, 80)
	first := tableau[0].(map[string]any)
	require.True(t, strings.HasPrefix(first["id"].(string), "tableau."))
	require.NotEmpty(t, first["colors"])

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"family": "pastel"}
	_, err := h.colorSchemeLookup(context.Background(), req)
	require.ErrorContains(t, err, "brewer/office/tableau")
}

func TestChartColorSchemeCreateNeedsColours(t *testing.T) {
	withFakeSchemes(t, nil)
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"name": "Brand"}
	_, err := (&chartHandler{}).colorSchemeCreate(context.Background(), req)
	require.ErrorContains(t, err, "colors is required")
}
