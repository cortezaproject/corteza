package types

import (
	"fmt"
	"strings"

	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/spf13/cast"
)

// FieldRefs are the module fields a page's blocks use. A block that shows the
// page's own record names fields of the page's module.
func (p Page) FieldRefs() (out []resourceref.FieldRef) {
	for i, b := range p.Blocks {
		for _, r := range b.fieldRefs(p.ModuleID) {
			r.Path = fmt.Sprintf("Blocks.%d.%s", i, r.Path)
			if r.Entry != "" {
				r.Entry = fmt.Sprintf("Blocks.%d.%s", i, r.Entry)
			}
			out = append(out, r)
		}
	}

	return
}

// fieldRefs are the fields one block uses, each located relative to the block.
func (b PageBlock) fieldRefs(pageModuleID uint64) (out []resourceref.FieldRef) {
	opt := b.Options
	if opt == nil {
		opt = map[string]interface{}{}
	}

	own := func(o map[string]interface{}) (uint64, string) {
		return resourceref.FieldModule(blockOptString(o, "moduleID", "module"))
	}

	// What every block shows of the page's record: its title and description,
	// and whether it is shown at all.
	out = append(out, fieldTemplate(pageModuleID, b.Title, "Title")...)
	out = append(out, fieldTemplate(pageModuleID, b.Description, "Description")...)
	if vis, ok := b.Meta["visibility"].(map[string]interface{}); ok {
		out = append(out, fieldExpression(pageModuleID, blockOptString(vis, "expression"), false, "Meta.visibility.expression")...)
	}

	switch b.Kind {
	case "Content":
		out = append(out, fieldTemplate(pageModuleID, blockOptString(opt, "body"), "Options.body")...)

	case "RecordList":
		mid, mh := own(opt)
		for _, key := range []string{"fields", "editFields", "inlineEditFields", "searchableFields"} {
			out = append(out, fieldList(mid, mh, opt, key, "Options."+key)...)
		}
		out = append(out, fieldSettings(mid, mh, opt, "Options", "positionField", "refField")...)
		blockOptEach(opt, "summaries", func(i int, s map[string]interface{}) {
			out = append(out, fieldSettingList(mid, mh, s, "field", fmt.Sprintf("Options.summaries.%d.field", i))...)
		})
		if ts, ok := opt["textStyles"].(map[string]interface{}); ok {
			out = append(out, fieldList(mid, mh, ts, "wrappedFields", "Options.textStyles.wrappedFields")...)
		}
		blockOptEach(opt, "filterPresets", func(i int, p map[string]interface{}) {
			blockOptEach(p, "filter", func(g int, group map[string]interface{}) {
				blockOptEach(group, "filter", func(k int, row map[string]interface{}) {
					at := fmt.Sprintf("Options.filterPresets.%d.filter.%d.filter.%d", i, g, k)
					for _, r := range resourceref.FieldsAt(mid, mh, at+".name", resourceref.FieldInSetting, blockOptString(row, "name")) {
						r.Entry = at
						out = append(out, r)
					}
				})
			})
		})
		out = append(out, fieldFilter(mid, mh, blockOptString(opt, "prefilter"), "Options.prefilter")...)
		out = append(out, resourceref.AsEntries(resourceref.FieldsAt(mid, mh, "Options.presort", resourceref.FieldInSetting, sortFields(blockOptString(opt, "presort"))...))...)

	case "Record":
		out = append(out, fieldList(pageModuleID, "", opt, "fields", "Options.fields")...)
		if r, ok := resourceref.FieldByID(blockOptString(opt, "referenceField"), "Options.referenceField"); ok {
			out = append(out, r)
		}
		blockOptEach(opt, "fieldConditions", func(i int, c map[string]interface{}) {
			if r, ok := resourceref.FieldByID(blockOptString(c, "field"), fmt.Sprintf("Options.fieldConditions.%d.field", i)); ok {
				out = append(out, r)
			}
			out = append(out, fieldExpression(pageModuleID, blockOptString(c, "condition"), false, fmt.Sprintf("Options.fieldConditions.%d.condition", i))...)
		})

	case "Chart", "Metric":
		if dd, ok := opt["drillDown"].(map[string]interface{}); ok {
			if rl, ok := dd["recordListOptions"].(map[string]interface{}); ok {
				raw, _ := rl["fields"].([]interface{})
				for i, f := range raw {
					if o, ok := f.(map[string]interface{}); ok {
						f = o["name"]
					}
					if r, ok := resourceref.FieldByID(cast.ToString(f), fmt.Sprintf("Options.drillDown.recordListOptions.fields.%d", i)); ok {
						r.Entry = r.Path
						out = append(out, r)
					}
				}
			}
		}

		blockOptEach(opt, "metrics", func(i int, m map[string]interface{}) {
			mid, mh := own(m)
			path := fmt.Sprintf("Options.metrics.%d", i)
			out = append(out, fieldSettings(mid, mh, m, path, "metricField", "dimensionField")...)
			out = append(out, fieldFilter(mid, mh, blockOptString(m, "filter"), path+".filter")...)
			if c, ok := m["comparison"].(map[string]interface{}); ok {
				out = append(out, fieldFilter(mid, mh, blockOptString(c, "customFilter"), path+".comparison.customFilter")...)
			}
		})

	case "Progress":
		for _, key := range []string{"value", "minValue", "maxValue"} {
			if v, ok := opt[key].(map[string]interface{}); ok {
				mid, mh := own(v)
				out = append(out, fieldSettings(mid, mh, v, "Options."+key, "field")...)
				out = append(out, fieldFilter(mid, mh, blockOptString(v, "filter"), "Options."+key+".filter")...)
			}
		}

	case "Comment":
		mid, mh := own(opt)
		out = append(out, fieldSettings(mid, mh, opt, "Options",
			"titleField", "contentField", "replyField", "referenceField", "attachmentField", "reactionsField")...)
		out = append(out, fieldFilter(mid, mh, blockOptString(opt, "filter"), "Options.filter")...)

	case "Calendar", "Geometry":
		blockOptEach(opt, "feeds", func(i int, f map[string]interface{}) {
			fo, _ := f["options"].(map[string]interface{})
			mid, mh := own(fo)
			path := fmt.Sprintf("Options.feeds.%d", i)
			out = append(out, fieldSettings(mid, mh, f, path, "startField", "endField", "titleField", "geometryField")...)
			out = append(out, fieldFilter(mid, mh, blockOptString(fo, "prefilter"), path+".options.prefilter")...)
		})

	case "RecordOrganizer":
		mid, mh := own(opt)
		out = append(out, fieldSettings(mid, mh, opt, "Options", "groupField", "labelField", "descriptionField", "positionField")...)
		out = append(out, fieldFilter(mid, mh, blockOptString(opt, "filter"), "Options.filter")...)

	case "RecordRevisions":
		out = append(out, fieldList(pageModuleID, "", opt, "displayedFields", "Options.displayedFields")...)

	case "IFrame":
		out = append(out, fieldSettings(pageModuleID, "", opt, "Options", "srcField")...)
		out = append(out, fieldTemplate(pageModuleID, blockOptString(opt, "src"), "Options.src")...)
	}

	return
}

