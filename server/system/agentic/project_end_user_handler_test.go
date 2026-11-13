package agentic

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// endUserCalls records the writes the end-user tools make.
type endUserCalls struct {
	added, removed []uint64
	notices        map[uint64]bool
	notes          map[uint64]string
	created        bool
	// acceptances the stubbed notice list answers.
	accepted sysTypes.ProjectPrivacyNoticeSet
	// people added to the project, and the project's user groups with
	// their members.
	records sysTypes.ProjectEndUserSet
	groups  sysTypes.UserGroupSet
	inGroup map[uint64][]uint64
}

// withEndUserRoles stubs the end-user roles of each version and the users
// (and "g<ID>" user groups) holding each role; users 7 and 8 exist, by ID or
// by handle.
func withEndUserRoles(t *testing.T, roles map[uint64]sysTypes.RoleSet, members map[uint64][]string) *endUserCalls {
	t.Helper()
	if members == nil {
		members = map[uint64][]string{}
	}

	calls := &endUserCalls{notices: map[uint64]bool{}, notes: map[uint64]string{}, inGroup: map[uint64][]uint64{}}
	origE, origM := projectEndUsers, projectMembers
	t.Cleanup(func() { projectEndUsers, projectMembers = origE, origM })

	projectEndUsers.roles = func(_ context.Context, projectID uint64) (sysTypes.RoleSet, error) {
		return roles[projectID], nil
	}
	projectEndUsers.members = func(_ context.Context, roleID uint64) (sysTypes.RoleMemberSet, error) {
		var out sysTypes.RoleMemberSet
		for _, m := range members[roleID] {
			res := "corteza::system:user/" + m
			if g, ok := strings.CutPrefix(m, "g"); ok {
				res = "corteza::system:user-group/" + g
			}
			out = append(out, &sysTypes.RoleMember{RoleID: roleID, Resource: res})
		}
		return out, nil
	}
	projectEndUsers.records = func(context.Context, uint64) (sysTypes.ProjectEndUserSet, error) { return calls.records, nil }
	projectEndUsers.groups = func(context.Context, uint64) (sysTypes.UserGroupSet, error) { return calls.groups, nil }
	projectEndUsers.groupMembers = func(_ context.Context, groupID uint64) (sysTypes.UserSet, error) {
		var out sysTypes.UserSet
		for _, id := range calls.inGroup[groupID] {
			out = append(out, &sysTypes.User{ID: id})
		}
		return out, nil
	}
	projectEndUsers.add = func(_ context.Context, _, userID uint64) error {
		calls.added = append(calls.added, userID)
		calls.records = append(calls.records, &sysTypes.ProjectEndUser{UserID: userID})
		return nil
	}
	projectEndUsers.remove = func(_ context.Context, _, userID uint64) error {
		calls.removed = append(calls.removed, userID)
		return nil
	}
	projectEndUsers.notices = func(context.Context, uint64) (sysTypes.ProjectPrivacyNoticeSet, error) { return calls.accepted, nil }
	projectEndUsers.notice = func(context.Context, uint64) (*sysTypes.ProjectPrivacyNoticeState, error) {
		return noticeVersions(), nil
	}
	projectEndUsers.setNotice = func(_ context.Context, _, userID uint64, accepted bool, note string) error {
		calls.notices[userID] = accepted
		calls.notes[userID] = note
		return nil
	}
	projectEndUsers.create = func(_ context.Context, _ uint64, _, _ string, accepted bool) (*sysTypes.User, error) {
		calls.created = true
		calls.records = append(calls.records, &sysTypes.ProjectEndUser{UserID: 9})
		calls.notices[9] = accepted
		return &sysTypes.User{ID: 9}, nil
	}
	projectMembers.findUser = func(_ context.Context, ref string) (*sysTypes.User, error) {
		switch ref {
		case "7", "ana":
			return &sysTypes.User{ID: 7, Handle: "ana"}, nil
		case "8":
			return &sysTypes.User{ID: 8}, nil
		case "10":
			return &sysTypes.User{ID: 10}, nil
		}
		return nil, errors.New("user not found")
	}

	origUsers := findUsers
	t.Cleanup(func() { findUsers = origUsers })
	findUsers = func(context.Context, []string) (sysTypes.UserSet, error) { return nil, nil }

	return calls
}

// noticeVersions is a notice with v1 and the current v2 published.
func noticeVersions() *sysTypes.ProjectPrivacyNoticeState {
	at := time.Date(2026, 10, 3, 9, 0, 0, 0, time.UTC)
	v1 := &sysTypes.ProjectPrivacyNoticeVersion{ID: 901, Number: 1, Title: "Privacy notice", Body: "v1 text", PublishedAt: &at, PublishedBy: 3}
	v2 := &sysTypes.ProjectPrivacyNoticeVersion{ID: 902, Number: 2, Title: "Privacy notice", Body: "v2 text", PublishedAt: &at, PublishedBy: 3}
	return &sysTypes.ProjectPrivacyNoticeState{Current: v2, Versions: sysTypes.ProjectPrivacyNoticeVersionSet{v2, v1}}
}

