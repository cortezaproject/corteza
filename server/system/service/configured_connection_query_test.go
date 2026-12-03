package service

import (
	"testing"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestBuildHTTPRequest_LeavesOutBlankQueryParams(t *testing.T) {
	req := types.ConnectionHTTPAction{
		Method: "GET",
		Path:   types.ConnectionTemplate{Value: "/items"},
		QueryParams: map[string]types.ConnectionTemplate{
			"q":       {Value: "{{query}}"},
			"from":    {Value: "{{from}}"},
			"to":      {Value: " {{to}} "},
			"label":   {Value: "label:{{label}}"},
			"orderBy": {Value: "startTime"},
		},
	}

	path, _, _, err := buildHTTPRequest(req, &expr.Vars{}, map[string]any{"query": "", "to": "  ", "label": ""})
	require.NoError(t, err)
	require.Equal(t, "/items?label=label%3A&orderBy=startTime", path)

	path, _, _, err = buildHTTPRequest(req, &expr.Vars{}, map[string]any{"query": "Board review", "from": "2026-12-07", "to": "x", "label": "work"})
	require.NoError(t, err)
	require.Equal(t, "/items?from=2026-12-07&label=label%3Awork&orderBy=startTime&q=Board+review&to=+x+", path)
}
