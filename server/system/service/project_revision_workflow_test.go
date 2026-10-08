package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func withRecordingWorkflowRuntime(t *testing.T, s store.Storer) *recordingTAQRuntime {
	t.Helper()

	rec := &recordingTAQRuntime{s: s}
	prev := projectWorkflows
	projectWorkflows = func() projectTAQRuntime { return rec }
	t.Cleanup(func() { projectWorkflows = prev })
	return rec
}

func wfArg(target string, value interface{}) *automationTypes.Expr {
	return &automationTypes.Expr{Target: target, Value: value}
}

func seedProjectWorkflow(t *testing.T, s store.Storer, projectID uint64, handle string, steps ...*automationTypes.WorkflowStep) *automationTypes.Workflow {
	t.Helper()

	w := &automationTypes.Workflow{
		ID:        nextID(),
		ProjectID: projectID,
		Handle:    handle,
		Enabled:   true,
		Meta:      &automationTypes.WorkflowMeta{Name: handle},
		Steps:     steps,
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateAutomationWorkflow(context.Background(), s, w))
	return w
}

func seedWorkflowTrigger(t *testing.T, s store.Storer, w *automationTypes.Workflow, event string, cc ...*automationTypes.TriggerConstraint) *automationTypes.Trigger {
	t.Helper()

	tr := &automationTypes.Trigger{
		ID:           nextID(),
		ProjectID:    w.ProjectID,
		WorkflowID:   w.ID,
		StepID:       1,
		Enabled:      true,
		ResourceType: "compose:record",
		EventType:    event,
		Constraints:  cc,
		Meta:         &automationTypes.TriggerMeta{Description: event},
		CreatedAt:    time.Now(),
	}
	require.NoError(t, store.CreateAutomationTrigger(context.Background(), s, tr))
	return tr
}

func wfConstraint(name string, values ...string) *automationTypes.TriggerConstraint {
	return &automationTypes.TriggerConstraint{Name: name, Op: "=", Values: values}
}

func loadProjectWorkflow(t *testing.T, s store.Storer, projectID uint64, handle string) *automationTypes.Workflow {
	t.Helper()

	w, err := store.LookupAutomationWorkflowByProjectIDHandle(context.Background(), s, projectID, handle)
	require.NoError(t, err)
	return w
}

func loadWorkflowTriggers(t *testing.T, s store.Storer, workflowID uint64) map[string]*automationTypes.Trigger {
	t.Helper()

	tt, _, err := store.SearchAutomationTriggers(context.Background(), s, automationTypes.TriggerFilter{
		WorkflowID: []string{idStr(workflowID)},
		Disabled:   filter.StateInclusive,
	})
	require.NoError(t, err)

	out := make(map[string]*automationTypes.Trigger, len(tt))
	for _, tr := range tt {
		out[tr.EventType] = tr
	}
	return out
}

func stepArg(w *automationTypes.Workflow, stepID uint64, target string) *automationTypes.Expr {
	for _, st := range w.Steps {
		if st.ID != stepID {
			continue
		}
		for _, a := range st.Arguments {
			if a.Target == target {
				return a
			}
		}
	}
	return nil
}

