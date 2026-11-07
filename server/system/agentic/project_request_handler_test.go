package agentic

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeRequests stands in for the request service; every version below is of
// the chain rooted at draftProjectID but otherProjectID.
type fakeRequests struct {
	*fakeRecords[sysTypes.ProjectRequest, sysTypes.ProjectRequestSet, sysTypes.ProjectRequestFilter]
	searched *sysTypes.ProjectRequestFilter
	assigned *[]uint64
	// calls are the people and discussion calls made, as "<call> <args>".
	calls *[]string
}

func (f fakeRequests) Search(ctx context.Context, flt sysTypes.ProjectRequestFilter) (sysTypes.ProjectRequestSet, sysTypes.ProjectRequestFilter, error) {
	*f.searched = flt
	return f.fakeRecords.Search(ctx, flt)
}

func (fakeRequests) RootOf(_ context.Context, projectID uint64) uint64 {
	if projectID == otherProjectID {
		return otherProjectID
	}
	return draftProjectID
}

func (fakeRequests) Timeline(_ context.Context, id uint64) (*sysService.RequestTimeline, error) {
	return &sysService.RequestTimeline{
		Entries: []sysService.RequestTimelineEntry{{ActionID: "9", Event: "created", ActorID: "7", At: time.Date(2026, 10, 22, 9, 0, 0, 0, time.UTC)}},
		Users:   map[string]string{"7": "Ana Novak"},
	}, nil
}

func (f fakeRequests) Assign(_ context.Context, projectID uint64, ids []uint64, assigneeID uint64, _ bool) (sysTypes.ProjectRequestSet, error) {
	*f.assigned = append(*f.assigned, projectID, assigneeID)
	*f.assigned = append(*f.assigned, ids...)
	r, err := f.FindByID(context.Background(), 500)
	return sysTypes.ProjectRequestSet{r}, err
}

func (f fakeRequests) People(_ context.Context, id uint64) (*sysService.RequestPeople, error) {
	return &sysService.RequestPeople{
		People:   sysTypes.ProjectRequestPersonSet{{RequestID: id, UserID: 7, Kind: sysTypes.RequestPersonWatcher}},
		Eligible: []string{"7", "8"},
		Names:    map[string]string{"7": "Ana Novak", "8": "Luka Horvat"},
	}, nil
}

func (f fakeRequests) AddPerson(ctx context.Context, id, userID uint64, kind string) (*sysService.RequestPeople, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("add %d %d %s", id, userID, kind))
	return f.People(ctx, id)
}

func (f fakeRequests) RemovePerson(ctx context.Context, id, userID uint64) (*sysService.RequestPeople, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("remove %d %d", id, userID))
	return f.People(ctx, id)
}

func (fakeRequests) Messages(_ context.Context, id uint64) (sysTypes.ProjectRequestMessageSet, error) {
	return sysTypes.ProjectRequestMessageSet{{ID: 90, RequestID: id, Body: "<p>Looking</p>", CreatedBy: 7}}, nil
}

func (f fakeRequests) PostMessage(_ context.Context, id uint64, body string) (*sysTypes.ProjectRequestMessage, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("post %d %s", id, body))
	return &sysTypes.ProjectRequestMessage{ID: 91, RequestID: id, Body: body}, nil
}

func (f fakeRequests) EditMessage(_ context.Context, id, messageID uint64, body string) (*sysTypes.ProjectRequestMessage, error) {
	*f.calls = append(*f.calls, fmt.Sprintf("edit %d %d %s", id, messageID, body))
	return &sysTypes.ProjectRequestMessage{ID: messageID, RequestID: id, Body: body}, nil
}