func endUserFixture(t *testing.T) *endUserCalls {
	t.Helper()
	withProjects(t,
		&sysTypes.Project{ID: draftProjectID, Status: sysTypes.ProjectStatusDraft},
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive},
	)
	return withEndUserRoles(t, map[uint64]sysTypes.RoleSet{
		draftProjectID: {
			{ID: 501, ProjectID: draftProjectID, Name: "Agent", Handle: "proj_1_agent"},
			{ID: 502, ProjectID: draftProjectID, Name: "Supervisor", Handle: "proj_1_supervisor"},
			// A role the store answers that belongs elsewhere.
			{ID: 701, ProjectID: otherProjectID, Name: "Other"},
		},
		activeProjectID: {
			{ID: 601, ProjectID: activeProjectID, Name: "Agent", Handle: "proj_2_agent"},
		},
	}, map[uint64][]string{501: {"7"}, 601: {"7"}})
}

func TestProjectEndUserLookup(t *testing.T) {
	endUserFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_end_user_lookup", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)
	assert.Len(t, out["endUserRoles"], 2)
	users := out["endUsers"].([]any)
	require.Len(t, users, 1)
	assert.Equal(t, "7", users[0].(map[string]any)["userID"])
	assert.EqualValues(t, 2, out["currentPrivacyNoticeVersion"])
	assert.Nil(t, users[0].(map[string]any)["privacyNotice"], "nothing accepted, nothing reported")

	out, err = reg.call(t, "system_project_end_user_lookup", map[string]any{"projectID": pid(draftProjectID), "user": "8"})
	require.NoError(t, err)
	assert.Empty(t, out["endUsers"], "a user neither added, nor holding a role, nor in a group is not an end-user")
}

func TestProjectEndUserLookupSources(t *testing.T) {
	calls := withEndUserRoles(t, nil, nil)
	withProjects(t, &sysTypes.Project{ID: draftProjectID, Status: sysTypes.ProjectStatusDraft})
	reg := projectTools(t)

	// 7 holds Agent directly and is in Front desk, which gives Agent and
	// Supervisor; 8 was added with no access.
	projectEndUsers.roles = func(context.Context, uint64) (sysTypes.RoleSet, error) {
		return sysTypes.RoleSet{
			{ID: 501, ProjectID: draftProjectID, Name: "Agent"},
			{ID: 502, ProjectID: draftProjectID, Name: "Supervisor"},
		}, nil
	}
	base := projectEndUsers.members
	projectEndUsers.members = func(ctx context.Context, roleID uint64) (sysTypes.RoleMemberSet, error) {
		set, _ := base(ctx, roleID)
		switch roleID {
		case 501:
			set = append(set,
				&sysTypes.RoleMember{RoleID: 501, Resource: "corteza::system:user/7"},
				&sysTypes.RoleMember{RoleID: 501, Resource: "corteza::system:user-group/40"})
		case 502:
			set = append(set, &sysTypes.RoleMember{RoleID: 502, Resource: "corteza::system:user-group/40"})
		}
		return set, nil
	}
	calls.groups = sysTypes.UserGroupSet{{ID: 40, Handle: "front", Meta: &sysTypes.UserGroupMeta{Short: "Front desk"}}}
	calls.inGroup[40] = []uint64{7}
	calls.records = sysTypes.ProjectEndUserSet{{UserID: 8}}

	out, err := reg.call(t, "system_project_end_user_lookup", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)
	byID := map[string]map[string]any{}
	for _, u := range out["endUsers"].([]any) {
		byID[u.(map[string]any)["userID"].(string)] = u.(map[string]any)
	}
	require.Len(t, byID, 2)

	assert.Empty(t, byID["8"]["roles"], "added with no access")
	assert.Nil(t, byID["8"]["group"])

	assert.Equal(t, "Front desk", byID["7"]["group"].(map[string]any)["name"])
	roles := byID["7"]["roles"].([]any)
	require.Len(t, roles, 2, "Agent once, held directly; Supervisor through the group")
	assert.Equal(t, "Agent", roles[0].(map[string]any)["name"])
	assert.Nil(t, roles[0].(map[string]any)["group"])
	assert.Equal(t, "Supervisor", roles[1].(map[string]any)["name"])
	assert.Equal(t, "Front desk", roles[1].(map[string]any)["group"])
}

