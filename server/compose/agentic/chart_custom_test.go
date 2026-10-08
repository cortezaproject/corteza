package agentic

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
)

// TestCustomChartCasesContract is the Go half of the custom chart contract; the
// other is lib/js/src/compose/types/chart/custom.test.ts, on the same fixture.
func TestCustomChartCasesContract(t *testing.T) {
	var fixture struct {
		Cases []struct {
			Name    string                        `json:"name"`
			Reports []*cmpTypes.ChartConfigReport `json:"reports"`
			Option  any                           `json:"option"`
			Columns [][]string                    `json:"columns"`
			Errors  []struct{ Code, Path string } `json:"errors"`
		} `json:"cases"`
	}

	raw, err := os.ReadFile("testdata/custom_chart_cases.json")
	if err != nil {
		t.Fatalf("cannot read the shared fixture: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&fixture); err != nil {
		t.Fatalf("cannot decode the shared fixture: %v", err)
	}
	if len(fixture.Cases) == 0 {
		t.Fatal("the shared fixture has no cases")
	}

	for _, c := range fixture.Cases {
		t.Run(c.Name, func(t *testing.T) {
			if len(c.Columns) != len(c.Reports) {
				t.Fatalf("fixture lists columns for %d reports, has %d", len(c.Columns), len(c.Reports))
			}
			for i, r := range c.Reports {
				if got := customChartColumns(r); !slices.Equal(got, c.Columns[i]) {
					t.Errorf("report %d columns = %v, want %v", i, got, c.Columns[i])
				}
			}

			want := make([]string, len(c.Errors))
			for i, e := range c.Errors {
				want[i] = e.Code + " @ " + e.Path
			}
			errs := validateCustomChart(c.Reports, c.Option)
			got := make([]string, len(errs))
			for i, e := range errs {
				got[i] = e.Code + " @ " + e.Path
			}
			sort.Strings(want)
			sort.Strings(got)
			if !slices.Equal(got, want) {
				t.Errorf("errors = %v, want %v", got, want)
			}

			for _, e := range errs {
				if e.Code == "unknown_column" && !strings.Contains(e.Message, "dimension_0") {
					t.Errorf("unknown_column message does not name the columns: %s", e.Message)
				}
			}
		})
	}
}

func TestCustomChartOptionTooLarge(t *testing.T) {
	reports := []*cmpTypes.ChartConfigReport{{Metrics: []map[string]any{{"field": "count"}}}}
	option := func(n int) map[string]any {
		return map[string]any{
			"title":  map[string]any{"text": strings.Repeat("x", n)},
			"series": []any{map[string]any{"type": "bar", "encode": map[string]any{"x": "dimension_0", "y": "count"}}},
		}
	}

	if errs := validateCustomChart(reports, option(1000)); len(errs) != 0 {
		t.Fatalf("a small option is refused: %v", errs)
	}

	errs := validateCustomChart(reports, option(customChartOptionLimit))
	if len(errs) != 1 || errs[0].Code != "option_too_large" || errs[0].Path != "" {
		t.Fatalf("an option over 64 KiB gives %v, want one option_too_large at the root", errs)
	}
}

// A fraction's missing max says both forms it takes.
func TestCustomChartFractionMaxMessage(t *testing.T) {
	reports := []*cmpTypes.ChartConfigReport{{Metrics: []map[string]any{{"field": "count"}}}}
	option := map[string]any{"series": []any{map[string]any{
		"type": "custom",
		"data": map[string]any{"$report": 0, "as": "fraction", "value": "count"},
	}}}

	errs := validateCustomChart(reports, option)
	if len(errs) != 1 || errs[0].Code != "shaper_param_missing" || !strings.Contains(errs[0].Message, "a number above zero or a column name") {
		t.Fatalf("a fraction without max gives %v, want one shaper_param_missing naming both forms", errs)
	}
}

func TestParseChartConfigCustom(t *testing.T) {
	const moduleID = `"481516234200001"`

	t.Run("custom chart needs no metric type and keeps the option", func(t *testing.T) {
		cfg, err := parseChartConfig(`{"reports":[{"moduleID":` + moduleID + `,"dimensions":[{"field":"stage"}],` +
			`"metrics":[{"field":"amount","aggregate":"sum"}]}],` +
			`"custom":{"option":{"xAxis":{"type":"category"},"yAxis":{},"series":[{"type":"bar","encode":{"x":"dimension_0","y":"sum_amount"}}]}}}`)
		if err != nil {
			t.Fatalf("refused a valid custom chart: %v", err)
		}
		if cfg.Custom == nil || cfg.Custom.Option["series"] == nil {
			t.Fatalf("custom option was not kept: %+v", cfg.Custom)
		}
		if cfg.Reports[0].Metrics[0]["aggregate"] != "SUM" {
			t.Errorf("aggregate not normalised: %v", cfg.Reports[0].Metrics[0]["aggregate"])
		}
	})

	t.Run("custom chart still needs an aggregate", func(t *testing.T) {
		_, err := parseChartConfig(`{"reports":[{"moduleID":` + moduleID + `,"metrics":[{"field":"amount"}]}],` +
			`"custom":{"option":{"series":[{"type":"bar"}]}}}`)
		if err == nil || !strings.Contains(err.Error(), `"aggregate" is required`) {
			t.Fatalf("got %v, want the aggregate error", err)
		}
	})

	t.Run("every error in one message, naming the columns", func(t *testing.T) {
		_, err := parseChartConfig(`{"reports":[{"moduleID":` + moduleID + `,"dimensions":[{"field":"stage"}],"metrics":[{"field":"count"}]}],` +
			`"custom":{"option":{"series":[{"type":"bar","encode":{"x":"stage","y":"total"}}]}}}`)
		if err == nil {
			t.Fatal("accepted encode columns the report does not have")
		}
		for _, want := range []string{"series.0.encode.x", "series.0.encode.y", "dimension_0, count"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not mention %q", err, want)
			}
		}
	})

	t.Run("option that is not an object", func(t *testing.T) {
		_, err := parseChartConfig(`{"reports":[{"moduleID":` + moduleID + `,"metrics":[{"field":"count"}]}],"custom":{"option":[1]}}`)
		if err == nil || !strings.Contains(err.Error(), "must be a JSON object") {
			t.Fatalf("got %v, want option_not_object", err)
		}
	})

	t.Run("typed chart still needs a metric type", func(t *testing.T) {
		_, err := parseChartConfig(`{"reports":[{"moduleID":` + moduleID + `,"metrics":[{"field":"count"}]}]}`)
		if err == nil || !strings.Contains(err.Error(), `"type" is required`) {
			t.Fatalf("got %v, want the type error", err)
		}
	})
}
