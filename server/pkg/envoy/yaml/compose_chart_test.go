package yaml

import (
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestComposeChart_UnmarshalYAML(t *testing.T) {
	var (
		parseString = func(src string) (*composeChart, error) {
			w := &composeChart{}
			return w, yaml.Unmarshal([]byte(src), w)
		}
	)

	t.Run("empty", func(t *testing.T) {
		req := require.New(t)

		w, err := parseString(``)
		req.NoError(err)
		req.NotNil(w)
		req.Nil(w.res)
	})

	t.Run("simple name", func(t *testing.T) {
		req := require.New(t)

		w, err := parseString(`{ name: Test }`)
		req.NoError(err)
		req.NotNil(w)
		req.NotNil(w.res)
		req.NotEmpty(w.res.Name)
	})

	t.Run("doc 1", func(t *testing.T) {
		req := require.New(t)

		doc, err := parseDocument("compose_chart_1")
		req.NoError(err)
		req.NotNil(doc)
		req.NotNil(doc.compose)
		req.Len(doc.compose.Charts, 2)
		req.Equal(1, len(doc.compose.Charts[0].res.Config.Reports))
		req.NotNil(doc.compose.Charts[1].rbac)
		req.NotEmpty(doc.compose.Charts[1].rbac)
	})

	t.Run("doc rbac", func(t *testing.T) {
		req := require.New(t)

		doc, err := parseDocument("compose_chart_rbac")
		req.NoError(err)
		req.NotNil(doc)
		req.NotNil(doc.compose)

		ch := doc.compose.Charts[0]
		req.Len(ch.rbac, 2)
		a := ch.rbac[0]
		b := ch.rbac[1]
		req.Equal(a.res.Operation, "read")
		req.Equal(a.res.Access, rbac.Allow)
		req.Equal(b.res.Operation, "delete")
		req.Equal(b.res.Access, rbac.Deny)
	})
}

func TestComposeChartConfig_CustomRoundTrip(t *testing.T) {
	req := require.New(t)

	option := map[string]any{
		"xAxis": map[string]any{"type": "category"},
		"yAxis": map[string]any{},
		"series": []any{
			map[string]any{"type": "bar", "datasetIndex": 0, "encode": map[string]any{"x": "dimension_0", "y": []any{"count", "sum_amount"}}},
		},
	}

	in := &composeChartConfig{config: types.ChartConfig{
		ColorScheme: "tableau.Tableau10",
		Custom:      &types.ChartConfigCustom{Option: option},
	}}

	out, err := yaml.Marshal(in)
	req.NoError(err)

	back := &composeChartConfig{refReportModules: map[int]string{}}
	req.NoError(yaml.Unmarshal(out, back))
	req.NotNil(back.config.Custom, "config.custom was dropped:\n%s", out)
	req.Equal(option, back.config.Custom.Option)
	req.Equal("tableau.Tableau10", back.config.ColorScheme)
}

func TestComposeChartConfigReport_NameRoundTrip(t *testing.T) {
	req := require.New(t)

	in := &composeChartConfigReport{
		report:    &types.ChartConfigReport{Name: "Won deals", Filter: "stage = 'won'"},
		relModule: &types.Module{Handle: "deal"},
	}

	out, err := yaml.Marshal(in)
	req.NoError(err)

	back := &composeChartConfigReport{}
	req.NoError(yaml.Unmarshal(out, back))
	req.Equal("Won deals", back.report.Name, "report name was dropped:\n%s", out)
	req.Equal("deal", back.refModule)
}
