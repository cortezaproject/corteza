package agentic

import (
	"context"
	"errors"
	"fmt"
	"testing"

	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// withNoticeWrites stubs the notice service writes and records their
// arguments.
func withNoticeWrites(t *testing.T) *[]string {
	t.Helper()
	var calls []string
	orig := projectNotice
	t.Cleanup(func() { projectNotice = orig })

	projectNotice.save = func(_ context.Context, projectID uint64, title, body string, checklist []string) (*sysTypes.ProjectPrivacyNoticeVersion, error) {
		ticks := "keep"
		if checklist != nil {
			ticks = fmt.Sprint(checklist)
		}
		calls = append(calls, "save:"+title+":"+body+":"+ticks)
		return &sysTypes.ProjectPrivacyNoticeVersion{ID: 903, Number: 3, Title: title, Body: body}, nil
	}
	projectNotice.publish = func(_ context.Context, projectID uint64) (*sysTypes.ProjectPrivacyNoticeVersion, error) {
		calls = append(calls, "publish")
		return nil, errors.New("there is no draft privacy notice version to publish")
	}
	return &calls
}

func TestProjectEndUserNoticeLookup(t *testing.T) {
	endUserFixture(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_end_user_notice_lookup", map[string]any{"projectID": pid(activeProjectID)})
	require.NoError(t, err)
	cur := out["current"].(map[string]any)
	assert.EqualValues(t, 2, cur["version"])
	assert.Equal(t, "v2 text", cur["body"], "the current version's text is returned")
	assert.Equal(t, "published", cur["status"])
	assert.Nil(t, out["draft"])
	versions := out["versions"].([]any)
	require.Len(t, versions, 2)
	assert.Nil(t, versions[1].(map[string]any)["body"], "the history leaves the text out")

	out, err = reg.call(t, "system_project_end_user_notice_lookup", map[string]any{"projectID": pid(activeProjectID), "version": "v1"})
	require.NoError(t, err)
	assert.Equal(t, "v1 text", out["version"].(map[string]any)["body"])

	_, err = reg.call(t, "system_project_end_user_notice_lookup", map[string]any{"projectID": pid(activeProjectID), "version": "7"})
	require.ErrorContains(t, err, "has no version 7")
	_, err = reg.call(t, "system_project_end_user_notice_lookup", map[string]any{"projectID": pid(activeProjectID), "version": "latest"})
	require.ErrorContains(t, err, "version number")
}

func TestProjectEndUserNoticeWrites(t *testing.T) {
	endUserFixture(t)
	calls := withNoticeWrites(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_end_user_notice_update", map[string]any{
		"projectID": pid(activeProjectID), "title": " Privacy notice ", "body": "We keep your email.",
	})
	require.NoError(t, err, "the notice is chain-wide: a published version takes it")
	assert.EqualValues(t, 3, out["draft"].(map[string]any)["version"])
	assert.Contains(t, out["note"], "system_project_end_user_notice_publish")

	_, err = reg.call(t, "system_project_end_user_notice_update", map[string]any{"projectID": pid(activeProjectID), "title": "x"})
	require.ErrorContains(t, err, "body is required")

	_, err = reg.call(t, "system_project_end_user_notice_update", map[string]any{
		"projectID": pid(activeProjectID), "title": "Notice", "body": "b", "checklist": `["controller","rights"]`,
	})
	require.NoError(t, err)
	_, err = reg.call(t, "system_project_end_user_notice_update", map[string]any{
		"projectID": pid(activeProjectID), "title": "Notice", "body": "b", "checklist": "[]",
	})
	require.NoError(t, err, "an empty list clears the ticks")
	_, err = reg.call(t, "system_project_end_user_notice_update", map[string]any{
		"projectID": pid(activeProjectID), "title": "Notice", "body": "b", "checklist": `["gossip"]`,
	})
	require.ErrorContains(t, err, `checklist key "gossip"`)

	_, err = reg.call(t, "system_project_end_user_notice_publish", map[string]any{"projectID": pid(activeProjectID)})
	require.ErrorContains(t, err, "no draft")

	assert.Equal(t, []string{"save:Privacy notice:We keep your email.:keep", "save:Notice:b:[controller rights]", "save:Notice:b:[]", "publish"}, *calls)
}
