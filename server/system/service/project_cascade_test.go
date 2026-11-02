package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// projectHoldings counts what a project version holds that is not deleted,
// by kind.
func projectHoldings(t *testing.T, s store.Storer, p *types.Project) map[string]int {
	t.Helper()
	ctx := context.Background()
	id := p.ID
	out := map[string]int{}
	n := func(kind string, count int, err error) {
		require.NoError(t, err, kind)
		out[kind] = count
	}

	ns := p.Config.NamespaceID
	nn, _, err := store.SearchComposeNamespaces(ctx, s, composeTypes.NamespaceFilter{NamespaceID: []string{idStr(ns)}})
	n("namespace", len(nn), err)
	mm, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: ns})
	n("module", len(mm), err)
	pp, _, err := store.SearchComposePages(ctx, s, composeTypes.PageFilter{NamespaceID: ns})
	n("page", len(pp), err)
	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: id, Archived: filter.StateInclusive})
	n("role", len(rr), err)
	aa, _, err := store.SearchAgents(ctx, s, types.AgentFilter{ProjectID: id})
	n("agent", len(aa), err)
	cc, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{ProjectID: id})
	n("chatbot", len(cc), err)
	kk, _, err := store.SearchKnowledgeBases(ctx, s, types.KnowledgeBaseFilter{ProjectID: id})
	n("knowledgeBase", len(kk), err)
	ap, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{ProjectID: id})
	n("application", len(ap), err)
	tq, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{ProjectID: id, Disabled: filter.StateInclusive})
	n("taq", len(tq), err)
	wf, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{ProjectID: id, Disabled: filter.StateInclusive, SubWorkflow: filter.StateInclusive})
	n("workflow", len(wf), err)
	tr, _, err := store.SearchAutomationTriggers(ctx, s, automationTypes.TriggerFilter{ProjectID: id, Disabled: filter.StateInclusive})
	n("trigger", len(tr), err)
	po, _, err := store.SearchProjectPolicys(ctx, s, types.ProjectPolicyFilter{ProjectID: id})
	n("policy", len(po), err)
	sd, _, err := store.SearchProjectSensitiveDatas(ctx, s, types.ProjectSensitiveDataFilter{ProjectID: id})
	n("sensitiveData", len(sd), err)
	kr, _, err := store.SearchProjectKnowledgeRegisters(ctx, s, types.ProjectKnowledgeRegisterFilter{ProjectID: id})
	n("knowledgeRegister", len(kr), err)
	dp, _, err := store.SearchProjectDpias(ctx, s, types.ProjectDpiaFilter{ProjectID: id})
	n("dpia", len(dp), err)
	me, _, err := store.SearchProjectMembers(ctx, s, types.ProjectMemberFilter{ProjectID: id})
	n("member", len(me), err)
	ac, _, err := store.SearchAuthClients(ctx, s, types.AuthClientFilter{ProjectID: id})
	n("authClient", len(ac), err)
	ef, _, err := store.SearchProjectExternalForms(ctx, s, types.ProjectExternalFormFilter{ProjectID: id})
	n("externalForm", len(ef), err)
	pw, _, err := store.SearchProjectPwas(ctx, s, types.ProjectPwaFilter{ProjectID: id})
	n("pwa", len(pw), err)
	cd, _, err := store.SearchProjectCdns(ctx, s, types.ProjectCdnFilter{ProjectID: id})
	n("cdn", len(cd), err)

	return out
}

