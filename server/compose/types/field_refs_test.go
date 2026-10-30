package types

import (
	"encoding/json"
	"sort"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/stretchr/testify/require"
)

// refLines are refs as "path module/field form" lines, sorted, so a test reads
// as the list of uses it expects.
func refLines(rr []resourceref.FieldRef) []string {
	out := make([]string, len(rr))
	for i, r := range rr {
		mod := r.ModuleHandle
		if r.ModuleID != 0 {
			mod = strconv.FormatUint(r.ModuleID, 10)
		}
		if r.ByID {
			mod = "id"
		}
		out[i] = r.Path + " " + mod + "/" + r.Field + " " + r.Form
	}
	sort.Strings(out)
	return out
}

func blocksFrom(t *testing.T, raw string) PageBlocks {
	var bb PageBlocks
	require.NoError(t, json.Unmarshal([]byte(raw), &bb))
	return bb
}

func TestPageFieldRefs(t *testing.T) {
	p := Page{ModuleID: 9, Blocks: blocksFrom(t, `[
	  {"kind":"RecordList","options":{"moduleID":"5",
	    "fields":["amount",{"name":"status"}],"editFields":[{"name":"amount"}],"inlineEditFields":[],
	    "searchableFields":["title"],"positionField":"rank","refField":"parent",
	    "summaries":[{"field":["amount"]}],"textStyles":{"wrappedFields":["notes"]},
	    "filterPresets":[{"name":"Open","filter":[{"groupCondition":"OR","filter":[{"name":"status","operator":"=","value":"open"}]}]}],
	    "prefilter":"total > ${record.values.limit}","presort":"due DESC, title"}},
	  {"kind":"Record","title":"Invoice ${record.values.number}","description":"Due ${record.values.due}",
	    "meta":{"visibility":{"expression":"record.values.paid == false"}},
	    "options":{"fields":[{"name":"title"}],"referenceField":"77",
	    "fieldConditions":[{"field":"78","condition":"record.values.vip == true"},{"field":"createdAt","condition":""}]}},
	  {"kind":"Chart","options":{"chartID":"3","drillDown":{"recordListOptions":{"fields":["79",{"name":"80"},"amount"]}}}},
	  {"kind":"Metric","options":{"metrics":[{"moduleID":"5","metricField":"amount","dimensionField":"status","filter":"paid = true",
	    "comparison":{"customFilter":"year = 2025"}}]}},
	  {"kind":"Progress","options":{"value":{"moduleID":"5","field":"done","filter":""},"maxValue":{"moduleID":"5","field":"total"}}},
	  {"kind":"Comment","options":{"moduleID":"6","titleField":"subject","contentField":"body","filter":"thread = 1"}},
	  {"kind":"Calendar","options":{"feeds":[{"startField":"from","endField":"to","titleField":"name","options":{"moduleID":"7","prefilter":"room = 'A'"}}]}},
	  {"kind":"Geometry","options":{"feeds":[{"titleField":"name","geometryField":"location","options":{"moduleID":"7"}}]}},
	  {"kind":"RecordOrganizer","options":{"moduleID":"5","groupField":"status","labelField":"title","filter":""}},
	  {"kind":"RecordRevisions","options":{"displayedFields":["amount"]}},
	  {"kind":"IFrame","options":{"srcField":"url","src":"https://maps.example/${record.values.place}"}},
	  {"kind":"Content","options":{"body":"${record.values.amount}"}}
	]`)}

	require.Equal(t, []string{
		"Blocks.0.Options.editFields.0 5/amount setting",
		"Blocks.0.Options.fields.0 5/amount setting",
		"Blocks.0.Options.fields.1 5/status setting",
		"Blocks.0.Options.filterPresets.0.filter.0.filter.0.name 5/status setting",
		"Blocks.0.Options.positionField 5/rank setting",
		"Blocks.0.Options.prefilter 5/total filter",
		"Blocks.0.Options.presort 5/due setting",
		"Blocks.0.Options.presort 5/title setting",
		"Blocks.0.Options.refField 5/parent setting",
		"Blocks.0.Options.searchableFields.0 5/title setting",
		"Blocks.0.Options.summaries.0.field.0 5/amount setting",
		"Blocks.0.Options.textStyles.wrappedFields.0 5/notes setting",
		"Blocks.1.Description 9/due expression",
		"Blocks.1.Meta.visibility.expression 9/paid expression",
		"Blocks.1.Options.fieldConditions.0.condition 9/vip expression",
		"Blocks.1.Options.fieldConditions.0.field id/78 setting",
		"Blocks.1.Options.fields.0 9/title setting",
		"Blocks.1.Options.referenceField id/77 setting",
		"Blocks.1.Title 9/number expression",
		"Blocks.10.Options.src 9/place expression",
		"Blocks.10.Options.srcField 9/url setting",
		"Blocks.11.Options.body 9/amount expression",
		"Blocks.2.Options.drillDown.recordListOptions.fields.0 id/79 setting",
		"Blocks.2.Options.drillDown.recordListOptions.fields.1 id/80 setting",
		"Blocks.3.Options.metrics.0.comparison.customFilter 5/year filter",
		"Blocks.3.Options.metrics.0.dimensionField 5/status setting",
		"Blocks.3.Options.metrics.0.filter 5/paid filter",
		"Blocks.3.Options.metrics.0.metricField 5/amount setting",
		"Blocks.4.Options.maxValue.field 5/total setting",
		"Blocks.4.Options.value.field 5/done setting",
		"Blocks.5.Options.contentField 6/body setting",
		"Blocks.5.Options.filter 6/thread filter",
		"Blocks.5.Options.titleField 6/subject setting",
		"Blocks.6.Options.feeds.0.endField 7/to setting",
		"Blocks.6.Options.feeds.0.options.prefilter 7/room filter",
		"Blocks.6.Options.feeds.0.startField 7/from setting",
		"Blocks.6.Options.feeds.0.titleField 7/name setting",
		"Blocks.7.Options.feeds.0.geometryField 7/location setting",
		"Blocks.7.Options.feeds.0.titleField 7/name setting",
		"Blocks.8.Options.groupField 5/status setting",
		"Blocks.8.Options.labelField 5/title setting",
		"Blocks.9.Options.displayedFields.0 9/amount setting",
	}, refLines(p.FieldRefs()))
}

