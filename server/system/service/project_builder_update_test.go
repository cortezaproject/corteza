package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// Update access the way a project builder holds it: on the items of their
// own project, and nothing else
type (
	builderAgentAccess struct {
		permissiveAgentAccess
		projectID uint64
	}
	builderChatbotAccess struct {
		permissiveChatbotAccess
		projectID uint64
	}
	builderKnowledgeBaseAccess struct {
		permissiveKnowledgeBaseAccess
		projectID uint64
	}
)

func (a builderAgentAccess) CanUpdateAgent(_ context.Context, r *types.Agent) bool {
	return r.ProjectID == a.projectID
}

func (a builderChatbotAccess) CanUpdateChatbot(_ context.Context, r *types.Chatbot) bool {
	return r.ProjectID == a.projectID
}

func (a builderKnowledgeBaseAccess) CanUpdateKnowledgeBase(_ context.Context, r *types.KnowledgeBase) bool {
	return r.ProjectID == a.projectID
}

// TL;DR: a builder saves an agent, chatbot or knowledge base of their project
// through an update that does not carry the project, as the REST update does,
// and is refused one of another project.
func TestProjectBuilderUpdatesBuildItems(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	ours := seedAgentProject(t, s, types.ProjectStatusDraft)
	theirs := seedAgentProject(t, s, types.ProjectStatusDraft)

	t.Run("agent", func(t *testing.T) {
		svc := &agent{store: s, ac: permissiveAgentAccess{}}
		mine, err := svc.Create(ctx, &types.Agent{ProjectID: ours.ID, Handle: "builder_agent", Meta: types.AgentMeta{Short: "Agent"}})
		require.NoError(t, err)
		other, err := svc.Create(ctx, &types.Agent{ProjectID: theirs.ID, Handle: "other_agent", Meta: types.AgentMeta{Short: "Agent"}})
		require.NoError(t, err)

		svc.ac = builderAgentAccess{projectID: ours.ID}
		upd := *mine
		upd.ProjectID = 0
		upd.Meta.Short = "Renamed"
		res, err := svc.Update(ctx, &upd)
		require.NoError(t, err, "a builder saves their project's agent")
		require.Equal(t, ours.ID, res.ProjectID)

		upd = *other
		upd.ProjectID = 0
		_, err = svc.Update(ctx, &upd)
		require.Error(t, err, "but not another project's")
	})

	t.Run("chatbot", func(t *testing.T) {
		svc := &chatbot{store: s, ac: permissiveChatbotAccess{}}
		mine, err := svc.Create(ctx, &types.Chatbot{ProjectID: ours.ID, Handle: "builder_bot", Name: "Bot"})
		require.NoError(t, err)
		other, err := svc.Create(ctx, &types.Chatbot{ProjectID: theirs.ID, Handle: "other_bot", Name: "Bot"})
		require.NoError(t, err)

		svc.ac = builderChatbotAccess{projectID: ours.ID}
		upd := *mine
		upd.ProjectID = 0
		upd.Name = "Renamed"
		res, err := svc.Update(ctx, &upd)
		require.NoError(t, err, "a builder saves their project's chatbot")
		require.Equal(t, ours.ID, res.ProjectID)

		upd = *other
		upd.ProjectID = 0
		_, err = svc.Update(ctx, &upd)
		require.Error(t, err, "but not another project's")
	})

	t.Run("knowledge base", func(t *testing.T) {
		svc := &knowledgeBase{store: s, ac: permissiveKnowledgeBaseAccess{}}
		mine, err := svc.Create(ctx, &types.KnowledgeBase{ProjectID: ours.ID, Handle: "builder_kb", Title: "Handbook"})
		require.NoError(t, err)
		other, err := svc.Create(ctx, &types.KnowledgeBase{ProjectID: theirs.ID, Handle: "other_kb", Title: "Handbook"})
		require.NoError(t, err)

		svc.ac = builderKnowledgeBaseAccess{projectID: ours.ID}
		upd := *mine
		upd.ProjectID = 0
		upd.Title = "Renamed"
		res, err := svc.Update(ctx, &upd)
		require.NoError(t, err, "a builder saves their project's knowledge base")
		require.Equal(t, ours.ID, res.ProjectID)

		upd = *other
		upd.ProjectID = 0
		_, err = svc.Update(ctx, &upd)
		require.Error(t, err, "but not another project's")
	})
}
