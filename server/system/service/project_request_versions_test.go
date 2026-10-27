package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// A request is tagged with every version from the one it was raised on to the
// last one it was carried over to. A live one is archived once the live
// version is not among them, a test one once its draft is no longer the
// draft. Live requests are raised on the live version, test ones on the draft.
func TestRequestVersions_Tags(t *testing.T) {
	v1 := &types.Project{ID: 1, Status: types.ProjectStatusDeprecated}
	v2 := &types.Project{ID: 2, Status: types.ProjectStatusDeprecated, Revision: 1}
	v3 := &types.Project{ID: 3, Status: types.ProjectStatusActive, Revision: 2}
	v4 := &types.Project{ID: 4, Status: types.ProjectStatusDraft, Revision: 3}
	vv := &requestVersions{chain: types.ProjectSet{v1, v2, v3, v4}, live: v3, draft: v4}

	carried := &types.ProjectRequest{RevisionID: 1, LastRevisionID: 3}
	left := &types.ProjectRequest{RevisionID: 2, LastRevisionID: 2}
	unstamped := &types.ProjectRequest{RevisionID: 3}
	test := &types.ProjectRequest{RevisionID: 4, LastRevisionID: 4, Test: true}
	stale := &types.ProjectRequest{RevisionID: 2, LastRevisionID: 2, Test: true}

	require.Equal(t, []uint64{1, 2, 3}, vv.tags(carried))
	require.False(t, vv.archived(carried))
	require.Equal(t, []uint64{2}, vv.tags(left))
	require.True(t, vv.archived(left))
	require.Equal(t, []uint64{3}, vv.tags(unstamped), "its last version is the one it was raised on")
	require.False(t, vv.archived(unstamped))
	require.False(t, vv.archived(test), "a test request is worked on the draft")
	require.True(t, vv.archived(stale), "a test request of a draft that went live")
	require.True(t, vv.archived(&types.ProjectRequest{RevisionID: 4, LastRevisionID: 4}), "a live request is never worked on the draft")

	f := types.ProjectRequestFilter{}
	require.True(t, vv.filterTagged(&f, 2))
	require.Equal(t, []uint64{1, 2}, f.RevisionIDs, "raised on it or before it")
	require.Equal(t, []uint64{2, 3, 4}, f.LastRevisionIDs, "and carried over to it or past it")
	require.False(t, vv.filterTagged(&f, 99), "a version of no such chain")

	raises := func(id uint64) [2]bool {
		test, ok := vv.raisesOn(id)
		return [2]bool{test, ok}
	}
	require.Equal(t, [2]bool{false, true}, raises(3), "live on the live version")
	require.Equal(t, [2]bool{true, true}, raises(4), "tests on the draft")
	require.Equal(t, [2]bool{false, false}, raises(2), "nothing on an archived version")

	vv = &requestVersions{chain: types.ProjectSet{v4}, draft: v4}
	require.Equal(t, [2]bool{true, true}, raises(4), "tests on the draft while nothing is published")
	require.True(t, vv.archived(unstamped), "nothing is live to work a live request on")
}

