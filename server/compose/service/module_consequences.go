package service

import (
	"context"
	"regexp"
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
	resourceType string
	id           uint64
	name         string
	fields       []resourceref.FieldRef
	modules      []resourceref.Ref
	text         []string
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

	kept := make(map[uint64]bool, len(fields))
	for _, f := range fields {
		if f != nil && f.ID != 0 && f.DeletedAt == nil {
			kept[f.ID] = true
		}
	}

	var dropped types.ModuleFieldSet
	for _, f := range m.Fields {
		if f != nil && f.DeletedAt == nil && !kept[f.ID] {
			dropped = append(dropped, f)
		}
	}

	out := &types.ModuleConsequences{Changes: []*types.ModuleConsequence{}}
	if !deleting && len(dropped) == 0 {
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

	keep := func(c *types.ModuleConsequence) {
		if c.Records+c.LiveRecords > 0 || len(c.Uses) > 0 {
			out.Changes = append(out.Changes, c)
		}
	}

	if deleting {
		keep(&types.ModuleConsequence{
			Kind:        types.ModuleConsequenceModuleDeleted,
			Records:     svc.countValues(ctx, m, ""),
			LiveRecords: svc.countValues(ctx, live, ""),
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
			Records:     svc.countValues(ctx, m, f.Name),
			LiveRecords: svc.countValues(ctx, live, f.Name),
			Uses:        usesOfField(append(holders, self), m, f),
		})
	}

	return out, nil
}

// countValues is how many of a module's records hold a value in field, or,
// with no field, how many records it has. A module whose records can not be
// counted reports none.
func (svc *module) countValues(ctx context.Context, m *types.Module, field string) uint64 {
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
	if field != "" {
		f.Query = field + " IS NOT NULL"
	}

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
				out = append(out, h.use(r.Path, r.Form))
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
	return &types.ModuleConsequenceUse{ResourceType: h.resourceType, ResourceID: h.id, Name: h.name, Path: path, Form: form}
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
			resourceType: types.PageResourceType, id: p.ID, name: p.Title,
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
			resourceType: types.PageLayoutResourceType, id: l.ID, name: name,
			fields: l.FieldRefs(pageModule[l.PageID]),
		})
	}

	charts, _, err := store.SearchComposeCharts(ctx, s, types.ChartFilter{NamespaceID: ns.ID})
	if err != nil {
		return nil, err
	}
	for _, c := range charts {
		out = append(out, &consequenceHolder{
			resourceType: types.ChartResourceType, id: c.ID, name: c.Name,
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
			resourceType: automationTypes.NgAutomationResourceType, id: a.ID, name: name,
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
			resourceType: automationTypes.WorkflowResourceType, id: w.ID, name: name,
			fields: w.FieldRefs(), modules: w.ResourceRefs(),
		})
	}

	triggers, _, err := store.SearchAutomationTriggers(ctx, s, automationTypes.TriggerFilter{ProjectID: ns.ProjectID, Disabled: filter.StateInclusive})
	if err != nil {
		return nil, err
	}
	for _, t := range triggers {
		out = append(out, &consequenceHolder{
			resourceType: automationTypes.TriggerResourceType, id: t.ID, name: t.EventType,
			fields: t.FieldRefs(), modules: t.ResourceRefs(),
		})
	}

	agents, _, err := store.SearchAgents(ctx, s, systemTypes.AgentFilter{ProjectID: ns.ProjectID})
	if err != nil {
		return nil, err
	}
	for _, a := range agents {
		out = append(out, &consequenceHolder{
			resourceType: systemTypes.AgentResourceType, id: a.ID, name: a.Meta.Short,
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
			resourceType: systemTypes.ProjectMonitoringRuleResourceType, id: r.ID, name: r.Name,
			fields: r.FieldRefs(),
		})
	}

	entries, _, err := store.SearchProjectSensitiveDatas(ctx, s, systemTypes.ProjectSensitiveDataFilter{ProjectID: ns.ProjectID})
	if err != nil {
		return nil, err
	}
	for _, d := range entries {
		out = append(out, &consequenceHolder{
			resourceType: systemTypes.ProjectSensitiveDataResourceType, id: d.ID, name: d.Name,
			fields: d.FieldRefs(),
		})
	}

	return out, nil
}

func moduleHolder(m *types.Module) *consequenceHolder {
	return &consequenceHolder{
		resourceType: types.ModuleResourceType, id: m.ID, name: m.Name,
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
