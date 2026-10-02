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
)

// projectTAQs resolves the TAQ runtime the revision flow drives; nil when the
// automation service is not running.
var projectTAQs = func() projectTAQRuntime {
	if autoService.DefaultNgAutomation == nil {
		return nil
	}
	return autoService.DefaultNgAutomation
}

// syncProjectTAQs re-registers the TAQs of each project. A failure is logged:
// it runs after the change it follows has been committed.
func syncProjectTAQs(ctx context.Context, projectIDs ...uint64) {
	rt := projectTAQs()
	if rt == nil {
		return
	}

	for _, id := range projectIDs {
		if err := rt.SyncProject(ctx, id); err != nil && DefaultLogger != nil {
			DefaultLogger.Warn(
				"could not bring the project's automation triggers in line with its revision",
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
	}

	return taqConstraintOther
}

// remapTAQTriggers repoints a copied automation's trigger constraints at the
// draft: namespace and module IDs through the clone's ID map, the parent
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

// repointPageAutomationButtons points the draft's Automation-block buttons and
// record-list selection buttons at the TAQ copies.
func (svc *project) repointPageAutomationButtons(ctx context.Context, s store.Storer, c *projectClone) error {
	if len(c.ids[resourceref.KindNgAutomation]) == 0 || c.draft.Config.NamespaceID == 0 {
		return nil
	}

	pp, _, err := store.SearchComposePages(ctx, s, composeTypes.PageFilter{
		NamespaceID: c.draft.Config.NamespaceID,
		Deleted:     filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	for _, p := range pp {
		changed := false

		for _, b := range p.Blocks {
			var key string
			switch b.Kind {
			case "Automation":
				key = "buttons"
			case "RecordList":
				key = "selectionButtons"
			default:
				continue
			}

			bb, _ := b.Options[key].([]interface{})
			for _, raw := range bb {
				btn, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}

				for _, k := range []string{"automationID", "automation"} {
					v, has := btn[k]
					if !has {
						continue
					}

					id, perr := strconv.ParseUint(cast.ToString(v), 10, 64)
					if perr != nil {
						continue
					}

					if mapped, ok := c.ids.get(resourceref.KindNgAutomation, id); ok {
						btn[k] = strconv.FormatUint(mapped, 10)
						changed = true
					}
				}
			}
		}

		if !changed {
			continue
		}

		if err = store.UpdateComposePage(ctx, s, p); err != nil {
			return err
		}
	}

	return nil
}
