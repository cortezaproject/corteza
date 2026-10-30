package types

import (
	"fmt"
	"strings"

	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/spf13/cast"
)

// triggerModule is a module a trigger fires for, by ID or handle.
type triggerModule struct {
	id     uint64
	handle string
}

// FieldRefs are the module fields a TAQ uses: what its record triggers are
// constrained by and what its steps and paths read through record.values, on
// the modules its triggers fire for; and what each record step writes,
// queries and sorts by, on that step's module.
func (a NgAutomation) FieldRefs() (out []resourceref.FieldRef) {
	var mods []triggerModule

	for i, t := range a.Triggers {
		if t == nil {
			continue
		}

		var tm []triggerModule
		for _, c := range t.Constraints {
			if isModuleConstraint(t.ResourceType, c.Name) {
				for _, v := range c.Values {
					tm = appendModule(tm, v.Value)
				}
			}
		}
		mods = append(mods, tm...)

		for j, c := range t.Constraints {
			if f := constraintField(c.Name); f != "" {
				out = append(out, onModules(tm, fmt.Sprintf("Triggers.%d.Constraints.%d.Name", i, j), resourceref.FieldInSetting, f)...)
			}
		}
	}

	for i, s := range a.Steps {
		if s != nil {
			out = append(out, stepFieldRefs(s.Ref, s.Arguments, fmt.Sprintf("Steps.%d", i), mods)...)
		}
	}

	for i, p := range a.Paths {
		if p == nil || p.Condition == nil {
			continue
		}
		for _, sym := range p.Condition.CollectSymbols() {
			out = append(out, onModules(mods, fmt.Sprintf("Paths.%d.Condition", i), resourceref.FieldInExpression,
				resourceref.FieldsInExpression(sym, false)...)...)
		}
	}

	return
}

// FieldRefs are the module fields a workflow's record steps write, query and
// sort by, on each step's module. What its expressions read through
// record.values belongs to whichever trigger runs it, and is not here.
func (w Workflow) FieldRefs() (out []resourceref.FieldRef) {
	for i, s := range w.Steps {
		if s != nil {
			out = append(out, stepFieldRefs(s.Ref, s.Arguments, fmt.Sprintf("Steps.%d", i), nil)...)
		}
	}

	return
}

// FieldRefs are the record values a trigger is constrained by, on the modules
// it fires for.
func (t Trigger) FieldRefs() (out []resourceref.FieldRef) {
	var mods []triggerModule
	for _, c := range t.Constraints {
		if c != nil && isModuleConstraint(t.ResourceType, c.Name) {
			for _, v := range c.Values {
				mods = appendModule(mods, v)
			}
		}
	}

	for i, c := range t.Constraints {
		if c == nil {
			continue
		}
		if f := constraintField(c.Name); f != "" {
			out = append(out, onModules(mods, fmt.Sprintf("Constraints.%d.Name", i), resourceref.FieldInSetting, f)...)
		}
	}

	return
}

// stepFieldRefs are the fields one step uses. A record step names fields of
// its own module: the values it writes, its query and its sort. Any argument's
// expression reads the triggering record's values, on the trigger's modules.
func stepFieldRefs(ref string, args []*Expr, path string, trigger []triggerModule) (out []resourceref.FieldRef) {
	var mid uint64
	var mh string

	isRecordStep := strings.HasPrefix(ref, "composeRecords")
	if isRecordStep {
		for _, a := range args {
			if a != nil && a.Target == "module" && a.Value != nil {
				mid, mh = resourceref.FieldModule(cast.ToString(a.Value))
			}
		}
	}

	for i, a := range args {
		if a == nil {
			continue
		}

		at := fmt.Sprintf("%s.Arguments.%d", path, i)

		if isRecordStep {
			switch {
			case a.ArgumentName == "values":
				out = append(out, resourceref.FieldsAt(mid, mh, at+".Target", resourceref.FieldInSetting, a.Target)...)
			case a.Target == "query" && a.Value != nil:
				names, form := resourceref.FieldsInFilter(cast.ToString(a.Value))
				out = append(out, resourceref.FieldsAt(mid, mh, at+".Value", form, names...)...)
			case a.Target == "sort" && a.Value != nil:
				for _, part := range strings.Split(cast.ToString(a.Value), ",") {
					if ff := strings.Fields(part); len(ff) > 0 {
						out = append(out, resourceref.FieldsAt(mid, mh, at+".Value", resourceref.FieldInSetting, ff[0])...)
					}
				}
			}
		}

		if a.Expr != "" {
			out = append(out, onModules(trigger, at+".Expr", resourceref.FieldInExpression,
				resourceref.FieldsInExpression(a.Expr, false)...)...)
		}
	}

	return
}

// constraintField is the field a record-values constraint names
// ("record.values.amount"), or "".
func constraintField(name string) string {
	if f, ok := strings.CutPrefix(name, "record.values."); ok {
		return f
	}
	return ""
}

func appendModule(mm []triggerModule, v string) []triggerModule {
	id, handle := resourceref.FieldModule(v)
	if id == 0 && handle == "" {
		return mm
	}
	return append(mm, triggerModule{id: id, handle: handle})
}

// onModules are uses of the named fields on each of the modules.
func onModules(mm []triggerModule, path, form string, names ...string) (out []resourceref.FieldRef) {
	for _, m := range mm {
		out = append(out, resourceref.FieldsAt(m.id, m.handle, path, form, names...)...)
	}
	return
}
