package service

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// requestAC lets a caller edit Manage sections of the chain, or not; the
// component-wide create is never held, so a raise rests on the section.
// Incidents are editable, and so are the `areas` named.
type requestAC struct {
	edit  bool
	areas []string
}

func (requestAC) CanCreateProjectRequest(context.Context) bool  { return false }
func (requestAC) CanSearchProjectRequests(context.Context) bool { return true }
func (requestAC) CanReadProjectRequest(context.Context, *types.ProjectRequest) bool {
	return true
}
func (ac requestAC) CanUpdateProjectRequest(context.Context, *types.ProjectRequest) bool {
	return ac.edit
}
func (ac requestAC) CanDeleteProjectRequest(context.Context, *types.ProjectRequest) bool {
	return ac.edit
}
func (ac requestAC) CanEditChainSection(_ context.Context, _ uint64, areas ...string) bool {
	return ac.edit && len(areas) == 1 && (areas[0] == "manage.incidents" || slices.Contains(ac.areas, areas[0]))
}

// A request raised on a published version belongs to the chain, names that
// version, is numbered per type, and is held to its type's fields.
func TestProjectRequest_RaisedOnAVersion(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)

	ac := &requestAC{edit: true}
	svc := &projectRequest{store: s, ac: ac}

	inc := func(title string) *types.ProjectRequest {
		return &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: title}
	}

	first, err := svc.Create(ctx, inc(" Bulk deletion "))
	require.NoError(t, err)
	require.Equal(t, root.ID, first.ProjectID, "filed under the chain root")
	require.Equal(t, rev.ID, first.RevisionID, "raised on the version it was asked on")
	require.Equal(t, "INC-0001", first.Ref())
	require.Equal(t, "Bulk deletion", first.Title)
	require.Equal(t, []string{"new", "medium", "portal"}, []string{first.Status, first.Priority, first.Source})

	second, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: root.ID, RevisionID: rev.ID, Type: types.ProjectRequestIncident, Title: "second"})
	require.NoError(t, err)
	require.Equal(t, "INC-0002", second.Ref(), "numbered within the chain and type")

	other := &types.Project{ID: nextID(), Status: types.ProjectStatusActive}
	other.Handle = "request-other-" + strconv.FormatUint(other.ID, 10)
	require.NoError(t, store.CreateProject(ctx, s, other))
	_, err = svc.Create(ctx, &types.ProjectRequest{ProjectID: root.ID, RevisionID: other.ID, Type: types.ProjectRequestIncident, Title: "x"})
	requireErrMessage(t, err, "the version must be one of this project's own")

	set, _, err := svc.Search(ctx, types.ProjectRequestFilter{ProjectID: rev.ID, RevisionID: rev.ID, Type: types.ProjectRequestIncident})
	require.NoError(t, err)
	require.Len(t, set, 2, "listed from the version")

	for _, c := range []struct {
		name string
		r    *types.ProjectRequest
		msg  string
	}{
		{"no title", inc("  "), "a request needs a title"},
		{"unknown status", &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Status: "open"}, "a request's type, status, priority or source is not one of the allowed values"},
		{"unknown type", &types.ProjectRequest{ProjectID: rev.ID, Type: "bug", Title: "x"}, "a request's type, status, priority or source is not one of the allowed values"},
		{"a field of no type", &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Meta: types.ProjectRequestMeta{Fields: map[string]string{"product_area": "Pages"}}}, "a field is not part of this request type, or its value is not one of the allowed values"},
		{"a value it does not allow", &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Meta: types.ProjectRequestMeta{Fields: map[string]string{"impact": "huge"}}}, "a field is not part of this request type, or its value is not one of the allowed values"},
		{"resolved with no note", &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Status: "resolved"}, "resolving a request needs a resolution note"},
		{"an assignee who is no member", &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", AssigneeID: nextID()}, "the assignee must be a member of this project"},
		{"a scenario of no such version", &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", RiskScenarioID: nextID()}, "the risk scenario must be one of the version's own"},
	} {
		_, err = svc.Create(ctx, c.r)
		requireErrMessage(t, err, c.msg)
	}

	ac.edit = false
	_, err = svc.Create(ctx, inc("not mine to raise"))
	requireErrMessage(t, err, "not allowed to raise this request")
	_, err = svc.Update(ctx, &types.ProjectRequest{ID: first.ID, Title: "x", Status: "new", Priority: "low", Source: "portal"})
	requireErrMessage(t, err, "not allowed to update this request")
}

