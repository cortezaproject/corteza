package agentic

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/ql"
	"github.com/mark3labs/mcp-go/mcp"
)

// MCP Apps pages for compose tools, rendered by hosts that support the
// extension. Everything a page needs is inlined, so none declares a CSP origin.

const (
	uiRecordLookup = "ui://human/compose/record-lookup"
	uiRecordReport = "ui://human/compose/record-report"
	uiRecordForm   = "ui://human/compose/record-form"
)

var (
	//go:embed mcpui/record_lookup.gen.html
	uiRecordLookupHTML []byte

	//go:embed mcpui/record_report.gen.html
	uiRecordReportHTML []byte

	//go:embed mcpui/record_form.gen.html
	uiRecordFormHTML []byte
)

func registerUIResources(reg toolRegistrar) {
	reg.RegisterUIResource(hmcp.UIResource{
		URI:         uiRecordLookup,
		Name:        "Record lookup",
		Description: "Renders the records a compose_record_lookup call returned.",
		HTML:        uiRecordLookupHTML,
		Public:      true,
		Chat:        true,
	})
	reg.RegisterUIResource(hmcp.UIResource{
		URI:         uiRecordReport,
		Name:        "Record report",
		Description: "Charts the groups a compose_record_report call returned.",
		HTML:        uiRecordReportHTML,
		Public:      true,
		Chat:        true,
	})
	reg.RegisterUIResource(hmcp.UIResource{
		URI:         uiRecordForm,
		Name:        "Record form",
		Description: "Lets the user edit and save the record a compose_record_draft call proposed.",
		HTML:        uiRecordFormHTML,
		Public:      true,
	})
}

type (
	// recordView is what the record lookup page renders beside the records:
	// the columns, where each record opens in @Human, where the module's
	// records are listed and whether a filter narrowed the lookup.
	recordView struct {
		Module   recordViewModule  `json:"module"`
		Fields   []recordViewField `json:"fields"`
		Links    map[string]string `json:"links,omitempty"`
		List     string            `json:"list,omitempty"`
		Filtered bool              `json:"filtered,omitempty"`
		// Named are the fields the lookup's filter and sort use, which a view
		// shows before the rest.
		Named []string `json:"named,omitempty"`
		// References are the records and people the records' Record and User
		// values point at that the caller may read, by ID.
		References map[string]refView `json:"references,omitempty"`
		// Sorted says the caller ordered the records, so the first of them is
		// the answer even when more match.
		Sorted bool `json:"sorted,omitempty"`
	}

	// lookupPage is how a lookup's records stand against all that match:
	// Total counts them when the caller asked for it, More says a further page
	// holds others, Sorted that the caller ordered them.
	lookupPage struct {
		Total  uint
		More   bool
		Sorted bool
	}

	// reportView is what the record report page needs to label a report: the
	// field the rows are grouped by, the date bucket wrapping it, each metric in
	// the order they were asked for, and whether to draw headline figures
	// ("metrics") rather than a chart.
	reportView struct {
		Module    recordViewModule `json:"module"`
		Dimension *recordViewField `json:"dimension,omitempty"`
		Bucket    string           `json:"bucket,omitempty"`
		Metrics   []reportMetric   `json:"metrics"`
		Display   string           `json:"display,omitempty"`

		// References is where each Record or User group opens for the
		// caller, keyed by ID; a group the caller may not read has none.
		References map[string]refView `json:"references,omitempty"`
	}

	// reportMetric is a metric's key in the result rows and the field it
	// aggregates, which is what the result's units are keyed by. A metric that
	// is one aggregate of one field (SUM(amount)) also carries the aggregate
	// and the field's label, so it can be titled by what it is.
	reportMetric struct {
		Key       string `json:"key"`
		Field     string `json:"field,omitempty"`
		Aggregate string `json:"aggregate,omitempty"`
		Label     string `json:"label,omitempty"`
	}

	// recordFormView is what the record form needs to edit a draft: every
	// field with its full options, what each reference field can point at, and
	// where the record opens when it already exists.
	recordFormView struct {
		Module  recordViewModule        `json:"module"`
		Fields  []formField             `json:"fields"`
		Choices map[string]fieldChoices `json:"choices,omitempty"`
		Link    string                  `json:"link,omitempty"`
	}

	formField struct {
		Name     string                      `json:"name"`
		Label    string                      `json:"label,omitempty"`
		Kind     string                      `json:"kind"`
		Multi    bool                        `json:"multi,omitempty"`
		Required bool                        `json:"required,omitempty"`
		Options  cmpTypes.ModuleFieldOptions `json:"options,omitempty"`
	}

	// fieldChoices is what a Record or User field offers; More says there are
	// others the form was not given.
	fieldChoices struct {
		Items []fieldChoice `json:"items"`
		More  bool          `json:"more,omitempty"`
	}

	fieldChoice struct {
		ID    string `json:"id"`
		Label string `json:"label"`
	}

	recordViewModule struct {
		Name   string `json:"name"`
		Handle string `json:"handle,omitempty"`
		// Namespace is the name of the namespace the module is in.
		Namespace string `json:"namespace,omitempty"`
	}

	recordViewField struct {
		Name    string `json:"name"`
		Label   string `json:"label,omitempty"`
		Kind    string `json:"kind"`
		Multi   bool   `json:"multi,omitempty"`
		Options any    `json:"options,omitempty"`
	}
)

