package agentic

import (
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/stretchr/testify/require"
)

// checkChartReports and checkChartModules split the work: the first can only
// see that a moduleID is non-zero, the second whether it is really there. These
// pin the half that needs no service.
func TestCheckChartReports_ModuleID(t *testing.T) {
	report := func(modID uint64) []*cmpTypes.ChartConfigReport {
		return []*cmpTypes.ChartConfigReport{{
			ModuleID: modID,
			Metrics:  []map[string]any{{"field": "count", "type": "bar"}},
			Dimensions: []map[string]any{
				{"field": "rarity", "modifier": chartNoGrouping},
			},
		}}
	}

	t.Run("a zero moduleID is refused with the fix named", func(t *testing.T) {
		err := checkChartReports(report(0))
		require.Error(t, err)
		require.Contains(t, err.Error(), "compose_module_lookup")
	})

	t.Run("a non-zero moduleID passes this check", func(t *testing.T) {
		require.NoError(t, checkChartReports(report(12345)))
	})
}

// TL;DR: a report with no module to check is left to checkChartReports.
// Example: checkChartModules must not double-report the zero case, nor panic on
// a nil report entry.
func TestCheckChartModules_SkipsWhatItCannotJudge(t *testing.T) {
	// namespaceID is irrelevant: nothing here reaches a service.
	require.NoError(t, checkChartModules(t.Context(), 1, nil))
	require.NoError(t, checkChartModules(t.Context(), 1, []*cmpTypes.ChartConfigReport{nil}))
	require.NoError(t, checkChartModules(t.Context(), 1, []*cmpTypes.ChartConfigReport{{ModuleID: 0}}))
}

// checkChartFields refuses what the chart builder's pickers never offer: a
// field the module lacks, a date bucket on a field that is not a date, and an
// aggregate over a field that is not a number.
func TestCheckChartFields(t *testing.T) {
	mod := &cmpTypes.Module{Handle: "ticket", Fields: cmpTypes.ModuleFieldSet{
		{Name: "title", Kind: "String"},
		{Name: "status", Kind: "Select"},
		{Name: "opened_at", Kind: "DateTime"},
		{Name: "cost", Kind: "Number"},
	}}
	report := func(dim, modifier, metric string) *cmpTypes.ChartConfigReport {
		m := map[string]any{"field": metric, "type": "bar"}
		if metric != "count" {
			m["aggregate"] = "SUM"
		}
		return &cmpTypes.ChartConfigReport{
			ModuleID:   1,
			Metrics:    []map[string]any{m},
			Dimensions: []map[string]any{{"field": dim, "modifier": modifier}},
		}
	}

	for _, ok := range []*cmpTypes.ChartConfigReport{
		report("status", chartNoGrouping, "count"),
		report("opened_at", "MONTH", "cost"),
		report("createdAt", "YEAR", "count"),
		report("ownedBy", chartNoGrouping, "cost"),
	} {
		require.NoError(t, checkChartFields(mod, 1, ok))
	}

	for name, c := range map[string]struct {
		r    *cmpTypes.ChartConfigReport
		want string
	}{
		"unknown dimension":  {report("statsu", chartNoGrouping, "count"), `no field "statsu"`},
		"bucketed select":    {report("status", "MONTH", "count"), `"status" is a Select field`},
		"unknown metric":     {report("status", chartNoGrouping, "cots"), `no field "cots"`},
		"sum over text":      {report("status", chartNoGrouping, "title"), `"title" is a String field`},
		"system field total": {report("status", chartNoGrouping, "revision"), `no field "revision"`},
	} {
		t.Run(name, func(t *testing.T) {
			err := checkChartFields(mod, 1, c.r)
			require.Error(t, err)
			require.Contains(t, err.Error(), c.want)
		})
	}
}
