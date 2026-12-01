package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/types"
)

// startOnlyAccess may start conversations and nothing else: an end-user role
// given "use" on an agent.
type startOnlyAccess struct{}

func (startOnlyAccess) CanCreateAiConversation(context.Context) bool   { return true }
func (startOnlyAccess) CanBuildInProject(context.Context, uint64) bool { return false }
func (startOnlyAccess) CanReadInProject(context.Context, uint64) bool  { return false }
func (startOnlyAccess) CanSearchAiConversations(context.Context) bool  { return false }
func (startOnlyAccess) CanReadAiConversation(context.Context, *types.AiConversation) bool {
	return false
}
func (startOnlyAccess) CanUpdateAiConversation(context.Context, *types.AiConversation) bool {
	return false
}
func (startOnlyAccess) CanDeleteAiConversation(context.Context, *types.AiConversation) bool {
	return false
}

// TL;DR: a conversation is its starter's — they read, continue and list it,
// nobody else without the permission does.
// Example: an applicant allowed to start conversations with the help agent
// could not read the one they had just started, so every answer failed with
// "conversation not found"; a conversation did not even record who started it.
func TestAiConversation_StarterHoldsIt(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &aiConversation{store: s, ac: startOnlyAccess{}}

	as := func(id uint64) context.Context { return a.SetIdentityToContext(ctx, a.Authenticated(id)) }
	vesna, tina := as(101), as(102)

	conv, err := svc.Create(vesna, &types.AiConversation{AgentID: 7})
	require.NoError(t, err)
	require.Equal(t, uint64(101), conv.CreatedBy, "the starter is recorded")

	t.Run("the starter reads and continues it", func(t *testing.T) {
		got, err := svc.FindByID(vesna, conv.ID)
		require.NoError(t, err)
		got.Messages = types.AiConversationMessages{{Role: "user", Content: "When does the round close?"}}
		got.UpdatedBy = 0
		_, err = svc.Update(vesna, got)
		require.NoError(t, err)

		stored, err := svc.FindByID(vesna, conv.ID)
		require.NoError(t, err)
		require.Equal(t, uint64(101), stored.UpdatedBy, "the update records who made it")
	})

	t.Run("someone else cannot read or continue it", func(t *testing.T) {
		_, err := svc.FindByID(tina, conv.ID)
		require.Error(t, err)
		_, err = svc.Update(tina, &types.AiConversation{ID: conv.ID})
		require.Error(t, err)
	})

	t.Run("a missing conversation reads as not allowed to a stranger", func(t *testing.T) {
		_, err := svc.FindByID(tina, nextID())
		require.Error(t, err)
	})

	t.Run("without search, each lists only their own", func(t *testing.T) {
		_, err := svc.Create(tina, &types.AiConversation{AgentID: 7})
		require.NoError(t, err)

		mine, _, err := svc.Search(vesna, types.AiConversationFilter{})
		require.NoError(t, err)
		require.Len(t, mine, 1)
		require.Equal(t, conv.ID, mine[0].ID)
	})
}

// builderAccess builds in project 1 and may not start conversations otherwise.
type builderAccess struct{ startOnlyAccess }

func (builderAccess) CanCreateAiConversation(context.Context) bool { return false }
func (builderAccess) CanBuildInProject(_ context.Context, projectID uint64) bool {
	return projectID == 1
}

// TL;DR: a project's builders run its agents without the conversation permission.
// Example: a builder created an agent and system_project_agent_exec refused it
// with "not allowed to create AI conversations", so the agent went untested.
func TestAiConversation_BuildersRunTheirProjectsAgents(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &aiConversation{store: s, ac: builderAccess{}}
	ctx = a.SetIdentityToContext(ctx, a.Authenticated(101))

	conv, err := svc.Create(ctx, &types.AiConversation{AgentID: 7, ProjectID: 1})
	require.NoError(t, err)
	require.Equal(t, uint64(1), conv.ProjectID)

	_, err = svc.Create(ctx, &types.AiConversation{AgentID: 8, ProjectID: 2})
	require.Error(t, err, "another project's agent")

	_, err = svc.Create(ctx, &types.AiConversation{AgentID: 9})
	require.Error(t, err, "an agent in no project")
}

// memberAccess reads project 1 and builds nowhere.
type memberAccess struct{ startOnlyAccess }

func (memberAccess) CanCreateAiConversation(context.Context) bool { return false }
func (memberAccess) CanReadInProject(_ context.Context, projectID uint64) bool {
	return projectID == 1
}

// TL;DR: every member of a project runs its agents, not only its builders.
// Example: a governance owner reviewing the project's AI system was refused
// with "not allowed to create AI conversations" when they tried its agent.
func TestAiConversation_MembersRunTheirProjectsAgents(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &aiConversation{store: s, ac: memberAccess{}}
	ctx = a.SetIdentityToContext(ctx, a.Authenticated(102))

	_, err := svc.Create(ctx, &types.AiConversation{AgentID: 7, ProjectID: 1})
	require.NoError(t, err)

	_, err = svc.Create(ctx, &types.AiConversation{AgentID: 8, ProjectID: 2})
	require.Error(t, err, "another project's agent")

	_, err = svc.Create(ctx, &types.AiConversation{AgentID: 9})
	require.Error(t, err, "an agent in no project")
}

// searchAccess may search every conversation: an administrator.
type searchAccess struct{ startOnlyAccess }

func (searchAccess) CanSearchAiConversations(context.Context) bool { return true }
func (searchAccess) CanReadAiConversation(context.Context, *types.AiConversation) bool {
	return true
}