// Each type is held to its own fields: it takes its own, with the values a
// restricted one allows, and no other's.
func TestProjectRequest_TypeFields(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true, areas: []string{
		"manage.features", "manage.tasks", "manage.privacy", "manage.reviews", "manage.backlog",
	}}}

	raise := func(typ string, fields map[string]string) (*types.ProjectRequest, error) {
		return svc.Create(ctx, &types.ProjectRequest{
			ProjectID: rev.ID, Type: typ, Title: "x",
			Meta: types.ProjectRequestMeta{Fields: fields},
		})
	}

	fr, err := raise(types.ProjectRequestFeature, map[string]string{
		"category": "safeguard", "problem_statement": "Reviewers cannot see why a reply was refused",
	})
	require.NoError(t, err)
	require.Equal(t, "FR-0001", fr.Ref())
	require.Equal(t, "safeguard", fr.Meta.Fields["category"])

	tsk, err := raise(types.ProjectRequestTask, map[string]string{"task_type": "remediation", "approval_required": "required"})
	require.NoError(t, err)
	require.Equal(t, "TSK-0001", tsk.Ref())

	for typ, want := range map[string]struct {
		ref    string
		fields map[string]string
	}{
		types.ProjectRequestPrivacy: {"PRV-0001", map[string]string{
			"privacy_request_type": "erasure", "legal_regime": "uk_gdpr", "statutory_due_at": "2026-11-23T00:00",
		}},
		types.ProjectRequestReview: {"REV-0001", map[string]string{
			"review_type": "post_incident", "framework": "iso_42001", "review_scope": "The refusal log since v2",
		}},
		types.ProjectRequestBacklog: {"BLG-0001", map[string]string{
			"issue_type": "technical_debt", "severity": "high", "backlog_state": "ready",
		}},
	} {
		r, err := raise(typ, want.fields)
		require.NoError(t, err, typ)
		require.Equal(t, want.ref, r.Ref())
		got := maps.Clone(r.Meta.Fields)
		if typ == types.ProjectRequestPrivacy {
			require.Equal(t, r.ResolveBy.UTC().Format(time.RFC3339), got["statutory_due_at"], "a statutory due date is the clock's, whatever was sent")
			delete(got, "statutory_due_at")
			delete(want.fields, "statutory_due_at")
		}
		require.Equal(t, want.fields, got)
	}

	for _, c := range []struct {
		name   string
		typ    string
		fields map[string]string
	}{
		{"a category it does not allow", types.ProjectRequestFeature, map[string]string{"category": "banana"}},
		{"an incident's field on a feature", types.ProjectRequestFeature, map[string]string{"environment": "production"}},
		{"a feature's field on a task", types.ProjectRequestTask, map[string]string{"product_area": "pages"}},
		{"a task type it does not allow", types.ProjectRequestTask, map[string]string{"task_type": "nap"}},
		{"a privacy request type it does not allow", types.ProjectRequestPrivacy, map[string]string{"privacy_request_type": "gossip"}},
		{"an incident's severity on a backlog item", types.ProjectRequestBacklog, map[string]string{"severity": "critical_serious"}},
		{"a backlog field on a review", types.ProjectRequestReview, map[string]string{"issue_type": "bug"}},
	} {
		_, err = raise(c.typ, c.fields)
		requireErrMessage(t, err, "a field is not part of this request type, or its value is not one of the allowed values")
	}
}