func withRequestFakes(t *testing.T) fakeRequests {
	t.Helper()
	f := fakeRequests{
		fakeRecords: newFake[sysTypes.ProjectRequest, sysTypes.ProjectRequestSet, sysTypes.ProjectRequestFilter](
			func(r *sysTypes.ProjectRequest) uint64 { return r.ID }, func(r *sysTypes.ProjectRequest, id uint64) { r.ID = id },
			&sysTypes.ProjectRequest{
				ID: 500, ProjectID: draftProjectID, RevisionID: activeProjectID, Type: sysTypes.ProjectRequestIncident, RefNo: 3,
				Title: "Bulk deletion", Status: "new", Priority: "high", Source: "monitoring", RuleID: 81, Untriaged: true,
				Meta: sysTypes.ProjectRequestMeta{Tags: []string{"tickets"}, Impact: "high", Urgency: "high", Fields: map[string]string{"detection_method": "agent", "environment": "production"},
					Advice: &sysTypes.ProjectRequestAdvice{Queue: "first_line", Impact: "high", Urgency: "high"}},
				CreatedAt: time.Date(2026, 10, 22, 9, 0, 0, 0, time.UTC),
			},
			&sysTypes.ProjectRequest{ID: 501, ProjectID: otherProjectID, RevisionID: otherProjectID, Type: sysTypes.ProjectRequestTask, RefNo: 1, Title: "Elsewhere"},
		),
		searched: &sysTypes.ProjectRequestFilter{},
		assigned: &[]uint64{},
		calls:    &[]string{},
	}

	orig := requestService
	t.Cleanup(func() { requestService = orig })
	requestService = func() sysService.ProjectRequestService { return f }
	return f
}

func TestProjectRequestToolContracts(t *testing.T) {
	reg := projectTools(t)
	for name, want := range map[string][]string{
		"system_project_request_lookup": {"projectID"},
		"system_project_request_create": {"projectID", "type", "title"},
		"system_project_request_update": {"projectID", "requestID"},
		"system_project_request_assign": {"projectID", "requestIDs"},

		"system_project_request_person_add":     {"projectID", "requestID", "kind"},
		"system_project_request_person_remove":  {"projectID", "requestID"},
		"system_project_request_message_create": {"projectID", "requestID", "body"},
		"system_project_request_message_update": {"projectID", "requestID", "messageID", "body"},
	} {
		tool, ok := reg.tools[name]
		require.True(t, ok, name)
		assert.ElementsMatch(t, want, tool.InputSchema.Required, name)
	}
	assert.NotContains(t, reg.tools, "system_project_request_delete", "requests are not deleted through MCP")
	assert.Contains(t, reg.tools["system_project_request_create"].InputSchema.Properties["fields"].(map[string]any)["description"],
		"severity (critical_serious, major, minor, cosmetic)", "the fields are documented from the type's own")
}

// A request is raised on the version named, with the
// console's labels read as keys.
func TestProjectRequestCreateOnAPublishedVersion(t *testing.T) {
	fakes := withRequestFakes(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_request_create", map[string]any{
		"projectID": pid(activeProjectID), "type": "Incident", "title": "Override rate", "impact": "Medium", "urgency": "High",
		"fields": map[string]any{"severity": "Critical/Serious", "service_or_component": "Replies"},
		"tags":   []any{"replies"},
	})
	require.NoError(t, err)
	require.Len(t, fakes.created, 1)
	got := fakes.created[0]
	assert.Equal(t, activeProjectID, got.ProjectID, "raised on the version named")
	assert.Equal(t, sysTypes.ProjectRequestIncident, got.Type)
	assert.Equal(t, []string{"medium", "high"}, []string{got.Meta.Impact, got.Meta.Urgency})
	assert.Equal(t, map[string]string{"severity": "critical_serious", "service_or_component": "Replies"}, got.Meta.Fields)
	assert.Equal(t, []string{"replies"}, got.Meta.Tags)
	assert.True(t, got.Untriaged, "an agent's request waits in Triage")
	assert.Contains(t, out["url"], "/desk/incidents?project=2&panel=", "a live request opens in the Service Desk")

	for name, args := range map[string]map[string]any{
		"an unknown type":             {"type": "bug"},
		"a field of no such type":     {"type": "incident", "fields": `{"product_area":"Pages"}`},
		"a field value not allowed":   {"type": "incident", "fields": `{"severity":"huge"}`},
		"a field on a type of none":   {"type": "task", "fields": `{"severity":"major"}`},
		"an impact that is no level":  {"type": "incident", "impact": "huge"},
		"an urgency that is no level": {"type": "incident", "urgency": "now"},
		"an unknown status":           {"type": "incident", "status": "open"},
		"a due date that is no date":  {"type": "incident", "dueAt": "tomorrow"},
	} {
		args["projectID"], args["title"] = pid(activeProjectID), "X"
		_, err = reg.call(t, "system_project_request_create", args)
		require.Error(t, err, name)
	}
	assert.Len(t, fakes.created, 1, "a refused call reached the service")
}

