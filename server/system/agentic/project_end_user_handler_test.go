package agentic

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// endUserCalls records the membership writes the end-user tools make.
type endUserCalls struct {
	added, removed []string
	notices        map[uint64]bool
	notes          map[uint64]string
	created        []uint64
	// acceptances the stubbed notice list answers.
	accepted sysTypes.ProjectPrivacyNoticeSet
}

// withEndUserRoles stubs the end-user roles of each version and the users
// holding each role; users 7 and 8 exist, by ID or by handle.
func withEndUserRoles(t *testing.T, roles map[uint64]sysTypes.RoleSet, members map[uint64][]uint64) *endUserCalls {
	t.Helper()
	if members == nil {
		members = map[uint64][]uint64{}
	}

	calls := &endUserCalls{notices: map[uint64]bool{}, notes: map[uint64]string{}}
	origE, origM := projectEndUsers, projectMembers
	t.Cleanup(func() { projectEndUsers, projectMembers = origE, origM })

	projectEndUsers.roles = func(_ context.Context, projectID uint64) (sysTypes.RoleSet, error) {
		return roles[projectID], nil
	}
	projectEndUsers.members = func(_ context.Context, roleID uint64) (sysTypes.RoleMemberSet, error) {
		var out sysTypes.RoleMemberSet
		for _, u := range members[roleID] {
			out = append(out, &sysTypes.RoleMember{RoleID: roleID, Resource: fmt.Sprintf("corteza::system:user/%d", u)})
		}
		return out, nil
	}
	projectEndUsers.memberAdd = func(_ context.Context, roleID, userID uint64) error {
		calls.added = append(calls.added, fmt.Sprintf("%d:%d", roleID, userID))
		members[roleID] = append(members[roleID], userID)
		return nil
	}
	projectEndUsers.memberRemove = func(_ context.Context, roleID, userID uint64) error {
		calls.removed = append(calls.removed, fmt.Sprintf("%d:%d", roleID, userID))
		kept := members[roleID][:0]
		for _, u := range members[roleID] {
			if u != userID {
				kept = append(kept, u)
			}
		}
		members[roleID] = kept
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
	projectEndUsers.create = func(_ context.Context, _ uint64, _, _ string, roleIDs []uint64, accepted bool) (*sysTypes.User, error) {
		calls.created = roleIDs
		for _, r := range roleIDs {
			members[r] = append(members[r], 9)
		}
		calls.notices[9] = accepted
		return &sysTypes.User{ID: 9}, nil
	}
	projectMembers.findUser = func(_ context.Context, ref string) (*sysTypes.User, error) {
		switch ref {
		case "7", "ana":
			return &sysTypes.User{ID: 7, Handle: "ana"}, nil
		case "8":
			return &sysTypes.User{ID: 8}, nil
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
	}, map[uint64][]uint64{501: {7}, 601: {7}})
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
	assert.Empty(t, out["endUsers"], "a user holding no end-user role is not an end-user")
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

	t.Run("creates with the version's roles", func(t *testing.T) {
		calls := endUserFixture(t)
		out, err := reg.call(t, "system_project_end_user_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "Ben", "email": "ben@example.com",
			"roles": `["supervisor","501"]`, "privacyNoticeAccepted": true,
		})
		require.NoError(t, err)
		assert.Equal(t, []uint64{502, 501}, calls.created)
		assert.True(t, calls.notices[9])
		assert.Len(t, out["endUser"].(map[string]any)["roles"], 2)
	})

	t.Run("a role of another version or project is refused", func(t *testing.T) {
		calls := endUserFixture(t)
		for _, ref := range []string{"601", "701", "Other"} {
			_, err := reg.call(t, "system_project_end_user_create", map[string]any{
				"projectID": pid(draftProjectID), "name": "Ben", "email": "ben@example.com", "roles": `["` + ref + `"]`,
			})
			require.ErrorContains(t, err, "is not an end-user role of project", ref)
		}
		assert.Nil(t, calls.created)
	})

	t.Run("roles are required", func(t *testing.T) {
		endUserFixture(t)
		_, err := reg.call(t, "system_project_end_user_create", map[string]any{
			"projectID": pid(draftProjectID), "name": "Ben", "email": "ben@example.com",
		})
		require.ErrorContains(t, err, "roles is required")
	})
}

func TestProjectEndUserUpdate(t *testing.T) {
	reg := projectTools(t)

	t.Run("roles are the whole set, on a published version too", func(t *testing.T) {
		calls := endUserFixture(t)
		_, err := reg.call(t, "system_project_end_user_update", map[string]any{
			"projectID": pid(draftProjectID), "user": "ana", "roles": `["Supervisor"]`,
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"502:7"}, calls.added)
		assert.Equal(t, []string{"501:7"}, calls.removed)

		_, err = reg.call(t, "system_project_end_user_update", map[string]any{
			"projectID": pid(activeProjectID), "user": "8", "roles": `["Agent"]`, "privacyNoticeAccepted": false,
		})
		require.NoError(t, err, "end-user membership is chain-wide: a published version takes it")
		assert.Contains(t, calls.added, "601:8")
		assert.Equal(t, false, calls.notices[8])
	})

	t.Run("an empty set is refused", func(t *testing.T) {
		calls := endUserFixture(t)
		_, err := reg.call(t, "system_project_end_user_update", map[string]any{
			"projectID": pid(draftProjectID), "user": "7", "roles": `[]`,
		})
		require.ErrorContains(t, err, "system_project_end_user_remove")
		assert.Empty(t, calls.removed)
	})

	t.Run("only the privacy notice, recorded on their behalf with a note", func(t *testing.T) {
		calls := endUserFixture(t)
		_, err := reg.call(t, "system_project_end_user_update", map[string]any{
			"projectID": pid(draftProjectID), "user": "7", "privacyNoticeAccepted": true, "privacyNoticeNote": "signed paper copy",
		})
		require.NoError(t, err)
		assert.Empty(t, calls.added)
		assert.Empty(t, calls.removed)
		assert.True(t, calls.notices[7])
		assert.Equal(t, "signed paper copy", calls.notes[7])
	})
}

func TestProjectEndUserRemove(t *testing.T) {
	reg := projectTools(t)
	calls := endUserFixture(t)

	out, err := reg.call(t, "system_project_end_user_remove", map[string]any{"projectID": pid(draftProjectID), "user": "7"})
	require.NoError(t, err)
	assert.Equal(t, []string{"501:7"}, calls.removed, "only the version's roles the person holds")
	assert.Len(t, out["rolesRemoved"], 1)

	_, err = reg.call(t, "system_project_end_user_remove", map[string]any{"projectID": pid(draftProjectID), "user": "8"})
	require.ErrorContains(t, err, "holds no end-user role")
}