// Resolving takes a note and stamps the time; reopening clears it. The type,
// version and number stay as raised.
func TestProjectRequest_Resolving(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}}

	r, err := svc.Create(ctx, &types.ProjectRequest{
		ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "Override rate",
		Meta: types.ProjectRequestMeta{Fields: map[string]string{"severity": "major", "detected_at": " "}},
	})
	require.NoError(t, err)
	require.Equal(t, map[string]string{"severity": "major"}, r.Meta.Fields, "empty fields are dropped")

	upd := *r
	upd.Type, upd.RevisionID, upd.RefNo = types.ProjectRequestTask, nextID(), 99
	upd.Status = "resolved"
	_, err = svc.Update(ctx, &upd)
	requireErrMessage(t, err, "resolving a request needs a resolution note")

	upd.Meta.Resolution = "Rolled the safeguard back"
	upd.Meta.Fields = map[string]string{"impact": "widespread", "serious_incident_art73": "no"}
	r, err = svc.Update(ctx, &upd)
	require.NoError(t, err)
	require.Equal(t, "resolved", r.Status)
	require.NotNil(t, r.ResolvedAt)
	require.Equal(t, types.ProjectRequestIncident, r.Type, "the type stays as raised")
	require.Equal(t, rev.ID, r.RevisionID, "and the version")
	require.Equal(t, 1, r.RefNo, "and the number")

	upd = *r
	upd.Status = "in_progress"
	r, err = svc.Update(ctx, &upd)
	require.NoError(t, err)
	require.Nil(t, r.ResolvedAt, "reopened")
}

// A request is resolved only once its required backlog items are done; an
// optional one does not keep it open, and an update keeps whether an item is
// required as the rule filed it.
func TestProjectRequest_BlockedByItsBacklog(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true, areas: []string{"manage.backlog"}}}

	inc, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "Override rate"})
	require.NoError(t, err)
	item := func(title string, blocks bool) *types.ProjectRequest {
		r := &types.ProjectRequest{
			ID: nextID(), ProjectID: inc.ProjectID, RevisionID: rev.ID, Type: types.ProjectRequestBacklog, Title: title,
			Status: types.ProjectRequestStatusNew, Priority: "medium", Source: "monitoring", ParentID: inc.ID, CreatedAt: time.Now(),
			Meta: types.ProjectRequestMeta{BlocksParent: blocks},
		}
		require.NoError(t, store.CreateProjectRequest(ctx, s, r))
		return r
	}
	item("Optional", false)
	required := item("Required", true)

	resolve := func() error {
		upd := *inc
		upd.Status, upd.Meta.Resolution = "resolved", "Rolled back"
		upd.Meta.Fields = map[string]string{"serious_incident_art73": "no"}
		_, err := svc.Update(ctx, &upd)
		return err
	}
	requireErrMessage(t, resolve(), "resolving this request needs its required backlog items done first")

	upd := *required
	upd.Title, upd.Meta.BlocksParent = "Still required", false
	required, err = svc.Update(ctx, &upd)
	require.NoError(t, err)
	require.True(t, required.Meta.BlocksParent, "kept as the rule filed it")
	requireErrMessage(t, resolve(), "resolving this request needs its required backlog items done first")

	upd = *required
	upd.Status, upd.Meta.Resolution = "resolved", "Guarded"
	_, err = svc.Update(ctx, &upd)
	require.NoError(t, err)
	require.NoError(t, resolve(), "the optional item still open does not block")
}

