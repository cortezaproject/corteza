package service

import (
	"context"
	"encoding/json"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
)

// consequenceHolder is one configuration that may use a module or its
// fields: the fields it names, the modules it names as a whole, and text a
// field's name may appear in.
type consequenceHolder struct {
	resource     any
	resourceType string
	id           uint64
	name         string
	fields       []resourceref.FieldRef
	modules      []resourceref.Ref
	text         []string

	// fixable is whether the list entries it holds may be taken out: it is a
	// page, layout or other module the person may update.
	fixable bool

	// parentID is what it is edited in: a layout's page, a trigger's workflow.
	parentID uint64
}

// Consequences is what saving the module with fields, or deleting it, would
// cost: for each field the save drops, or for the module when deleting, the
// records holding values that would be lost and every configuration using
// what goes. Changes that cost nothing are left out.
func (svc *module) Consequences(ctx context.Context, namespaceID, moduleID uint64, fields types.ModuleFieldSet, deleting bool) (*types.ModuleConsequences, error) {
	m, err := loadModule(ctx, svc.store, moduleID)
	if err != nil {
		return nil, err
	}
	if m.NamespaceID != namespaceID {
		return nil, ModuleErrNotFound()
	}
	if deleting && !svc.ac.CanDeleteModule(ctx, m) {
		return nil, ModuleErrNotAllowedToDelete()
	}
	if !deleting && !svc.ac.CanUpdateModule(ctx, m) {
		return nil, ModuleErrNotAllowedToUpdate()
	}
	if err = loadModuleFields(ctx, svc.store, m); err != nil {
		return nil, err
	}

	ns, err := loadNamespace(ctx, svc.store, namespaceID)
	if err != nil {
		return nil, err
	}

	dropped := droppedFields(m.Fields, fields)

	removals := removedOptions(m.Fields, fields)

	out := &types.ModuleConsequences{Changes: []*types.ModuleConsequence{}}
	if !deleting && len(dropped) == 0 && len(removals) == 0 {
		return out, nil
	}

	live := svc.parentModule(ctx, m)
	if live != nil {
		if err = loadModuleFields(ctx, svc.store, live); err != nil {
			return nil, err
		}
	}

	holders, err := consequenceHolders(ctx, svc.store, ns, m.ID)
	if err != nil {
		return nil, err
	}
	for _, h := range holders {
		h.fixable = svc.mayFix(ctx, h)
	}

	keep := func(c *types.ModuleConsequence) {
		if c.Records+c.LiveRecords > 0 || len(c.Uses) > 0 {
			out.Changes = append(out.Changes, c)
		}
	}

	if deleting {
		keep(&types.ModuleConsequence{
			Kind:        types.ModuleConsequenceModuleDeleted,
			Records:     svc.countRecords(ctx, m, ""),
			LiveRecords: svc.countRecords(ctx, live, ""),
			Uses:        usesOfModule(holders, m),
		})
		return out, nil
	}

	// The module as it would be saved names its own fields too.
	saved := *m
	saved.Fields = fields
	self := moduleHolder(&saved)

	for _, f := range dropped {
		keep(&types.ModuleConsequence{
			Kind:        types.ModuleConsequenceFieldDeleted,
			FieldID:     f.ID,
			Field:       f.Name,
			Label:       f.Label,
			Records:     svc.countRecords(ctx, m, f.Name+" IS NOT NULL"),
			LiveRecords: svc.countRecords(ctx, live, f.Name+" IS NOT NULL"),
			Uses:        usesOfField(append(holders, self), m, f),
		})
	}

	for _, r := range removals {
		holding := r.stored.Name + " = " + qlString(r.option.Value)
		c := &types.ModuleConsequence{
			Kind:        types.ModuleConsequenceOptionRemoved,
			FieldID:     r.stored.ID,
			Field:       r.stored.Name,
			Label:       r.stored.Label,
			Option:      r.option.Value,
			OptionLabel: r.option.Text,
			Remaining:   r.saved.SelectOptionTexts(),
			Records:     svc.countRecords(ctx, m, holding),
			LiveRecords: svc.countRecords(ctx, live, holding),
			Uses:        usesOfValue(append(holders, self), m, r.stored, r.option.Value),
		}
		if to, ok := r.saved.OptionMoves()[r.option.Value]; ok {
			c.MovedTo = &to
		}
		keep(c)
	}

	return out, nil
}

