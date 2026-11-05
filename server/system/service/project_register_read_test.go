package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// allowRegisters lets every register operation through.
type allowRegisters struct{}

func (allowRegisters) CanEditSectionInProject(context.Context, uint64, ...string) bool { return true }

func (allowRegisters) CanCreateProjectPolicy(context.Context) bool                       { return true }
func (allowRegisters) CanSearchProjectPolicys(context.Context) bool                      { return true }
func (allowRegisters) CanReadProjectPolicy(context.Context, *types.ProjectPolicy) bool   { return true }
func (allowRegisters) CanUpdateProjectPolicy(context.Context, *types.ProjectPolicy) bool { return true }
func (allowRegisters) CanDeleteProjectPolicy(context.Context, *types.ProjectPolicy) bool { return true }
func (allowRegisters) CanCreateProjectDpia(context.Context) bool                         { return true }
func (allowRegisters) CanSearchProjectDpias(context.Context) bool                        { return true }
func (allowRegisters) CanReadProjectDpia(context.Context, *types.ProjectDpia) bool       { return true }
func (allowRegisters) CanUpdateProjectDpia(context.Context, *types.ProjectDpia) bool     { return true }
func (allowRegisters) CanDeleteProjectDpia(context.Context, *types.ProjectDpia) bool     { return true }
func (allowRegisters) CanCreateProjectAiSystem(context.Context) bool                     { return true }
func (allowRegisters) CanSearchProjectAiSystems(context.Context) bool                    { return true }
func (allowRegisters) CanReadProjectAiSystem(context.Context, *types.ProjectAiSystem) bool {
	return true
}
func (allowRegisters) CanUpdateProjectAiSystem(context.Context, *types.ProjectAiSystem) bool {
	return true
}
func (allowRegisters) CanDeleteProjectAiSystem(context.Context, *types.ProjectAiSystem) bool {
	return true
}
func (allowRegisters) CanManageResourcesOnProjectAiSystem(context.Context, *types.ProjectAiSystem) bool {
	return true
}
func (allowRegisters) CanCreateProjectFriaScenario(context.Context) bool  { return true }
func (allowRegisters) CanSearchProjectFriaScenarios(context.Context) bool { return true }
func (allowRegisters) CanReadProjectFriaScenario(context.Context, *types.ProjectFriaScenario) bool {
	return true
}
func (allowRegisters) CanUpdateProjectFriaScenario(context.Context, *types.ProjectFriaScenario) bool {
	return true
}
func (allowRegisters) CanDeleteProjectFriaScenario(context.Context, *types.ProjectFriaScenario) bool {
	return true
}
func (allowRegisters) CanCreateProjectKnowledgeRegister(context.Context) bool  { return true }
func (allowRegisters) CanSearchProjectKnowledgeRegisters(context.Context) bool { return true }
func (allowRegisters) CanReadProjectKnowledgeRegister(context.Context, *types.ProjectKnowledgeRegister) bool {
	return true
}
func (allowRegisters) CanUpdateProjectKnowledgeRegister(context.Context, *types.ProjectKnowledgeRegister) bool {
	return true
}
func (allowRegisters) CanDeleteProjectKnowledgeRegister(context.Context, *types.ProjectKnowledgeRegister) bool {
	return true
}
func (allowRegisters) CanCreateProjectRiskFramework(context.Context) bool  { return true }
func (allowRegisters) CanSearchProjectRiskFrameworks(context.Context) bool { return true }
func (allowRegisters) CanReadProjectRiskFramework(context.Context, *types.ProjectRiskFramework) bool {
	return true
}
func (allowRegisters) CanUpdateProjectRiskFramework(context.Context, *types.ProjectRiskFramework) bool {
	return true
}
func (allowRegisters) CanDeleteProjectRiskFramework(context.Context, *types.ProjectRiskFramework) bool {
	return true
}
func (allowRegisters) CanCreateProjectSensitiveData(context.Context) bool  { return true }
func (allowRegisters) CanSearchProjectSensitiveDatas(context.Context) bool { return true }
func (allowRegisters) CanReadProjectSensitiveData(context.Context, *types.ProjectSensitiveData) bool {
	return true
}
func (allowRegisters) CanUpdateProjectSensitiveData(context.Context, *types.ProjectSensitiveData) bool {
	return true
}
func (allowRegisters) CanDeleteProjectSensitiveData(context.Context, *types.ProjectSensitiveData) bool {
	return true
}

// A published version's register entries open one by one, as they list;
// only writing to them is locked.
func TestProjectRegisterEntryOfAPublishedVersionReads(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	rev.Status = types.ProjectStatusActive
	require.NoError(t, store.UpdateProject(ctx, s, rev))

	ac := allowRegisters{}
	now := time.Now()
	const locked = "the project is read-only — only draft projects can be modified; it has no open draft: the project owner creates a new revision in the console, and the change is made there"

	policy := &types.ProjectPolicy{ID: nextID(), ProjectID: rev.ID, CreatedAt: now}
	require.NoError(t, store.CreateProjectPolicy(ctx, s, policy))
	policies := &projectPolicy{store: s, ac: ac}
	_, err := policies.FindByID(ctx, policy.ID)
	require.NoError(t, err, "policy")
	requireErrMessage(t, policies.guard(ctx, policy), locked)

	data := &types.ProjectSensitiveData{ID: nextID(), ProjectID: rev.ID, CreatedAt: now}
	require.NoError(t, store.CreateProjectSensitiveData(ctx, s, data))
	_, err = (&projectSensitiveData{store: s, ac: ac}).FindByID(ctx, data.ID)
	require.NoError(t, err, "sensitive data")

	dpia := &types.ProjectDpia{ID: nextID(), ProjectID: rev.ID, CreatedAt: now}
	require.NoError(t, store.CreateProjectDpia(ctx, s, dpia))
	_, err = (&projectDpia{store: s, ac: ac}).FindByID(ctx, dpia.ID)
	require.NoError(t, err, "DPIA")

	scenario := &types.ProjectFriaScenario{ID: nextID(), ProjectID: rev.ID, CreatedAt: now}
	require.NoError(t, store.CreateProjectFriaScenario(ctx, s, scenario))
	_, err = (&projectFriaScenario{store: s, ac: ac}).FindByID(ctx, scenario.ID)
	require.NoError(t, err, "risk scenario")

	framework := &types.ProjectRiskFramework{ID: nextID(), ProjectID: rev.ID, CreatedAt: now}
	require.NoError(t, store.CreateProjectRiskFramework(ctx, s, framework))
	_, err = (&projectRiskFramework{store: s, ac: ac}).FindByID(ctx, framework.ID)
	require.NoError(t, err, "risk framework")

	knowledge := &types.ProjectKnowledgeRegister{ID: nextID(), ProjectID: rev.ID, CreatedAt: now}
	require.NoError(t, store.CreateProjectKnowledgeRegister(ctx, s, knowledge))
	_, err = (&projectKnowledgeRegister{store: s, ac: ac}).FindByID(ctx, knowledge.ID)
	require.NoError(t, err, "knowledge register")

	_, err = (&projectAiSystem{store: s, ac: ac}).FindByID(ctx, seedAiSystem(t, s, rev.ID).ID)
	require.NoError(t, err, "AI system")
}
