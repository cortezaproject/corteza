package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/objstore/plain"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type permissiveChatbotAccess struct{}

func (permissiveChatbotAccess) CanCreateChatbot(context.Context) bool                 { return true }
func (permissiveChatbotAccess) CanSearchChatbots(context.Context) bool                { return true }
func (permissiveChatbotAccess) CanReadChatbot(context.Context, *types.Chatbot) bool   { return true }
func (permissiveChatbotAccess) CanUpdateChatbot(context.Context, *types.Chatbot) bool { return true }
func (permissiveChatbotAccess) CanDeleteChatbot(context.Context, *types.Chatbot) bool { return true }

func seedChatbot(t *testing.T, s store.Storer, projectID uint64) *types.Chatbot {
	t.Helper()

	id := nextID()
	c := &types.Chatbot{
		ID:        id,
		ProjectID: projectID,
		Handle:    fmt.Sprintf("seeded_%d", id),
		Name:      "Seeded",
		WidgetKey: fmt.Sprintf("key-%d", id),
		CreatedAt: *now(),
	}
	require.NoError(t, store.CreateChatbot(context.Background(), s, c))
	return c
}

func tinyPNG(t *testing.T) []byte {
	t.Helper()

	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 1, 1))))
	return buf.Bytes()
}

// TL;DR: creating a chatbot, rotating its widget key and uploading its assets
// all honour the project draft lock; create also checks the handle format.
func TestChatbotWrites_Guards(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &chatbot{store: s, ac: permissiveChatbotAccess{}}

	draft := seedAgentProject(t, s, types.ProjectStatusDraft)
	live := seedAgentProject(t, s, types.ProjectStatusActive)
	old := seedAgentProject(t, s, types.ProjectStatusDeprecated)

	named := func(projectID uint64, handle string) *types.Chatbot {
		return &types.Chatbot{ProjectID: projectID, Handle: handle, Name: "Bot"}
	}

	t.Run("a draft project accepts a new chatbot", func(t *testing.T) {
		res, err := svc.Create(ctx, named(draft.ID, "draft_bot"))
		require.NoError(t, err)
		require.NotZero(t, res.ID)
		require.NotEmpty(t, res.WidgetKey)
	})

	for _, p := range []*types.Project{live, old} {
		t.Run(fmt.Sprintf("a %s project refuses a new chatbot", p.Status), func(t *testing.T) {
			_, err := svc.Create(ctx, named(p.ID, "locked_bot"))
			require.ErrorContains(t, err, "only draft projects can be modified")

			set, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{ProjectID: p.ID})
			require.NoError(t, err)
			require.Empty(t, set)
		})
	}

	t.Run("a malformed handle is refused", func(t *testing.T) {
		_, err := svc.Create(ctx, named(draft.ID, "not a handle!"))
		require.ErrorContains(t, err, "invalid handle")
	})

	t.Run("an empty handle is accepted", func(t *testing.T) {
		_, err := svc.Create(ctx, named(draft.ID, ""))
		require.NoError(t, err)
	})

	t.Run("a draft chatbot's widget key can be regenerated", func(t *testing.T) {
		c := seedChatbot(t, s, draft.ID)
		res, err := svc.RegenerateWidgetKey(ctx, c.ID)
		require.NoError(t, err)
		require.NotEqual(t, c.WidgetKey, res.WidgetKey)
	})

	t.Run("a published chatbot's widget key is not regenerated", func(t *testing.T) {
		c := seedChatbot(t, s, live.ID)
		_, err := svc.RegenerateWidgetKey(ctx, c.ID)
		require.ErrorContains(t, err, "only draft projects can be modified")

		got, err := store.LookupChatbotByID(ctx, s, c.ID)
		require.NoError(t, err)
		require.Equal(t, c.WidgetKey, got.WidgetKey)
	})

	files, err := plain.NewWithAfero(afero.NewMemMapFs(), "test")
	require.NoError(t, err)
	att := attachment{store: s, files: files, logger: zap.NewNop()}
	img := tinyPNG(t)

	t.Run("a draft chatbot accepts an asset", func(t *testing.T) {
		c := seedChatbot(t, s, draft.ID)
		a, err := att.CreateChatbotAttachment(ctx, c.ID, "logo.png", int64(len(img)), bytes.NewReader(img))
		require.NoError(t, err)
		require.NotZero(t, a.ID)
	})

	t.Run("a published chatbot refuses an asset", func(t *testing.T) {
		c := seedChatbot(t, s, live.ID)
		_, err := att.CreateChatbotAttachment(ctx, c.ID, "logo.png", int64(len(img)), bytes.NewReader(img))
		require.ErrorContains(t, err, "only draft projects can be modified")

		set, _, err := store.SearchAttachments(ctx, s, types.AttachmentFilter{Kind: types.AttachmentKindChatbot})
		require.NoError(t, err)
		for _, a := range set {
			require.NotEqual(t, fmt.Sprint(c.ID), a.Meta.Labels["chatbotID"])
		}
	})
}

// TL;DR: a chatbot records who created, last changed and deleted it, and an
// update keeps its creator.
func TestChatbotWrites_Authorship(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &chatbot{store: s, ac: permissiveChatbotAccess{}}
	draft := seedAgentProject(t, s, types.ProjectStatusDraft)

	creator := &types.User{ID: nextID()}
	editor := &types.User{ID: nextID()}

	res, err := svc.Create(a.SetIdentityToContext(ctx, creator), &types.Chatbot{ProjectID: draft.ID, Name: "Bot"})
	require.NoError(t, err)
	require.Equal(t, creator.ID, res.CreatedBy)

	res, err = svc.Update(a.SetIdentityToContext(ctx, editor), &types.Chatbot{ID: res.ID, Name: "Renamed"})
	require.NoError(t, err)
	require.Equal(t, creator.ID, res.CreatedBy, "the creator is kept")
	require.Equal(t, editor.ID, res.UpdatedBy)

	require.NoError(t, svc.DeleteByID(a.SetIdentityToContext(ctx, editor), res.ID))
	got, err := store.LookupChatbotByID(ctx, s, res.ID)
	require.NoError(t, err)
	require.Equal(t, editor.ID, got.DeletedBy)

	require.NoError(t, svc.UndeleteByID(ctx, res.ID))
	got, err = store.LookupChatbotByID(ctx, s, res.ID)
	require.NoError(t, err)
	require.Zero(t, got.DeletedBy)
	require.Equal(t, creator.ID, got.CreatedBy)
}

func (permissiveChatbotAccess) CanBuildInProject(context.Context, uint64) bool { return true }