// optionRemoval is one option a save takes off a Select field it keeps.
type optionRemoval struct {
	stored, saved *types.ModuleField
	option        types.ModuleFieldOption
}

// removedOptions are the options the fields as saved take off the stored
// Select fields they keep.
func removedOptions(stored, saved types.ModuleFieldSet) (out []optionRemoval) {
	for _, f := range stored {
		if f == nil || f.DeletedAt != nil || f.Kind != "Select" {
			continue
		}
		var s *types.ModuleField
		for _, n := range saved {
			if n != nil && n.ID == f.ID && n.DeletedAt == nil {
				s = n
			}
		}
		if s == nil || s.Kind != "Select" {
			continue
		}

		keeps := make(map[string]bool)
		for _, v := range s.SelectOptions() {
			keeps[v] = true
		}
		for _, o := range f.SelectOptionTexts() {
			if !keeps[o.Value] {
				out = append(out, optionRemoval{stored: f, saved: s, option: o})
			}
		}
	}

	return
}

// qlString is v as a record filter's string literal.
func qlString(v string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(v) + "'"
}

// countRecords is how many of a module's records match the record filter
// query, or, with none, how many records it has. A module whose records can
// not be counted reports none.
func (svc *module) countRecords(ctx context.Context, m *types.Module, query string) uint64 {
	if svc.services.dal == nil || m == nil || m.ID == 0 {
		return 0
	}
	if len(svc.services.dal.SearchModelIssues(m.ID)) > 0 {
		return 0
	}

	f := types.RecordFilter{
		ModuleID:    m.ID,
		NamespaceID: m.NamespaceID,
		Paging:      filter.Paging{Limit: 1, IncTotal: true},
	}
	f.Query = query

	_, out, err := dalutils.ComposeRecordsList(ctx, svc.services.dal, m, f)
	if err != nil {
		return 0
	}

	return uint64(out.Total)
}

// usesOfField are the places the holders use field f of module m: where they
// name it, and, as mentions, text that has its name as a word.
func usesOfField(holders []*consequenceHolder, m *types.Module, f *types.ModuleField) (out []*types.ModuleConsequenceUse) {
	out = []*types.ModuleConsequenceUse{}
	word := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(f.Name) + `\b`)

	for _, h := range holders {
		for _, r := range h.fields {
			if r.Names(m.ID, m.Handle, f.Name, f.ID) {
				u := h.use(r.Path, r.Form)
				u.Fixable = h.fixable && r.Entry != ""
				out = append(out, u)
			}
		}
		for _, t := range h.text {
			if word.MatchString(t) {
				out = append(out, h.use("", resourceref.FieldInMention))
				break
			}
		}
	}

	return
}

// usesOfValue are the places the holders use value of field f of module m:
// a filter or expression on f quoting it, or a setting naming f beside it
// (a trigger constraint's values, a step's value for f).
func usesOfValue(holders []*consequenceHolder, m *types.Module, f *types.ModuleField, value string) (out []*types.ModuleConsequenceUse) {
	out = []*types.ModuleConsequenceUse{}

	for _, h := range holders {
		for _, r := range h.fields {
			if !r.Names(m.ID, m.Handle, f.Name, f.ID) {
				continue
			}
			at := r.Path
			if r.Form == resourceref.FieldInSetting {
				at = at[:max(strings.LastIndex(at, "."), 0)]
			}
			if mentionsValue(valueAt(h.resource, at), value) {
				out = append(out, h.use(r.Path, r.Form))
			}
		}
	}

	return
}

// mentionsValue reports whether text holds value as a quoted string.
func mentionsValue(text, value string) bool {
	return strings.Contains(text, "'"+value+"'") || strings.Contains(text, `"`+value+`"`)
}

// valueAt is what sits at path in v (struct fields by name, map keys, slice
// indexes, dotted): a string as it is, anything else as JSON.
func valueAt(v any, path string) string {
	rv := reflect.ValueOf(v)
	for _, seg := range strings.Split(path, ".") {
		for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
			if rv.IsNil() {
				return ""
			}
			rv = rv.Elem()
		}

		switch rv.Kind() {
		case reflect.Struct:
			rv = rv.FieldByName(seg)
		case reflect.Map:
			rv = rv.MapIndex(reflect.ValueOf(seg).Convert(rv.Type().Key()))
		case reflect.Slice, reflect.Array:
			i, err := strconv.Atoi(seg)
			if err != nil || i < 0 || i >= rv.Len() {
				return ""
			}
			rv = rv.Index(i)
		default:
			return ""
		}
		if !rv.IsValid() {
			return ""
		}
	}

	if s, ok := rv.Interface().(string); ok {
		return s
	}
	raw, _ := json.Marshal(rv.Interface())
	return string(raw)
}