// Requests are raised on the live version, and as tests on the draft, each
// kind numbered on its own; never on an archived version. A rule of the draft
// files tests and the live version's live requests, and a repeat firing folds
// only into a request of its own kind. A list leaves tests out unless it names
// the draft.
func TestProjectRequest_RaisedLiveOrAsATest(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)

	draft := &types.Project{ID: nextID(), Status: types.ProjectStatusDraft, ProjectID: root.ID, Revision: 2}
	draft.Handle = "request-draft-" + strconv.FormatUint(draft.ID, 10)
	require.NoError(t, store.CreateProject(ctx, s, draft))

	svc := &projectRequest{store: s, ac: &requestAC{edit: true}}
	inc := func(on uint64, title string) *types.ProjectRequest {
		return &types.ProjectRequest{ProjectID: on, Type: types.ProjectRequestIncident, Title: title}
	}
	raise := func(on uint64, title string) *types.ProjectRequest {
		t.Helper()
		r, err := svc.Create(ctx, inc(on, title))
		require.NoError(t, err)
		return r
	}

	live := raise(rev.ID, "Live one")
	require.False(t, live.Test)
	require.Equal(t, "INC-0001", live.Ref())
	require.Equal(t, rev.ID, live.LastRevisionID, "tagged with the version it was raised on")

	tried := raise(draft.ID, "Tried out")
	require.True(t, tried.Test, "raised on the draft")
	require.Equal(t, "TEST-INC-0001", tried.Ref(), "numbered apart from the live ones")
	require.Contains(t, tried.Link(), "/projects/"+strconv.FormatUint(draft.ID, 10)+"/manage/incidents?panel=", "a test opens in its draft's Manage")
	require.Contains(t, live.Link(), "/desk/incidents?project="+strconv.FormatUint(root.ID, 10), "a live one in the Service Desk")
	require.Equal(t, "TEST-INC-0002", raise(draft.ID, "Tried again").Ref())
	require.Equal(t, "INC-0002", raise(rev.ID, "Live two").Ref(), "the live numbers have no gap")

	_, err := svc.Create(ctx, inc(root.ID, "x"))
	requireErrMessage(t, err, "requests are raised on the project's live version or its draft only")

	upd := *tried
	upd.Status = "in_progress"
	_, err = svc.Update(ctx, &upd)
	require.NoError(t, err, "a test request is worked on its draft")

	titles := func(f types.ProjectRequestFilter) []string {
		t.Helper()
		set, _, err := svc.Search(ctx, f)
		require.NoError(t, err)
		out := []string{}
		for _, r := range set {
			// The in-memory store is the whole package's.
			if r.ProjectID == root.ID {
				out = append(out, r.Title)
			}
		}
		return out
	}
	require.ElementsMatch(t, []string{"Live one", "Live two"}, titles(types.ProjectRequestFilter{ProjectID: rev.ID}), "a list leaves tests out")
	require.ElementsMatch(t, []string{"Live one", "Live two"}, titles(types.ProjectRequestFilter{}), "so does the desk's")
	require.ElementsMatch(t, []string{"Live one", "Live two"}, titles(types.ProjectRequestFilter{ProjectID: rev.ID, VersionID: rev.ID}))
	require.ElementsMatch(t, []string{"Tried out", "Tried again"}, titles(types.ProjectRequestFilter{ProjectID: draft.ID, VersionID: draft.ID}), "the draft lists its tests")
	require.ElementsMatch(t, []string{"Tried out", "Tried again"}, titles(types.ProjectRequestFilter{ProjectID: root.ID, RevisionID: draft.ID}))

	// The draft's rule is a copy of the live one's, its action under the same ID.
	act := types.ProjectMonitoringRuleAction{ID: "a1", Type: types.ProjectRequestIncident, Title: "Filed"}
	rule := func(on uint64) *types.ProjectMonitoringRule {
		r := &types.ProjectMonitoringRule{
			ID: nextID(), ProjectID: on, Name: "Rule", Status: "active", Pattern: "single", CreatedAt: time.Now(),
			Meta: types.ProjectMonitoringRuleMeta{Actions: []types.ProjectMonitoringRuleAction{act}},
		}
		require.NoError(t, store.CreateProjectMonitoringRule(ctx, s, r))
		return r
	}
	liveRule, draftRule, oldRule := rule(rev.ID), rule(draft.ID), rule(root.ID)

	file := func(r *types.ProjectMonitoringRule) *types.ProjectRequest {
		t.Helper()
		res, err := svc.FileFromRule(ctx, r, act, nextID())
		require.NoError(t, err)
		return res
	}
	filedLive := file(liveRule)
	require.False(t, filedLive.Test)
	require.Equal(t, "INC-0003", filedLive.Ref())

	filedTest := file(draftRule)
	require.True(t, filedTest.Test, "the draft's rule files a test")
	require.NotEqual(t, filedLive.ID, filedTest.ID, "and does not fold into the live one")
	require.Equal(t, "TEST-INC-0003", filedTest.Ref())

	again := file(draftRule)
	require.Equal(t, filedTest.ID, again.ID, "a test firing folds into the test one")
	require.Equal(t, 1, again.Meta.Repeats)
	again = file(liveRule)
	require.Equal(t, filedLive.ID, again.ID, "a live firing folds into the live one")
	require.Equal(t, 1, again.Meta.Repeats)

	_, err = svc.FileFromRule(ctx, oldRule, act, nextID())
	requireErrMessage(t, err, "requests are raised on the project's live version or its draft only")

	was := DefaultProjectRequest
	DefaultProjectRequest = svc
	t.Cleanup(func() { DefaultProjectRequest = was })

	rules := &projectMonitoringRule{store: s, ac: &mrReadAC{read: true}, actionlog: &mrLog{}}
	rules.fired(ctx, oldRule, []types.ProjectMonitoringRuleFiringMatch{{Step: 0, ActionID: nextID(), At: time.Now()}})

	firings, err := rules.Firings(ctx, oldRule.ID, 0)
	require.NoError(t, err)
	require.Len(t, firings, 1, "an archived version's rule keeps its firing and evidence")
	set, _, err := store.SearchProjectRequests(ctx, s, types.ProjectRequestFilter{RuleID: oldRule.ID, Test: filter.StateInclusive})
	require.NoError(t, err)
	require.Empty(t, set, "and files nothing")
}

