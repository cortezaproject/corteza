package service

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// publishNotice writes the draft of the project's next notice version and
// publishes it.
func publishNotice(t *testing.T, svc *project, ctx context.Context, projectID uint64, body string) *types.ProjectPrivacyNoticeVersion {
	t.Helper()
	_, err := svc.SavePrivacyNoticeDraft(ctx, projectID, "Privacy notice", body, nil, nil)
	require.NoError(t, err)
	v, err := svc.PublishPrivacyNotice(ctx, projectID)
	require.NoError(t, err)
	return v
}

func holdRole(t *testing.T, s store.Storer, roleID, userID uint64) {
	t.Helper()
	require.NoError(t, store.CreateRoleMember(context.Background(), s, &types.RoleMember{
		RoleID:   roleID,
		Resource: fmt.Sprintf("corteza::system:user/%d", userID),
	}))
}

// TL;DR: a privacy notice is numbered versions on the chain root. Editing
// writes one draft, the next number after the newest version; publishing it
// makes it current and the next edit starts a new draft. A draft needs a
// title, a publish needs a draft with text, and only someone who may manage
// the version's end-user role members, or edit a Privacy Notice section by
// the chain's live matrices, edits or publishes.
func TestProject_PrivacyNoticeVersions(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := asUser(4242)

	root := seedAgentProject(t, s, types.ProjectStatusDeprecated)
	live := seedAgentProject(t, s, types.ProjectStatusActive)
	live.ProjectID = root.ID
	require.NoError(t, store.UpdateProject(ctx, s, live))
	seedRoleIn(t, s, live.ID)

	t.Run("a project starts with no notice", func(t *testing.T) {
		st, err := svc.PrivacyNotice(ctx, live.ID)
		require.NoError(t, err)
		require.Nil(t, st.Current)
		require.Nil(t, st.Draft)
		require.Empty(t, st.Versions)
	})

	t.Run("a draft needs a title", func(t *testing.T) {
		_, err := svc.SavePrivacyNoticeDraft(ctx, live.ID, "  ", "text", nil, nil)
		require.ErrorContains(t, err, "title")
	})

	t.Run("publishing needs a draft", func(t *testing.T) {
		_, err := svc.PublishPrivacyNotice(ctx, live.ID)
		require.ErrorContains(t, err, "no draft")
	})

	t.Run("editing writes one draft, v1, on the chain root", func(t *testing.T) {
		d, err := svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "", nil, nil)
		require.NoError(t, err)
		require.Equal(t, 1, d.Number)
		require.Equal(t, root.ID, d.ProjectID)
		require.Equal(t, uint64(4242), d.CreatedBy)

		again, err := svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "We keep your email.", nil, nil)
		require.NoError(t, err)
		require.Equal(t, d.ID, again.ID, "the same draft, edited")

		st, err := svc.PrivacyNotice(ctx, live.ID)
		require.NoError(t, err)
		require.Len(t, st.Versions, 1)
		require.Nil(t, st.Current)
		require.Equal(t, "We keep your email.", st.Draft.Body)
	})

	t.Run("a save stamped before someone else's is refused as stale", func(t *testing.T) {
		st, err := svc.PrivacyNotice(ctx, live.ID)
		require.NoError(t, err)
		opened := *st.Versions[0].UpdatedAt

		_, err = svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "We keep your email.", nil, &opened)
		require.NoError(t, err, "the stamp it opened with saves")

		before := opened.Add(-time.Minute)
		_, err = svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "Mine", nil, &before)
		require.ErrorContains(t, err, "modified by someone else", "a stamp older than the draft is stale")

		_, err = svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "We keep your email.", nil, nil)
		require.NoError(t, err, "no stamp, no check")
	})

	t.Run("publishing a draft with no text is refused", func(t *testing.T) {
		_, err := svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", " \n ", nil, nil)
		require.NoError(t, err)
		_, err = svc.PublishPrivacyNotice(ctx, live.ID)
		require.ErrorContains(t, err, "no text")
	})

	t.Run("publishing makes the draft current", func(t *testing.T) {
		_, err := svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "We keep your email.", nil, nil)
		require.NoError(t, err)
		v, err := svc.PublishPrivacyNotice(ctx, live.ID)
		require.NoError(t, err)
		require.Equal(t, 1, v.Number)
		require.NotNil(t, v.PublishedAt)
		require.Equal(t, uint64(4242), v.PublishedBy)

		st, err := svc.PrivacyNotice(ctx, root.ID)
		require.NoError(t, err)
		require.Equal(t, v.ID, st.Current.ID)
		require.Nil(t, st.Draft)
	})

	t.Run("the next edit is v2, a draft beside the current v1", func(t *testing.T) {
		d, err := svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "We keep your email and phone.", nil, nil)
		require.NoError(t, err)
		require.Equal(t, 2, d.Number)

		st, err := svc.PrivacyNotice(ctx, live.ID)
		require.NoError(t, err)
		require.Equal(t, 1, st.Current.Number)
		require.Equal(t, 2, st.Draft.Number)
		require.Equal(t, []int{2, 1}, []int{st.Versions[0].Number, st.Versions[1].Number}, "newest first")
		require.Equal(t, "We keep your email.", st.Current.Body, "the published text is not edited")

		v, err := svc.PublishPrivacyNotice(ctx, live.ID)
		require.NoError(t, err)
		st, err = svc.PrivacyNotice(ctx, live.ID)
		require.NoError(t, err)
		require.Equal(t, v.ID, st.Current.ID)
		require.Equal(t, 2, st.Current.Number)
	})

	t.Run("managing end-users or their roles' members is not enough", func(t *testing.T) {
		for _, ac := range []projectAccessController{roleMembersAccess{}, chainEditorAccess{}} {
			denied := &project{store: s, ac: ac, services: svc.services}
			_, err := denied.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "x", nil, nil)
			require.ErrorContains(t, err, "not allowed to change this project's privacy notice")
			_, err = denied.PublishPrivacyNotice(ctx, live.ID)
			require.ErrorContains(t, err, "not allowed to change this project's privacy notice")
		}

		st, err := svc.PrivacyNotice(ctx, live.ID)
		require.NoError(t, err)
		require.Nil(t, st.Draft, "the refused edit did not land")
	})

	t.Run("someone outside the project who may update it edits it", func(t *testing.T) {
		updater := &project{store: s, ac: noRoleMembersAccess{}, services: svc.services}
		_, err := updater.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "Draft by an administrator.", nil, nil)
		require.NoError(t, err)
	})

	t.Run("an editor of a Privacy Notice section edits and publishes it", func(t *testing.T) {
		editor := &project{store: s, ac: noticeEditorAccess{}, services: svc.services}
		_, err := editor.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "Written by the governance owner.", nil, nil)
		require.NoError(t, err)
		v, err := editor.PublishPrivacyNotice(ctx, live.ID)
		require.NoError(t, err)

		st, err := svc.PrivacyNotice(ctx, live.ID)
		require.NoError(t, err)
		require.Equal(t, v.ID, st.Current.ID)
		require.Equal(t, "Written by the governance owner.", st.Current.Body)
	})

	t.Run("someone who may not read the project is refused", func(t *testing.T) {
		denied := &project{store: s, ac: denyingProjectAccess{}, services: svc.services}
		_, err := denied.PrivacyNotice(ctx, live.ID)
		require.Error(t, err)
	})
}

