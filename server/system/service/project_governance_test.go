package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// seedGovernanceRevision creates a root project, a draft revision of it, and one
// member of the chain (held on the root) with two roles.
func seedGovernanceRevision(t *testing.T, s store.Storer) (rev *types.Project, memberID uint64) {
	t.Helper()
	ctx := context.Background()

	root := &types.Project{ID: nextID(), Status: types.ProjectStatusActive}
	root.Handle = "gov-root-" + strconv.FormatUint(root.ID, 10)
	require.NoError(t, store.CreateProject(ctx, s, root))

	rev = &types.Project{ID: nextID(), ProjectID: root.ID, Status: types.ProjectStatusDraft}
	rev.Handle = "gov-rev-" + strconv.FormatUint(rev.ID, 10)
	require.NoError(t, store.CreateProject(ctx, s, rev))

	// Two roles, so the owner check reads membership across rows.
	memberID = nextID()
	for _, r := range []types.ProjectMemberRole{types.ProjectMemberRoleBuilder, types.ProjectMemberRoleGovernanceOwner} {
		require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{
			ID:        nextID(),
			ProjectID: root.ID,
			UserID:    memberID,
			Role:      r,
			CreatedAt: time.Now(),
		}))
	}

	return rev, memberID
}

func requireErrMessage(t *testing.T, err error, msg string) {
	t.Helper()
	require.Error(t, err)
	var e *errors.Error
	require.ErrorAs(t, err, &e)
	require.Equal(t, msg, e.Error())
}

// TestProjectPolicy_OwnerMustBeChainMember pins the owner rule on both paths:
// a member of the chain root is accepted on a revision, anyone else refused.
func TestProjectPolicy_OwnerMustBeChainMember(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, member := seedGovernanceRevision(t, s)
	svc := &projectPolicy{store: s}

	ok := &types.ProjectPolicy{ProjectID: rev.ID, OwnerID: member}
	require.NoError(t, svc.beforeCreate(ctx, ok))
	require.Equal(t, "draft", ok.Status)
	require.Equal(t, "text", ok.Kind)

	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectPolicy{ProjectID: rev.ID, OwnerID: nextID()}),
		"owner must be a member of this project")

	existing := &types.ProjectPolicy{ProjectID: rev.ID, OwnerID: member}
	requireErrMessage(t,
		svc.beforeUpdate(ctx, &types.ProjectPolicy{OwnerID: nextID()}, existing),
		"owner must be a member of this project")
	require.NoError(t, svc.beforeUpdate(ctx, &types.ProjectPolicy{OwnerID: member}, existing))
	require.NoError(t, svc.beforeUpdate(ctx, &types.ProjectPolicy{}, existing), "clearing the owner is allowed")
}

func TestProjectSensitiveData_OwnerMustBeChainMember(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, member := seedGovernanceRevision(t, s)
	svc := &projectSensitiveData{store: s}

	require.NoError(t, svc.beforeCreate(ctx, &types.ProjectSensitiveData{ProjectID: rev.ID, OwnerID: member}))
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectSensitiveData{ProjectID: rev.ID, OwnerID: nextID()}),
		"owner must be a member of this project")

	existing := &types.ProjectSensitiveData{ProjectID: rev.ID}
	requireErrMessage(t,
		svc.beforeUpdate(ctx, &types.ProjectSensitiveData{OwnerID: nextID()}, existing),
		"owner must be a member of this project")
	require.NoError(t, svc.beforeUpdate(ctx, &types.ProjectSensitiveData{OwnerID: member}, existing))
}

