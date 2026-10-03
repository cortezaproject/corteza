package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
)

// A project's automations name their own project's namespaces and modules, or
// global ones, never another project's.
func TestProjectAutomationsRefuseAnotherProjectsResources(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	const projectA, projectB = 2001, 2002
	nsA := &composeTypes.Namespace{ID: 3001, ProjectID: projectA, Slug: "auto_ns_a", Name: "A", CreatedAt: *now()}
	nsGlobal := &composeTypes.Namespace{ID: 3002, Slug: "auto_ns_g", Name: "G", CreatedAt: *now()}
	modA := &composeTypes.Module{ID: 3003, NamespaceID: nsA.ID, ProjectID: projectA, Handle: "mod_a", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, s, nsA))
	require.NoError(t, store.CreateComposeNamespace(ctx, s, nsGlobal))
	require.NoError(t, store.CreateComposeModule(ctx, s, modA))

	idv := func(id uint64) types.NgTriggerConstraintValue {
		return types.NgTriggerConstraintValue{Type: "ID", Value: strconv.FormatUint(id, 10)}
	}

	taqWith := func(ns uint64) types.NgAutomationTriggerSet {
		return types.NgAutomationTriggerSet{{Handle: "t", Constraints: []types.NgTriggerConstraint{
			{Name: "namespace", Values: []types.NgTriggerConstraintValue{idv(ns)}},
		}}}
	}

	require.ErrorContains(t,
		checkProjectRefs(ctx, s, projectB, "TAQ", taqProjectRefs(taqWith(nsA.ID), nil)),
		`triggers[0] "t" constraint "namespace": namespace`)
	require.NoError(t, checkProjectRefs(ctx, s, projectA, "TAQ", taqProjectRefs(taqWith(nsA.ID), nil)))
	require.NoError(t, checkProjectRefs(ctx, s, projectB, "TAQ", taqProjectRefs(taqWith(nsGlobal.ID), nil)), "a global namespace is shared")
	require.NoError(t, checkProjectRefs(ctx, s, 0, "TAQ", taqProjectRefs(taqWith(nsA.ID), nil)), "a global TAQ is not checked")

	steps := types.NgAutomationStepSet{{Handle: "s", Ref: "composeRecordsLookup", Arguments: []*types.Expr{
		{ArgumentName: "module", Value: strconv.FormatUint(modA.ID, 10), Type: "ID"},
	}}}
	require.ErrorContains(t, checkProjectRefs(ctx, s, projectB, "TAQ", taqProjectRefs(nil, steps)), `steps "s" argument "module": module`)

	tr := &types.Trigger{Constraints: types.TriggerConstraintSet{{Name: "moduleID", Values: []string{strconv.FormatUint(modA.ID, 10)}}}}
	require.ErrorContains(t, checkProjectRefs(ctx, s, projectB, "trigger", triggerProjectRefs(tr)), `constraint "moduleID": module`)
}