// TL;DR: a person's own history is the conversations they started, even for
// someone allowed to search everybody's.
// Example: an administrator's Assistant history listed the website visitors'
// conversations with the site's agent and other people's chats.
func TestAiConversation_OwnHistoryForASearcher(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &aiConversation{store: s, ac: searchAccess{}}

	as := func(id uint64) context.Context { return a.SetIdentityToContext(ctx, a.Authenticated(id)) }
	admin, visitor := as(101), as(102)
	agentID := nextID()

	mine, err := svc.Create(admin, &types.AiConversation{AgentID: agentID})
	require.NoError(t, err)
	_, err = svc.Create(visitor, &types.AiConversation{AgentID: agentID})
	require.NoError(t, err)

	all, _, err := svc.Search(admin, types.AiConversationFilter{AgentID: agentID})
	require.NoError(t, err)
	require.Len(t, all, 2, "the agent's whole history, for its review")

	own, _, err := svc.Search(admin, types.AiConversationFilter{AgentID: agentID, CreatedBy: 101})
	require.NoError(t, err)
	require.Len(t, own, 1)
	require.Equal(t, mine.ID, own[0].ID)
}

// TL;DR: an agent's History narrows by who started a conversation, when, and
// its title, and lists who has started one.
func TestAiConversation_HistoryFilters(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &aiConversation{store: s, ac: searchAccess{}}

	as := func(id uint64) context.Context { return a.SetIdentityToContext(ctx, a.Authenticated(id)) }
	admin, visitor := as(101), as(102)
	agentID := nextID()

	_, err := svc.Create(admin, &types.AiConversation{AgentID: agentID, Title: "Black Lotus price check"})
	require.NoError(t, err)
	_, err = svc.Create(visitor, &types.AiConversation{AgentID: agentID, Title: "Summarise a card"})
	require.NoError(t, err)

	count := func(f types.AiConversationFilter) int {
		f.AgentID = agentID
		set, _, err := svc.Search(admin, f)
		require.NoError(t, err)
		return len(set)
	}

	t.Run("by who started it", func(t *testing.T) {
		require.Equal(t, 1, count(types.AiConversationFilter{CreatedBy: 102}))
	})

	t.Run("by when it started", func(t *testing.T) {
		hourAgo, inAnHour := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
		require.Equal(t, 2, count(types.AiConversationFilter{CreatedFrom: &hourAgo}))
		require.Equal(t, 0, count(types.AiConversationFilter{CreatedFrom: &inAnHour}))
	})

	t.Run("by its title", func(t *testing.T) {
		require.Equal(t, 1, count(types.AiConversationFilter{Query: "lotus"}))
		require.Equal(t, 0, count(types.AiConversationFilter{Query: "nowhere"}))
	})

	t.Run("who started one", func(t *testing.T) {
		_, err := svc.Create(as(103), &types.AiConversation{AgentID: nextID()})
		require.NoError(t, err, "another agent's starter")

		ids, err := svc.Starters(admin, agentID)
		require.NoError(t, err)
		require.Equal(t, []uint64{101, 102}, ids)

		own := &aiConversation{store: s, ac: startOnlyAccess{}}
		ids, err = own.Starters(visitor, agentID)
		require.NoError(t, err)
		require.Equal(t, []uint64{102}, ids, "without search, only yourself")
	})
}

// TL;DR: a title written after a run fills an empty title only, and touches
// nothing else in the conversation.
// Example: the title of a stopped run is written a moment after the run saved;
// a turn saved in between must keep its messages.
func TestAiConversation_SetTitleFillsAnEmptyTitle(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &aiConversation{store: s, ac: searchAccess{}}
	me := a.SetIdentityToContext(ctx, a.Authenticated(101))

	conv, err := svc.Create(me, &types.AiConversation{AgentID: nextID(), Messages: types.AiConversationMessages{{Role: "user", Content: "hi"}}})
	require.NoError(t, err)

	require.NoError(t, svc.SetTitle(ctx, conv.ID, "Greeting"))
	require.NoError(t, svc.SetTitle(ctx, conv.ID, "Something else"))

	got, err := svc.FindByID(me, conv.ID)
	require.NoError(t, err)
	require.Equal(t, "Greeting", got.Title, "a named conversation keeps its name")
	require.Len(t, got.Messages, 1)
}

// adminAccess reads, updates and deletes every conversation: the admin role.
type adminAccess struct{ searchAccess }

func (adminAccess) CanReadAiConversation(context.Context, *types.AiConversation) bool   { return true }
func (adminAccess) CanUpdateAiConversation(context.Context, *types.AiConversation) bool { return true }

// TL;DR: only a conversation's starter adds turns to it, whatever anyone
// else's roles allow; they may still read it.
// Example: an administrator opened a colleague's conversation from the agent's
// History and could ask in it, so the colleague's history held a question they
// never wrote.
func TestAiConversation_OnlyTheStarterContinues(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &aiConversation{store: s, ac: adminAccess{}}

	as := func(id uint64) context.Context { return a.SetIdentityToContext(ctx, a.Authenticated(id)) }
	colleague, admin := as(101), as(102)

	conv, err := svc.Create(colleague, &types.AiConversation{AgentID: nextID()})
	require.NoError(t, err)

	require.NoError(t, svc.Continuable(colleague, conv.ID))
	require.Error(t, svc.Continuable(admin, conv.ID), "the admin's roles do not make it theirs")
	require.Error(t, svc.Continuable(admin, nextID()), "a missing conversation is refused alike")

	_, err = svc.FindByID(admin, conv.ID)
	require.NoError(t, err, "the admin still reads it")
}