func TestProjectKnowledgeRegister_OwnerAndKnowledgeBaseAreTheProjectsOwn(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, member := seedGovernanceRevision(t, s)
	svc := &projectKnowledgeRegister{store: s}

	require.NoError(t, svc.beforeCreate(ctx, &types.ProjectKnowledgeRegister{ProjectID: rev.ID, OwnerID: member}))
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectKnowledgeRegister{ProjectID: rev.ID, OwnerID: nextID()}),
		"owner must be a member of this project")

	// A bound knowledge base must be the project's own.
	ours := &types.KnowledgeBase{ID: nextID(), ProjectID: rev.ID, Handle: "help_centre", Title: "Help centre"}
	require.NoError(t, store.CreateKnowledgeBase(ctx, s, ours))
	theirs := &types.KnowledgeBase{ID: nextID(), ProjectID: nextID(), Handle: "elsewhere"}
	require.NoError(t, store.CreateKnowledgeBase(ctx, s, theirs))
	require.NoError(t, svc.beforeCreate(ctx, &types.ProjectKnowledgeRegister{ProjectID: rev.ID, KnowledgeBaseID: ours.ID}))
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectKnowledgeRegister{ProjectID: rev.ID, KnowledgeBaseID: theirs.ID}),
		"the knowledge base must be one of this project's own")
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectKnowledgeRegister{ProjectID: rev.ID, KnowledgeBaseID: nextID()}),
		"the knowledge base must be one of this project's own")

	existing := &types.ProjectKnowledgeRegister{ProjectID: rev.ID}
	requireErrMessage(t,
		svc.beforeUpdate(ctx, &types.ProjectKnowledgeRegister{OwnerID: nextID()}, existing),
		"owner must be a member of this project")
	requireErrMessage(t,
		svc.beforeUpdate(ctx, &types.ProjectKnowledgeRegister{KnowledgeBaseID: theirs.ID}, existing),
		"the knowledge base must be one of this project's own")
	upd := &types.ProjectKnowledgeRegister{OwnerID: member, KnowledgeBaseID: ours.ID, Meta: types.ProjectKnowledgeRegisterMeta{Notes: "n"}}
	require.NoError(t, svc.beforeUpdate(ctx, upd, existing))
	require.Equal(t, "n", existing.Meta.Notes, "the meta is taken as sent")
}