// usesOfModule are the places the holders use module m: as a whole, or any
// of its fields, and, as mentions, text that has its handle or name as a word.
func usesOfModule(holders []*consequenceHolder, m *types.Module) (out []*types.ModuleConsequenceUse) {
	out = []*types.ModuleConsequenceUse{}

	var names []string
	for _, n := range []string{m.Handle, m.Name} {
		if n != "" {
			names = append(names, regexp.QuoteMeta(n))
		}
	}
	word := regexp.MustCompile(`(?i)\b(` + strings.Join(names, "|") + `)\b`)

	for _, h := range holders {
		for _, t := range h.text {
			if len(names) > 0 && word.MatchString(t) {
				out = append(out, h.use("", resourceref.FieldInMention))
				break
			}
		}
		for _, r := range h.modules {
			if r.Kind() != resourceref.KindComposeModule {
				continue
			}
			if r.ID() == m.ID || (r.Label != "" && strings.EqualFold(r.Label, m.Handle)) {
				out = append(out, h.use(r.Path, types.ModuleConsequenceUseModule))
			}
		}
		for _, r := range h.fields {
			if (r.ModuleID != 0 && r.ModuleID == m.ID) || (r.ModuleHandle != "" && strings.EqualFold(r.ModuleHandle, m.Handle)) {
				out = append(out, h.use(r.Path, r.Form))
			}
		}
	}

	return
}

func (h *consequenceHolder) use(path, form string) *types.ModuleConsequenceUse {
	return &types.ModuleConsequenceUse{ResourceType: h.resourceType, ResourceID: h.id, ParentID: h.parentID, Name: h.name, Path: path, Form: form}
}

// droppedFields are the stored fields a save of fields leaves out.
func droppedFields(stored, fields types.ModuleFieldSet) (out types.ModuleFieldSet) {
	kept := make(map[uint64]bool, len(fields))
	for _, f := range fields {
		if f != nil && f.ID != 0 && f.DeletedAt == nil {
			kept[f.ID] = true
		}
	}

	for _, f := range stored {
		if f != nil && f.DeletedAt == nil && !kept[f.ID] {
			out = append(out, f)
		}
	}
	return
}