// An update lays what was sent over the stored request; fields merge by key
// and one sent empty is removed.
func TestProjectRequestUpdateMerges(t *testing.T) {
	fakes := withRequestFakes(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_request_update", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500), "status": "Waiting on customer",
		"urgency": "Low", "fields": `{"environment":"","severity":"Minor"}`,
	})
	require.NoError(t, err)
	require.Len(t, fakes.updated, 1)
	got := fakes.updated[0]
	assert.Equal(t, "waiting_customer", got.Status)
	assert.Equal(t, map[string]string{"detection_method": "agent", "severity": "minor"}, got.Meta.Fields)
	assert.Equal(t, []string{"high", "low"}, []string{got.Meta.Impact, got.Meta.Urgency}, "the urgency sent, the impact kept")
	assert.Equal(t, "Bulk deletion", got.Title)
	assert.Equal(t, []string{"tickets"}, got.Meta.Tags)
	assert.Equal(t, "INC-0003", out["ref"])
	assert.Equal(t, "81", out["ruleID"])
	assert.True(t, got.Untriaged, "a change leaves it in Triage")

	_, err = reg.call(t, "system_project_request_update", map[string]any{"projectID": pid(activeProjectID), "requestID": pid(500), "triaged": true})
	require.NoError(t, err)
	assert.False(t, fakes.updated[1].Untriaged, "confirmed when it says so")

	_, err = reg.call(t, "system_project_request_update", map[string]any{"projectID": pid(activeProjectID), "requestID": pid(500), "title": " "})
	require.Error(t, err, "the title cannot be emptied")

	_, err = reg.call(t, "system_project_request_update", map[string]any{"projectID": pid(draftProjectID), "requestID": pid(501), "status": "closed"})
	require.ErrorContains(t, err, "request 501 belongs to project 3")
	assert.Len(t, fakes.updated, 2)
}

// A list follows the filters, "open" standing for every status before
// resolved, newest first.
func TestProjectRequestLookup(t *testing.T) {
	fakes := withRequestFakes(t)
	reg := projectTools(t)

	_, err := reg.call(t, "system_project_request_lookup", map[string]any{
		"projectID": pid(activeProjectID), "type": "feature request", "status": "open", "revisionID": pid(activeProjectID),
	})
	require.NoError(t, err)
	assert.Equal(t, sysTypes.ProjectRequestFeature, fakes.searched.Type)
	assert.Equal(t, sysTypes.ProjectRequestOpenStatuses, fakes.searched.Status)
	assert.Equal(t, activeProjectID, fakes.searched.RevisionID)
	assert.Equal(t, "createdAt", fakes.searched.Sort[0].Column)
	assert.False(t, fakes.searched.Untriaged)

	_, err = reg.call(t, "system_project_request_lookup", map[string]any{"projectID": pid(activeProjectID), "untriaged": true})
	require.NoError(t, err)
	assert.True(t, fakes.searched.Untriaged, "only those awaiting triage")

	out, err := reg.call(t, "system_project_request_lookup", map[string]any{"projectID": pid(activeProjectID), "requestID": pid(500)})
	require.NoError(t, err)
	assert.Equal(t, "Bulk deletion", out["title"])
	assert.Equal(t, true, out["untriaged"])
	assert.Equal(t, "first_line", out["advice"].(map[string]any)["queue"], "with what the triage advisor recommended")
	assert.Equal(t, pid(activeProjectID), out["revisionID"])
	assert.Equal(t, map[string]any{
		"entries": []any{map[string]any{"actionID": "9", "at": "2026-10-22T09:00:00Z", "event": "created", "actorID": "7"}},
		"users":   map[string]any{"7": "Ana Novak"},
	}, out["timeline"], "one request comes with its timeline")

	people := out["people"].(map[string]any)
	assert.Equal(t, []any{"7", "8"}, people["eligible"], "one request comes with its people")
	assert.Equal(t, "watcher", people["people"].([]any)[0].(map[string]any)["kind"])
	assert.Equal(t, "<p>Looking</p>", out["discussion"].([]any)[0].(map[string]any)["body"], "and its discussion")

	_, err = reg.call(t, "system_project_request_lookup", map[string]any{"projectID": pid(draftProjectID), "requestID": pid(501)})
	require.Error(t, err, "a request of another project is not read")
}

