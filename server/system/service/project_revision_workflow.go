package service

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	autoService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/spf13/cast"
)

// A project's classic workflows across revisions: copied into a draft with
// their triggers, they fire on the draft's own namespace; the live revision's
// fire on the live one and a retired revision's not at all.

// projectWorkflows resolves the workflow runtime the revision flow drives; nil
// when the automation service is not running.
var projectWorkflows = func() projectTAQRuntime {
	if autoService.DefaultWorkflow == nil {
		return nil
	}
	return autoService.DefaultWorkflow
}

// syncProjectWorkflows re-registers the workflow triggers of each project.
func syncProjectWorkflows(ctx context.Context, projectIDs ...uint64) {
	syncProjectRuntime(ctx, projectWorkflows(), "workflow", projectIDs...)
}

// workflowTriggerConstraint is what the values of one workflow trigger
// constraint name, by the constraint's name (compose and system event
// matchers, compose/service/event and system/service/event).
func workflowTriggerConstraint(name string) taqConstraintTarget {
	switch name {
	case "id", "module.id", "moduleID", "namespace.id", "namespaceID", "configuredConnectionID":
		return taqConstraintAnyID
	case "namespace", "namespace.slug", "namespace.handle":
		return taqConstraintNamespaceSlug
	case "role", "role.handle":
		return taqConstraintRoleHandle
	}

	return taqConstraintOther
}

// literalID matches an expression that is nothing but an ID, quoted or not.
var literalID = regexp.MustCompile(`^\s*"?(\d+)"?\s*$`)