func TestProjectRuntimeEnforcement_ReferencesAreTheVersionsOwn(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, member := seedGovernanceRevision(t, s)
	svc := &projectRuntimeEnforcement{store: s}

	sys := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, Handle: "notifier", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, sys))
	agentRef := resourceref.KindAgent + "/" + strconv.FormatUint(nextID(), 10)
	require.NoError(t, store.CreateProjectAiSystemEntry(ctx, s, &types.ProjectAiSystemEntry{
		ID: nextID(), ProjectAiSystemID: sys.ID, ResourceRef: agentRef, CreatedAt: time.Now(),
	}))
	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Title: "Disclosure", Meta: types.ProjectFriaScenarioMeta{AiSystemIDs: []uint64{sys.ID}}, CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))
	elsewhere := &types.ProjectAiSystem{ID: nextID(), ProjectID: nextID(), Handle: "other", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, elsewhere))

	// A new enforcement is a draft that blocks on stems; terms are trimmed and
	// kept once.
	draft := &types.ProjectRuntimeEnforcement{ProjectID: rev.ID, Meta: types.ProjectRuntimeEnforcementMeta{Terms: []string{" NHS number ", "nhs number", ""}}}
	require.NoError(t, svc.beforeCreate(ctx, draft))
	require.Equal(t, types.RuntimeEnforcementDraft, draft.Status)
	require.Equal(t, types.RuntimeEnforcementBlock, draft.Action)
	require.Equal(t, types.RuntimeEnforcementStem, draft.Matching)
	require.Equal(t, []string{"NHS number"}, draft.Meta.Terms)

	terms := types.ProjectRuntimeEnforcementMeta{Terms: []string{"NHS number"}}
	ok := &types.ProjectRuntimeEnforcement{ProjectID: rev.ID, Status: "active", AiSystemID: sys.ID, RiskScenarioID: scn.ID, ResourceRef: agentRef, OwnerID: member, Meta: terms}
	require.NoError(t, svc.beforeCreate(ctx, ok))

	// An active enforcement checks something: an agent, with terms.
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectRuntimeEnforcement{ProjectID: rev.ID, Status: "active", AiSystemID: sys.ID, Meta: terms}),
		"an active runtime enforcement needs the agent or chatbot it checks")
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectRuntimeEnforcement{ProjectID: rev.ID, Status: "active", AiSystemID: sys.ID, ResourceRef: agentRef}),
		"an active runtime enforcement needs something to check: a term, a pattern, a detector or a classifier")
	require.NoError(t, svc.beforeCreate(ctx, &types.ProjectRuntimeEnforcement{ProjectID: rev.ID, Status: "paused"}), "only active needs both")

	for msg, bad := range map[string]*types.ProjectRuntimeEnforcement{
		"a runtime enforcement's state, stage, kind, action, matching or detector is not one of the allowed values": {ProjectID: rev.ID, Status: "on"},
		"owner must be a member of this project":                            {ProjectID: rev.ID, OwnerID: nextID()},
		"the AI system must be one of this project's own":                   {ProjectID: rev.ID, AiSystemID: elsewhere.ID},
		"the risk scenario must be one of this project's own":               {ProjectID: rev.ID, RiskScenarioID: nextID()},
		"the checked agent or chatbot must be part of the chosen AI system": {ProjectID: rev.ID, ResourceRef: agentRef},
	} {
		requireErrMessage(t, svc.beforeCreate(ctx, bad), msg)
	}
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectRuntimeEnforcement{ProjectID: rev.ID, AiSystemID: sys.ID, ResourceRef: resourceref.KindAgent + "/1"}),
		"the checked agent or chatbot must be part of the chosen AI system")
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectRuntimeEnforcement{ProjectID: rev.ID, AiSystemID: sys.ID, ResourceRef: resourceref.KindComposeModule + "/1"}),
		"the checked agent or chatbot must be part of the chosen AI system")

	// What each stage and kind can do, and what each kind is given.
	for msg, bad := range map[string]*types.ProjectRuntimeEnforcement{
		"rephrase applies to replies only; redact is not possible on a tool call or with a classifier":              {ProjectID: rev.ID, Stage: "input", Action: "rephrase"},
		"a runtime enforcement's state, stage, kind, action, matching or detector is not one of the allowed values": {ProjectID: rev.ID, Kind: "pii", Meta: types.ProjectRuntimeEnforcementMeta{Detectors: []string{"passport"}}},
		"a pattern is not a valid regular expression":                                                               {ProjectID: rev.ID, Kind: "regex", Meta: types.ProjectRuntimeEnforcementMeta{Patterns: []string{"(unclosed"}}},
		"the classifier must be an LLM provider set up as a Llama Guard":                                            {ProjectID: rev.ID, Kind: "classifier", Meta: types.ProjectRuntimeEnforcementMeta{ClassifierProviderID: nextID()}},
	} {
		requireErrMessage(t, svc.beforeCreate(ctx, bad), msg)
	}
	for _, bad := range []*types.ProjectRuntimeEnforcement{
		{ProjectID: rev.ID, Stage: "toolCall", Action: "redact"},
		{ProjectID: rev.ID, Kind: "classifier", Action: "redact"},
	} {
		requireErrMessage(t, svc.beforeCreate(ctx, bad), "rephrase applies to replies only; redact is not possible on a tool call or with a classifier")
	}
	pii := &types.ProjectRuntimeEnforcement{ProjectID: rev.ID, Status: "active", Stage: "toolResult", Kind: "pii", Action: "redact",
		AiSystemID: sys.ID, ResourceRef: agentRef, Meta: types.ProjectRuntimeEnforcementMeta{Detectors: []string{"card", "email"}}}
	require.NoError(t, svc.beforeCreate(ctx, pii), "an active pii check needs only its detectors")
	plain := &types.ProjectRuntimeEnforcement{ProjectID: rev.ID}
	require.NoError(t, svc.beforeCreate(ctx, plain))
	require.Equal(t, types.RuntimeEnforcementStageOutput, plain.Stage, "a stage left out is the reply")
	require.Equal(t, types.RuntimeEnforcementKindTerms, plain.Kind, "a kind left out is a term list")

	existing := &types.ProjectRuntimeEnforcement{ProjectID: rev.ID}
	upd := &types.ProjectRuntimeEnforcement{Status: "paused", Meta: types.ProjectRuntimeEnforcementMeta{Terms: []string{"sort code"}}}
	require.NoError(t, svc.beforeUpdate(ctx, upd, existing))
	require.Equal(t, []string{"sort code"}, existing.Meta.Terms, "the meta is taken as sent")
}