// Publishing carries the outgoing live version's open requests over to the
// version going live; completed ones stay tagged with the archived version
// only, and refuse changes. The draft's test requests are deleted.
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
	tried, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: v2.ID, Type: types.ProjectRequestIncident, Title: "Tried out"})
	require.NoError(t, err)
	require.True(t, tried.Test)

	approveDraft(t, svc, s, v2)
	_, err = svc.Publish(ctx, v2.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)

	open, err = store.LookupProjectRequestByID(ctx, s, open.ID)
	require.NoError(t, err)
	require.Equal(t, []uint64{v1.ID, v2.ID}, []uint64{open.RevisionID, open.LastRevisionID}, "carried over")
	done, err = store.LookupProjectRequestByID(ctx, s, done.ID)
	require.NoError(t, err)
	require.Equal(t, []uint64{v1.ID, v1.ID}, []uint64{done.RevisionID, done.LastRevisionID}, "left on the archived version")
	tried, err = store.LookupProjectRequestByID(ctx, s, tried.ID)
	require.NoError(t, err)
	require.NotNil(t, tried.DeletedAt, "the draft's test request is deleted")
	require.Nil(t, open.DeletedAt)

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
	requireErrMessage(t, err, "requests are raised on the project's live version or its draft only")
	r, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: v1.ID, RevisionID: v2.ID, Type: types.ProjectRequestIncident, Title: "On v2"})
	require.NoError(t, err)
	require.Equal(t, v2.ID, r.LastRevisionID)
	require.False(t, r.Test)
	require.Equal(t, "INC-0003", r.Ref(), "the deleted test took no live number")
}

// A first publish deletes the test requests raised while nothing was live,
// and the first live request is INC-0001.
func TestFirstPublish_DeletesTheTestRequests(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	nsID := nextID()
	require.NoError(t, store.CreateComposeNamespace(ctx, s, &composeTypes.Namespace{
		ID: nsID, Slug: "ns-requests-first-" + strconv.FormatUint(nsID, 10), Name: "namespace",
	}))
	draft := &types.Project{
		ID:     nextID(),
		Handle: "requests-first-" + strconv.FormatUint(nsID, 10),
		Status: types.ProjectStatusDraft,
		Config: types.ProjectConfig{NamespaceID: nsID},
	}
	require.NoError(t, store.CreateProject(ctx, s, draft))

	requests := &projectRequest{store: s, ac: &requestAC{edit: true}}
	tried, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: draft.ID, Type: types.ProjectRequestIncident, Title: "Tried out"})
	require.NoError(t, err)
	require.Equal(t, "TEST-INC-0001", tried.Ref())

	approveDraft(t, svc, s, draft)
	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true})
	require.NoError(t, err)

	tried, err = store.LookupProjectRequestByID(ctx, s, tried.ID)
	require.NoError(t, err)
	require.NotNil(t, tried.DeletedAt, "deleted as its draft went live")

	r, err := requests.Create(ctx, &types.ProjectRequest{ProjectID: draft.ID, Type: types.ProjectRequestIncident, Title: "Live"})
	require.NoError(t, err)
	require.False(t, r.Test)
	require.Equal(t, "INC-0001", r.Ref())
}