// TL;DR: a branch copies the parent's workflows and triggers into the draft
// with handles and step IDs kept, every remappable reference pointed at the
// draft's copies, and the parent's rows untouched.
func TestCreateRevision_WorkflowsFollowTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	withRecordingTAQRuntime(t, s)
	rec := withRecordingWorkflowRuntime(t, s)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "wf-follow")
	setNamespaceSlug(t, s, parent.Config.NamespaceID, parent.Handle)
	nsID := parent.Config.NamespaceID

	orders := seedCloneModule(t, s, parent.ID, nsID, "orders", "Orders")
	unnamed := seedCloneModule(t, s, parent.ID, nsID, "", "Unnamed")

	conn := &types.ConfiguredConnection{ID: nextID(), ProjectID: parent.ID, Name: "crm", CreatedAt: time.Now()}
	require.NoError(t, store.CreateConfiguredConnection(ctx, s, conn))

	agent := &types.Agent{ID: nextID(), ProjectID: parent.ID, Handle: "wf_agent", Status: "active", CreatedAt: time.Now()}
	require.NoError(t, store.CreateAgent(ctx, s, agent))

	role := &types.Role{ID: nextID(), ProjectID: parent.ID, Handle: fmt.Sprintf("proj_%d_editor", parent.ID), Name: "Editor", CreatedAt: time.Now()}
	require.NoError(t, store.CreateRole(ctx, s, role))

	const sharedModuleID = uint64(55501)

	sub := seedProjectWorkflow(t, s, parent.ID, "sub", &automationTypes.WorkflowStep{ID: 1, Kind: automationTypes.WorkflowStepKindTermination})
	main := seedProjectWorkflow(t, s, parent.ID, "main",
		&automationTypes.WorkflowStep{ID: 1, Kind: automationTypes.WorkflowStepKindFunction, Ref: "composeRecordsCreate", Arguments: []*automationTypes.Expr{
			wfArg("module", idStr(orders.ID)),
			wfArg("namespace", idStr(nsID)),
		}},
		&automationTypes.WorkflowStep{ID: 2, Kind: automationTypes.WorkflowStepKindFunction, Ref: "composeRecordsLookup", Arguments: []*automationTypes.Expr{
			{Target: "module", Expr: fmt.Sprintf("%q", idStr(orders.ID))},
			wfArg("namespace", idStr(sharedModuleID)),
		}},
		&automationTypes.WorkflowStep{ID: 3, Kind: automationTypes.WorkflowStepKindExecWorkflow, Arguments: []*automationTypes.Expr{
			wfArg("workflow", idStr(sub.ID)),
		}},
		&automationTypes.WorkflowStep{ID: 4, Kind: automationTypes.WorkflowStepKindFunction, Ref: "agentRun", Arguments: []*automationTypes.Expr{
			wfArg("agentID", idStr(agent.ID)),
		}},
		&automationTypes.WorkflowStep{ID: 5, Kind: automationTypes.WorkflowStepKindFunction, Ref: "rolesAddMember", Arguments: []*automationTypes.Expr{
			wfArg("role", idStr(role.ID)),
		}},
		&automationTypes.WorkflowStep{ID: 6, Kind: automationTypes.WorkflowStepKindFunction, Ref: "conn_77_fetch", Arguments: []*automationTypes.Expr{
			wfArg("configurationID", idStr(conn.ID)),
		}},
	)
	main.Labels = map[string]labelTypes.LabelValue{"tier": {Val: "gold"}}
	require.NoError(t, label.Create(ctx, s, main))

	input, err := expr.NewVars(map[string]interface{}{"x": "y"})
	require.NoError(t, err)

	byID := seedWorkflowTrigger(t, s, main, "afterCreate",
		wfConstraint("namespaceID", idStr(nsID)),
		wfConstraint("module.id", idStr(orders.ID)),
	)
	byID.Input = input
	require.NoError(t, store.UpdateAutomationTrigger(ctx, s, byID))
	seedWorkflowTrigger(t, s, main, "afterUpdate",
		wfConstraint("namespace", parent.Handle),
		wfConstraint("module", "orders"),
	)
	seedWorkflowTrigger(t, s, main, "afterDelete", wfConstraint("id", idStr(unnamed.ID)))
	seedWorkflowTrigger(t, s, main, "beforeCreate", wfConstraint("role", role.Handle))
	seedWorkflowTrigger(t, s, main, "beforeUpdate", wfConstraint("module.id", idStr(sharedModuleID)))

	draft, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	draftNs, err := store.LookupComposeNamespaceByID(ctx, s, draft.Config.NamespaceID)
	require.NoError(t, err)
	draftMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: draftNs.ID})
	require.NoError(t, err)
	draftOrders := draftMods.FindByHandle("orders")
	require.NotNil(t, draftOrders)

	draftAgent, err := store.LookupAgentByProjectIDHandle(ctx, s, draft.ID, agent.Handle)
	require.NoError(t, err)
	draftRole, err := store.LookupRoleByProjectIDHandle(ctx, s, draft.ID, projectRoleHandle(draft.ID, role.Handle))
	require.NoError(t, err)
	draftConns, _, err := store.SearchConfiguredConnections(ctx, s, types.ConfiguredConnectionFilter{ProjectID: draft.ID})
	require.NoError(t, err)
	require.Len(t, draftConns, 1)

	cpSub := loadProjectWorkflow(t, s, draft.ID, "sub")
	cp := loadProjectWorkflow(t, s, draft.ID, "main")
	require.NotEqual(t, main.ID, cp.ID)
	require.Equal(t, draft.ID, cp.ProjectID)
	require.Len(t, cp.Steps, len(main.Steps))
	for i := range main.Steps {
		require.Equal(t, main.Steps[i].ID, cp.Steps[i].ID, "step IDs survive, so triggers still start at their step")
	}

	require.Equal(t, idStr(draftOrders.ID), stepArg(cp, 1, "module").Value, "a constant module argument names the draft's module")
	require.Equal(t, idStr(draftNs.ID), stepArg(cp, 1, "namespace").Value)
	require.Equal(t, fmt.Sprintf("%q", idStr(draftOrders.ID)), stepArg(cp, 2, "module").Expr, "an expression that is only an ID is remapped too")
	require.Equal(t, idStr(sharedModuleID), stepArg(cp, 2, "namespace").Value, "a reference outside the project is left alone")
	require.Equal(t, idStr(cpSub.ID), stepArg(cp, 3, "workflow").Value, "an exec-workflow step runs the draft's copy")
	require.Equal(t, idStr(draftAgent.ID), stepArg(cp, 4, "agentID").Value, "an agent copied after the workflow is repointed")
	require.Equal(t, idStr(draftRole.ID), stepArg(cp, 5, "role").Value, "a role copied after the workflow is repointed")
	require.Equal(t, "conn_77_fetch", cp.Steps[5].Ref, "the connector is global")
	require.Equal(t, idStr(draftConns[0].ID), stepArg(cp, 6, "configurationID").Value, "a connector step calls the draft's configured connection")

	require.NoError(t, label.Load(ctx, s, cp))
	require.Equal(t, map[string]labelTypes.LabelValue{"tier": {Val: "gold"}}, cp.Labels)

	tt := loadWorkflowTriggers(t, s, cp.ID)
	require.Len(t, tt, 5)
	for _, tr := range tt {
		require.Equal(t, draft.ID, tr.ProjectID)
		require.Equal(t, uint64(1), tr.StepID)
	}

	require.Equal(t, []string{idStr(draftNs.ID)}, tt["afterCreate"].Constraints[0].Values)
	require.Equal(t, []string{idStr(draftOrders.ID)}, tt["afterCreate"].Constraints[1].Values)
	require.Equal(t, "y", expr.Must(expr.Select(tt["afterCreate"].Input, "x")).Get())
	require.Equal(t, []string{draftNs.Slug}, tt["afterUpdate"].Constraints[0].Values, "the namespace slug becomes the draft's")
	require.NotEqual(t, parent.Handle, draftNs.Slug)
	require.Equal(t, []string{"orders"}, tt["afterUpdate"].Constraints[1].Values, "a module handle survives")
	require.False(t, tt["afterDelete"].Enabled, "a trigger on a parent module with no copy must not fire on the parent's data")
	require.True(t, tt["afterCreate"].Enabled)
	require.Equal(t, []string{draftRole.Handle}, tt["beforeCreate"].Constraints[0].Values, "a project role handle names the copy")
	require.Equal(t, []string{idStr(sharedModuleID)}, tt["beforeUpdate"].Constraints[0].Values)

	// The parent's rows are untouched.
	orig := loadProjectWorkflow(t, s, parent.ID, "main")
	require.Equal(t, idStr(orders.ID), stepArg(orig, 1, "module").Value)
	require.Equal(t, idStr(sub.ID), stepArg(orig, 3, "workflow").Value)
	origT := loadWorkflowTriggers(t, s, main.ID)
	require.Equal(t, []string{parent.Handle}, origT["afterUpdate"].Constraints[0].Values)
	require.True(t, origT["afterDelete"].Enabled)

	require.Equal(t, []syncedProject{{id: draft.ID, status: types.ProjectStatusDraft}}, rec.synced,
		"the draft's workflow copies are registered once the draft exists")
}