// A reference going away is cleared from the enforcements that hold it; the
// enforcements stay, an active one left without an agent returns to draft, and
// those holding something else are left alone.
func TestProjectRuntimeEnforcement_ReferencesGoingAwayAreCleared(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)

	sys := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, Handle: "notifier", CreatedAt: time.Now()}
	other := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, Handle: "other", CreatedAt: time.Now()}
	agentRef := resourceref.KindAgent + "/" + strconv.FormatUint(nextID(), 10)
	chatRef := resourceref.KindChatbot + "/" + strconv.FormatUint(nextID(), 10)
	for _, g := range []*types.ProjectAiSystem{sys, other} {
		require.NoError(t, store.CreateProjectAiSystem(ctx, s, g))
		for _, ref := range []string{agentRef, chatRef} {
			require.NoError(t, store.CreateProjectAiSystemEntry(ctx, s, &types.ProjectAiSystemEntry{
				ID: nextID(), ProjectAiSystemID: g.ID, ResourceRef: ref, CreatedAt: time.Now(),
			}))
		}
	}
	scn := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, Title: "Disclosure", CreatedAt: time.Now()}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scn))

	enf := func(sysID uint64, ref string) *types.ProjectRuntimeEnforcement {
		e := &types.ProjectRuntimeEnforcement{
			ID: nextID(), ProjectID: rev.ID, Status: types.RuntimeEnforcementActive,
			AiSystemID: sysID, ResourceRef: ref, RiskScenarioID: scn.ID, CreatedAt: time.Now(),
			Meta: types.ProjectRuntimeEnforcementMeta{Terms: []string{"date of birth"}},
		}
		require.NoError(t, store.CreateProjectRuntimeEnforcement(ctx, s, e))
		return e
	}
	onAgent, onChat, onOther := enf(sys.ID, agentRef), enf(sys.ID, chatRef), enf(other.ID, agentRef)
	reload := func(e *types.ProjectRuntimeEnforcement) *types.ProjectRuntimeEnforcement {
		got, err := store.LookupProjectRuntimeEnforcementByID(ctx, s, e.ID)
		require.NoError(t, err)
		return got
	}

	sysSvc := &projectAiSystem{store: s, ac: allowRegisters{}}
	require.NoError(t, sysSvc.onMemberRemove(ctx, &projectAiSystemActionProps{}, sys.ID, agentRef))
	require.Empty(t, reload(onAgent).ResourceRef, "the removed agent is still checked")
	require.Equal(t, types.RuntimeEnforcementDraft, reload(onAgent).Status, "active while checking nothing")
	require.Equal(t, types.RuntimeEnforcementActive, reload(onChat).Status)
	require.Equal(t, sys.ID, reload(onAgent).AiSystemID)
	require.Equal(t, chatRef, reload(onChat).ResourceRef)
	require.Equal(t, agentRef, reload(onOther).ResourceRef, "another AI system's entry was cleared")

	require.NoError(t, sysSvc.beforeDelete(ctx, sys))
	got := reload(onChat)
	require.Zero(t, got.AiSystemID)
	require.Empty(t, got.ResourceRef)
	require.Nil(t, got.DeletedAt, "the enforcement went with its AI system")
	require.Equal(t, types.RuntimeEnforcementDraft, got.Status)
	require.Equal(t, other.ID, reload(onOther).AiSystemID)

	require.NoError(t, (&projectFriaScenario{store: s}).beforeDelete(ctx, scn))
	for _, e := range []*types.ProjectRuntimeEnforcement{onAgent, onChat, onOther} {
		require.Zero(t, reload(e).RiskScenarioID)
	}
	require.Equal(t, types.RuntimeEnforcementActive, reload(onOther).Status, "still checks its agent")

	// What is left saves again.
	svc := &projectRuntimeEnforcement{store: s}
	upd := reload(onChat)
	require.NoError(t, svc.beforeUpdate(ctx, upd, reload(onChat)))
}

