package envoy

import (
	"bytes"
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	systemTypes "github.com/crusttech/human/server/system/types"
)

const (
	taqSecret       = "bearer-that-never-travels"
	taqSecretHeader = "Basic header-that-never-travels"
	taqRunnerEmail  = "runner@example.com"
)

// taqFixture is the staging compose fixture with an agent and a user, a TAQ
// outside any project that runs as the user, fires on the deal module, reads
// it, calls the agent and posts with a credential, a disabled one, and a
// TAQ of a project
type taqFixture struct {
	nsID, dealID uint64
	agent        *systemTypes.Agent
	runner       *systemTypes.User
	onDeal       *automationTypes.NgAutomation
}

func taqHere(ctx context.Context, t *testing.T) (agent *systemTypes.Agent, runner *systemTypes.User) {
	t.Helper()
	require.NoError(t, store.TruncateAgents(ctx, defaultStore))
	now := time.Now()
	agent = &systemTypes.Agent{ID: id.Next(), Handle: "helper", Status: "active", CreatedAt: now}
	require.NoError(t, store.CreateAgent(ctx, defaultStore, agent))
	runner = &systemTypes.User{ID: id.Next(), Email: taqRunnerEmail, Handle: "runner", CreatedAt: now}
	require.NoError(t, store.CreateUser(ctx, defaultStore, runner))
	return
}

func taqStaging(ctx context.Context, t *testing.T) (f taqFixture) {
	t.Helper()
	req := require.New(t)
	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))

	ns := promoNamespace(ctx, t, "crm")
	deal := promoModule(ctx, t, ns.ID, "deal")
	f.nsID, f.dealID = ns.ID, deal.ID
	f.agent, f.runner = taqHere(ctx, t)

	var (
		now   = time.Now()
		nsID  = strconv.FormatUint(ns.ID, 10)
		modID = strconv.FormatUint(deal.ID, 10)
	)

	f.onDeal = &automationTypes.NgAutomation{
		ID: id.Next(), Handle: "on_deal", Enabled: true, RunAs: f.runner.ID, OwnedBy: f.runner.ID, CreatedBy: f.runner.ID, CreatedAt: now,
		Meta: &automationTypes.NgAutomationMeta{Short: "On deal"},
		Triggers: automationTypes.NgAutomationTriggerSet{{
			ID: id.Next(), Handle: "created", Enabled: true, ResourceType: "compose:record", EventType: "afterCreate",
			Constraints: []automationTypes.NgTriggerConstraint{
				{Name: "namespace", Op: "=", Values: []automationTypes.NgTriggerConstraintValue{{Type: "ID", Value: nsID}}},
				{Name: "module", Op: "=", Values: []automationTypes.NgTriggerConstraintValue{{Type: "ID", Value: modID}}},
			},
		}},
		Steps: automationTypes.NgAutomationStepSet{
			{ID: id.Next(), Handle: "find", Kind: "function", Ref: "composeRecordsSearch", Arguments: []*automationTypes.Expr{
				{Target: "namespace", Type: "ID", Value: nsID},
				{Target: "module", Type: "ID", Value: modID},
			}},
			{ID: id.Next(), Handle: "ask", Kind: "function", Ref: "agentRun", Arguments: []*automationTypes.Expr{
				{Target: "agentID", Type: "ID", Value: strconv.FormatUint(f.agent.ID, 10)},
			}},
			{ID: id.Next(), Handle: "post", Kind: "function", Ref: "httpRequestSend", Arguments: []*automationTypes.Expr{
				{Target: "url", Type: "String", Value: "https://example.com/hook"},
				{Target: "headerAuthBearer", Type: "String", Value: taqSecret},
				{Target: "headers", Type: "KVV", Value: map[string]any{"Authorization": []any{taqSecretHeader}, "Accept": []any{"application/json"}}},
			}},
		},
	}
	req.NoError(store.CreateAutomationNgAutomation(ctx, defaultStore, f.onDeal,
		&automationTypes.NgAutomation{ID: id.Next(), Handle: "off_taq", Meta: &automationTypes.NgAutomationMeta{Short: "Off"}, CreatedAt: now},
		&automationTypes.NgAutomation{ID: id.Next(), Handle: "proj_taq", ProjectID: id.Next(), Enabled: true, Meta: &automationTypes.NgAutomationMeta{Short: "A project's"}, CreatedAt: now},
	))
	return
}

func taqOne(ctx context.Context, t *testing.T, handle string) *automationTypes.NgAutomation {
	t.Helper()
	a, err := store.LookupAutomationNgAutomationByProjectIDHandle(ctx, defaultStore, 0, handle)
	require.NoError(t, err)
	return a
}