// FieldRefs are the module fields a page layout uses: the fields it requires,
// named by ID, and the record values its conditions, visibility and title
// read, on the module of the layout's page.
func (l PageLayout) FieldRefs(pageModuleID uint64) (out []resourceref.FieldRef) {
	out = append(out, fieldExpression(pageModuleID, l.Config.Visibility.Expression, false, "Config.Visibility.Expression")...)
	out = append(out, fieldTemplate(pageModuleID, l.Meta.Title, "Meta.Title")...)

	for i, r := range l.Config.Validation.RequiredFields {
		path := fmt.Sprintf("Config.Validation.RequiredFields.%d", i)
		if ref, ok := resourceref.FieldByID(r.Field, path+".Field"); ok {
			ref.Entry = path
			out = append(out, ref)
		}
		out = append(out, fieldExpression(pageModuleID, r.Condition, false, path+".Condition")...)
	}

	return
}

// FieldRefs are the module fields a chart's reports use.
func (c Chart) FieldRefs() (out []resourceref.FieldRef) {
	for i, r := range c.Config.Reports {
		if r == nil {
			continue
		}

		path := fmt.Sprintf("Config.Reports.%d", i)
		for j, d := range r.Dimensions {
			out = append(out, resourceref.FieldsAt(r.ModuleID, "", fmt.Sprintf("%s.Dimensions.%d.field", path, j), resourceref.FieldInSetting, cast.ToString(d["field"]))...)
		}
		for j, m := range r.Metrics {
			if f := cast.ToString(m["field"]); f != "count" {
				out = append(out, resourceref.FieldsAt(r.ModuleID, "", fmt.Sprintf("%s.Metrics.%d.field", path, j), resourceref.FieldInSetting, f)...)
			}
		}
		out = append(out, fieldFilter(r.ModuleID, "", r.Filter, path+".Filter")...)
	}

	return
}

