package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type permissiveKnowledgeBaseAccess struct{}

func (permissiveKnowledgeBaseAccess) CanCreateKnowledgeBase(context.Context) bool  { return true }
func (permissiveKnowledgeBaseAccess) CanSearchKnowledgeBases(context.Context) bool { return true }
func (permissiveKnowledgeBaseAccess) CanReadKnowledgeBase(context.Context, *types.KnowledgeBase) bool {
	return true
}
func (permissiveKnowledgeBaseAccess) CanUpdateKnowledgeBase(context.Context, *types.KnowledgeBase) bool {
	return true
}
func (permissiveKnowledgeBaseAccess) CanDeleteKnowledgeBase(context.Context, *types.KnowledgeBase) bool {
	return true
}

// TL;DR: a knowledge base belongs to a project: listed per project, its handle
// unique within one, writable only while that project is a draft.
func TestKnowledgeBase_ProjectScoped(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &knowledgeBase{store: s, ac: permissiveKnowledgeBaseAccess{}}

	one := seedAgentProject(t, s, types.ProjectStatusDraft)
	two := &types.Project{ID: nextID(), Handle: fmt.Sprintf("kb-two-%d", nextID()), Status: types.ProjectStatusDraft}
	require.NoError(t, store.CreateProject(ctx, s, two))
	live := seedAgentProject(t, s, types.ProjectStatusActive)

	kb := func(projectID uint64, handle string) *types.KnowledgeBase {
		return &types.KnowledgeBase{
			ProjectID: projectID,
			Handle:    handle,
			Title:     "Handbook",
			Context: &types.KnowledgeBaseContext{Namespaces: []types.KnowledgeBaseNamespaceContext{
				{NamespaceID: 11, ModuleIDs: types.KnowledgeBaseIDList{21, 22}},
			}},
		}
	}

	inOne, err := svc.Create(ctx, kb(one.ID, "handbook"))
	require.NoError(t, err)

	t.Run("the same handle in another project is fine", func(t *testing.T) {
		_, err := svc.Create(ctx, kb(two.ID, "handbook"))
		require.NoError(t, err)
	})

	t.Run("the same handle twice in one project is refused", func(t *testing.T) {
		_, err := svc.Create(ctx, kb(one.ID, "HANDBOOK"))
		require.Error(t, err)
		require.Contains(t, err.Error(), "not unique")
	})

	t.Run("a project lists only its own", func(t *testing.T) {
		set, _, err := svc.Search(ctx, types.KnowledgeBaseFilter{ProjectID: one.ID})
		require.NoError(t, err)
		require.Len(t, set, 1)
		require.Equal(t, inOne.ID, set[0].ID)
		require.Equal(t, types.KnowledgeBaseIDList{21, 22}, set[0].Context.Namespaces[0].ModuleIDs)
	})

	t.Run("a non-draft project refuses a new one", func(t *testing.T) {
		_, err := svc.Create(ctx, kb(live.ID, "live_kb"))
		require.ErrorContains(t, err, "only draft projects can be modified")
	})

	t.Run("a malformed handle is refused", func(t *testing.T) {
		_, err := svc.Create(ctx, kb(one.ID, "not a handle!"))
		require.ErrorContains(t, err, "invalid handle")
	})

	t.Run("update keeps the owning project", func(t *testing.T) {
		upd := inOne.Clone()
		upd.ProjectID = two.ID
		upd.Title = "Renamed"
		res, err := svc.Update(ctx, upd)
		require.NoError(t, err)
		require.Equal(t, one.ID, res.ProjectID)
		require.Equal(t, "Renamed", res.Title)
	})
}

func (permissiveKnowledgeBaseAccess) CanBuildInProject(context.Context, uint64) bool { return true }