// lookupLinks is the namespace of mod and where its records open for the
// caller; both empty without a module.
func lookupLinks(ctx context.Context, mod *cmpTypes.Module) (*cmpTypes.Namespace, recordLinker) {
	if mod == nil {
		return nil, recordLinker{}
	}
	ns, _ := cmpService.DefaultNamespace.FindByID(ctx, mod.NamespaceID)
	return ns, recordLinkerFor(ctx, ns, mod.ID)
}

// withRecordView attaches the record lookup page's data to a lookup result;
// page is how the records stand against all that match, filtered says a
// filter narrowed the lookup, named are the fields it and the sort use, and
// refs what the records' references resolved to. Without the module there are
// no columns to describe, and without records nothing to draw, so the result
// goes out as it is.
func withRecordView(res *mcp.CallToolResult, mod *cmpTypes.Module, ns *cmpTypes.Namespace, links recordLinker, set cmpTypes.RecordSet, page lookupPage, filtered bool, named []string, refs map[string]refView) *mcp.CallToolResult {
	if res == nil || mod == nil || len(set) == 0 {
		return res
	}

	v := recordViewOf(mod, links, set)
	v.List, v.Filtered, v.Named, v.References, v.Sorted = links.list(), filtered, named, refs, page.Sorted
	if ns != nil {
		v.Module.Namespace = ns.Name
	}
	return hmcp.WithViewOnly(hmcp.WithViewShown(hmcp.WithViewData(res, v), lookupShown(mod, set, page)), "links")
}

// lookupShown is what the chat draws a lookup as, in words for the model: one
// record as a card when it is all that matched or the first in the caller's
// order, records any of which holds a location as a map with a Table switch,
// any others as a table, each saying when more records match than it holds.
func lookupShown(mod *cmpTypes.Module, set cmpTypes.RecordSet, page lookupPage) string {
	located := 0
	for _, r := range set {
		if hasLocation(mod, r) {
			located++
		}
	}

	n := len(set)
	more := page.More || int(page.Total) > n
	if n == 1 && (!more || page.Sorted) {
		if located == 1 {
			return "a card of this record with all its field values, its location on a small map and a link that opens it; under it, say only which record it is"
		}
		return "a card of this record with all its field values and a link that opens it; under it, say only which record it is"
	}

	these, part := fmt.Sprintf("these %d records", n), ""
	switch {
	case int(page.Total) > n:
		these = fmt.Sprintf("%d of the %d records that match", n, page.Total)
	case more:
		these = fmt.Sprintf("the first %d of more records that match", n)
	}
	if more {
		part = "; they are " + these
	}

	switch {
	case located == n:
		return fmt.Sprintf("a map of %s, with a Table switch; each opens its record", these)
	case located == 1:
		return fmt.Sprintf("a map of the one record of these %d that has a location, with a Table switch to all of them; each opens its record%s", n, part)
	case located > 1:
		return fmt.Sprintf("a map of the %d records of these %d that have a location, with a Table switch to all of them; each opens its record%s", located, n, part)
	}
	return fmt.Sprintf("a table of %s, each row opening its record", these)
}

