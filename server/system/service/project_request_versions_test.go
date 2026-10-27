package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A request is tagged with every version from the one it was raised on to the
// last one it was carried over to, and is archived once the Current version
// is not among them.
func TestRequestVersions_Tags(t *testing.T) {
	v1 := &types.Project{ID: 1, Status: types.ProjectStatusDeprecated}
	v2 := &types.Project{ID: 2, Status: types.ProjectStatusDeprecated, Revision: 1}
	v3 := &types.Project{ID: 3, Status: types.ProjectStatusActive, Revision: 2}
	v4 := &types.Project{ID: 4, Status: types.ProjectStatusDraft, Revision: 3}
	vv := &requestVersions{chain: types.ProjectSet{v1, v2, v3, v4}, current: v3}

	carried := &types.ProjectRequest{RevisionID: 1, LastRevisionID: 3}
	left := &types.ProjectRequest{RevisionID: 2, LastRevisionID: 2}
	unstamped := &types.ProjectRequest{RevisionID: 3}

	require.Equal(t, []uint64{1, 2, 3}, vv.tags(carried))
	require.False(t, vv.archived(carried))
	require.Equal(t, []uint64{2}, vv.tags(left))
	require.True(t, vv.archived(left))
	require.Equal(t, []uint64{3}, vv.tags(unstamped), "its last version is the one it was raised on")
	require.False(t, vv.archived(unstamped))

	f := types.ProjectRequestFilter{}
	require.True(t, vv.filterTagged(&f, 2))
	require.Equal(t, []uint64{1, 2}, f.RevisionIDs, "raised on it or before it")
	require.Equal(t, []uint64{2, 3, 4}, f.LastRevisionIDs, "and carried over to it or past it")
	require.False(t, vv.filterTagged(&f, 99), "a version of no such chain")

	require.True(t, vv.isCurrent(3))
	require.False(t, vv.isCurrent(4), "the draft of a published chain is not Current")
	vv = &requestVersions{chain: types.ProjectSet{v4}, current: v4}
	require.True(t, vv.isCurrent(4), "the draft is Current while nothing is published")
}

// Requests are raised on the Current version only, by hand or by a rule: a
// rule on the draft of a published chain fires and keeps its evidence, and
// files nothing.
func TestProjectRequest_RaisedOnTheCurrentVersion(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)

	draft := &types.Project{ID: nextID(), Status: types.ProjectStatusDraft, ProjectID: root.ID, Revision: 2}
	draft.Handle = "request-draft-" + strconv.FormatUint(draft.ID, 10)
	require.NoError(t, store.CreateProject(ctx, s, draft))

	svc := &projectRequest{store: s, ac: &requestAC{edit: true}}
	inc := func(on uint64) *types.ProjectRequest {
		return &types.ProjectRequest{ProjectID: on, Type: types.ProjectRequestIncident, Title: "x"}
	}

	r, err := svc.Create(ctx, inc(rev.ID))
	require.NoError(t, err)
	require.Equal(t, rev.ID, r.LastRevisionID, "tagged with the version it was raised on")
	for _, on := range []uint64{root.ID, draft.ID} {
		_, err = svc.Create(ctx, inc(on))
		requireErrMessage(t, err, "requests are raised on the project's current version only")
	}

	rule := &types.ProjectMonitoringRule{
		ID: nextID(), ProjectID: draft.ID, Name: "Draft rule", Status: "active", Pattern: "single", CreatedAt: time.Now(),
		Meta: types.ProjectMonitoringRuleMeta{Actions: []types.ProjectMonitoringRuleAction{{ID: "a1", Type: types.ProjectRequestIncident, Title: "never filed"}}},
	}
	require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, rule))

	_, err = svc.FileRuleAction(ctx, draft.ID, rule.ID, "a1")
	requireErrMessage(t, err, "requests are raised on the project's current version only")

	was := DefaultProjectRequest
	DefaultProjectRequest = svc
	t.Cleanup(func() { DefaultProjectRequest = was })

	rules := &projectMonitoringRule{store: s, ac: &mrReadAC{read: true}, actionlog: &mrLog{}}
	rules.fired(ctx, rule, []types.ProjectMonitoringRuleFiringMatch{{Step: 0, ActionID: nextID(), At: time.Now()}})

	firings, err := rules.Firings(ctx, rule.ID, 0)
	require.NoError(t, err)
	require.Len(t, firings, 1, "the firing and its evidence are kept")
	set, _, err := store.SearchProjectRequests(ctx, s, types.ProjectRequestFilter{RuleID: rule.ID})
	require.NoError(t, err)
	require.Empty(t, set, "and nothing is filed")
}

