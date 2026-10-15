package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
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

func TestProjectPersonalDataGroup_NeedsAProjectAndTakesTheMetaAsSent(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectPersonalDataGroup{store: s}

	requireErrMessage(t, svc.beforeCreate(ctx, &types.ProjectPersonalDataGroup{}), "project is required")
	g := &types.ProjectPersonalDataGroup{ProjectID: rev.ID}
	require.NoError(t, svc.beforeCreate(ctx, g))
	require.Equal(t, rev.TenantID, g.TenantID, "the tenant is the project's")

	existing := &types.ProjectPersonalDataGroup{ProjectID: rev.ID, Meta: types.ProjectPersonalDataGroupMeta{
		Picks:    []types.ProjectPersonalDataGroupPick{{ModuleID: "1", Fields: []string{"email"}}},
		Purposes: []types.ProjectPersonalDataGroupPurpose{{ID: "p1", Basis: "consent"}},
	}}
	upd := &types.ProjectPersonalDataGroup{Meta: types.ProjectPersonalDataGroupMeta{
		Purposes: []types.ProjectPersonalDataGroupPurpose{{ID: "p2", Basis: "contract"}},
	}}
	require.NoError(t, svc.beforeUpdate(ctx, upd, existing))
	require.Empty(t, existing.Meta.Picks, "an emptied list clears")
	require.Equal(t, "p2", existing.Meta.Purposes[0].ID, "the meta is taken as sent")
}

// TestProjectFieldClassification_ClassifiesOneFieldOfTheProjectsOwnModules
// pins the hooks: a level from the vocabulary, a field of a module in the
// project's namespace, and one live classification per field.
func TestProjectFieldClassification_ClassifiesOneFieldOfTheProjectsOwnModules(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	rev.TenantID = nextID()
	rev.Config.NamespaceID = nextID()
	require.NoError(t, store.UpdateProject(ctx, s, rev))
	svc := &projectFieldClassification{store: s}

	orders := seedCloneModule(t, s, rev.ID, rev.Config.NamespaceID, "orders", "Orders")
	foreign := seedCloneModule(t, s, nextID(), nextID(), "elsewhere", "Elsewhere")
	for _, m := range []*composeTypes.Module{orders, foreign} {
		require.NoError(t, store.CreateComposeModuleField(ctx, s, &composeTypes.ModuleField{
			ID: nextID(), NamespaceID: m.NamespaceID, ModuleID: m.ID, Kind: "Email", Name: "email", CreatedAt: time.Now(),
		}))
	}

	const (
		invalidLevel = "level must be public, internal, confidential or restricted"
		notInProject = "the field must be one of this project's own modules' fields"
	)
	requireErrMessage(t, svc.beforeCreate(ctx, &types.ProjectFieldClassification{Level: "public"}), "project is required")
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectFieldClassification{ProjectID: rev.ID, ModuleID: orders.ID, FieldName: "email", Level: "secret"}),
		invalidLevel)
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectFieldClassification{ProjectID: rev.ID, ModuleID: foreign.ID, FieldName: "email", Level: "public"}),
		notInProject)
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectFieldClassification{ProjectID: rev.ID, ModuleID: orders.ID, FieldName: "phone", Level: "public"}),
		notInProject)

	ok := &types.ProjectFieldClassification{ProjectID: rev.ID, ModuleID: orders.ID, FieldName: "email", Level: "confidential"}
	require.NoError(t, svc.beforeCreate(ctx, ok))
	require.Equal(t, rev.TenantID, ok.TenantID, "the tenant is the project's")

	ok.ID = nextID()
	require.NoError(t, store.CreateProjectFieldClassification(ctx, s, ok))
	requireErrMessage(t,
		svc.beforeCreate(ctx, &types.ProjectFieldClassification{ProjectID: rev.ID, ModuleID: orders.ID, FieldName: "email", Level: "public"}),
		"this field is already classified; change its level instead")

	now := time.Now()
	ok.DeletedAt = &now
	require.NoError(t, store.UpdateProjectFieldClassification(ctx, s, ok))
	require.NoError(t,
		svc.beforeCreate(ctx, &types.ProjectFieldClassification{ProjectID: rev.ID, ModuleID: orders.ID, FieldName: "email", Level: "public"}),
		"a deleted classification leaves the field unclassified")

	requireErrMessage(t, svc.beforeUpdate(ctx, &types.ProjectFieldClassification{Level: "top-secret"}, ok), invalidLevel)
	require.NoError(t, svc.beforeUpdate(ctx, &types.ProjectFieldClassification{Level: "restricted"}, ok))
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

	const locked = "the project is read-only — only draft projects can be modified"
	requireErrMessage(t, (&projectPolicy{store: s}).beforeCreate(ctx, &types.ProjectPolicy{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectPolicy{store: s}).guard(ctx, &types.ProjectPolicy{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectSensitiveData{store: s}).guard(ctx, &types.ProjectSensitiveData{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectKnowledgeRegister{store: s}).guard(ctx, &types.ProjectKnowledgeRegister{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectKnowledgeRegister{store: s}).beforeCreate(ctx, &types.ProjectKnowledgeRegister{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectPersonalDataGroup{store: s}).guard(ctx, &types.ProjectPersonalDataGroup{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectPersonalDataGroup{store: s}).beforeCreate(ctx, &types.ProjectPersonalDataGroup{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectFieldClassification{store: s}).guard(ctx, &types.ProjectFieldClassification{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectFieldClassification{store: s}).beforeCreate(ctx, &types.ProjectFieldClassification{ProjectID: rev.ID, Level: "public"}), locked)
	requireErrMessage(t, (&projectFriaScenario{store: s}).guard(ctx, &types.ProjectFriaScenario{ProjectID: rev.ID}), locked)
	requireErrMessage(t, (&projectRiskFramework{store: s}).guard(ctx, &types.ProjectRiskFramework{ProjectID: rev.ID}), locked)
}
