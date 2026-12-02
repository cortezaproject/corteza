package agentic

import (
	"strings"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecordViewDescribesFieldsAndLinksRecords(t *testing.T) {
	mod := &cmpTypes.Module{
		ID:     42,
		Name:   "Tasks",
		Handle: "task",
		Fields: cmpTypes.ModuleFieldSet{
			{Name: "title", Label: "Title", Kind: "String"},
			{Name: "tags", Kind: "String", Multi: true},
			{Name: "priority", Kind: "Select", Options: cmpTypes.ModuleFieldOptions{
				"options":    []any{map[string]any{"value": "high", "text": "High"}},
				"selectType": "default",
			}},
		},
	}
	set := cmpTypes.RecordSet{{ID: 7}, {ID: 8}}

	v := recordViewOf(mod, recordLinker{slug: "crm", moduleID: 42, pageID: 5}, set)

	assert.Equal(t, recordViewModule{Name: "Tasks", Handle: "task"}, v.Module)
	require.Len(t, v.Fields, 3)
	assert.Equal(t, recordViewField{Name: "title", Label: "Title", Kind: "String"}, v.Fields[0])
	assert.True(t, v.Fields[1].Multi)
	assert.Equal(t, []any{map[string]any{"value": "high", "text": "High"}}, v.Fields[2].Options,
		"a Select column carries its options and nothing else from the field's options")

	require.Len(t, v.Links, 2)
	assert.True(t, strings.HasSuffix(v.Links["7"], "/compose/namespace/crm/pages/5/records/7"), v.Links["7"])
}

func TestRecordViewWithoutSlugHasNoLinks(t *testing.T) {
	v := recordViewOf(&cmpTypes.Module{ID: 42}, recordLinker{moduleID: 42, manage: true}, cmpTypes.RecordSet{{ID: 7}})
	assert.Nil(t, v.Links)
}

func TestReportViewNamesMetricsAndTheDimensionField(t *testing.T) {
	mod := &cmpTypes.Module{
		Name: "Deals",
		Fields: cmpTypes.ModuleFieldSet{
			{Name: "stage", Label: "Stage", Kind: "Select", Options: cmpTypes.ModuleFieldOptions{
				"options": []any{"lead", "won"},
			}},
			{Name: "closed", Kind: "DateTime"},
			{Name: "amount", Label: "Amount (EUR)", Kind: "Number"},
			{Name: "quantity", Kind: "Number"},
		},
	}

	v := reportViewOf(mod, "stage", "SUM(amount) AS total, AVG(quantity * price), COUNT(id), max( quantity ), MIN(createdAt)", "")

	require.NotNil(t, v.Dimension)
	assert.Equal(t, "Stage", v.Dimension.Label)
	assert.Equal(t, []any{"lead", "won"}, v.Dimension.Options)
	assert.Equal(t, []reportMetric{
		{Key: "total", Field: "amount", Aggregate: "SUM", Label: "Amount (EUR)"},
		{Key: "AVG(quantity * price)", Field: "quantity"},
		{Key: "COUNT(id)", Field: "id", Aggregate: "COUNT"},
		{Key: "max( quantity )", Field: "quantity", Aggregate: "MAX", Label: "quantity"},
		{Key: "MIN(createdAt)", Field: "createdAt"},
	}, v.Metrics, "each metric keeps the key the rows carry it under, in the order asked; "+
		"one aggregate of one module field also carries the aggregate and the field's label")
}

func TestReportViewReadsTheFieldInsideADateBucket(t *testing.T) {
	mod := &cmpTypes.Module{Fields: cmpTypes.ModuleFieldSet{{Name: "closed", Kind: "DateTime"}}}

	v := reportViewOf(mod, "DATE(closed)", "", "")

	require.NotNil(t, v.Dimension)
	assert.Equal(t, "DateTime", v.Dimension.Kind)
	assert.Equal(t, "DATE", v.Bucket)
	assert.Empty(t, v.Metrics)

	v = reportViewOf(mod, "month( closed )", "", "metrics")
	require.NotNil(t, v.Dimension, "every date bucket names its field")
	assert.Equal(t, "MONTH", v.Bucket)
	assert.Equal(t, "metrics", v.Display)

	assert.Empty(t, reportViewOf(mod, "closed", "", "").Bucket, "a bare field is not bucketed")
}

func TestReportViewWithoutAKnownDimensionHasNone(t *testing.T) {
	assert.Nil(t, reportViewOf(&cmpTypes.Module{}, "", "", "").Dimension)
	assert.Nil(t, reportViewOf(&cmpTypes.Module{}, "missing", "", "").Dimension)
}

// A lookup that found nothing, and a report with no rows, carry no view: there
// is nothing to draw.
func TestEmptyResultsCarryNoView(t *testing.T) {
	res := mcp.NewToolResultText(`{"records":[]}`)
	out := withRecordView(res, &cmpTypes.Module{ID: 1, Name: "Deals"}, nil, recordLinker{}, nil, false)
	assert.Nil(t, out.Meta, "a lookup with no records")

	assert.False(t, hasRows([]map[string]any{}))
	assert.False(t, hasRows(nil))
	assert.True(t, hasRows([]map[string]any{{"count": 1}}))
}