// Publishing carries the outgoing live version's open requests over to the
// version going live; completed ones stay tagged with the archived version
// only, and refuse changes.
func TestPublish_CarriesOpenRequestsOver(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	ctx := context.Background()

	v1 := seedRevisionProject(t, s, "project-request-carry-over")
	requests := &projectRequest{store: s, ac: &requestAC{edit: true}}

	open, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: v1.ID, Type: types.ProjectRequestIncident, Title: "Still open"})
	require.NoError(t, err)
	done, err := requests.Create(ctx, &types.ProjectRequest{
		ProjectID: v1.ID, Type: types.ProjectRequestIncident, Title: "Done with", Status: "resolved",
		Meta: types.ProjectRequestMeta{Resolution: "Fixed", Fields: map[string]string{"serious_incident_art73": "no"}},
	})
	require.NoError(t, err)

	v2, err := svc.CreateRevision(ctx, v1.ID)
	require.NoError(t, err)
	_, err = requests.Create(ctx, &types.ProjectRequest{ProjectID: v2.ID, Type: types.ProjectRequestIncident, Title: "x"})
	requireErrMessage(t, err, "requests are raised on the project's current version only")

	approveDraft(t, svc, s, v2)
	_, err = svc.Publish(ctx, v2.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)

	open, err = store.LookupProjectRequestByID(ctx, s, open.ID)
	require.NoError(t, err)
	require.Equal(t, []uint64{v1.ID, v2.ID}, []uint64{open.RevisionID, open.LastRevisionID}, "carried over")
	done, err = store.LookupProjectRequestByID(ctx, s, done.ID)
	require.NoError(t, err)
	require.Equal(t, []uint64{v1.ID, v1.ID}, []uint64{done.RevisionID, done.LastRevisionID}, "left on the archived version")

	tag := requests.VersionTagger(ctx, v1.ID)
	tags, archived := tag(open)
	require.Equal(t, []uint64{v1.ID, v2.ID}, tags)
	require.False(t, archived)
	tags, archived = tag(done)
	require.Equal(t, []uint64{v1.ID}, tags)
	require.True(t, archived)

	listed := func(versionID uint64) []string {
		set, _, err := requests.Search(ctx, types.ProjectRequestFilter{ProjectID: v2.ID, VersionID: versionID})
		require.NoError(t, err)
		out := make([]string, 0, len(set))
		for _, r := range set {
			out = append(out, r.Title)
		}
		return out
	}
	require.ElementsMatch(t, []string{"Still open", "Done with"}, listed(v1.ID))
	require.Equal(t, []string{"Still open"}, listed(v2.ID))
	require.Empty(t, listed(nextID()), "a version of no such chain")

	upd := *done
	upd.Status = "in_progress"
	_, err = requests.Update(ctx, &upd)
	requireErrMessage(t, err, "this request belongs to an archived version and can no longer be changed")

	upd = *open
	upd.Status = "in_progress"
	_, err = requests.Update(ctx, &upd)
	require.NoError(t, err, "worked on the version it was carried over to")

	_, err = requests.Create(ctx, &types.ProjectRequest{ProjectID: v1.ID, Type: types.ProjectRequestIncident, Title: "x"})
	requireErrMessage(t, err, "requests are raised on the project's current version only")
	r, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: v1.ID, RevisionID: v2.ID, Type: types.ProjectRequestIncident, Title: "On v2"})
	require.NoError(t, err)
	require.Equal(t, v2.ID, r.LastRevisionID)
}