// hasLocation says whether r holds a point in any of mod's Geometry fields,
// stored as {"coordinates":[lat,lng]}.
func hasLocation(mod *cmpTypes.Module, r *cmpTypes.Record) bool {
	for _, f := range mod.Fields {
		if f.Kind != "Geometry" {
			continue
		}
		for _, v := range r.Values.FilterByName(f.Name) {
			var p struct {
				Coordinates []float64 `json:"coordinates"`
			}
			if json.Unmarshal([]byte(v.Value), &p) == nil && len(p.Coordinates) == 2 {
				return true
			}
		}
	}
	return false
}

// recordViewOf describes mod's fields as columns and links each record in set
// where it opens for the caller.
func recordViewOf(mod *cmpTypes.Module, links recordLinker, set cmpTypes.RecordSet) recordView {
	v := recordView{
		Module: recordViewModule{Name: mod.Name, Handle: mod.Handle},
		Fields: make([]recordViewField, 0, len(mod.Fields)),
	}

	for _, f := range mod.Fields {
		v.Fields = append(v.Fields, viewFieldOf(f))
	}

	v.Links = links.urls(set)
	return v
}

// namedFields is the fields of mod that query and sort name, in the order
// they first appear, the filter's before the sort's. A query that does not
// parse names none.
func namedFields(mod *cmpTypes.Module, query string, sort filter.SortExprSet) []string {
	if mod == nil {
		return nil
	}

	var (
		out  []string
		seen = map[string]bool{}
	)
	// A reference path (account.name) names the field it starts from.
	add := func(name string) {
		name, _, _ = strings.Cut(name, ".")
		if f := mod.Fields.FindByName(name); f != nil && !seen[f.Name] {
			seen[f.Name] = true
			out = append(out, f.Name)
		}
	}

	if strings.TrimSpace(query) != "" {
		var idents []string
		p := ql.NewParser()
		p.OnIdent = func(i ql.Ident) (ql.Ident, error) {
			idents = append(idents, i.Value)
			return i, nil
		}
		if _, err := p.Parse(query); err == nil {
			for _, name := range idents {
				add(name)
			}
		}
	}

	for _, e := range sort {
		add(e.Column)
	}
	return out
}

// viewFieldOf describes one field as a column, with the options its viewer
// reads a value by: a Select's options, a DateTime's date-only or time-only
// setting, a Number's prefix, suffix and precision.
func viewFieldOf(f *cmpTypes.ModuleField) recordViewField {
	vf := recordViewField{Name: f.Name, Label: f.Label, Kind: f.Kind, Multi: f.Multi}
	switch f.Kind {
	case "Select":
		vf.Options = f.Options["options"]
	case "DateTime":
		vf.Options = pickOptions(f.Options, "onlyDate", "onlyTime")
	case "Number":
		vf.Options = pickOptions(f.Options, "prefix", "suffix", "precision")
	}
	return vf
}

