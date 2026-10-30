package service

import (
	"context"
	"strconv"

	autoService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/spf13/cast"
	"go.uber.org/zap"
)

// A project's TAQs across revisions: a draft's copies fire on the draft's own
// namespace, the live revision's on the live one, and a retired revision's not
// at all.

type (
	// projectTAQRuntime brings a project's TAQ eventbus registrations in line
	// with the project's state.
	projectTAQRuntime interface {
		SyncProject(ctx context.Context, projectID uint64) error
	}

	// taqConstraintTarget is what a trigger constraint value names.
	taqConstraintTarget uint8
)

const (
	taqConstraintOther taqConstraintTarget = iota
	taqConstraintNamespaceID
	taqConstraintModuleID
	taqConstraintNamespaceSlug
	// An ID of a kind the constraint name does not settle.
	taqConstraintAnyID
	taqConstraintRoleHandle
	// A connector webhook trigger's configured connection.
	taqConstraintConfigurationID
)

// projectTAQs resolves the TAQ runtime the revision flow drives; nil when the
// automation service is not running.
var projectTAQs = func() projectTAQRuntime {
	if autoService.DefaultNgAutomation == nil {
		return nil
	}
	return autoService.DefaultNgAutomation
}

// syncProjectTAQs re-registers the TAQs of each project.
func syncProjectTAQs(ctx context.Context, projectIDs ...uint64) {
	syncProjectRuntime(ctx, projectTAQs(), "taq", projectIDs...)
}

// syncProjectRuntime brings one automation runtime in line with each project's
// revision. A failure is logged: it runs after the change it follows has been
// committed.
func syncProjectRuntime(ctx context.Context, rt projectTAQRuntime, kind string, projectIDs ...uint64) {
	if rt == nil {
		return
	}

	for _, id := range projectIDs {
		if err := rt.SyncProject(ctx, id); err != nil && DefaultLogger != nil {
			DefaultLogger.Warn(
				"could not bring the project's automation triggers in line with its revision",
				zap.String("kind", kind),
				zap.Uint64("projectID", id),
				zap.Error(err),
			)
		}
	}
}

// classifyTAQConstraint names what the values of one trigger constraint match
// on the event: the namespace or module ID, or the namespace slug (see the
// compose event matchers in compose/service/event).
func classifyTAQConstraint(name, valueType string) taqConstraintTarget {
	match, ok := automationTypes.TriggerConstraintMatchName(name, valueType)
	if !ok {
		return taqConstraintOther
	}

	switch match {
	case "namespace.id":
		return taqConstraintNamespaceID
	case "module.id":
		return taqConstraintModuleID
	case "namespace.handle":
		return taqConstraintNamespaceSlug
	case "configurationID.id":
		return taqConstraintConfigurationID
	}

	return taqConstraintOther
}

// remapTAQTriggers repoints a copied automation's trigger constraints at the
// draft: namespace, module and configured connection IDs through the clone's
// ID map, the parent
// namespace's slug to the draft's. A trigger naming a parent module that has no
// copy is disabled, so it can never fire on the parent's data.
func (c *projectClone) remapTAQTriggers(ctx context.Context, s store.Storer, cp *automationTypes.NgAutomation) (dropped []droppedRef, err error) {
	if cp.Triggers == nil {
		return nil, nil
	}

	tt := make(automationTypes.NgAutomationTriggerSet, 0, len(cp.Triggers))
	for _, t := range cp.Triggers {
		if t == nil {
			tt = append(tt, nil)
			continue
		}

		t = t.Clone()
		for i := range t.Constraints {
			cn := &t.Constraints[i]
			for j := range cn.Values {
				v := &cn.Values[j]

				var kind string
				switch classifyTAQConstraint(cn.Name, v.Type) {
				case taqConstraintNamespaceSlug:
					if v.Value != "" && v.Value == c.parentNsSlug {
						v.Value = c.draftNsSlug
					}
					continue
				case taqConstraintNamespaceID:
					kind = resourceref.KindComposeNamespace
				case taqConstraintModuleID:
					kind = resourceref.KindComposeModule
				case taqConstraintConfigurationID:
					kind = resourceref.KindConfiguredConnection
				default:
					continue
				}

				id, perr := strconv.ParseUint(v.Value, 10, 64)
				if perr != nil {
					continue
				}

				if mapped, ok := c.ids.get(kind, id); ok {
					v.Value = strconv.FormatUint(mapped, 10)
					continue
				}

				owned, oerr := c.ownedByParent(ctx, s, kind, id)
				if oerr != nil {
					return nil, oerr
				}
				if owned {
					t.Enabled = false
					dropped = append(dropped, droppedRef{kind: kind, id: id})
				}
			}
		}

		tt = append(tt, t)
	}

	cp.Triggers = tt
	return dropped, nil
}