func taqStep(a *automationTypes.NgAutomation, handle string) *automationTypes.NgAutomationStep {
	for _, st := range a.Steps {
		if st.Handle == handle {
			return st
		}
	}
	return nil
}

func taqArg(st *automationTypes.NgAutomationStep, name string) *automationTypes.Expr {
	for _, a := range st.Arguments {
		if a.ArgKey() == name {
			return a
		}
	}
	return nil
}

func TestTAQSelectionExport(t *testing.T) {
	ctx := context.Background()
	f := taqStaging(ctx, t)

	sel := func(handle, depth string) commands.ExportRequest {
		return commands.ExportRequest{Select: []commands.ExportSelection{commands.ParseExportSelection("taq", handle)}, Depth: depth}
	}

	t.Run("alone it needs what it names, the agent and the user too", func(t *testing.T) {
		part, file := selectionExport(ctx, t, sel("on_deal", commands.DepthAlone))
		require.Equal(t, []string{"taq on_deal"}, items(part.Holds))
		require.Equal(t, []string{"agent helper", "module crm/deal", "namespace crm", "user " + taqRunnerEmail}, items(part.Requires))
		require.Empty(t, part.Unportable)

		require.NotContains(t, file, strconv.FormatUint(f.dealID, 10), "the module is named by handle")
		require.NotContains(t, file, strconv.FormatUint(f.agent.ID, 10), "the agent is named by handle")
		require.NotContains(t, file, taqSecret, "a credential stays")
		require.NotContains(t, file, "header-that-never-travels", "a credential header stays")
		require.Contains(t, file, "application/json", "other headers travel")
		require.Contains(t, file, taqRunnerEmail, "the user it runs as is named by email")
		require.NotContains(t, file, strconv.FormatUint(f.runner.ID, 10), "users never travel by ID")
	})

	t.Run("related takes the namespace and module, never the agent", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, sel("on_deal", commands.DepthRelated))
		require.Contains(t, items(part.Holds), "module crm/deal")
		require.Contains(t, items(part.Holds), "namespace crm")
		require.Contains(t, items(part.Holds), "taq on_deal")
		require.Equal(t, []string{"agent helper", "user " + taqRunnerEmail}, items(part.Requires))
		require.Equal(t, "taq-on_deal.zip", commands.SelectionExportName(part))
	})

	t.Run("what fires on a module is listed among its users", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{{Kind: "module", Namespace: "crm", Handle: "deal"}}, Depth: commands.DepthAlone})
		require.Contains(t, items(part.UsedBy), "taq on_deal")
	})

	t.Run("a project's TAQ is refused by name", func(t *testing.T) {
		_, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, sel("proj_taq", ""), commands.ExportAccess{}, &bytes.Buffer{})
		require.ErrorContains(t, err, "taq proj_taq belongs to a project")
	})

	t.Run("it is held to its own read check", func(t *testing.T) {
		deny := commands.ExportAccess{TAQ: func(*automationTypes.NgAutomation) bool { return false }}
		_, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, sel("on_deal", commands.DepthAlone), deny, &bytes.Buffer{})
		require.ErrorContains(t, err, "not allowed to export")
	})

	t.Run("decoding every TAQ leaves a project's to its package", func(t *testing.T) {
		nn, _, err := defaultEnvoy.Decode(ctx, envoyx.DecodeParams{
			Type:   envoyx.DecodeTypeStore,
			Params: map[string]any{"storer": defaultStore, "dal": defaultDal},
			Filter: map[string]envoyx.ResourceFilter{automationTypes.NgAutomationResourceType: {}},
		})
		require.NoError(t, err)
		var got []string
		for _, n := range nn {
			got = append(got, n.Resource.(*automationTypes.NgAutomation).Handle)
		}
		require.ElementsMatch(t, []string{"off_taq", "on_deal"}, got)
	})

	t.Run("an ID that has no handle is listed as it is", func(t *testing.T) {
		gone := strconv.FormatUint(id.Next(), 10)
		a := taqOne(ctx, t, "off_taq")
		a.Steps = automationTypes.NgAutomationStepSet{{ID: id.Next(), Handle: "lost", Kind: "function", Ref: "composeRecordsSearch", Arguments: []*automationTypes.Expr{
			{Target: "module", Type: "ID", Value: gone},
		}}}
		require.NoError(t, store.UpdateAutomationNgAutomation(ctx, defaultStore, a))

		part, _ := selectionExport(ctx, t, sel("off_taq", commands.DepthAlone))
		require.Len(t, part.Unportable, 1)
		require.Equal(t, gone, part.Unportable[0].Handle)
		require.Contains(t, part.Unportable[0].Name, "taq off_taq")
	})
}