// pickOptions is the named options a field sets, nil when it sets none.
func pickOptions(opts cmpTypes.ModuleFieldOptions, names ...string) any {
	out := map[string]any{}
	for _, n := range names {
		if v, ok := opts[n]; ok && v != nil && v != "" && v != false {
			out[n] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// systemDimensions are the columns every record has that a report may group
// by, described as the field a view draws them as.
var systemDimensions = map[string]recordViewField{
	"id":        {Name: "recordID", Kind: "Record"},
	"recordid":  {Name: "recordID", Kind: "Record"},
	"createdat": {Name: "createdAt", Kind: "DateTime"},
	"updatedat": {Name: "updatedAt", Kind: "DateTime"},
	"deletedat": {Name: "deletedAt", Kind: "DateTime"},
	"ownedby":   {Name: "ownedBy", Kind: "User"},
	"createdby": {Name: "createdBy", Kind: "User"},
	"updatedby": {Name: "updatedBy", Kind: "User"},
}

// reportViewOf labels a report over mod grouped by dimension, which may wrap
// its field in a date bucket (DATE, WEEK, MONTH, QUARTER, YEAR), drawn as
// display. A dimension naming neither a field of mod nor a system column is
// left out.
func reportViewOf(mod *cmpTypes.Module, dimension, metrics, display string) reportView {
	v := reportView{
		Module:  recordViewModule{Name: mod.Name, Handle: mod.Handle},
		Metrics: reportMetrics(mod, metrics),
		Display: display,
	}

	name := strings.TrimSpace(dimension)
	if m := dateBucket.FindStringSubmatch(name); m != nil {
		v.Bucket, name = strings.ToUpper(m[1]), m[2]
	}
	if f := mod.Fields.FindByName(name); f != nil {
		vf := viewFieldOf(f)
		v.Dimension = &vf
	} else if sf, ok := systemDimensions[strings.ToLower(name)]; ok {
		v.Dimension = &sf
	}

	return v
}

var dateBucket = regexp.MustCompile(`(?i)^(DATE|WEEK|MONTH|QUARTER|YEAR)\(\s*([A-Za-z_][A-Za-z0-9_]*)\s*\)$`)

// reportMetrics names each metric by its result key — its alias, or the
// expression itself when it has none — and the field inside its aggregate.
// A metric that is one aggregate of one field of mod (or a count) gets the
// aggregate and that field's label.
func reportMetrics(mod *cmpTypes.Module, metrics string) []reportMetric {
	out := []reportMetric{}
	for _, m := range splitMetrics(metrics) {
		rm := reportMetric{Key: strings.TrimSpace(m)}
		if a := asAlias.FindString(m); a != "" {
			words := strings.Fields(a)
			rm.Key = words[len(words)-1]
		}
		if f := metricFieldRef.FindStringSubmatch(m); f != nil {
			if ids := metricIdent.FindAllString(f[1], 1); len(ids) > 0 {
				rm.Field = ids[0]
			}
		}
		if a := singleAggregate.FindStringSubmatch(asAlias.ReplaceAllString(m, "")); a != nil {
			agg, f := strings.ToUpper(a[1]), mod.Fields.FindByName(a[2])
			switch {
			case agg == "COUNT":
				rm.Aggregate = agg
			case f != nil:
				rm.Aggregate, rm.Label = agg, cmp.Or(f.Label, f.Name)
			}
		}
		out = append(out, rm)
	}
	return out
}

// singleAggregate matches one aggregate of one field, or a count of anything.
var singleAggregate = regexp.MustCompile(`(?i)^\s*(SUM|AVG|MIN|MAX|COUNT)\(\s*([A-Za-z_][A-Za-z0-9_]*|\*)\s*\)\s*$`)

// recordFormViewOf describes mod's fields for the record form.
func recordFormViewOf(mod *cmpTypes.Module, choices map[string]fieldChoices) recordFormView {
	v := recordFormView{
		Module:  recordViewModule{Name: mod.Name, Handle: mod.Handle},
		Fields:  make([]formField, 0, len(mod.Fields)),
		Choices: choices,
	}
	for _, f := range mod.Fields {
		v.Fields = append(v.Fields, formField{
			Name:     f.Name,
			Label:    f.Label,
			Kind:     f.Kind,
			Multi:    f.Multi,
			Required: f.Required,
			Options:  f.Options,
		})
	}
	return v
}