// An incident is resolved only once its questions are answered, Art. 73's
// with its case when it is a serious incident, unless its system is not
// high-risk, and personal data's when it is a privacy or security incident; a
// breach assessment only once Art. 33's is, and a data subject's request
// once its outcome is, a refusal with its reasons and the rights told; other
// requests ask nothing.
func TestProjectRequest_RegulatoryCheck(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true, areas: []string{"manage.privacy", "manage.tasks"}}}

	resolve := func(typ string, fields map[string]string) (*types.ProjectRequest, error) {
		r, err := svc.Create(ctx, &types.ProjectRequest{
			ProjectID: rev.ID, Type: typ, Title: "x", Meta: types.ProjectRequestMeta{Fields: fields},
		})
		require.NoError(t, err)
		upd := *r
		upd.Status, upd.Meta.Resolution = "resolved", "Done"
		return svc.Update(ctx, &upd)
	}
	const unanswered = "resolving this request needs its regulatory questions answered, with the reasons and the rights told when it is not wholly fulfilled"

	_, err := resolve(types.ProjectRequestIncident, nil)
	requireErrMessage(t, err, unanswered)
	_, err = resolve(types.ProjectRequestIncident, map[string]string{"serious_incident_art73": "yes"})
	requireErrMessage(t, err, unanswered)
	_, err = resolve(types.ProjectRequestIncident, map[string]string{"serious_incident_art73": "yes", "serious_incident_case": "other"})
	require.NoError(t, err)

	breach := map[string]string{"privacy_request_type": "breach_assessment"}
	_, err = resolve(types.ProjectRequestPrivacy, breach)
	requireErrMessage(t, err, unanswered)
	breach["authority_notification_art33"] = "no"
	_, err = resolve(types.ProjectRequestPrivacy, breach)
	require.NoError(t, err)

	_, err = resolve(types.ProjectRequestPrivacy, map[string]string{"privacy_request_type": "access"})
	requireErrMessage(t, err, unanswered)
	_, err = resolve(types.ProjectRequestPrivacy, map[string]string{"privacy_request_type": "access", "privacy_outcome": "fulfilled"})
	require.NoError(t, err, "only a breach assessment asks Art. 33")
	refused := map[string]string{"privacy_request_type": "access", "privacy_outcome": "refused", "refusal_reasons": "Manifestly unfounded"}
	_, err = resolve(types.ProjectRequestPrivacy, refused)
	requireErrMessage(t, err, unanswered)
	refused["rights_told"] = "yes"
	_, err = resolve(types.ProjectRequestPrivacy, refused)
	require.NoError(t, err, "a refusal gives its reasons and tells the person their rights")
	_, err = resolve(types.ProjectRequestPrivacy, map[string]string{"privacy_request_type": "complaint"})
	require.NoError(t, err, "a complaint is not a data subject's request")
	_, err = resolve(types.ProjectRequestTask, nil)
	require.NoError(t, err)

	_, err = resolve(types.ProjectRequestIncident, map[string]string{"incident_category": "security", "serious_incident_art73": "no"})
	requireErrMessage(t, err, unanswered)
	_, err = resolve(types.ProjectRequestIncident, map[string]string{"incident_category": "security", "serious_incident_art73": "no", "personal_data_affected": "no"})
	require.NoError(t, err, "a security incident says whether personal data was affected")

	minimal := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, RiskClass: types.AiSystemMinimal}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, minimal))
	r, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", AiSystemID: minimal.ID})
	require.NoError(t, err)
	upd := *r
	upd.Status, upd.Meta.Resolution = "resolved", "Done"
	_, err = svc.Update(ctx, &upd)
	require.NoError(t, err, "Art. 73 is not asked of an incident about a minimal-risk system")

	_, err = svc.Create(ctx, &types.ProjectRequest{
		ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Status: "resolved",
		Meta: types.ProjectRequestMeta{Resolution: "Done"},
	})
	requireErrMessage(t, err, unanswered)
}

// Deleting a project deletes its chain's requests with it.
func TestProjectRequest_GoesWithTheProject(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}}

	r, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x"})
	require.NoError(t, err)

	at := time.Now()
	_, err = cascadeChain(ctx, s, root.ID, &at, nil)
	require.NoError(t, err)

	got, err := store.LookupProjectRequestByID(ctx, s, r.ID)
	require.NoError(t, err)
	require.NotNil(t, got.DeletedAt)

	set, _, err := svc.Search(ctx, types.ProjectRequestFilter{ProjectID: root.ID, Deleted: filter.StateExcluded})
	require.NoError(t, err)
	require.Empty(t, set)
}

