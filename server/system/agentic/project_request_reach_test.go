package agentic

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Without a project the lookup is the Service Desk's: every project the
// caller reads, narrowed to what they work and what is about to breach.
func TestProjectRequestLookupAcrossProjects(t *testing.T) {
	fakes := withRequestFakes(t)
	reg := projectTools(t)
	me := auth.SetIdentityToContext(context.Background(), auth.Authenticated(42))

	out, err := reg.callIn(me, t, "system_project_request_lookup", map[string]any{"mine": true, "slaHot": true, "status": "open"})
	require.NoError(t, err)
	assert.Zero(t, fakes.searched.ProjectID, "no project: every project")
	assert.Equal(t, uint64(42), fakes.searched.WorkerID, "mine is what the caller works")
	assert.True(t, fakes.searched.SLAHot)
	items := out["requests"].([]any)
	require.NotEmpty(t, items)
	assert.Contains(t, items[0].(map[string]any), "projectID", "each says which project it is of")

	_, err = reg.callIn(me, t, "system_project_request_lookup", map[string]any{})
	require.NoError(t, err)
	assert.Zero(t, fakes.searched.WorkerID, "not mine unless asked")
	assert.False(t, fakes.searched.SLAHot)

	got, err := reg.call(t, "system_project_request_lookup", map[string]any{"requestID": pid(501)})
	require.NoError(t, err, "one request is read by its ID alone")
	assert.Equal(t, "Elsewhere", got["title"])
}

func TestProjectRequestLookupByRef(t *testing.T) {
	fakes := withRequestFakes(t)
	reg := projectTools(t)

	_, err := reg.call(t, "system_project_request_lookup", map[string]any{"ref": " inc-0003 "})
	require.NoError(t, err)
	assert.Equal(t, sysTypes.ProjectRequestIncident, fakes.searched.Type)
	assert.Equal(t, 3, fakes.searched.RefNo)
	assert.NotEqual(t, filter.StateExclusive, fakes.searched.Test)

	_, err = reg.call(t, "system_project_request_lookup", map[string]any{"ref": "TEST-FR-0001"})
	require.NoError(t, err)
	assert.Equal(t, sysTypes.ProjectRequestFeature, fakes.searched.Type)
	assert.Equal(t, 1, fakes.searched.RefNo)
	assert.Equal(t, filter.StateExclusive, fakes.searched.Test, "a TEST- reference is a test request")

	for _, bad := range []string{"XYZ-0001", "INC-", "INC-abc", "INC-0000", "0003"} {
		_, err = reg.call(t, "system_project_request_lookup", map[string]any{"ref": bad})
		assert.Error(t, err, bad)
	}

	_, err = reg.call(t, "system_project_request_lookup", map[string]any{"ref": "INC-0003", "type": "task"})
	assert.Error(t, err, "a reference of another type than the one filtered")
}

// A request's clock: the deadlines still running and the stage each reached.
func TestRequestClock(t *testing.T) {
	now := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	past, soon, later := now.Add(-time.Hour), now.Add(10*time.Minute), now.Add(48*time.Hour)

	r := &sysTypes.ProjectRequest{Status: "in_progress", RespondBy: &past, ResolveBy: &later,
		Meta: sysTypes.ProjectRequestMeta{SLAPolicy: "standard", RespondMins: 60, ResolveMins: 2880}}
	c := newRequestClock(r, now)
	require.NotNil(t, c)
	assert.Equal(t, map[string]string{sysTypes.SLAClockRespond: sysTypes.SLABreached}, c.Stages)
	assert.Equal(t, &past, c.RespondBy)

	answered := now.Add(-2 * time.Hour)
	r.RespondedAt, r.ResolveBy = &answered, &soon
	c = newRequestClock(r, now)
	assert.Nil(t, c.RespondBy, "a first response given stops that clock")
	assert.Equal(t, map[string]string{sysTypes.SLAClockResolve: sysTypes.SLAWarned}, c.Stages)

	r.PausedAt = &answered
	c = newRequestClock(r, now)
	assert.True(t, c.Paused)
	assert.Empty(t, c.Stages, "a paused clock reaches no stage")

	assert.Nil(t, newRequestClock(&sysTypes.ProjectRequest{Status: "new"}, now), "no service level, no clock")
	r.Status = sysTypes.ProjectRequestStatusResolved
	assert.Nil(t, newRequestClock(r, now), "a resolved request has no clock")
}
