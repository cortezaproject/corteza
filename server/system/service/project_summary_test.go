package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func TestProjectSummaryFieldsRoundTripAndBranch(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	editor := &types.User{ID: nextID()}
	ctx := a.SetIdentityToContext(context.Background(), editor)

	p := seedRevisionProject(t, s, "project-summary-roundtrip")

	// A new draft starts from its parent's Summary.
	p.Meta.Domain = "Finance"
	p.Meta.Privacy = &types.ProjectPrivacy{GdprRole: "controller", DpoEmail: "dpo@example.com"}
	p.Meta.Qms = "QUALITY MANAGEMENT SYSTEM"
	require.NoError(t, store.UpdateProject(ctx, s, p))
	draft, err := svc.CreateRevision(ctx, p.ID)
	require.NoError(t, err)
	require.Equal(t, "Finance", draft.Meta.Domain)
	require.Equal(t, "dpo@example.com", draft.Meta.Privacy.DpoEmail)
	require.Equal(t, "QUALITY MANAGEMENT SYSTEM", draft.Meta.Qms)

	// Only the draft edits it.
	upd := *draft
	upd.Meta.Domain = "Procurement · ERP"
	upd.Meta.Privacy = &types.ProjectPrivacy{
		GdprRole:   "controller",
		DpoUserID:  42,
		DpoEmail:   "dpo@example.com",
		DpoPhone:   "+31 20 555 0142",
		DpoAddress: "Keizersgracht 241, Amsterdam",
	}
	upd.Meta.Qms = "QUALITY MANAGEMENT SYSTEM, revised"

	got, err := svc.Update(ctx, &upd)
	require.NoError(t, err)

	stored, err := store.LookupProjectByID(ctx, s, draft.ID)
	require.NoError(t, err)
	require.Equal(t, "Procurement · ERP", stored.Meta.Domain)
	require.Equal(t, *upd.Meta.Privacy, *stored.Meta.Privacy)
	require.Equal(t, "QUALITY MANAGEMENT SYSTEM, revised", stored.Meta.Qms)
	require.NotNil(t, stored.Meta.QmsUpdatedAt, "a QMS change is stamped")
	require.Equal(t, editor.ID, stored.Meta.QmsUpdatedBy)

	// A change elsewhere keeps the QMS stamp, and a client cannot set it.
	stamp := *stored.Meta.QmsUpdatedAt
	again := *got
	again.Meta.Domain = "Finance"
	again.Meta.QmsUpdatedBy = 7
	again.Meta.QmsUpdatedAt = nil
	got, err = svc.Update(ctx, &again)
	require.NoError(t, err)
	require.Equal(t, editor.ID, got.Meta.QmsUpdatedBy)
	require.NotNil(t, got.Meta.QmsUpdatedAt)
	require.True(t, stamp.Equal(*got.Meta.QmsUpdatedAt))
}

func TestProjectSummaryRefusesAnUnknownGdprRole(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	p := seedRevisionProject(t, s, "project-summary-gdpr")
	draft, err := svc.CreateRevision(ctx, p.ID)
	require.NoError(t, err)

	upd := *draft
	upd.Meta.Privacy = &types.ProjectPrivacy{GdprRole: "overlord"}
	_, err = svc.Update(ctx, &upd)
	require.Error(t, err)

	upd.Meta.Privacy.GdprRole = "joint-controller"
	_, err = svc.Update(ctx, &upd)
	require.NoError(t, err)
}

// The landing lists one row per chain: the live one while a chain has it,
// otherwise its head.
func TestProjectListLiveOrHead(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	// Live v1 with a draft v2: v1.
	live := seedRevisionProject(t, s, "project-summary-live")
	liveDraft, err := svc.CreateRevision(ctx, live.ID)
	require.NoError(t, err)

	// Never published: its only row, the draft.
	draftOnly := &types.Project{ID: nextID(), Handle: "project-summary-draft", Status: types.ProjectStatusDraft}
	require.NoError(t, store.CreateProject(ctx, s, draftOnly))

	// Live v1 whose v2 draft was discarded: v1.
	discarded := seedRevisionProject(t, s, "project-summary-discarded")
	gone, err := svc.CreateRevision(ctx, discarded.ID)
	require.NoError(t, err)
	gone.DeletedAt = now()
	require.NoError(t, store.UpdateProject(ctx, s, gone))

	mine := []string{}
	for _, p := range []*types.Project{live, liveDraft, draftOnly, discarded, gone} {
		mine = append(mine, strconv.FormatUint(p.ID, 10))
	}
	set, _, err := store.SearchProjects(ctx, s, types.ProjectFilter{ProjectID: mine, LiveOrHead: true})
	require.NoError(t, err)

	ids := map[uint64]bool{}
	for _, p := range set {
		ids[p.ID] = true
	}
	require.True(t, ids[live.ID], "a chain with a live row lists that row")
	require.False(t, ids[liveDraft.ID], "not its draft")
	require.True(t, ids[draftOnly.ID], "a chain with no live row lists its head")
	require.True(t, ids[discarded.ID], "a discarded draft leaves the live row")
	require.False(t, ids[gone.ID])
}