// A run is checked only by the active enforcements with terms that name its
// agent, or the chatbot that started it, in the agent's own version.
func TestProjectRuntimeEnforcement_ActiveChecksOnlyTheNamedRun(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	other, _ := seedGovernanceRevision(t, s)

	agent := &types.Agent{ID: nextID(), ProjectID: rev.ID}
	chatbotID := nextID()
	agentRef := resourceref.KindAgent + "/" + strconv.FormatUint(agent.ID, 10)
	chatRef := resourceref.KindChatbot + "/" + strconv.FormatUint(chatbotID, 10)
	terms := types.ProjectRuntimeEnforcementMeta{Terms: []string{"date of birth"}}

	add := func(projectID uint64, status, ref string, meta types.ProjectRuntimeEnforcementMeta) uint64 {
		e := &types.ProjectRuntimeEnforcement{ID: nextID(), ProjectID: projectID, Status: status, ResourceRef: ref, Meta: meta, CreatedAt: time.Now()}
		require.NoError(t, store.CreateProjectRuntimeEnforcement(ctx, s, e))
		return e.ID
	}
	onAgent := add(rev.ID, types.RuntimeEnforcementActive, agentRef, terms)
	onChat := add(rev.ID, types.RuntimeEnforcementActive, chatRef, terms)
	add(rev.ID, types.RuntimeEnforcementDraft, agentRef, terms)
	add(rev.ID, types.RuntimeEnforcementPaused, agentRef, terms)
	add(rev.ID, types.RuntimeEnforcementActive, agentRef, types.ProjectRuntimeEnforcementMeta{})
	add(rev.ID, types.RuntimeEnforcementActive, resourceref.KindAgent+"/1", terms)
	add(other.ID, types.RuntimeEnforcementActive, agentRef, terms)

	ids := func(set types.ProjectRuntimeEnforcementSet) (out []uint64) {
		for _, e := range set {
			out = append(out, e.ID)
		}
		return out
	}
	svc := &projectRuntimeEnforcement{store: s}

	got, err := svc.Active(ctx, agent, 0)
	require.NoError(t, err)
	require.Equal(t, []uint64{onAgent}, ids(got))

	got, err = svc.Active(ctx, agent, chatbotID)
	require.NoError(t, err)
	require.ElementsMatch(t, []uint64{onAgent, onChat}, ids(got))

	got, err = svc.Active(ctx, &types.Agent{ID: nextID(), ProjectID: rev.ID}, 0)
	require.NoError(t, err)
	require.Empty(t, got, "another agent is checked")
}