// cloneProjectWorkflows copies the parent's workflows and their triggers into
// the draft. Handles and step IDs are kept, so the publish diff matches the
// copies and every trigger still starts at its step.
func (svc *project) cloneProjectWorkflows(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	ww, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{
		ProjectID:   c.parent.ID,
		Deleted:     filter.StateExcluded,
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	if err != nil || len(ww) == 0 {
		return err
	}

	ll := make([]label.LabeledResource, len(ww))
	for i := range ww {
		ll[i] = ww[i]
	}
	if err = label.Load(ctx, s, ll...); err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range ww {
		c.setOwned(resourceref.KindAutomationWorkflow, src.ID, true)
	}

	for _, src := range ww {
		cp := *src.Clone()
		cp.Steps = cloneWorkflowSteps(src.Steps)

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		c.remapWorkflowSteps(&cp)

		if err = store.CreateAutomationWorkflow(ctx, s, &cp); err != nil {
			return err
		}
		if err = label.Create(ctx, s, &cp); err != nil {
			return err
		}

		c.ids.set(resourceref.KindAutomationWorkflow, src.ID, cp.ID)
		c.copiedWorkflows = append(c.copiedWorkflows, &cp)
	}

	return svc.cloneProjectWorkflowTriggers(ctx, s, c, ww)
}

// cloneProjectWorkflowTriggers copies the triggers of the parent's workflows
// onto the copies, constraints repointed at the draft.
func (svc *project) cloneProjectWorkflowTriggers(ctx context.Context, s store.Storer, c *projectClone, ww automationTypes.WorkflowSet) (err error) {
	tt, _, err := store.SearchAutomationTriggers(ctx, s, automationTypes.TriggerFilter{
		WorkflowID: id.Strings(ww.IDs()...),
		Deleted:    filter.StateExcluded,
		Disabled:   filter.StateInclusive,
	})
	if err != nil || len(tt) == 0 {
		return err
	}

	ll := make([]label.LabeledResource, len(tt))
	for i := range tt {
		ll[i] = tt[i]
	}
	if err = label.Load(ctx, s, ll...); err != nil {
		return err
	}

	invoker := a.GetIdentityFromContext(ctx).Identity()

	for _, src := range tt {
		wfID, ok := c.ids.get(resourceref.KindAutomationWorkflow, src.WorkflowID)
		if !ok {
			continue
		}

		cp := *src.Clone()
		cp.Constraints = cloneTriggerConstraints(src.Constraints)

		cp.ID = nextID()
		cp.WorkflowID = wfID
		cp.ProjectID = c.draft.ID
		cp.CreatedAt = *now()
		cp.CreatedBy = invoker
		cp.UpdatedAt, cp.UpdatedBy = nil, 0
		cp.DeletedAt, cp.DeletedBy = nil, 0

		var dropped []droppedRef
		if dropped, err = c.remapWorkflowTrigger(ctx, s, &cp); err != nil {
			return err
		}

		if err = store.CreateAutomationTrigger(ctx, s, &cp); err != nil {
			return err
		}
		if err = label.Create(ctx, s, &cp); err != nil {
			return err
		}

		c.reportDroppedRefs("workflow-trigger", cp.ID, "", dropped)
	}

	return nil
}

// cloneWorkflowSteps deep-copies a step set down to each argument.
func cloneWorkflowSteps(ss automationTypes.WorkflowStepSet) automationTypes.WorkflowStepSet {
	if ss == nil {
		return nil
	}

	out := make(automationTypes.WorkflowStepSet, 0, len(ss))
	for _, st := range ss {
		if st == nil {
			out = append(out, nil)
			continue
		}

		cp := *st
		if st.Arguments != nil {
			cp.Arguments = make([]*automationTypes.Expr, 0, len(st.Arguments))
			for _, arg := range st.Arguments {
				if arg == nil {
					cp.Arguments = append(cp.Arguments, nil)
					continue
				}
				argCp := *arg
				cp.Arguments = append(cp.Arguments, &argCp)
			}
		}
		out = append(out, &cp)
	}

	return out
}

// cloneTriggerConstraints deep-copies a trigger's constraints.
func cloneTriggerConstraints(cc automationTypes.TriggerConstraintSet) automationTypes.TriggerConstraintSet {
	if cc == nil {
		return nil
	}

	out := make(automationTypes.TriggerConstraintSet, 0, len(cc))
	for _, cn := range cc {
		if cn == nil {
			out = append(out, nil)
			continue
		}

		cp := *cn
		cp.Values = append([]string(nil), cn.Values...)
		out = append(out, &cp)
	}

	return out
}

// remapWorkflowSteps repoints a copied workflow's steps at whatever the ID map
// holds so far: connection-generated function refs, and resource-typed
// arguments given as a constant or as an expression that is only an ID. It
// reports whether anything changed.
func (c *projectClone) remapWorkflowSteps(cp *automationTypes.Workflow) (changed bool) {
	for _, step := range cp.Steps {
		if step == nil {
			continue
		}

		if ref := c.remapConnFunctionRef(step.Ref); ref != step.Ref {
			step.Ref = ref
			changed = true
		}

		kinds := automationTypes.WorkflowStepParamKinds(step)
		if len(kinds) == 0 {
			continue
		}

		for _, arg := range step.Arguments {
			if arg == nil {
				continue
			}

			kind, is := kinds[arg.Target]
			if !is {
				continue
			}

			if arg.Value != nil {
				if v, ok := c.remapIDValue(kind, cast.ToString(arg.Value)); ok {
					arg.Value = v
					changed = true
				}
				continue
			}

			if m := literalID.FindStringSubmatch(arg.Expr); m != nil {
				if v, ok := c.remapIDValue(kind, m[1]); ok {
					arg.Expr = strings.Replace(arg.Expr, m[1], v, 1)
					changed = true
				}
			}
		}
	}

	return changed
}

// remapWorkflowTrigger repoints a copied trigger's constraints at the draft:
// IDs through the clone's ID map, the parent namespace's slug to the draft's
// and a parent project role's handle to its copy's. A trigger naming a parent
// module or namespace with no copy is disabled, so it never fires on the
// parent's data.
func (c *projectClone) remapWorkflowTrigger(ctx context.Context, s store.Storer, cp *automationTypes.Trigger) (dropped []droppedRef, err error) {
	parentRole := fmt.Sprintf("proj_%d_", c.parent.ID)

	for _, cn := range cp.Constraints {
		if cn == nil {
			continue
		}

		for i, v := range cn.Values {
			switch workflowTriggerConstraint(cn.Name) {
			case taqConstraintNamespaceSlug:
				if v != "" && v == c.parentNsSlug {
					cn.Values[i] = c.draftNsSlug
				}

			case taqConstraintRoleHandle:
				if strings.HasPrefix(v, parentRole) {
					cn.Values[i] = projectRoleHandle(c.draft.ID, v)
				}

			case taqConstraintAnyID:
				ref, perr := strconv.ParseUint(v, 10, 64)
				if perr != nil {
					continue
				}

				if mapped, ok := c.ids.lookupAny(ref); ok {
					cn.Values[i] = strconv.FormatUint(mapped, 10)
					continue
				}

				for _, kind := range []string{resourceref.KindComposeModule, resourceref.KindComposeNamespace} {
					if c.owned[kind][ref] {
						cp.Enabled = false
						dropped = append(dropped, droppedRef{kind: kind, id: ref})
					}
				}
			}
		}
	}

	return dropped, nil
}

// repointWorkflowRefs runs the step remap again over the copies once every kind
// is copied: agents, roles and other workflows (exec-workflow) are copied after
// the workflows that name them.
func (svc *project) repointWorkflowRefs(ctx context.Context, s store.Storer, c *projectClone) error {
	for _, cp := range c.copiedWorkflows {
		if !c.remapWorkflowSteps(cp) {
			continue
		}

		if err := store.UpdateAutomationWorkflow(ctx, s, cp); err != nil {
			return err
		}
	}

	return nil
}

// retargetWorkflowNamespaceSlug rewrites the namespace slug constraints of a
// project's workflow triggers from one slug to another.
func retargetWorkflowNamespaceSlug(ctx context.Context, s store.Storer, projectID uint64, from, to string) error {
	if projectID == 0 || from == "" || from == to {
		return nil
	}

	tt, _, err := store.SearchAutomationTriggers(ctx, s, automationTypes.TriggerFilter{
		ProjectID: projectID,
		Deleted:   filter.StateExcluded,
		Disabled:  filter.StateInclusive,
	})
	if err != nil {
		return err
	}

	for _, t := range tt {
		changed := false

		for _, cn := range t.Constraints {
			if cn == nil || workflowTriggerConstraint(cn.Name) != taqConstraintNamespaceSlug {
				continue
			}

			for i, v := range cn.Values {
				if v == from {
					cn.Values[i] = to
					changed = true
				}
			}
		}

		if !changed {
			continue
		}

		if err = store.UpdateAutomationTrigger(ctx, s, t); err != nil {
			return err
		}
	}

	return nil
}