// TL;DR: only someone holding one of the version's end-user roles is gated.
// They accept the current version themselves, which is recorded as self; an
// older or unknown version is refused; a newly published version asks again;
// an acceptance recorded on their behalf lets them through too.
func TestProject_PrivacyNoticeGate(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	admin := asUser(4242)

	root := seedAgentProject(t, s, types.ProjectStatusDeprecated)
	live := seedAgentProject(t, s, types.ProjectStatusActive)
	live.ProjectID = root.ID
	require.NoError(t, store.UpdateProject(admin, s, live))
	role := seedRoleIn(t, s, live.ID)
	archived := seedRoleIn(t, s, live.ID, func(r *types.Role) { r.ArchivedAt = now() })
	other := seedRoleIn(t, s, seedAgentProject(t, s, types.ProjectStatusActive).ID)

	endUser, builder, formerHolder, outsider := seedRoleUser(t, s), seedRoleUser(t, s), seedRoleUser(t, s), seedRoleUser(t, s)
	holdRole(t, s, role.ID, endUser.ID)
	holdRole(t, s, archived.ID, formerHolder.ID)
	holdRole(t, s, other.ID, outsider.ID)
	me := asUser(endUser.ID)

	gate := func(ctx context.Context) *types.ProjectPrivacyNoticeGate {
		t.Helper()
		g, err := svc.PrivacyNoticeGate(ctx, live.ID)
		require.NoError(t, err)
		return g
	}

	t.Run("no notice published: an end-user is not asked", func(t *testing.T) {
		g := gate(me)
		require.True(t, g.EndUser)
		require.False(t, g.Required)
		require.Nil(t, g.Notice)

		_, err := svc.AcceptPrivacyNotice(me, live.ID, nextID())
		require.ErrorContains(t, err, "no published privacy notice")
	})

	v1 := publishNotice(t, svc, admin, live.ID, "v1 text")

	t.Run("a published notice asks the end-user", func(t *testing.T) {
		g := gate(me)
		require.True(t, g.Required)
		require.Equal(t, v1.ID, g.Notice.ID)
		require.Equal(t, "v1 text", g.Notice.Body)
		require.Nil(t, g.Accepted)
	})

	t.Run("only end-users are asked", func(t *testing.T) {
		for name, u := range map[string]*types.User{"a builder": builder, "an archived role's holder": formerHolder, "another project's end-user": outsider} {
			g := gate(asUser(u.ID))
			require.False(t, g.EndUser, name)
			require.False(t, g.Required, name)
			require.Nil(t, g.Notice, name, "the notice is not handed to someone who is not asked")

			_, err := svc.AcceptPrivacyNotice(asUser(u.ID), live.ID, v1.ID)
			require.ErrorContains(t, err, "only an end-user", name)
		}

		g, err := svc.PrivacyNoticeGate(context.Background(), live.ID)
		require.NoError(t, err)
		require.False(t, g.Required, "an anonymous caller is not asked")
	})

	t.Run("a version that is not the current one is refused", func(t *testing.T) {
		_, err := svc.AcceptPrivacyNotice(me, live.ID, nextID())
		require.ErrorContains(t, err, "only the current privacy notice version")
		require.True(t, gate(me).Required)
	})

	t.Run("accepting the current version lets them through, recorded as self", func(t *testing.T) {
		n, err := svc.AcceptPrivacyNotice(me, live.ID, v1.ID)
		require.NoError(t, err)
		require.Equal(t, root.ID, n.ProjectID)
		require.Equal(t, v1.ID, n.VersionID)
		require.Equal(t, endUser.ID, n.RecordedBy)
		require.Equal(t, types.PrivacyNoticeMethodSelf, n.Method)

		g := gate(me)
		require.False(t, g.Required)
		require.Equal(t, n.ID, g.Accepted.ID)

		again, err := svc.AcceptPrivacyNotice(me, live.ID, v1.ID)
		require.NoError(t, err)
		require.Equal(t, n.ID, again.ID, "accepting twice keeps one record")
	})

	v2 := publishNotice(t, svc, admin, live.ID, "v2 text")

	t.Run("a new version asks again, and the old one can no longer be accepted", func(t *testing.T) {
		g := gate(me)
		require.True(t, g.Required)
		require.Equal(t, v2.ID, g.Notice.ID)

		_, err := svc.AcceptPrivacyNotice(me, live.ID, v1.ID)
		require.ErrorContains(t, err, "only the current privacy notice version")

		set, err := svc.ListPrivacyNotices(admin, live.ID)
		require.NoError(t, err)
		require.Len(t, set, 1, "the v1 acceptance stays on record")
	})

	t.Run("an acceptance recorded on their behalf lets them through", func(t *testing.T) {
		n, err := svc.SetPrivacyNotice(admin, live.ID, endUser.ID, true, "signed paper copy", 0)
		require.NoError(t, err)
		require.Equal(t, v2.ID, n.VersionID)
		require.Equal(t, types.PrivacyNoticeMethodRecorded, n.Method)
		require.Equal(t, uint64(4242), n.RecordedBy)
		require.False(t, gate(me).Required)

		_, err = svc.SetPrivacyNotice(admin, live.ID, endUser.ID, false, "", 0)
		require.NoError(t, err)
		require.True(t, gate(me).Required, "withdrawn, they are asked again")
	})

	t.Run("a record for a version that is no longer current is refused", func(t *testing.T) {
		_, err := svc.SetPrivacyNotice(admin, live.ID, endUser.ID, true, "", v1.ID)
		require.ErrorContains(t, err, "only the current privacy notice version")
		require.True(t, gate(me).Required, "nothing was recorded")

		n, err := svc.SetPrivacyNotice(admin, live.ID, endUser.ID, true, "", v2.ID)
		require.NoError(t, err)
		require.Equal(t, v2.ID, n.VersionID)
	})
}