// With no project named, the desk lists every chain's requests in the
// caller's tenant; a version is only ever one project's.
func TestProjectRequest_AcrossProjects(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, revA := seedRevisionChain(t, s)
	_, revB := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}}

	a, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: revA.ID, Type: types.ProjectRequestIncident, Title: "in A"})
	require.NoError(t, err)
	b, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: revB.ID, Type: types.ProjectRequestIncident, Title: "in B"})
	require.NoError(t, err)

	ids := func(set types.ProjectRequestSet) (out []uint64) {
		for _, r := range set {
			out = append(out, r.ID)
		}
		return
	}

	set, _, err := svc.Search(ctx, types.ProjectRequestFilter{})
	require.NoError(t, err)
	require.Subset(t, ids(set), []uint64{a.ID, b.ID}, "both chains")

	set, _, err = svc.Search(ctx, types.ProjectRequestFilter{ProjectID: revB.ID})
	require.NoError(t, err)
	require.Equal(t, []uint64{b.ID}, ids(set), "one chain, by any of its versions")

	tenant := nextID()
	b.TenantID = tenant
	require.NoError(t, store.UpdateProjectRequest(ctx, s, b))
	set, _, err = svc.Search(scope.SetScopeToContext(ctx, scope.Scope{TenantID: tenant}), types.ProjectRequestFilter{})
	require.NoError(t, err)
	require.Equal(t, []uint64{b.ID}, ids(set), "only the caller's tenant")

	_, _, err = svc.Search(ctx, types.ProjectRequestFilter{VersionID: revA.ID})
	requireErrMessage(t, err, "project is required")
}

// newTestWorkItemStore is an upgraded in-memory sqlite store: the request
// service calls package-level store.* functions, so the tests run against a
// real store rather than a fake.
func newTestWorkItemStore(t *testing.T) store.Storer {
	t.Helper()
	ctx := context.Background()

	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	return s
}

// seedRevisionChain creates a root project and one revision branched off it:
// the chain HEAD (the revision) and the chain ROOT.
func seedRevisionChain(t *testing.T, s store.Storer) (root, rev *types.Project) {
	t.Helper()
	ctx := context.Background()

	// sqlite.ConnectInMemory hands every caller the same in-memory database, so
	// handles have to be unique across the whole package's tests, not just
	// within one of them.
	root = &types.Project{ID: nextID(), Status: types.ProjectStatusDeprecated}
	root.Handle = "work-item-scope-root-" + strconv.FormatUint(root.ID, 10)
	require.NoError(t, store.CreateProject(ctx, s, root))

	rev = &types.Project{ID: nextID(), Status: types.ProjectStatusActive, ProjectID: root.ID, Revision: 1}
	rev.Handle = "work-item-scope-rev-" + strconv.FormatUint(rev.ID, 10)
	require.NoError(t, store.CreateProject(ctx, s, rev))

	return root, rev
}

// A request is raised into a queue of its type: routed by where it came from
// and what kind it is unless one is named, moved to another of its type's,
// and kept when a save names none.
func TestProjectRequest_Queues(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true, areas: []string{"manage.privacy", "manage.backlog"}}}

	raise := func(r types.ProjectRequest) *types.ProjectRequest {
		t.Helper()
		r.ProjectID, r.Title = rev.ID, "x"
		res, err := svc.Create(ctx, &r)
		require.NoError(t, err)
		return res
	}
	fields := func(k, v string) types.ProjectRequestMeta {
		return types.ProjectRequestMeta{Fields: map[string]string{k: v}}
	}

	person := raise(types.ProjectRequest{Type: types.ProjectRequestIncident})
	require.Equal(t, "first_line", person.Queue, "a person's incident")
	require.Equal(t, "ai_behaviour", raise(types.ProjectRequest{Type: types.ProjectRequestIncident, Source: "monitoring"}).Queue)
	require.Equal(t, "problems", raise(types.ProjectRequest{Type: types.ProjectRequestIncident, Queue: "problems"}).Queue, "named")
	require.Equal(t, "erasure", raise(types.ProjectRequest{Type: types.ProjectRequestPrivacy, Meta: fields("privacy_request_type", "rectification")}).Queue)
	require.Equal(t, "subject_access", raise(types.ProjectRequest{Type: types.ProjectRequestPrivacy}).Queue)
	require.Equal(t, "fixes", raise(types.ProjectRequest{Type: types.ProjectRequestBacklog, Meta: fields("issue_type", "bug")}).Queue)
	require.Equal(t, "work_items", raise(types.ProjectRequest{Type: types.ProjectRequestBacklog}).Queue)

	_, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Queue: "erasure"})
	requireErrMessage(t, err, "the queue is not one of this request type's")

	moved, err := svc.Update(ctx, &types.ProjectRequest{ID: person.ID, Title: "x", Status: "new", Priority: "medium", Source: "portal", Queue: "problems"})
	require.NoError(t, err)
	require.Equal(t, "problems", moved.Queue)
	kept, err := svc.Update(ctx, &types.ProjectRequest{ID: person.ID, Title: "y", Status: "new", Priority: "medium", Source: "portal", UpdatedAt: moved.UpdatedAt})
	require.NoError(t, err)
	require.Equal(t, "problems", kept.Queue, "a save naming no queue keeps it")

	set, _, err := svc.Search(ctx, types.ProjectRequestFilter{ProjectID: rev.ID, Queue: "problems"})
	require.NoError(t, err)
	require.Len(t, set, 2)
}