func TestPageLayoutFieldRefs(t *testing.T) {
	l := PageLayout{}
	l.Meta.Title = "Edit ${record.values.number}"
	l.Config.Visibility.Expression = "record.values.archived != true"
	l.Config.Validation.RequiredFields = []PageLayoutRequiredField{
		{Field: "77", Condition: "record.values.kind == 'b2b'"},
		{Field: "ownedBy"},
	}

	require.Equal(t, []string{
		"Config.Validation.RequiredFields.0.Condition 9/kind expression",
		"Config.Validation.RequiredFields.0.Field id/77 setting",
		"Config.Visibility.Expression 9/archived expression",
		"Meta.Title 9/number expression",
	}, refLines(l.FieldRefs(9)))
}

func TestChartFieldRefs(t *testing.T) {
	c := Chart{Config: ChartConfig{Reports: []*ChartConfigReport{{
		ModuleID:   5,
		Filter:     "status = 'won'",
		Dimensions: []map[string]interface{}{{"field": "closedAt"}},
		Metrics:    []map[string]interface{}{{"field": "count"}, {"field": "amount"}},
	}}}}

	require.Equal(t, []string{
		"Config.Reports.0.Dimensions.0.field 5/closedAt setting",
		"Config.Reports.0.Filter 5/status filter",
		"Config.Reports.0.Metrics.1.field 5/amount setting",
	}, refLines(c.FieldRefs()))
}

func TestModuleFieldRefs(t *testing.T) {
	m := Module{ID: 5, Handle: "invoice", Fields: ModuleFieldSet{
		{Name: "total", Kind: "Number", Expressions: ModuleFieldExpr{
			ValueExpr:  "price * quantity",
			Validators: []ModuleFieldValidator{{Test: "values.total < 0"}},
		}},
		{Name: "account", Kind: "Record", Options: ModuleFieldOptions{
			"moduleID": "6", "labelField": "name", "queryFields": []interface{}{"name", "vat"}, "prefilter": "active = true",
		}},
	}}
	m.Config.RecordDeDup.Rules = DeDupRuleSet{{ConstraintSet: DeDupRuleConstraintSet{{Attribute: "number"}}}}

	require.Equal(t, []string{
		"Config.RecordDeDup.Rules.0.ConstraintSet.0.Attribute 5/number setting",
		"Fields.0.Expressions.Validators.0.Test 5/total expression",
		"Fields.0.Expressions.ValueExpr 5/price expression",
		"Fields.0.Expressions.ValueExpr 5/quantity expression",
		"Fields.1.Options.labelField 6/name setting",
		"Fields.1.Options.prefilter 6/active filter",
		"Fields.1.Options.queryFields.0 6/name setting",
		"Fields.1.Options.queryFields.1 6/vat setting",
	}, refLines(m.FieldRefs()))
}
