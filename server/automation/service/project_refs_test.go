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
	systemTypes "github.com/crusttech/human/server/system/types"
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

// A project's automations name only their own project's configured
// connections: not another project's, and not a global one.
func TestProjectAutomationsUseOnlyTheirOwnConfiguredConnections(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	const projectA, projectB = 2001, 2002
	ccA := &systemTypes.ConfiguredConnection{ID: 4001, ProjectID: projectA, ConnectionID: 9, Name: "A", CreatedAt: *now()}
	ccGlobal := &systemTypes.ConfiguredConnection{ID: 4002, ConnectionID: 9, Name: "G", CreatedAt: *now()}
	require.NoError(t, store.CreateConfiguredConnection(ctx, s, ccA))
	require.NoError(t, store.CreateConfiguredConnection(ctx, s, ccGlobal))

	id := func(v uint64) string { return strconv.FormatUint(v, 10) }

	taqStep := func(cc uint64) types.NgAutomationStepSet {
		return types.NgAutomationStepSet{{Handle: "s", Ref: "conn_9_list", Arguments: []*types.Expr{
			{ArgumentName: "configurationID", Value: id(cc), Type: "ID"},
		}}}
	}
	wfStep := func(cc uint64) types.WorkflowStepSet {
		return types.WorkflowStepSet{{ID: 1, Kind: types.WorkflowStepKindFunction, Ref: "conn_9_list", Arguments: []*types.Expr{
			{Target: "configurationID", Value: id(cc)},
		}}}
	}

	const want = `argument "configurationID": configured connection`

	require.ErrorContains(t, checkProjectRefs(ctx, s, projectB, "TAQ", taqProjectRefs(nil, taqStep(ccA.ID))), want)
	require.ErrorContains(t, checkProjectRefs(ctx, s, projectB, "TAQ", taqProjectRefs(nil, taqStep(ccGlobal.ID))), want, "a global configured connection is not shared")
	require.NoError(t, checkProjectRefs(ctx, s, projectA, "TAQ", taqProjectRefs(nil, taqStep(ccA.ID))))

	require.ErrorContains(t, checkProjectRefs(ctx, s, projectB, "workflow", workflowProjectRefs(wfStep(ccA.ID))), want)
	require.ErrorContains(t, checkProjectRefs(ctx, s, projectB, "workflow", workflowProjectRefs(wfStep(ccGlobal.ID))), want)
	require.NoError(t, checkProjectRefs(ctx, s, projectA, "workflow", workflowProjectRefs(wfStep(ccA.ID))))

	webhook := types.NgAutomationTriggerSet{{Handle: "t", Constraints: []types.NgTriggerConstraint{
		{Name: "configurationID", Values: []types.NgTriggerConstraintValue{{Type: "ID", Value: id(ccA.ID)}}},
	}}}
	require.ErrorContains(t, checkProjectRefs(ctx, s, projectB, "TAQ", taqProjectRefs(webhook, nil)),
		`triggers[0] "t" constraint "configurationID": configured connection`)

	tr := &types.Trigger{Constraints: types.TriggerConstraintSet{{Name: "configuredConnectionID", Values: []string{id(ccGlobal.ID)}}}}
	require.ErrorContains(t, checkProjectRefs(ctx, s, projectB, "trigger", triggerProjectRefs(tr)), `constraint "configuredConnectionID": configured connection`)
}