// A request is raised with its service level's deadlines, a wait moves them
// later when it ends, and one stored before service levels is read with the
// clocks it would have had.
func TestProjectRequest_ServiceLevel(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}}

	defer func(clock func() *time.Time) { now = clock }(now)
	at := time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)
	now = func() *time.Time { v := at; return &v }

	r, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Priority: "high"})
	require.NoError(t, err)
	require.Equal(t, types.SLAStandard, r.Meta.SLAPolicy)
	require.Equal(t, at.Add(30*time.Minute), *r.RespondBy)
	require.Equal(t, at.Add(8*time.Hour), *r.ResolveBy)

	save := func(status string, after time.Duration) *types.ProjectRequest {
		t.Helper()
		at = time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC).Add(after)
		res, err := svc.Update(ctx, &types.ProjectRequest{ID: r.ID, Title: "x", Status: status, Priority: "high", Source: "portal", UpdatedAt: r.UpdatedAt})
		require.NoError(t, err)
		r = res
		return res
	}
	save("waiting_customer", time.Hour)
	save("in_progress", 3*time.Hour)

	got, err := svc.FindByID(ctx, r.ID)
	require.NoError(t, err)
	start := time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)
	require.Equal(t, start.Add(time.Hour), got.RespondedAt.UTC())
	require.Equal(t, start.Add(10*time.Hour), got.ResolveBy.UTC())
	require.Nil(t, got.PausedAt)

	old := &types.ProjectRequest{ID: nextID(), ProjectID: rev.ID, RevisionID: rev.ID, LastRevisionID: rev.ID, Type: types.ProjectRequestIncident,
		Title: "old", Status: "assigned", Priority: "low", Queue: "first_line", CreatedAt: start}
	require.NoError(t, store.CreateProjectRequest(ctx, s, old))
	set, _, err := svc.Search(ctx, types.ProjectRequestFilter{ProjectID: rev.ID})
	require.NoError(t, err)
	for _, x := range set {
		if x.ID == old.ID {
			require.Equal(t, start.Add(80*time.Hour), x.ResolveBy.UTC())
			require.Equal(t, start, x.RespondedAt.UTC())
		}
	}
}

// A search for those about to breach finds the requests whose running clock
// has passed its warning share, and leaves out one that is paused.
func TestProjectRequest_SLAHot(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}}

	defer func(clock func() *time.Time) { now = clock }(now)
	at := time.Now().Add(-10 * time.Hour)
	now = func() *time.Time { v := at; return &v }
	raise := func(title, priority string) *types.ProjectRequest {
		t.Helper()
		r, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: title, Priority: priority, Status: "in_progress"})
		require.NoError(t, err)
		return r
	}
	late := raise("late", "high") // 8h, raised 10h ago
	paused := raise("paused", "high")
	raise("early", "low") // 80h
	at = time.Now()
	_, err := svc.Update(ctx, &types.ProjectRequest{ID: paused.ID, Title: "paused", Status: "waiting_customer", Priority: "high", Source: "portal"})
	require.NoError(t, err)

	set, _, err := svc.Search(ctx, types.ProjectRequestFilter{ProjectID: rev.ID, SLAHot: true})
	require.NoError(t, err)
	require.Len(t, set, 1)
	require.Equal(t, late.ID, set[0].ID)
}

