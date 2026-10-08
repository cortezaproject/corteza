package service

import (
	"context"
	"fmt"
	"strconv"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/projectref"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/spf13/cast"
)

// automationRef is a resource a project automation names by ID: in a trigger
// constraint or in a step argument.
type automationRef struct {
	where, kind string
	id          uint64
}

// refKindLabels are the resource kinds an automation names, as an error names
// them.
var refKindLabels = map[string]string{
	resourceref.KindComposeNamespace:     "namespace",
	resourceref.KindComposeModule:        "module",
	resourceref.KindAgent:                "agent",
	resourceref.KindAutomationWorkflow:   "workflow",
	resourceref.KindRole:                 "role",
	resourceref.KindConfiguredConnection: "configured connection",
}

// ownOnlyKinds are the kinds a project automation may name only of its own
// project, global ones included: a configured connection outside the project
// carries someone else's credentials.
var ownOnlyKinds = map[string]bool{
	resourceref.KindConfiguredConnection: true,
}

// checkProjectRefs refuses an automation of a project naming a resource that
// another project owns; global resources and unresolvable IDs pass.
func checkProjectRefs(ctx context.Context, s store.Storer, projectID uint64, holder string, refs []automationRef) error {
	if projectID == 0 {
		return nil
	}

	for _, r := range refs {
		owner, found, err := automationRefOwner(ctx, s, r.kind, r.id)
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		if ownOnlyKinds[r.kind] {
			err = projectref.CheckOwn(projectID, owner, holder, r.where, refKindLabels[r.kind], r.id)
		} else {
			err = projectref.Check(projectID, owner, holder, r.where, refKindLabels[r.kind], r.id)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// automationRefOwner is the project that owns the resource, and whether it
// exists.
func automationRefOwner(ctx context.Context, s store.Storer, kind string, id uint64) (owner uint64, found bool, err error) {
	switch kind {
	case resourceref.KindComposeNamespace:
		ns, err := store.LookupComposeNamespaceByID(ctx, s, id)
		if err != nil {
			return 0, false, ignoreNotFound(err)
		}
		return ns.ProjectID, true, nil
	case resourceref.KindComposeModule:
		m, err := store.LookupComposeModuleByID(ctx, s, id)
		if err != nil {
			return 0, false, ignoreNotFound(err)
		}
		return m.ProjectID, true, nil
	case resourceref.KindAgent:
		a, err := store.LookupAgentByID(ctx, s, id)
		if err != nil {
			return 0, false, ignoreNotFound(err)
		}
		return a.ProjectID, true, nil
	case resourceref.KindAutomationWorkflow:
		w, err := store.LookupAutomationWorkflowByID(ctx, s, id)
		if err != nil {
			return 0, false, ignoreNotFound(err)
		}
		return w.ProjectID, true, nil
	case resourceref.KindRole:
		r, err := store.LookupRoleByID(ctx, s, id)
		if err != nil {
			return 0, false, ignoreNotFound(err)
		}
		return r.ProjectID, true, nil
	case resourceref.KindConfiguredConnection:
		cc, err := store.LookupConfiguredConnectionByID(ctx, s, id)
		if err != nil {
			return 0, false, ignoreNotFound(err)
		}
		return cc.ProjectID, true, nil
	}
	return 0, false, nil
}

func ignoreNotFound(err error) error {
	if errors.IsNotFound(err) {
		return nil
	}
	return err
}

// taqProjectRefs lists what a TAQ's triggers and steps name by ID.
func taqProjectRefs(tt types.NgAutomationTriggerSet, ss types.NgAutomationStepSet) (out []automationRef) {
	for i, t := range tt {
		if t == nil {
			continue
		}
		for _, c := range t.Constraints {
			for _, v := range c.Values {
				match, ok := types.TriggerConstraintMatchName(c.Name, v.Type)
				if !ok {
					continue
				}
				kind := ""
				switch match {
				case "namespace.id":
					kind = resourceref.KindComposeNamespace
				case "module.id":
					kind = resourceref.KindComposeModule
				case "configurationID.id":
					kind = resourceref.KindConfiguredConnection
				}
				if id, err := strconv.ParseUint(v.Value, 10, 64); err == nil && kind != "" {
					out = append(out, automationRef{
						where: fmt.Sprintf("triggers[%d] %q constraint %q", i, t.Handle, c.Name), kind: kind, id: id,
					})
				}
			}
		}
	}

	for _, st := range ss {
		if st == nil {
			continue
		}
		out = append(out, argumentRefs(fmt.Sprintf("steps %q", st.Handle), types.NgAutomationStepParamKinds(st), st.Arguments)...)
	}
	return out
}

// workflowProjectRefs lists what a workflow's steps name by ID.
func workflowProjectRefs(ss types.WorkflowStepSet) (out []automationRef) {
	for _, st := range ss {
		if st == nil {
			continue
		}
		out = append(out, argumentRefs(fmt.Sprintf("step %d", st.ID), types.WorkflowStepParamKinds(st), st.Arguments)...)
	}
	return out
}

// triggerProjectRefs lists what a workflow trigger's constraints name by ID.
func triggerProjectRefs(t *types.Trigger) (out []automationRef) {
	if t == nil {
		return nil
	}
	for _, c := range t.Constraints {
		if c == nil {
			continue
		}
		kind := ""
		switch c.Name {
		case "namespace.id", "namespaceID":
			kind = resourceref.KindComposeNamespace
		case "module.id", "moduleID":
			kind = resourceref.KindComposeModule
		case "configuredConnectionID":
			kind = resourceref.KindConfiguredConnection
		default:
			continue
		}
		for _, v := range c.Values {
			if id, err := strconv.ParseUint(v, 10, 64); err == nil {
				out = append(out, automationRef{where: fmt.Sprintf("constraint %q", c.Name), kind: kind, id: id})
			}
		}
	}
	return out
}

// argumentRefs lists the literal IDs a step's resource-typed arguments hold.
func argumentRefs(step string, kinds map[string]string, args []*types.Expr) (out []automationRef) {
	if len(kinds) == 0 {
		return nil
	}
	for _, a := range args {
		if a == nil || a.Value == nil || a.Expr != "" || a.Source != "" {
			continue
		}
		name := a.ArgumentName
		if name == "" {
			name = a.Target
		}
		kind, ok := kinds[name]
		if !ok {
			continue
		}
		if id, err := strconv.ParseUint(cast.ToString(a.Value), 10, 64); err == nil {
			out = append(out, automationRef{where: fmt.Sprintf("%s argument %q", step, name), kind: kind, id: id})
		}
	}
	return out
}