// consequenceHolders are the configurations that may use a module of the
// namespace: its pages, layouts, charts and other modules, and the
// automations, agents and governance registers of its project, or, outside
// a project, every automation and agent.
func consequenceHolders(ctx context.Context, s store.Storer, ns *types.Namespace, moduleID uint64) (out []*consequenceHolder, err error) {
	pages, _, err := store.SearchComposePages(ctx, s, types.PageFilter{NamespaceID: ns.ID})
	if err != nil {
		return nil, err
	}
	pageModule := make(map[uint64]uint64, len(pages))
	pageTitle := make(map[uint64]string, len(pages))
	for _, p := range pages {
		pageModule[p.ID], pageTitle[p.ID] = p.ModuleID, p.Title
		out = append(out, &consequenceHolder{
			resource: p, resourceType: types.PageResourceType, id: p.ID, name: p.Title,
			fields: p.FieldRefs(), modules: p.ResourceRefs(),
		})
	}

	layouts, _, err := store.SearchComposePageLayouts(ctx, s, types.PageLayoutFilter{NamespaceID: ns.ID})
	if err != nil {
		return nil, err
	}
	for _, l := range layouts {
		name := l.Meta.Title
		if name == "" {
			name = pageTitle[l.PageID]
		}
		out = append(out, &consequenceHolder{
			resource: l, resourceType: types.PageLayoutResourceType, id: l.ID, name: name,
			parentID: l.PageID, fields: l.FieldRefs(pageModule[l.PageID]),
		})
	}

	charts, _, err := store.SearchComposeCharts(ctx, s, types.ChartFilter{NamespaceID: ns.ID})
	if err != nil {
		return nil, err
	}
	for _, c := range charts {
		out = append(out, &consequenceHolder{
			resource: c, resourceType: types.ChartResourceType, id: c.ID, name: c.Name,
			fields: c.FieldRefs(), modules: c.ResourceRefs(),
		})
	}

	modules, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: ns.ID})
	if err != nil {
		return nil, err
	}
	if err = loadModuleFields(ctx, s, modules...); err != nil {
		return nil, err
	}
	for _, o := range modules {
		if o.ID != moduleID {
			out = append(out, moduleHolder(o))
		}
	}

	taqs, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{ProjectID: ns.ProjectID, Disabled: filter.StateInclusive})
	if err != nil {
		return nil, err
	}
	for _, a := range taqs {
		name := a.Handle
		if a.Meta != nil && a.Meta.Short != "" {
			name = a.Meta.Short
		}
		h := &consequenceHolder{
			resource: a, resourceType: automationTypes.NgAutomationResourceType, id: a.ID, name: name,
			fields: a.FieldRefs(), modules: a.ResourceRefs(),
		}
		for _, st := range a.Steps {
			if st != nil && st.Ref == "scriptRun" {
				h.text = append(h.text, argumentValues(st.Arguments, "source")...)
			}
		}
		out = append(out, h)
	}

	workflows, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{ProjectID: ns.ProjectID, Disabled: filter.StateInclusive})
	if err != nil {
		return nil, err
	}
	for _, w := range workflows {
		name := w.Handle
		if w.Meta != nil && w.Meta.Name != "" {
			name = w.Meta.Name
		}
		out = append(out, &consequenceHolder{
			resource: w, resourceType: automationTypes.WorkflowResourceType, id: w.ID, name: name,
			fields: w.FieldRefs(), modules: w.ResourceRefs(),
		})
	}

	triggers, _, err := store.SearchAutomationTriggers(ctx, s, automationTypes.TriggerFilter{ProjectID: ns.ProjectID, Disabled: filter.StateInclusive})
	if err != nil {
		return nil, err
	}
	for _, t := range triggers {
		out = append(out, &consequenceHolder{
			resource: t, resourceType: automationTypes.TriggerResourceType, id: t.ID, name: t.EventType,
			parentID: t.WorkflowID, fields: t.FieldRefs(), modules: t.ResourceRefs(),
		})
	}

	agents, _, err := store.SearchAgents(ctx, s, systemTypes.AgentFilter{ProjectID: ns.ProjectID})
	if err != nil {
		return nil, err
	}
	for _, a := range agents {
		out = append(out, &consequenceHolder{
			resource: a, resourceType: systemTypes.AgentResourceType, id: a.ID, name: a.Meta.Short,
			modules: a.ResourceRefs(),
			text:    append([]string{a.Behavior.SystemPrompt}, a.Behavior.Rules...),
		})
	}

	if ns.ProjectID == 0 {
		return out, nil
	}

	rules, _, err := store.SearchProjectMonitoringRules(ctx, s, systemTypes.ProjectMonitoringRuleFilter{ProjectID: ns.ProjectID})
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		out = append(out, &consequenceHolder{
			resource: r, resourceType: systemTypes.ProjectMonitoringRuleResourceType, id: r.ID, name: r.Name,
			fields: r.FieldRefs(),
		})
	}

	entries, _, err := store.SearchProjectSensitiveDatas(ctx, s, systemTypes.ProjectSensitiveDataFilter{ProjectID: ns.ProjectID})
	if err != nil {
		return nil, err
	}
	for _, d := range entries {
		out = append(out, &consequenceHolder{
			resource: d, resourceType: systemTypes.ProjectSensitiveDataResourceType, id: d.ID, name: d.Name,
			fields: d.FieldRefs(),
		})
	}

	return out, nil
}

func moduleHolder(m *types.Module) *consequenceHolder {
	return &consequenceHolder{
		resource: m, resourceType: types.ModuleResourceType, id: m.ID, name: m.Name,
		fields: m.FieldRefs(), modules: m.ResourceRefs(),
	}
}

// argumentValues are the constant values of a step's arguments to target.
func argumentValues(args []*automationTypes.Expr, target string) (out []string) {
	for _, a := range args {
		if a != nil && a.Target == target && a.Value != nil {
			out = append(out, cast.ToString(a.Value))
		}
	}
	return
}