// FieldRefs are the module fields a module's own configuration uses: its
// duplicate detection rules and its fields' expressions name its own fields;
// a record field's options name fields of the module it points at.
func (m Module) FieldRefs() (out []resourceref.FieldRef) {
	for i, r := range m.Config.RecordDeDup.Rules {
		if r == nil {
			continue
		}
		for j, c := range r.ConstraintSet {
			if c == nil {
				continue
			}
			out = append(out, resourceref.FieldsAt(m.ID, m.Handle,
				fmt.Sprintf("Config.RecordDeDup.Rules.%d.ConstraintSet.%d.Attribute", i, j),
				resourceref.FieldInSetting, c.Attribute)...)
		}
	}

	for i, f := range m.Fields {
		if f == nil {
			continue
		}

		path := fmt.Sprintf("Fields.%d", i)
		out = append(out, fieldExpression(m.ID, f.Expressions.ValueExpr, true, path+".Expressions.ValueExpr")...)
		for j, v := range f.Expressions.Validators {
			out = append(out, fieldExpression(m.ID, v.Test, false, fmt.Sprintf("%s.Expressions.Validators.%d.Test", path, j))...)
		}

		if f.Kind != "Record" {
			continue
		}

		mid, mh := resourceref.FieldModule(cast.ToString(f.Options["moduleID"]))
		opt := map[string]interface{}(f.Options)
		out = append(out, fieldSettings(mid, mh, opt, path+".Options", "labelField")...)
		out = append(out, fieldList(mid, mh, opt, "queryFields", path+".Options.queryFields")...)
		out = append(out, fieldFilter(mid, mh, cast.ToString(f.Options["prefilter"]), path+".Options.prefilter")...)
	}

	return
}

// fieldList are the fields an option list names: names, or objects with one.
// Each is an entry its list can do without.
func fieldList(mid uint64, mh string, opt map[string]interface{}, key, path string) []resourceref.FieldRef {
	return resourceref.AsEntries(fieldSettingList(mid, mh, opt, key, path))
}

// fieldSettingList are the fields a list names where the list needs them all,
// as a summary needs its field.
func fieldSettingList(mid uint64, mh string, opt map[string]interface{}, key, path string) (out []resourceref.FieldRef) {
	raw, _ := opt[key].([]interface{})
	for i, v := range raw {
		if o, ok := v.(map[string]interface{}); ok {
			v = o["name"]
		}
		out = append(out, resourceref.FieldsAt(mid, mh, fmt.Sprintf("%s.%d", path, i), resourceref.FieldInSetting, cast.ToString(v))...)
	}
	return
}

// fieldSettings are the fields named by single-field options.
func fieldSettings(mid uint64, mh string, opt map[string]interface{}, path string, keys ...string) (out []resourceref.FieldRef) {
	for _, k := range keys {
		out = append(out, resourceref.FieldsAt(mid, mh, path+"."+k, resourceref.FieldInSetting, blockOptString(opt, k))...)
	}
	return
}

// fieldFilter are the fields a record filter names.
func fieldFilter(mid uint64, mh, q, path string) []resourceref.FieldRef {
	names, form := resourceref.FieldsInFilter(q)
	return resourceref.FieldsAt(mid, mh, path, form, names...)
}

// fieldExpression are the fields an expression reads from a record.
func fieldExpression(mid uint64, expr string, bare bool, path string) []resourceref.FieldRef {
	return resourceref.FieldsAt(mid, "", path, resourceref.FieldInExpression, resourceref.FieldsInExpression(expr, bare)...)
}

// fieldTemplate are the fields a template reads from a record.
func fieldTemplate(mid uint64, text, path string) []resourceref.FieldRef {
	return resourceref.FieldsAt(mid, "", path, resourceref.FieldInExpression, resourceref.FieldsInTemplate(text)...)
}

// sortFields are the fields a sort ("a DESC, b") orders by.
func sortFields(sort string) (out []string) {
	for _, part := range strings.Split(sort, ",") {
		if ff := strings.Fields(part); len(ff) > 0 {
			out = append(out, ff[0])
		}
	}
	return
}