// TL;DR: role RBAC rules and page buttons on a parent workflow name the draft's
// copy after a branch.
func TestCreateRevision_WorkflowRulesAndButtonsFollowTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.nsSvc = pageCopyingCloner{fakeProjectNamespaceCloner{s: s}}
	withRecordingTAQRuntime(t, s)
	withRecordingWorkflowRuntime(t, s)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "wf-rules")
	w := seedProjectWorkflow(t, s, parent.ID, "button_wf", &automationTypes.WorkflowStep{ID: 7, Kind: automationTypes.WorkflowStepKindTermination})
	shared := seedProjectWorkflow(t, s, 0, "shared_wf", &automationTypes.WorkflowStep{ID: 7, Kind: automationTypes.WorkflowStepKindTermination})

	role := &types.Role{ID: nextID(), ProjectID: parent.ID, Handle: fmt.Sprintf("proj_%d_runner", parent.ID), Name: "Runner", CreatedAt: time.Now()}
	require.NoError(t, store.CreateRole(ctx, s, role))
	wfRes := w.RbacResource()
	require.NoError(t, store.CreateRbacRule(ctx, s, &rbac.Rule{RoleID: role.ID, Resource: wfRes, Operation: "execute", Access: rbac.Allow}))

	page := &composeTypes.Page{
		ID:          nextID(),
		ProjectID:   parent.ID,
		NamespaceID: parent.Config.NamespaceID,
		Handle:      "wf_buttons",
		Title:       "Buttons",
		CreatedAt:   time.Now(),
		Blocks: composeTypes.PageBlocks{
			{Kind: "Automation", Options: map[string]interface{}{"buttons": []interface{}{
				map[string]interface{}{"label": "Owned", "workflowID": idStr(w.ID), "stepID": "7"},
				map[string]interface{}{"label": "Shared", "workflowID": idStr(shared.ID), "stepID": "7"},
			}}},
		},
	}
	require.NoError(t, store.CreateComposePage(ctx, s, page))

	draft, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	cp := loadProjectWorkflow(t, s, draft.ID, "button_wf")

	draftRole, err := store.LookupRoleByProjectIDHandle(ctx, s, draft.ID, projectRoleHandle(draft.ID, role.Handle))
	require.NoError(t, err)
	rules, _, err := store.SearchRbacRules(ctx, s, rbac.RuleFilter{})
	require.NoError(t, err)
	var draftRules []string
	for _, r := range rules {
		if r.RoleID == draftRole.ID {
			draftRules = append(draftRules, r.Resource)
		}
	}
	require.Equal(t, []string{cp.RbacResource()}, draftRules, "the copied role grants on the draft's workflow")

	pp, _, err := store.SearchComposePages(ctx, s, composeTypes.PageFilter{NamespaceID: draft.Config.NamespaceID, Deleted: filter.StateInclusive})
	require.NoError(t, err)
	require.Len(t, pp, 1)

	buttons := pp[0].Blocks[0].Options["buttons"].([]interface{})
	require.Equal(t, idStr(cp.ID), buttons[0].(map[string]interface{})["workflowID"], "the draft's button runs the draft's workflow")
	require.Equal(t, "7", buttons[0].(map[string]interface{})["stepID"])
	require.Equal(t, idStr(shared.ID), buttons[1].(map[string]interface{})["workflowID"], "a workflow outside the project is left alone")
}