// retargetTAQNamespaceSlug rewrites the namespace slug constraints of a
// project's TAQs from one slug to another.
func retargetTAQNamespaceSlug(ctx context.Context, s store.Storer, projectID uint64, from, to string) error {
	if projectID == 0 || from == "" || from == to {
		return nil
	}

	aa, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{
		ProjectID: projectID,
		Deleted:   filter.StateExcluded,
		Disabled:  filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	for _, a := range aa {
		changed := false

		for _, t := range a.Triggers {
			if t == nil {
				continue
			}

			for i := range t.Constraints {
				cn := &t.Constraints[i]
				for j := range cn.Values {
					v := &cn.Values[j]
					if v.Value == from && classifyTAQConstraint(cn.Name, v.Type) == taqConstraintNamespaceSlug {
						v.Value = to
						changed = true
					}
				}
			}
		}

		if !changed {
			continue
		}

		if err = store.UpdateAutomationNgAutomation(ctx, s, a); err != nil {
			return err
		}
	}

	return nil
}

// repointPageReferences points the draft's pages and page layouts at the
// draft's copies of what the revision clone copies outside the namespace: TAQs
// and workflows (Automation buttons, record-list selection buttons), agents (AgentChat),
// chatbots (ChatbotInbox), custom applications (Custom), and project roles (block,
// filter-preset, summary and layout visibility); and a Custom block's resolved
// module IDs, which the namespace clone does not know. Compose references between pages, layouts, charts and
// modules are repointed by the namespace clone itself. A reference with no copy
// names something outside the project and is left as it is.
func (svc *project) repointPageReferences(ctx context.Context, s store.Storer, c *projectClone) error {
	nsID := c.draft.Config.NamespaceID
	if nsID == 0 {
		return nil
	}

	pp, _, err := store.SearchComposePages(ctx, s, composeTypes.PageFilter{
		NamespaceID: nsID,
		Deleted:     filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	for _, p := range pp {
		changed := false

		for i := range p.Blocks {
			if c.repointBlock(&p.Blocks[i]) {
				changed = true
			}
		}

		if !changed {
			continue
		}

		if err = store.UpdateComposePage(ctx, s, p); err != nil {
			return err
		}
	}

	ll, _, err := store.SearchComposePageLayouts(ctx, s, composeTypes.PageLayoutFilter{
		NamespaceID: nsID,
		Deleted:     filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	for _, l := range ll {
		roles, changed := c.remapIDStrings(resourceref.KindRole, l.Config.Visibility.Roles)
		l.Config.Visibility.Roles = roles

		for i, r := range l.Config.Validation.RequiredFields {
			if v, ok := c.remapIDValue(composeTypes.ModuleFieldResourceType, r.Field); ok {
				l.Config.Validation.RequiredFields[i].Field = v
				changed = true
			}
		}

		if !changed {
			continue
		}

		if err = store.UpdateComposePageLayout(ctx, s, l); err != nil {
			return err
		}
	}

	return nil
}

// repointBlock rewrites one block's references to the draft's copies and
// reports whether anything changed.
func (c *projectClone) repointBlock(b *composeTypes.PageBlock) (changed bool) {
	set := func(m map[string]interface{}, key, kind string) {
		if v, ok := c.remapIDValue(kind, m[key]); ok {
			m[key] = v
			changed = true
		}
	}

	setList := func(m map[string]interface{}, key, kind string) {
		if v, ok := c.remapIDValues(kind, m[key]); ok {
			m[key] = v
			changed = true
		}
	}

	eachObject := func(m map[string]interface{}, key string, fn func(map[string]interface{})) {
		raw, _ := m[key].([]interface{})
		for _, v := range raw {
			if o, ok := v.(map[string]interface{}); ok {
				fn(o)
			}
		}
	}

	button := func(btn map[string]interface{}) {
		set(btn, "automationID", resourceref.KindNgAutomation)
		set(btn, "automation", resourceref.KindNgAutomation)
		set(btn, "workflowID", resourceref.KindAutomationWorkflow)
	}

	// The fields a drill-down lists: names, objects with a name, or field IDs
	// as Corteza stored them.
	drillDownFields := func() {
		dd, _ := b.Options["drillDown"].(map[string]interface{})
		rl, _ := dd["recordListOptions"].(map[string]interface{})
		raw, _ := rl["fields"].([]interface{})
		for i, f := range raw {
			if o, ok := f.(map[string]interface{}); ok {
				set(o, "name", composeTypes.ModuleFieldResourceType)
				continue
			}
			if v, ok := c.remapIDValue(composeTypes.ModuleFieldResourceType, f); ok {
				raw[i] = v
				changed = true
			}
		}
	}

	switch b.Kind {
	case "Record":
		set(b.Options, "referenceField", composeTypes.ModuleFieldResourceType)
		eachObject(b.Options, "fieldConditions", func(o map[string]interface{}) {
			set(o, "field", composeTypes.ModuleFieldResourceType)
		})

	case "Chart", "Metric":
		drillDownFields()

	case "Automation":
		eachObject(b.Options, "buttons", button)

	case "RecordList":
		eachObject(b.Options, "selectionButtons", button)
		for _, key := range []string{"filterPresets", "summaries"} {
			eachObject(b.Options, key, func(o map[string]interface{}) {
				setList(o, "roles", resourceref.KindRole)
			})
		}

	case "AgentChat":
		set(b.Options, "defaultAgentID", resourceref.KindAgent)
		setList(b.Options, "allowedAgentIDs", resourceref.KindAgent)

	case "ChatbotInbox":
		setList(b.Options, "chatbotIDs", resourceref.KindChatbot)

	case "Custom":
		set(b.Options, "applicationID", resourceref.KindApplication)
		// The modules an inline source declared, resolved by handle when the
		// page was saved: left alone they name the parent's modules.
		if ids, ok := b.Options["moduleIDs"].(map[string]interface{}); ok {
			for handle := range ids {
				set(ids, handle, resourceref.KindComposeModule)
			}
		}
	}

	if vis, ok := b.Meta["visibility"].(map[string]interface{}); ok {
		setList(vis, "roles", resourceref.KindRole)
	}

	return
}

// remapIDValue resolves one ID-valued option to its copy, as the string the
// option holds.
func (c *projectClone) remapIDValue(kind string, v interface{}) (string, bool) {
	if v == nil {
		return "", false
	}

	id, err := strconv.ParseUint(cast.ToString(v), 10, 64)
	if err != nil || id == 0 {
		return "", false
	}

	mapped, ok := c.ids.get(kind, id)
	if !ok {
		return "", false
	}

	return strconv.FormatUint(mapped, 10), true
}

// remapIDValues resolves a list option of IDs; entries with no copy stay.
func (c *projectClone) remapIDValues(kind string, v interface{}) ([]interface{}, bool) {
	raw, _ := v.([]interface{})
	out := make([]interface{}, len(raw))
	changed := false

	for i, e := range raw {
		out[i] = e
		if mapped, ok := c.remapIDValue(kind, e); ok {
			out[i] = mapped
			changed = true
		}
	}

	return out, changed
}

// remapIDStrings is remapIDValues for a typed list.
func (c *projectClone) remapIDStrings(kind string, ids []string) ([]string, bool) {
	out := make([]string, len(ids))
	changed := false

	for i, e := range ids {
		out[i] = e
		if mapped, ok := c.remapIDValue(kind, e); ok {
			out[i] = mapped
			changed = true
		}
	}

	return out, changed
}