// TestProjectRiskFramework_ScenarioReferences pins the handle contract between
// scenarios and frameworks: a scenario may name "rights" or a framework of its
// own project row, and a framework named by a scenario can be neither deleted
// nor renamed.
func TestProjectRiskFramework_ScenarioReferences(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	other, _ := seedGovernanceRevision(t, s)

	fwSvc := &projectRiskFramework{store: s}
	scSvc := &projectFriaScenario{store: s}

	requireErrMessage(t,
		fwSvc.beforeCreate(ctx, &types.ProjectRiskFramework{ProjectID: rev.ID, Handle: "rights"}),
		"handle 'rights' is reserved for the built-in fundamental rights framework")

	fw := &types.ProjectRiskFramework{ID: nextID(), ProjectID: rev.ID, Handle: "eu-safety", Name: "EU safety", CreatedAt: time.Now()}
	require.NoError(t, fwSvc.beforeCreate(ctx, fw))
	require.NoError(t, store.CreateProjectRiskFramework(ctx, s, fw))

	requireErrMessage(t,
		fwSvc.beforeCreate(ctx, &types.ProjectRiskFramework{ProjectID: rev.ID, Handle: "eu-safety"}),
		"handle not unique")

	scenario := func(projectID uint64, framework string) *types.ProjectFriaScenario {
		return &types.ProjectFriaScenario{ProjectID: projectID, Meta: types.ProjectFriaScenarioMeta{Framework: framework, Kind: "harm"}}
	}

	require.NoError(t, scSvc.beforeCreate(ctx, scenario(rev.ID, "")))
	require.NoError(t, scSvc.beforeCreate(ctx, scenario(rev.ID, "rights")))
	require.NoError(t, scSvc.beforeCreate(ctx, scenario(rev.ID, "eu-safety")))
	requireErrMessage(t, scSvc.beforeCreate(ctx, scenario(rev.ID, "nope")),
		"risk framework does not exist in this project")
	requireErrMessage(t, scSvc.beforeCreate(ctx, scenario(other.ID, "eu-safety")),
		"risk framework does not exist in this project")
	requireErrMessage(t, scSvc.beforeUpdate(ctx, scenario(0, "nope"), scenario(rev.ID, "")),
		"risk framework does not exist in this project")

	// Unused: rename and delete are both allowed.
	require.NoError(t, fwSvc.beforeUpdate(ctx, &types.ProjectRiskFramework{Handle: "eu-safety-2"}, fw))
	require.NoError(t, fwSvc.beforeDelete(ctx, fw))

	sc := scenario(rev.ID, "eu-safety")
	sc.ID, sc.CreatedAt = nextID(), time.Now()
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, sc))

	requireErrMessage(t, fwSvc.beforeDelete(ctx, fw), "risk framework is used by FRIA scenarios")
	requireErrMessage(t,
		fwSvc.beforeUpdate(ctx, &types.ProjectRiskFramework{Handle: "eu-safety-2"}, fw),
		"risk framework is used by FRIA scenarios")
	require.NoError(t, fwSvc.beforeUpdate(ctx, &types.ProjectRiskFramework{Handle: "eu-safety", Name: "Renamed"}, fw),
		"changing anything but the handle stays allowed")

	now := time.Now()
	sc.DeletedAt = &now
	require.NoError(t, store.UpdateProjectFriaScenario(ctx, s, sc))
	require.NoError(t, fwSvc.beforeDelete(ctx, fw), "a deleted scenario does not hold the framework")
}

// A published version's policies and risk stay as they were published: none
// of them is created, changed or deleted there.
func TestProjectContextIsWrittenOnlyOnADraft(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	rev.Status = types.ProjectStatusActive
	require.NoError(t, store.UpdateProject(ctx, s, rev))

	const locked = "the project is read-only — only draft projects can be modified; it has no open draft: the project owner creates a new revision in the console, and the change is made there"
	requireErrMessage(t, (&projectPolicy{store: s}).beforeCreate(ctx, &types.ProjectPolicy{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectPolicy{store: s}).guard(ctx, &types.ProjectPolicy{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectSensitiveData{store: s}).guard(ctx, &types.ProjectSensitiveData{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectKnowledgeRegister{store: s}).guard(ctx, &types.ProjectKnowledgeRegister{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectKnowledgeRegister{store: s}).beforeCreate(ctx, &types.ProjectKnowledgeRegister{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectRuntimeEnforcement{store: s}).guard(ctx, &types.ProjectRuntimeEnforcement{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectRuntimeEnforcement{store: s}).beforeCreate(ctx, &types.ProjectRuntimeEnforcement{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectFriaScenario{store: s}).guard(ctx, &types.ProjectFriaScenario{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectRiskFramework{store: s}).guard(ctx, &types.ProjectRiskFramework{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectDpia{store: s}).guard(ctx, &types.ProjectDpia{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectDpia{store: s}).beforeCreate(ctx, &types.ProjectDpia{ProjectID: rev.ID, Name: "X"}), locked)
}