func TestTAQInstanceRoundTrip(t *testing.T) {
	ctx := context.Background()
	req := require.New(t)
	f := taqStaging(ctx, t)
	ops := &systemTypes.Role{ID: id.Next(), Handle: "ops", Name: "Ops", CreatedAt: time.Now()}
	req.NoError(store.CreateRole(ctx, defaultStore, ops))
	req.NoError(store.CreateRbacRule(ctx, defaultStore, &rbac.Rule{RoleID: ops.ID, Resource: f.onDeal.RbacResource(), Operation: "execute", Access: rbac.Allow}))

	var file bytes.Buffer
	part, err := commands.ExportInstanceFile(ctx, defaultStore, defaultDal, defaultEnvoy, &file)
	req.NoError(err)
	req.ElementsMatch([]string{"off_taq", "on_deal"}, holds(part, "taq"), "a disabled TAQ travels, a project's stays")
	req.NotContains(file.String(), taqSecret)

	// a fresh instance with the agent and the user the TAQ names
	cleanup(t)
	agent, runner := taqHere(ctx, t)

	taqLines := func(opt commands.ImportOptions) (out []string) {
		for _, l := range platformPlan(ctx, t, file.String(), opt) {
			if strings.Contains(l, " taq ") {
				out = append(out, l)
			}
		}
		return
	}
	req.Equal([]string{"create taq off_taq", "create taq on_deal"}, taqLines(commands.ImportOptions{}))
	req.NoError(promoCLIImport(ctx, t, file.String(), commands.ImportOptions{}))

	ns := promoNamespace(ctx, t, "crm")
	deal := promoModule(ctx, t, ns.ID, "deal")
	req.NotEqual(f.dealID, deal.ID, "a fresh instance gives new IDs")

	got := taqOne(ctx, t, "on_deal")
	req.Zero(got.ProjectID)
	req.True(got.Enabled, "it arrives enabled as it left")
	req.Equal(runner.ID, got.RunAs, "the user it runs as is found by email")
	req.Equal(strconv.FormatUint(deal.ID, 10), argString(taqArg(taqStep(got, "find"), "module").Value))
	req.Equal(strconv.FormatUint(ns.ID, 10), argString(taqArg(taqStep(got, "find"), "namespace").Value))
	req.Equal(strconv.FormatUint(agent.ID, 10), argString(taqArg(taqStep(got, "ask"), "agentID").Value))
	req.Len(got.Triggers, 1)
	req.Equal(strconv.FormatUint(ns.ID, 10), got.Triggers[0].Constraints[0].Values[0].Value)
	req.Equal(strconv.FormatUint(deal.ID, 10), got.Triggers[0].Constraints[1].Values[0].Value)
	req.Nil(taqArg(taqStep(got, "post"), "headerAuthBearer").Value, "the credential stayed on the source")
	req.False(taqOne(ctx, t, "off_taq").Enabled)

	role, err := store.LookupRoleByHandle(ctx, defaultStore, "ops")
	req.NoError(err)
	rr, _, err := store.SearchRbacRules(ctx, defaultStore, rbac.RuleFilter{})
	req.NoError(err)
	req.Len(rr, 1)
	req.Equal(role.ID, rr[0].RoleID)
	req.Equal(got.RbacResource()+" execute", rr[0].Resource+" "+rr[0].Operation, "a rule on it follows it")

	t.Run("again it updates, keeps the credentials here and replaces the triggers", func(t *testing.T) {
		here := taqOne(ctx, t, "on_deal")
		taqArg(taqStep(here, "post"), "headerAuthBearer").Value = "set-here"
		here.Triggers = append(here.Triggers, &automationTypes.NgAutomationTrigger{ID: id.Next(), Handle: "extra", ResourceType: "compose:record", EventType: "afterUpdate"})
		require.NoError(t, store.UpdateAutomationNgAutomation(ctx, defaultStore, here))

		require.Equal(t, []string{"update taq off_taq", "update taq on_deal"}, taqLines(commands.ImportOptions{}))
		require.NoError(t, promoCLIImport(ctx, t, file.String(), commands.ImportOptions{}))

		again := taqOne(ctx, t, "on_deal")
		require.Equal(t, got.ID, again.ID)
		require.Equal(t, "set-here", again.Steps[2].Arguments[1].Value, "a credential the file leaves out is kept")
		require.Len(t, again.Triggers, 1, "the file's triggers replace the ones here")
	})

	t.Run("skip leaves it, copy puts one next to it", func(t *testing.T) {
		require.Equal(t, []string{"skip taq off_taq", "skip taq on_deal"}, taqLines(commands.ImportOptions{Envoy: envoyx.EnvoyConfig{MergeAlg: envoyx.OnConflictSkip}}))
		require.Equal(t, []string{"copy taq off_taq_copy: next to off_taq", "copy taq on_deal_copy: next to on_deal"}, taqLines(commands.ImportOptions{CopyExistingWorkflows: true}))

		report, err := promoCLIImportReport(ctx, t, file.String(), commands.ImportOptions{CopyExistingWorkflows: true})
		require.NoError(t, err)
		require.Len(t, report.TAQs, 2)

		cp := taqOne(ctx, t, "on_deal_copy")
		require.NotEqual(t, got.ID, cp.ID)
		require.Equal(t, "On deal (copy)", cp.Meta.Short)
		require.Equal(t, strconv.FormatUint(deal.ID, 10), argString(taqArg(taqStep(cp, "find"), "module").Value))
		require.Equal(t, got.ID, taqOne(ctx, t, "on_deal").ID, "the original stays")
	})
}

