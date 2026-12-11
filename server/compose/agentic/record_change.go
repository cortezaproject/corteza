package agentic

import (
	"context"
	"slices"
	"strconv"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

type (
	// recordChangeView is what an update would do to a record, for the
	// person asked to approve it: the record's name and link, then each field
	// whose value changes, in the module's order, with its values now and
	// after. A Record or User value is an ID that refs names, and references
	// says where it opens for the caller.
	recordChangeView struct {
		Module     recordViewModule   `json:"module"`
		Title      string             `json:"title,omitempty"`
		Link       string             `json:"link,omitempty"`
		Fields     []recordViewField  `json:"fields"`
		Now        map[string]any     `json:"now"`
		After      map[string]any     `json:"after"`
		Refs       map[string]string  `json:"refs,omitempty"`
		References map[string]refView `json:"references,omitempty"`
		Unchanged  int                `json:"unchanged"`
	}
)

// updatePreview is the result of an update called for a preview: nothing is
// written, and the change from cur to next is its view data.
func updatePreview(ctx context.Context, mod *cmpTypes.Module, cur, next *cmpTypes.Record) (*mcp.CallToolResult, error) {
	res, err := toolkit.JSONResult(map[string]any{"preview": true, "message": "Preview of the update; nothing was written."})
	if err != nil {
		return nil, err
	}
	return hmcp.WithViewData(res, recordChangeOf(ctx, mod, cur, next)), nil
}

func recordChangeOf(ctx context.Context, mod *cmpTypes.Module, cur, next *cmpTypes.Record) recordChangeView {
	ns, links := lookupLinks(ctx, mod)
	v := recordChangeView{
		Module: recordViewModule{Name: mod.Name, Handle: mod.Handle},
		Title:  recordTitle(mod, cur.Values),
		Link:   links.url(cur.ID),
		Fields: []recordViewField{},
		Now:    map[string]any{},
		After:  map[string]any{},
	}
	if ns != nil {
		v.Module.Namespace = ns.Name
	}

	for _, f := range mod.Fields {
		now, after := fieldValues(cur.Values, f.Name), fieldValues(next.Values, f.Name)
		if sameValues(f, now, after) {
			v.Unchanged++
			continue
		}
		v.Fields = append(v.Fields, viewFieldOf(f))
		if len(now) > 0 {
			v.Now[f.Name] = valueOf(f, now)
		}
		if len(after) > 0 {
			v.After[f.Name] = valueOf(f, after)
		}
	}

	refs := resolveRefs(ctx, mod, cmpTypes.RecordSet{cur, next}, true)
	v.Refs, v.References = refs.labels, refs.views
	return v
}

// recordTitle is what a record is called: its first single String field
// holding a value, as the record views name it.
func recordTitle(mod *cmpTypes.Module, values cmpTypes.RecordValueSet) string {
	for _, f := range mod.Fields {
		if f.Kind != "String" || f.Multi {
			continue
		}
		if vv := fieldValues(values, f.Name); len(vv) > 0 {
			return vv[0]
		}
	}
	return ""
}

// fieldValues is a field's values in place order, empty ones left out.
func fieldValues(values cmpTypes.RecordValueSet, name string) []string {
	set := values.FilterByName(name)
	slices.SortStableFunc(set, func(a, b *cmpTypes.RecordValue) int { return int(a.Place) - int(b.Place) })

	var out []string
	for _, rv := range set {
		if rv.DeletedAt != nil || rv.Value == "" {
			continue
		}
		out = append(out, rv.Value)
	}
	return out
}

// sameValues says two value lists are the same value: a Number by what it is
// worth, so 92000 and 92000.00 do not read as a change.
func sameValues(f *cmpTypes.ModuleField, a, b []string) bool {
	return slices.EqualFunc(a, b, func(x, y string) bool {
		if x == y {
			return true
		}
		if f.Kind != "Number" {
			return false
		}
		fx, ex := strconv.ParseFloat(x, 64)
		fy, ey := strconv.ParseFloat(y, 64)
		return ex == nil && ey == nil && fx == fy
	})
}

// valueOf is a field's values as the record views read them: a list for a
// multi-value field, the value otherwise.
func valueOf(f *cmpTypes.ModuleField, vv []string) any {
	if f.Multi {
		return vv
	}
	return vv[0]
}