func seedProjectHoldings(t *testing.T, s store.Storer, p *types.Project, tag string) {
	t.Helper()
	ctx := context.Background()

	seedCloneModule(t, s, p.ID, p.Config.NamespaceID, "m_"+tag, "Module "+tag)
	require.NoError(t, store.CreateComposePage(ctx, s, &composeTypes.Page{ID: nextID(), NamespaceID: p.Config.NamespaceID, Title: "Page " + tag}))
	seedRoleIn(t, s, p.ID)
	require.NoError(t, store.CreateAgent(ctx, s, &types.Agent{ID: nextID(), ProjectID: p.ID, Handle: "agent_" + tag, Meta: types.AgentMeta{Short: "Agent"}}))
	seedChatbot(t, s, p.ID)
	require.NoError(t, store.CreateKnowledgeBase(ctx, s, &types.KnowledgeBase{ID: nextID(), ProjectID: p.ID, Handle: "kb_" + tag}))
	require.NoError(t, store.CreateApplication(ctx, s, &types.Application{ID: nextID(), ProjectID: p.ID, Name: "App " + tag, Unify: &types.ApplicationUnify{Kind: "custom"}}))
	seedCloneTAQ(t, s, p.ID, "taq_"+tag)
	w := seedCloneWorkflow(t, s, p.ID, "wf_"+tag)
	seedWorkflowTrigger(t, s, w, "onManual")
	require.NoError(t, store.CreateProjectPolicy(ctx, s, &types.ProjectPolicy{ID: nextID(), ProjectID: p.ID, Title: "Policy " + tag}))
	require.NoError(t, store.CreateProjectSensitiveData(ctx, s, &types.ProjectSensitiveData{ID: nextID(), ProjectID: p.ID, Name: "Data " + tag}))
	require.NoError(t, store.CreateProjectKnowledgeRegister(ctx, s, &types.ProjectKnowledgeRegister{ID: nextID(), ProjectID: p.ID, Name: "Library " + tag}))
	require.NoError(t, store.CreateProjectDpia(ctx, s, &types.ProjectDpia{ID: nextID(), ProjectID: p.ID, Name: "Process " + tag}))
	require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: p.ID, UserID: nextID(), Role: "builder"}))
	require.NoError(t, store.CreateAuthClient(ctx, s, &types.AuthClient{ID: nextID(), ProjectID: p.ID, Handle: "client_" + tag, Meta: &types.AuthClientMeta{Name: "Client " + tag}}))
	require.NoError(t, store.CreateProjectExternalForm(ctx, s, &types.ProjectExternalForm{ID: nextID(), ProjectID: p.ID, Name: "Form " + tag}))
	require.NoError(t, store.CreateProjectPwa(ctx, s, &types.ProjectPwa{ID: nextID(), ProjectID: p.ID, Name: "App " + tag}))
	require.NoError(t, store.CreateProjectCdn(ctx, s, &types.ProjectCdn{ID: nextID(), ProjectID: p.ID, Name: "CDN " + tag}))
}

// TL;DR: deleting a project takes every version of it and everything they
// own, and touches no other project; restoring brings back what went with it
// and leaves what was deleted before.
func TestProject_DeleteCascades(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	req := require.New(t)

	parent := seedRevisionProject(t, s, "cascade-parent")
	seedProjectHoldings(t, s, parent, "p")
	other := seedRevisionProject(t, s, "cascade-other")
	seedProjectHoldings(t, s, other, "o")

	draft, err := svc.CreateRevision(ctx, parent.ID)
	req.NoError(err)

	// Deleted on its own before the project goes; it stays deleted.
	early := &types.Agent{ID: nextID(), ProjectID: parent.ID, Handle: "agent_early", Meta: types.AgentMeta{Short: "Early"}}
	req.NoError(store.CreateAgent(ctx, s, early))
	hourAgo := now().Add(-time.Hour)
	early.DeletedAt = &hourAgo
	req.NoError(store.UpdateAgent(ctx, s, early))

	// A namespace linked to the project besides the one it was made with.
	extra := &composeTypes.Namespace{ID: nextID(), ProjectID: parent.ID, Slug: "cascade-extra", Name: "Extra"}
	req.NoError(store.CreateComposeNamespace(ctx, s, extra))
	extraModule := seedCloneModule(t, s, parent.ID, extra.ID, "m_extra", "Extra module")

	otherBefore := projectHoldings(t, s, other)
	parentBefore := projectHoldings(t, s, parent)
	draftBefore := projectHoldings(t, s, draft)
	for kind, n := range parentBefore {
		req.NotZero(n, "the parent holds a %s before the delete", kind)
	}
	req.NotZero(draftBefore["namespace"], "the draft has its own namespace")

	req.NoError(svc.DeleteByID(ctx, draft.ID))

	for _, p := range []*types.Project{parent, draft} {
		got, err := store.LookupProjectByID(ctx, s, p.ID)
		req.NoError(err)
		req.NotNil(got.DeletedAt, "every version of the chain is deleted")
		for kind, n := range projectHoldings(t, s, p) {
			req.Zero(n, "%s of version %d is left alive", kind, p.ID)
		}
	}
	req.Equal(otherBefore, projectHoldings(t, s, other), "another project is untouched")

	gone, err := store.LookupComposeNamespaceByID(ctx, s, extra.ID)
	req.NoError(err)
	req.NotNil(gone.DeletedAt, "a namespace linked to the project goes with it")
	goneModule, err := store.LookupComposeModuleByID(ctx, s, extraModule.ID)
	req.NoError(err)
	req.NotNil(goneModule.DeletedAt, "and what it holds")

	req.NoError(svc.UndeleteByID(ctx, parent.ID))

	req.Equal(parentBefore, projectHoldings(t, s, parent), "the parent comes back whole")
	req.Equal(draftBefore, projectHoldings(t, s, draft), "the draft comes back whole")

	back, err := store.LookupAgentByID(ctx, s, early.ID)
	req.NoError(err)
	req.NotNil(back.DeletedAt, "what was deleted before stays deleted")
}