// The draft keeps the contents its author ticked, in the checklist's order
// and without unknown keys; a save that sends none keeps them, the next draft
// starts with the version before it's, and nothing ticked holds up a publish.
func TestProject_PrivacyNoticeChecklist(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := asUser(4242)
	live := seedAgentProject(t, s, types.ProjectStatusActive)
	seedRoleIn(t, s, live.ID)

	d, err := svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "We keep your email.", []string{"rights", "gossip", "controller", "rights"}, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"controller", "rights"}, d.Meta.Checklist)

	d, err = svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "We keep your email for a year.", nil, nil)
	require.NoError(t, err)
	st, err := svc.PrivacyNotice(ctx, live.ID)
	require.NoError(t, err)
	require.Equal(t, []string{"controller", "rights"}, st.Draft.Meta.Checklist, "kept when none is sent, and read back from the store")

	_, err = svc.PublishPrivacyNotice(ctx, live.ID)
	require.NoError(t, err, "two of twelve ticked does not hold up a publish")

	next, err := svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "We keep your email for a year.", nil, nil)
	require.NoError(t, err)
	require.Equal(t, 2, next.Number)
	require.Equal(t, []string{"controller", "rights"}, next.Meta.Checklist, "the next draft starts with the ticks of the version before it")

	next, err = svc.SavePrivacyNoticeDraft(ctx, live.ID, "Privacy notice", "We keep your email for a year.", []string{}, nil)
	require.NoError(t, err)
	require.Empty(t, next.Meta.Checklist, "an empty list clears the ticks")
	st, err = svc.PrivacyNotice(ctx, live.ID)
	require.NoError(t, err)
	require.Equal(t, []string{"controller", "rights"}, st.Current.Meta.Checklist, "the published version keeps its own")
}

// noticeEditorAccess edits a Privacy Notice section of the chain and nothing
// else a member may.
type noticeEditorAccess struct{ projectMemberAccess }

func (noticeEditorAccess) CanEditChainSection(_ context.Context, _ uint64, areas ...string) bool {
	return slices.Equal(areas, types.ProjectPrivacyNoticeSections)
}