// TL;DR: publishing hands the incoming revision's workflow triggers the live
// slug and re-syncs both revisions after the parent is deprecated.
func TestPublish_WorkflowTriggersFollowTheLiveSlug(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	withRecordingTAQRuntime(t, s)
	rec := withRecordingWorkflowRuntime(t, s)
	ctx := context.Background()

	root := seedRevisionProject(t, s, "wf-publish")
	setNamespaceSlug(t, s, root.Config.NamespaceID, root.Handle)

	w := seedProjectWorkflow(t, s, root.ID, "by_slug", &automationTypes.WorkflowStep{ID: 1, Kind: automationTypes.WorkflowStepKindTermination})
	seedWorkflowTrigger(t, s, w, "afterCreate", wfConstraint("namespace.slug", root.Handle))

	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	cp := loadProjectWorkflow(t, s, draft.ID, "by_slug")
	require.Equal(t, []string{root.Handle + "-rev1"}, loadWorkflowTriggers(t, s, cp.ID)["afterCreate"].Constraints[0].Values)

	approveDraft(t, svc, s, draft)
	rec.synced = nil

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)

	require.Equal(t, []string{root.Handle}, loadWorkflowTriggers(t, s, cp.ID)["afterCreate"].Constraints[0].Values,
		"the incoming revision's triggers follow their namespace to the live slug")
	require.Equal(t, []string{root.Handle}, loadWorkflowTriggers(t, s, w.ID)["afterCreate"].Constraints[0].Values,
		"the outgoing revision's triggers are not rewritten")

	require.Equal(t, []syncedProject{
		{id: root.ID, status: types.ProjectStatusDeprecated},
		{id: draft.ID, status: types.ProjectStatusActive},
	}, rec.synced, "both revisions are re-synced once the swap is committed")
}