// Resolving an incident that affected personal data opens one breach
// assessment under it, received when the incident was detected, so its 72
// hours run from then; resolving it again opens no second, and "no" opens
// none.
func TestProjectRequest_PersonalDataOpensBreachAssessment(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}}

	detected := time.Now().UTC().Add(-6 * time.Hour).Truncate(time.Minute)
	raise := func(affected string) *types.ProjectRequest {
		t.Helper()
		r, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "Export link left public",
			Meta: types.ProjectRequestMeta{Fields: map[string]string{"incident_category": "security", "detected_at": detected.Format(time.RFC3339)}}})
		require.NoError(t, err)
		upd := *r
		upd.Status, upd.Meta.Resolution = "resolved", "Link revoked"
		upd.Meta.Fields = map[string]string{"incident_category": "security", "detected_at": detected.Format(time.RFC3339),
			types.PersonalDataField: affected, types.SeriousIncidentField: "no"}
		r, err = svc.Update(ctx, &upd)
		require.NoError(t, err)
		return r
	}
	children := func(r *types.ProjectRequest) types.ProjectRequestSet {
		t.Helper()
		set, _, err := store.SearchProjectRequests(ctx, s, types.ProjectRequestFilter{ProjectID: r.ProjectID, ParentID: r.ID, Test: filter.StateInclusive})
		require.NoError(t, err)
		return set
	}

	inc := raise("yes")
	set := children(inc)
	require.Len(t, set, 1)
	ba := set[0]
	require.True(t, ba.IsBreachAssessment())
	require.Equal(t, "breach", ba.Queue)
	require.Equal(t, inc.Test, ba.Test)
	require.Equal(t, "Personal data breach: Export link left public", ba.Title)
	require.Equal(t, detected, ba.AwareAt(), "received when the incident was detected")
	require.Equal(t, detected.Add(72*time.Hour), *ba.ResolveBy, "72 hours from the detection")

	reopened := *inc
	reopened.Status = "assigned"
	r, err := svc.Update(ctx, &reopened)
	require.NoError(t, err)
	again := *r
	again.Status = "resolved"
	_, err = svc.Update(ctx, &again)
	require.NoError(t, err)
	require.Len(t, children(inc), 1, "resolving it again opens no second")

	require.Empty(t, children(raise("no")))
}

// An extension names both when the person was told and why, and is told
// within the first month of receipt.
func TestProjectRequest_Extension(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	svc := &projectRequest{store: s, ac: &requestAC{edit: true, areas: []string{"manage.privacy"}}}

	received := time.Date(2026, 8, 10, 9, 0, 0, 0, time.UTC)
	r, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestPrivacy, Title: "Access to claim records",
		Meta: types.ProjectRequestMeta{Fields: map[string]string{"privacy_request_type": "access", "received_at": received.Format(time.RFC3339)}}})
	require.NoError(t, err)

	extend := func(told time.Time, reasons string) (*types.ProjectRequest, error) {
		upd := *r
		upd.Meta.Fields = map[string]string{"privacy_request_type": "access", "received_at": received.Format(time.RFC3339),
			types.ExtensionToldField: told.Format(time.RFC3339), types.ExtensionReasonsField: reasons}
		return svc.Update(ctx, &upd)
	}
	_, err = extend(time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), "")
	requireErrMessage(t, err, "an extension needs both the date the person was told and the reasons they were given")
	_, err = extend(time.Date(2026, 9, 12, 10, 0, 0, 0, time.UTC), "Records span three claim systems")
	requireErrMessage(t, err, "a request can be extended only when the person is told within the first month of its receipt")

	r, err = extend(time.Date(2026, 8, 20, 10, 0, 0, 0, time.UTC), "Records span three claim systems")
	require.NoError(t, err)
	require.True(t, r.Extended())
	require.Equal(t, time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC), *r.ResolveBy, "three months from receipt")
}
