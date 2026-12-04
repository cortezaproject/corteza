package agentic

import (
	"encoding/json"
	"strings"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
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

// A field's viewer options travel with it: a date-only DateTime, a Number's
// prefix and precision. A field setting none carries none.
func TestViewFieldCarriesItsViewerOptions(t *testing.T) {
	date := viewFieldOf(&cmpTypes.ModuleField{Name: "close", Kind: "DateTime", Options: cmpTypes.ModuleFieldOptions{"onlyDate": true, "outputRelative": true}})
	assert.Equal(t, map[string]any{"onlyDate": true}, date.Options)

	num := viewFieldOf(&cmpTypes.ModuleField{Name: "amount", Kind: "Number", Options: cmpTypes.ModuleFieldOptions{"prefix": "€ ", "precision": 0, "suffix": "", "display": "number"}})
	assert.Equal(t, map[string]any{"prefix": "€ ", "precision": 0}, num.Options)

	assert.Nil(t, viewFieldOf(&cmpTypes.ModuleField{Name: "n", Kind: "Number"}).Options)
	assert.Nil(t, viewFieldOf(&cmpTypes.ModuleField{Name: "s", Kind: "String", Options: cmpTypes.ModuleFieldOptions{"prefix": "x"}}).Options)
}

// A report grouped by a record's own columns names them as fields: its ID as
// a Record, its dates as DateTime, bucketed or not.
func TestReportViewNamesSystemDimensions(t *testing.T) {
	mod := &cmpTypes.Module{Name: "Deals"}

	v := reportViewOf(mod, "MONTH(createdAt)", "", "metrics")
	require.NotNil(t, v.Dimension)
	assert.Equal(t, recordViewField{Name: "createdAt", Kind: "DateTime"}, *v.Dimension)
	assert.Equal(t, "MONTH", v.Bucket)

	for _, d := range []string{"recordID", "ID"} {
		v = reportViewOf(mod, d, "", "")
		require.NotNil(t, v.Dimension, d)
		assert.Equal(t, recordViewField{Name: "recordID", Kind: "Record"}, *v.Dimension, d)
	}

	assert.Equal(t, "createdBy", reportViewOf(mod, "createdBy", "", "").Dimension.Name)
}

func TestReportViewWithoutAKnownDimensionHasNone(t *testing.T) {
	assert.Nil(t, reportViewOf(&cmpTypes.Module{}, "", "", "").Dimension)
	assert.Nil(t, reportViewOf(&cmpTypes.Module{}, "missing", "", "").Dimension)
}

// A lookup that found nothing, and a report with no rows, carry no view: there
// is nothing to draw.
func TestEmptyResultsCarryNoView(t *testing.T) {
	res := mcp.NewToolResultText(`{"records":[]}`)
	out := withRecordView(res, &cmpTypes.Module{ID: 1, Name: "Deals"}, nil, recordLinker{}, nil, lookupPage{}, false, nil, nil)
	assert.Nil(t, out.Meta, "a lookup with no records")

	assert.False(t, hasRows([]map[string]any{}))
	assert.False(t, hasRows(nil))
	assert.True(t, hasRows([]map[string]any{{"count": 1}}))
}

// A report grouped by a record's ID resolves its groups as records of the
// same module; by its owner or creator, as users.
func TestSystemRefFieldStandsInForIDColumns(t *testing.T) {
	mod := &cmpTypes.Module{ID: 42}

	f := systemRefField(mod, " recordID ")
	require.NotNil(t, f)
	assert.Equal(t, "Record", f.Kind)
	assert.Equal(t, "42", f.Options.String("moduleID"))

	assert.Equal(t, "User", systemRefField(mod, "ownedBy").Kind)
	assert.Nil(t, systemRefField(mod, "createdAt"), "a date holds no ID")
	assert.Nil(t, systemRefField(mod, "stage"))
}

// A lookup's view names the fields its filter and sort use, filter first,
// each once, and only the module's own.
func TestNamedFieldsAreTheFilterAndSortFields(t *testing.T) {
	mod := &cmpTypes.Module{Fields: cmpTypes.ModuleFieldSet{
		{Name: "name"}, {Name: "country"}, {Name: "revenue"}, {Name: "account"}, {Name: "stage"},
	}}

	var sort filter.SortExprSet
	require.NoError(t, sort.Set("revenue DESC, createdAt"))

	assert.Equal(t,
		[]string{"country", "account", "revenue"},
		namedFields(mod, "country IN ('Germany', 'Austria') AND account.name LIKE 'H%' AND country <> ''", sort))
	assert.Equal(t, []string{"revenue"}, namedFields(mod, "", sort), "sort alone")
	assert.Equal(t, []string{"revenue"}, namedFields(mod, "country = ", sort), "a filter that does not parse")
	assert.Nil(t, namedFields(nil, "country = 'x'", sort))
}

// TL;DR: a lookup tells the model what the chat draws it as: one record as a
// card, located records as a map with a Table switch, the rest as a table,
// and how many match when more do than came back.
func TestLookupShownNamesWhatTheChatDraws(t *testing.T) {
	mod := &cmpTypes.Module{Fields: cmpTypes.ModuleFieldSet{
		{Name: "name", Kind: "String"},
		{Name: "location", Kind: "Geometry"},
	}}
	rec := func(loc string) *cmpTypes.Record {
		r := &cmpTypes.Record{Values: cmpTypes.RecordValueSet{{Name: "name", Value: "Kras"}}}
		if loc != "" {
			r.Values = append(r.Values, &cmpTypes.RecordValue{Name: "location", Value: loc})
		}
		return r
	}
	at := `{"coordinates":[45.7097,13.873]}`

	assert.Equal(t, "a card of this record with all its field values and a link that opens it; under it, say only which record it is", lookupShown(mod, cmpTypes.RecordSet{rec("")}, lookupPage{}))
	assert.Equal(t, "a card of this record with all its field values, its location on a small map and a link that opens it; under it, say only which record it is", lookupShown(mod, cmpTypes.RecordSet{rec(at)}, lookupPage{}))
	assert.Equal(t, "a table of these 2 records, each row opening its record", lookupShown(mod, cmpTypes.RecordSet{rec(""), rec("")}, lookupPage{}))
	assert.Equal(t, "a map of these 2 records, with a Table switch; each opens its record", lookupShown(mod, cmpTypes.RecordSet{rec(at), rec(at)}, lookupPage{}))
	assert.Equal(t, "a map of the one record of these 2 that has a location, with a Table switch to all of them; each opens its record",
		lookupShown(mod, cmpTypes.RecordSet{rec(at), rec("")}, lookupPage{}))
	assert.Equal(t, "a map of the 2 records of these 3 that have a location, with a Table switch to all of them; each opens its record",
		lookupShown(mod, cmpTypes.RecordSet{rec(at), rec(""), rec(at)}, lookupPage{}))
	assert.Equal(t, "a table of these 2 records, each row opening its record", lookupShown(mod, cmpTypes.RecordSet{rec("not json"), rec(`{"coordinates":[1]}`)}, lookupPage{}),
		"a value that holds no point is no location")

	// Fewer came back than match: a lone record is a table saying so, unless the
	// caller ordered them and it is the first; the others say how many match.
	assert.Equal(t, "a table of 1 of the 2 records that match, each row opening its record",
		lookupShown(mod, cmpTypes.RecordSet{rec("")}, lookupPage{Total: 2, More: true}))
	assert.Equal(t, "a table of the first 1 of more records that match, each row opening its record",
		lookupShown(mod, cmpTypes.RecordSet{rec("")}, lookupPage{More: true}))
	assert.Equal(t, "a map of 1 of the 2 records that match, with a Table switch; each opens its record",
		lookupShown(mod, cmpTypes.RecordSet{rec(at)}, lookupPage{Total: 2, More: true}))
	assert.Equal(t, "a card of this record with all its field values and a link that opens it; under it, say only which record it is",
		lookupShown(mod, cmpTypes.RecordSet{rec("")}, lookupPage{Total: 42, More: true, Sorted: true}),
		"the first in the caller's order is the answer")
	assert.Equal(t, "a table of the first 2 of more records that match, each row opening its record",
		lookupShown(mod, cmpTypes.RecordSet{rec(""), rec("")}, lookupPage{More: true, Sorted: true}))
	assert.Equal(t, "a map of the one record of these 2 that has a location, with a Table switch to all of them; each opens its record; they are 2 of the 9 records that match",
		lookupShown(mod, cmpTypes.RecordSet{rec(at), rec("")}, lookupPage{Total: 9, More: true}))
	assert.Equal(t, "a table of these 2 records, each row opening its record",
		lookupShown(mod, cmpTypes.RecordSet{rec(""), rec("")}, lookupPage{Total: 2}), "a total no larger than what came back")

	plain := &cmpTypes.Module{Fields: cmpTypes.ModuleFieldSet{{Name: "location", Kind: "String"}}}
	assert.Equal(t, "a table of these 2 records, each row opening its record", lookupShown(plain, cmpTypes.RecordSet{rec(at), rec(at)}, lookupPage{}),
		"only a Geometry field holds a location")
}

// TL;DR: a report is figures without a dimension or when asked for metrics,
// and a chart with a Table switch otherwise.
func TestReportShownNamesWhatTheChatDraws(t *testing.T) {
	assert.Equal(t, "headline figures", reportShown("", ""))
	assert.Equal(t, "headline figures", reportShown("stage", "metrics"))
	assert.Contains(t, reportShown("stage", ""), "a chart of these groups")
}

// A report's view carries where each group opens under "references", keyed
// by ID as the lookup's does, and nothing when no group has one.
func TestReportViewCarriesGroupReferences(t *testing.T) {
	mod := &cmpTypes.Module{Name: "Opportunities", Fields: cmpTypes.ModuleFieldSet{{Name: "account", Kind: "Record"}}}

	v := reportViewOf(mod, "account", "", "")
	enc, err := json.Marshal(v)
	assert.NoError(t, err)
	assert.NotContains(t, string(enc), `"references"`)

	v.References = map[string]refView{"11": {URL: "https://x/records/11"}, "12": {}}
	enc, err = json.Marshal(v)
	assert.NoError(t, err)
	assert.Contains(t, string(enc), `"references":{"11":{"url":"https://x/records/11"},"12":{}}`)
}