// TL;DR: archiving or unarchiving a project re-syncs its workflows.
func TestArchive_SyncsTheProjectWorkflows(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	withRecordingTAQRuntime(t, s)
	rec := withRecordingWorkflowRuntime(t, s)
	ctx := context.Background()

	p := seedRevisionProject(t, s, "wf-archive")

	_, err := svc.Archive(ctx, p.ID)
	require.NoError(t, err)
	_, err = svc.Unarchive(ctx, p.ID)
	require.NoError(t, err)

	require.Len(t, rec.synced, 2)
}

// TL;DR: a project's workflows are graph nodes with edges to the modules their
// triggers fire on, and the deployment plan diffs them by handle.
func TestProjectGraphAndPlan_Workflows(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	withRecordingTAQRuntime(t, s)
	withRecordingWorkflowRuntime(t, s)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "wf-graph")
	orders := seedCloneModule(t, s, parent.ID, parent.Config.NamespaceID, "orders", "Orders")
	w := seedProjectWorkflow(t, s, parent.ID, "kept", &automationTypes.WorkflowStep{ID: 1, Kind: automationTypes.WorkflowStepKindTermination})
	seedWorkflowTrigger(t, s, w, "afterCreate", wfConstraint("module", "orders"))

	g := &projectGraphService{store: s}
	gctx, src, err := g.fetch(ctx, parent.ID)
	require.NoError(t, err)
	graph, err := g.transform(gctx, filterSources(src))
	require.NoError(t, err)

	var node *types.ProjectGraphNode
	for _, n := range graph.Nodes {
		if n.Kind == "workflow" {
			node = n
		}
	}
	require.NotNil(t, node, "a project workflow is a graph node")
	require.Equal(t, w.ID, node.ID)

	linked := false
	for _, e := range graph.Edges {
		if (e.SourceID == w.ID && e.TargetID == orders.ID) || (e.SourceID == orders.ID && e.TargetID == w.ID) {
			linked = true
		}
		require.False(t, e.SourceID == w.ID && e.TargetID == w.ID, "a trigger's own workflow is no edge")
	}
	require.True(t, linked, "the workflow links to the module its trigger fires on")

	draft, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)
	seedProjectWorkflow(t, s, draft.ID, "added", &automationTypes.WorkflowStep{ID: 1, Kind: automationTypes.WorkflowStepKindTermination})

	plan, err := svc.DeploymentPlan(ctx, draft.ID)
	require.NoError(t, err)

	var wfChanges []string
	for _, c := range plan.Changes {
		if c.Kind == "workflow" {
			wfChanges = append(wfChanges, string(c.Op)+" "+c.Path)
		}
	}
	require.Equal(t, []string{string(types.ProjectChangeOpAdded) + " workflow.added"}, wfChanges,
		"the copied workflow matches by handle; only the new one is a change")
}