// People are put on a request and taken off it, the caller when no one is
// named; a request of another project is refused before the service is asked.
func TestProjectRequestPeople(t *testing.T) {
	fakes := withRequestFakes(t)
	reg := projectTools(t)
	me := auth.SetIdentityToContext(context.Background(), auth.Authenticated(42))

	out, err := reg.callIn(me, t, "system_project_request_person_add", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500), "kind": "Watcher",
	})
	require.NoError(t, err)
	assert.Equal(t, "500", out["requestID"])
	assert.Equal(t, []any{"7", "8"}, out["people"].(map[string]any)["eligible"])

	_, err = reg.callIn(me, t, "system_project_request_person_add", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500), "kind": "collaborator", "userID": pid(8),
	})
	require.NoError(t, err)
	_, err = reg.callIn(me, t, "system_project_request_person_remove", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500),
	})
	require.NoError(t, err)
	_, err = reg.callIn(me, t, "system_project_request_person_remove", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500), "userID": pid(8),
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"add 500 42 watcher", "add 500 8 collaborator", "remove 500 42", "remove 500 8"}, *fakes.calls,
		"the caller when no one is named")

	*fakes.calls = nil
	_, err = reg.callIn(me, t, "system_project_request_person_add", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500), "kind": "owner",
	})
	require.Error(t, err, "a kind that is neither")
	_, err = reg.callIn(me, t, "system_project_request_person_add", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500),
	})
	require.Error(t, err, "no kind")
	_, err = reg.callIn(me, t, "system_project_request_person_add", map[string]any{
		"projectID": pid(draftProjectID), "requestID": pid(501), "kind": "watcher",
	})
	require.Error(t, err, "a request of another project")
	assert.Empty(t, *fakes.calls, "nothing reached the service")
}

// Messages are posted to and edited on a request of the project named.
func TestProjectRequestMessages(t *testing.T) {
	fakes := withRequestFakes(t)
	reg := projectTools(t)

	body := `<p>Over to <span data-type="mention" data-id="8">@Luka Horvat</span></p>`
	out, err := reg.call(t, "system_project_request_message_create", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500), "body": body,
	})
	require.NoError(t, err)
	assert.Equal(t, body, out["message"].(map[string]any)["body"])

	_, err = reg.call(t, "system_project_request_message_update", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500), "messageID": pid(91), "body": "<p>Over to Luka</p>",
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"post 500 " + body, "edit 500 91 <p>Over to Luka</p>"}, *fakes.calls)

	*fakes.calls = nil
	_, err = reg.call(t, "system_project_request_message_update", map[string]any{
		"projectID": pid(activeProjectID), "requestID": pid(500), "body": "x",
	})
	require.Error(t, err, "no message named")
	_, err = reg.call(t, "system_project_request_message_create", map[string]any{
		"projectID": pid(draftProjectID), "requestID": pid(501), "body": "x",
	})
	require.Error(t, err, "a request of another project")
	assert.Empty(t, *fakes.calls)
}

// Several requests are assigned in one call, to the caller unless a member
// is named.
func TestProjectRequestAssign(t *testing.T) {
	fakes := withRequestFakes(t)
	reg := projectTools(t)

	out, err := reg.call(t, "system_project_request_assign", map[string]any{
		"projectID": pid(activeProjectID), "requestIDs": []any{pid(500), pid(502)},
	})
	require.NoError(t, err)
	assert.Equal(t, []uint64{activeProjectID, 0, 500, 502}, *fakes.assigned, "the version named, the caller, the requests")
	assert.Equal(t, "INC-0003", out["requests"].([]any)[0].(map[string]any)["ref"])

	*fakes.assigned = nil
	_, err = reg.call(t, "system_project_request_assign", map[string]any{
		"projectID": pid(activeProjectID), "requestIDs": `["500"]`, "assigneeID": pid(77),
	})
	require.NoError(t, err)
	assert.Equal(t, []uint64{activeProjectID, 77, 500}, *fakes.assigned)

	_, err = reg.call(t, "system_project_request_assign", map[string]any{"projectID": pid(activeProjectID), "requestIDs": []any{"x"}})
	require.Error(t, err, "an ID that is no number")
}