func TestTAQImportRefusesWhatIsNotHere(t *testing.T) {
	ctx := context.Background()
	taqStaging(ctx, t)
	_, file := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{commands.ParseExportSelection("taq", "on_deal")}})

	t.Run("an agent the target does not hold", func(t *testing.T) {
		cleanup(t)
		taqHere(ctx, t)
		require.NoError(t, store.TruncateAgents(ctx, defaultStore))

		// a check stops before the first write here, so it is refused before
		// anything is encoded
		_, err := promoCLIImportReport(ctx, t, file, commands.ImportOptions{CheckOnly: true})
		require.ErrorContains(t, err, `TAQ "on_deal"`)
		require.ErrorContains(t, err, "helper")

		err = promoCLIImport(ctx, t, file, commands.ImportOptions{})
		require.ErrorContains(t, err, "references not found")
		require.ErrorContains(t, err, `TAQ "on_deal"`)
		require.ErrorContains(t, err, "helper")
		_, err = store.LookupAutomationNgAutomationByProjectIDHandle(ctx, defaultStore, 0, "on_deal")
		require.ErrorIs(t, err, store.ErrNotFound, "nothing was written")

		require.NoError(t, promoCLIImport(ctx, t, file, commands.ImportOptions{AllowUnresolved: true}))
	})

	t.Run("a user it runs as the target does not hold", func(t *testing.T) {
		cleanup(t)
		require.NoError(t, store.TruncateAgents(ctx, defaultStore))
		require.NoError(t, store.CreateAgent(ctx, defaultStore, &systemTypes.Agent{ID: id.Next(), Handle: "helper", CreatedAt: time.Now()}))

		err := promoCLIImport(ctx, t, file, commands.ImportOptions{})
		require.ErrorContains(t, err, taqRunnerEmail)

		require.NoError(t, promoCLIImport(ctx, t, file, commands.ImportOptions{AllowUnresolved: true}))
		require.Zero(t, taqOne(ctx, t, "on_deal").RunAs, "left empty")
	})
}

func TestTAQImportLeavesProjectTAQs(t *testing.T) {
	ctx := context.Background()
	req := require.New(t)
	cleanup(t)

	theirs := &automationTypes.NgAutomation{ID: id.Next(), Handle: "mine", ProjectID: id.Next(), Meta: &automationTypes.NgAutomationMeta{Short: "A project's"}, CreatedAt: time.Now()}
	req.NoError(store.CreateAutomationNgAutomation(ctx, defaultStore, theirs))

	src := "taqs:\n  mine: { meta: { short: Ours } }\n"
	req.Equal([]string{"create taq mine"}, platformPlan(ctx, t, src, commands.ImportOptions{}))
	req.NoError(promoCLIImport(ctx, t, src, commands.ImportOptions{}))

	got, err := store.LookupAutomationNgAutomationByID(ctx, defaultStore, theirs.ID)
	req.NoError(err)
	req.Equal("A project's", got.Meta.Short)
	req.Equal("Ours", taqOne(ctx, t, "mine").Meta.Short)

	// one that carries a project's TAQ's ID is new here and takes its own
	byID := "taqs:\n  - handle: other\n    id: " + strconv.FormatUint(theirs.ID, 10) + "\n    meta: { short: Taken over }\n"
	req.Equal([]string{"create taq other"}, platformPlan(ctx, t, byID, commands.ImportOptions{}))
	req.NoError(promoCLIImport(ctx, t, byID, commands.ImportOptions{}))
	got, err = store.LookupAutomationNgAutomationByID(ctx, defaultStore, theirs.ID)
	req.NoError(err)
	req.Equal("mine", got.Handle)
	req.Equal("A project's", got.Meta.Short)
	req.NotEqual(theirs.ID, taqOne(ctx, t, "other").ID)
}

func argString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