func TestProjectEndUserLookupAcceptances(t *testing.T) {
	reg := projectTools(t)
	at := time.Date(2026, 10, 3, 9, 0, 0, 0, time.UTC)

	cases := []struct {
		name     string
		accepted sysTypes.ProjectPrivacyNoticeSet
		want     map[string]any
	}{
		{"the current version wins over a newer-looking older one", sysTypes.ProjectPrivacyNoticeSet{
			{UserID: 7, VersionID: 902, AcceptedAt: &at, RecordedBy: 7, Method: "self"},
			{UserID: 7, VersionID: 901, AcceptedAt: &at, RecordedBy: 3, Method: "recorded", Note: "paper"},
		}, map[string]any{"acceptedCurrent": true, "version": float64(2), "method": "self", "recordedBy": "7"}},
		{"an older version is not the current one", sysTypes.ProjectPrivacyNoticeSet{
			{UserID: 7, VersionID: 901, AcceptedAt: &at, RecordedBy: 3, Method: "recorded", Note: "paper"},
		}, map[string]any{"acceptedCurrent": false, "version": float64(1), "method": "recorded", "note": "paper"}},
		{"a record from before versions is version 0", sysTypes.ProjectPrivacyNoticeSet{
			{UserID: 7, AcceptedAt: &at, RecordedBy: 3},
		}, map[string]any{"acceptedCurrent": false, "version": float64(0), "method": "recorded"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			calls := endUserFixture(t)
			calls.accepted = c.accepted
			out, err := reg.call(t, "system_project_end_user_lookup", map[string]any{"projectID": pid(draftProjectID)})
			require.NoError(t, err)
			got := out["endUsers"].([]any)[0].(map[string]any)["privacyNotice"].(map[string]any)
			for k, v := range c.want {
				assert.Equal(t, v, got[k], k)
			}
		})
	}
}

func TestProjectEndUserCreate(t *testing.T) {
	reg := projectTools(t)

	t.Run("creates with no access", func(t *testing.T) {
		calls := endUserFixture(t)
		out, err := reg.call(t, "system_project_end_user_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "Ben", "email": "ben@example.com", "privacyNoticeAccepted": true,
		})
		require.NoError(t, err)
		assert.True(t, calls.created)
		assert.True(t, calls.notices[9])
		eu := out["endUser"].(map[string]any)
		assert.Equal(t, "9", eu["userID"])
		assert.Empty(t, eu["roles"])
	})
}

func TestProjectEndUserAdd(t *testing.T) {
	reg := projectTools(t)
	calls := endUserFixture(t)

	out, err := reg.call(t, "system_project_end_user_add", map[string]any{"projectID": pid(activeProjectID), "user": "8"})
	require.NoError(t, err, "end-users are chain-wide: a published version takes one")
	assert.Equal(t, []uint64{8}, calls.added)
	eu := out["endUser"].(map[string]any)
	assert.Equal(t, "8", eu["userID"])
	assert.Empty(t, eu["roles"])
}

func TestProjectEndUserUpdate(t *testing.T) {
	reg := projectTools(t)

	t.Run("roles are refused and point at user groups", func(t *testing.T) {
		calls := endUserFixture(t)
		_, err := reg.call(t, "system_project_end_user_update", map[string]any{
			"projectID": pid(draftProjectID), "user": "ana", "roles": `["Supervisor"]`, "privacyNoticeAccepted": true,
		})
		require.ErrorContains(t, err, "user groups")
		assert.Empty(t, calls.notices)
	})

	t.Run("the privacy notice, recorded on their behalf with a note", func(t *testing.T) {
		calls := endUserFixture(t)
		_, err := reg.call(t, "system_project_end_user_update", map[string]any{
			"projectID": pid(draftProjectID), "user": "7", "privacyNoticeAccepted": true, "privacyNoticeNote": "signed paper copy",
		})
		require.NoError(t, err)
		assert.True(t, calls.notices[7])
		assert.Equal(t, "signed paper copy", calls.notes[7])
	})
}

func TestProjectEndUserRemove(t *testing.T) {
	reg := projectTools(t)
	calls := endUserFixture(t)
	calls.records = sysTypes.ProjectEndUserSet{{UserID: 10}}

	out, err := reg.call(t, "system_project_end_user_remove", map[string]any{"projectID": pid(draftProjectID), "user": "7"})
	require.NoError(t, err)
	assert.Equal(t, []uint64{7}, calls.removed)
	assert.Len(t, out["rolesRemoved"], 1, "the version's roles they held directly")

	_, err = reg.call(t, "system_project_end_user_remove", map[string]any{"projectID": pid(draftProjectID), "user": "10"})
	require.NoError(t, err, "someone added with no access is removed too")
	assert.Equal(t, []uint64{7, 10}, calls.removed)

	_, err = reg.call(t, "system_project_end_user_remove", map[string]any{"projectID": pid(draftProjectID), "user": "8"})
	require.ErrorContains(t, err, "is not an end-user")
}
