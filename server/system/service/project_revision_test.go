package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/service/dml"
	"github.com/crusttech/human/server/system/types"
)

// fakeProjectNamespaceCloner is a cut-down projectNamespaceSvc stub. The real
// implementation (compose/service namespace.CloneFromStore) drives envoy
// decode/encode and DAL services to clone every module/page/chart in the
// namespace — far more than CreateRevision's own logic needs to be exercised.
//
// It reproduces exactly the two properties the code under test depends on:
// the clone is PERSISTED (cloneProjectResources loads both namespaces to build
// its ID map), and modules come across with fresh IDs but their handles
// UNCHANGED — which is the only thing the two sides share, and so the only
// thing a reference remap can match on. Everything else about the source
// namespace is left out. It reports no ID map, so modules are remapped by
// handle alone.
type fakeProjectNamespaceCloner struct{ s store.Storer }

func (c fakeProjectNamespaceCloner) CloneFromStoreWithIDs(ctx context.Context, sourceNsID uint64, dup *composeTypes.Namespace) (*composeTypes.Namespace, composeTypes.NamespaceCloneIDs, error) {
	dup.ID = nextID()
	if err := store.CreateComposeNamespace(ctx, c.s, dup); err != nil {
		return nil, nil, err
	}

	mm, _, err := store.SearchComposeModules(ctx, c.s, composeTypes.ModuleFilter{NamespaceID: sourceNsID})
	if err != nil {
		return nil, nil, err
	}

	for _, m := range mm {
		cp := *m
		cp.ID = nextID()
		cp.NamespaceID = dup.ID
		if err = store.CreateComposeModule(ctx, c.s, &cp); err != nil {
			return nil, nil, err
		}
	}

	return dup, composeTypes.NamespaceCloneIDs{}, nil
}

// permissiveProjectAccess answers yes to everything. These tests are about the
// revision mechanics, not about who may run them; the access checks themselves
// are exercised where they belong (and the point of them is that they are in
// the service at all — before 2026-07-30 CreateRevision and Publish asked
// nothing, so a nil controller here would have panicked on nothing).
type permissiveProjectAccess struct{}

func (permissiveProjectAccess) CanCreateProject(context.Context) bool                  { return true }
func (permissiveProjectAccess) CanSearchProjects(context.Context) bool                 { return true }
func (permissiveProjectAccess) CanReadProject(context.Context, *types.Project) bool    { return true }
func (permissiveProjectAccess) CanUpdateProject(context.Context, *types.Project) bool  { return true }
func (permissiveProjectAccess) CanDeleteProject(context.Context, *types.Project) bool  { return true }
func (permissiveProjectAccess) CanReviseProject(context.Context, *types.Project) bool  { return true }
func (permissiveProjectAccess) CanPublishProject(context.Context, *types.Project) bool { return true }
func (permissiveProjectAccess) CanManageMembersOnProject(context.Context, *types.Project) bool {
	return true
}
func (permissiveProjectAccess) CanManageMembersOnRole(context.Context, *types.Role) bool {
	return true
}

// newTestProjectRevisionService wires a project service against a real
// in-memory sqlite store (schema applied via store.Upgrade) plus the fake
// namespace cloner above. This is the store.Storer seam: CreateRevision calls
// straight through to package-level store.* functions and svc.services.nsSvc,
// so there's no interface boundary to fake the store itself out at — but a
// sqlite-backed store runs in-process, in CI, with no live database, and
// still exercises the real uniqueness-constraint check (checkProjectConstraints
// in store/adapters/rdbms/rdbms.gen.go) that the bug this test locks in was
// tripping over.
func newTestProjectRevisionService(t *testing.T) (*project, store.Storer) {
	t.Helper()
	ctx := context.Background()

	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	svc := &project{
		store:    s,
		ac:       permissiveProjectAccess{},
		services: &projectServices{nsSvc: fakeProjectNamespaceCloner{s: s}},
	}
	return svc, s
}

// seedRevisionProject creates an active project plus the compose namespace
// CreateRevision loads via parent.Config.NamespaceID — the two preconditions
// CreateRevision needs before it can run at all.
func seedRevisionProject(t *testing.T, s store.Storer, handle string) *types.Project {
	t.Helper()
	ctx := context.Background()

	nsID := nextID()
	require.NoError(t, store.CreateComposeNamespace(ctx, s, &composeTypes.Namespace{
		ID:   nsID,
		Slug: "ns-" + strconv.FormatUint(nsID, 10),
		Name: "namespace",
	}))

	p := &types.Project{
		ID:     nextID(),
		Handle: handle,
		Status: types.ProjectStatusActive,
		Config: types.ProjectConfig{NamespaceID: nsID},
	}
	require.NoError(t, store.CreateProject(ctx, s, p))
	return p
}

// fakeProjectPublishDeps stands in for the DAL and record services Publish
// wires up for the record migration. The publish tests below carry no records,
// so nothing here is ever called — migrateRecords returns on the empty mapping
// set — but it refuses to run at all while the deps are unset, so they have to
// be something.
type fakeProjectPublishDeps struct{}

func (fakeProjectPublishDeps) NewMigration() *dml.Migration { return nil }

func (fakeProjectPublishDeps) ReplaceConnection(context.Context, *dal.ConnectionWrap, bool) error {
	return nil
}
func (fakeProjectPublishDeps) RemoveConnection(context.Context, uint64) error { return nil }

func (fakeProjectPublishDeps) Bulk(context.Context, bool, ...*composeTypes.RecordBulkOperation) ([]composeTypes.RecordBulkOperationResult, error) {
	return nil, nil
}

func (fakeProjectPublishDeps) Search(context.Context, composeTypes.RecordFilter) (composeTypes.RecordSet, composeTypes.RecordFilter, error) {
	return nil, composeTypes.RecordFilter{}, nil
}

// recordingActionlog keeps what the service filed, so a test can assert that an
// operation left a trail rather than only that it worked.
type recordingActionlog struct{ recorded []*actionlog.Action }

func (r *recordingActionlog) Record(_ context.Context, a *actionlog.Action) {
	r.recorded = append(r.recorded, a)
}

func (r *recordingActionlog) Find(context.Context, actionlog.Filter) (actionlog.ActionSet, actionlog.Filter, error) {
	return nil, actionlog.Filter{}, nil
}

func (r *recordingActionlog) Report(context.Context, actionlog.ReportRequest) (actionlog.ReportRowSet, error) {
	return nil, nil
}

func (r *recordingActionlog) names() []string {
	out := make([]string, len(r.recorded))
	for i, a := range r.recorded {
		// Resource is deliberately left out: it is the RBAC resource, which
		// carries the project id, and the assertions are about which operations
		// were recorded.
		out[i] = a.Action
	}
	return out
}

// namespaceEnabled reads the in-service flag of a project's compose namespace —
// what decides whether the deployed app answers at all.
func namespaceEnabled(t *testing.T, s store.Storer, nsID uint64) bool {
	t.Helper()
	ns, err := store.LookupComposeNamespaceByID(context.Background(), s, nsID)
	require.NoError(t, err)
	return ns.Enabled
}

// TestPublishKeepsTheChainRootsIdentity locks the ruling that a chain's name and
// URL belong to its ROOT.
//
// Both were derived from the row being branched from or published over, so both
// grew on every publish: a third revision was handled
// "myproj-rev1-rev2-rev3" (unbounded growth against a 64-char column) and the
// live namespace slug walked "myproj" -> "myproj-rev1" -> "myproj-rev1-rev2",
// moving the URL of a deployed app on every release and leaving "myproj"
// resolving to the deprecated row. Three publishes is the smallest chain that
// shows it: the first one looked correct even before the fix.
func TestPublishKeepsTheChainRootsIdentity(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	ctx := context.Background()

	root := seedRevisionProject(t, s, "project-revision-test-identity")

	// Start the live namespace where onCreate leaves it: slug == handle. That is
	// the slug the app is reachable at and the one every publish must restore.
	rootNs, err := store.LookupComposeNamespaceByID(ctx, s, root.Config.NamespaceID)
	require.NoError(t, err)
	rootNs.Slug, rootNs.Enabled = root.Handle, true
	require.NoError(t, store.UpdateComposeNamespace(ctx, s, rootNs))

	head := root
	for n := 1; n <= 3; n++ {
		draft, cerr := svc.CreateRevision(ctx, head.ID)
		require.NoError(t, cerr)

		require.Equal(t, root.Handle+"-rev"+strconv.Itoa(n), draft.Handle,
			"a revision handle is the ROOT's handle plus one suffix, however deep the chain is")

		draftNs, derr := store.LookupComposeNamespaceByID(ctx, s, draft.Config.NamespaceID)
		require.NoError(t, derr)
		require.Equal(t, "namespace (revision "+strconv.Itoa(n)+")", draftNs.Name,
			"a draft carries one revision suffix, not one per branch ever taken")

		// Nothing publishes unapproved any more; this test is about identity,
		// so it walks the cycle rather than restating it.
		approveDraft(t, svc, s, draft)

		head, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
		require.NoError(t, err)

		liveNs, lerr := store.LookupComposeNamespaceByID(ctx, s, head.Config.NamespaceID)
		require.NoError(t, lerr)
		require.Equal(t, root.Handle, liveNs.Slug,
			"the published app answers at the root's slug, so its URL never moves")
		require.True(t, liveNs.Enabled, "the revision going live has to be in service")
		require.Equal(t, "namespace", liveNs.Name,
			"the live version is called what the project is called; only a draft carries its revision")
	}

	require.Equal(t, 3, head.Revision)

	// And the slug is genuinely free for the chain to keep taking: the outgoing
	// namespace is renamed out of the way before the incoming one claims it, so
	// the canonical slug names exactly one live namespace.
	live, err := store.LookupComposeNamespaceBySlug(ctx, s, root.Handle)
	require.NoError(t, err)
	require.Equal(t, head.Config.NamespaceID, live.ID,
		"the canonical slug must resolve to the current head, not to a deprecated revision")
}

// TestArchivingTakesTheProjectOutOfService covers the second half of what
// archiving means. Stamping ArchivedAt was all it did, so a shelved project's
// compose app stayed enabled and fully reachable — "we took it down" changed
// nothing a user of the app could see — and neither direction left an
// action-log entry, so a compliance product had no record of who shelved what.
func TestArchivingTakesTheProjectOutOfService(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &recordingActionlog{}
	svc.actionlog = log
	ctx := context.Background()

	p := seedRevisionProject(t, s, "project-revision-test-shelf")

	ns, err := store.LookupComposeNamespaceByID(ctx, s, p.Config.NamespaceID)
	require.NoError(t, err)
	ns.Enabled = true
	require.NoError(t, store.UpdateComposeNamespace(ctx, s, ns))

	archived, err := svc.Archive(ctx, p.ID)
	require.NoError(t, err)
	require.NotNil(t, archived.ArchivedAt)
	require.False(t, namespaceEnabled(t, s, p.Config.NamespaceID),
		"a shelved project's app must be out of service")
	require.True(t, archived.Config.RestoreNamespaceOnUnarchive,
		"archiving records that it was the one that switched the namespace off")

	// Idempotent, and quiet about it: a retry must neither fail nor plant a
	// second entry naming a moment when nothing was shelved.
	_, err = svc.Archive(ctx, p.ID)
	require.NoError(t, err)

	restored, err := svc.Unarchive(ctx, p.ID)
	require.NoError(t, err)
	require.Nil(t, restored.ArchivedAt)
	require.True(t, namespaceEnabled(t, s, p.Config.NamespaceID),
		"unarchiving puts the app back in service")
	require.False(t, restored.Config.RestoreNamespaceOnUnarchive,
		"nothing left to restore once it has been restored")

	require.Equal(t,
		[]string{"archive", "unarchive"},
		log.names(),
		"both directions are recorded, and only the transitions are")

	// The asymmetry the flag exists for: a draft revision's namespace is
	// disabled from the moment it is branched, so shelving and unshelving one
	// must leave it exactly as disabled as it was. Without the flag, unarchive
	// would put a half-built revision on the air.
	draft, err := svc.CreateRevision(ctx, p.ID)
	require.NoError(t, err)
	require.False(t, namespaceEnabled(t, s, draft.Config.NamespaceID))

	_, err = svc.Archive(ctx, draft.ID)
	require.NoError(t, err)

	unshelved, err := svc.Unarchive(ctx, draft.ID)
	require.NoError(t, err)
	require.False(t, namespaceEnabled(t, s, unshelved.Config.NamespaceID),
		"unarchiving may only restore what archiving switched off")
}

// TestCreateRevision_ChainCanBeRevisedRepeatedly is the "publish once and the
// project is frozen forever" bug. The one-draft gate passed Status: draft to
// SearchProjects, but project.cue's filter did not list status in byValue, so
// no predicate was emitted and the gate matched every row in the chain —
// including the active revision itself. Every branch after the first was
// refused with "a draft revision already exists" against a draft that did not
// exist, and since non-draft projects are read-only, nothing about the project
// could ever be changed again.
func TestCreateRevision_ChainCanBeRevisedRepeatedly(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-test-chain")

	rev1, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	// A second branch while rev1 is still a draft is the case the gate is FOR.
	_, err = svc.CreateRevision(ctx, parent.ID)
	require.EqualError(t, err, "a draft revision already exists for this project")

	// Publishing rev1 leaves the chain with a deprecated parent and an active
	// head, and no draft — so it must be branchable again.
	rev1.Status = types.ProjectStatusActive
	require.NoError(t, store.UpdateProject(ctx, s, rev1))
	parent.Status = types.ProjectStatusDeprecated
	require.NoError(t, store.UpdateProject(ctx, s, parent))

	rev2, err := svc.CreateRevision(ctx, rev1.ID)
	require.NoError(t, err, "a chain that has published must still be revisable")
	require.Equal(t, 2, rev2.Revision)
	require.Equal(t, parent.ID, rev2.RootProjectID())

	// Shelving a draft must NOT free the chain: archived is a listing state,
	// not a lifecycle one, and the filter's default of excluding archived rows
	// would otherwise let a second draft through.
	_, err = svc.Archive(ctx, rev2.ID)
	require.NoError(t, err)

	_, err = svc.CreateRevision(ctx, rev1.ID)
	require.EqualError(t, err, "a draft revision already exists for this project",
		"an archived draft is still a draft")

	require.Contains(t,
		func() []uint64 {
			set, lerr := svc.ListRevisions(ctx, rev1.ID)
			require.NoError(t, lerr)
			ids := make([]uint64, len(set))
			for i, p := range set {
				ids[i] = p.ID
			}
			return ids
		}(),
		rev2.ID, "an archived revision must still appear in its chain")

	_, err = svc.Unarchive(ctx, rev2.ID)
	require.NoError(t, err)

	// And discarding a draft frees the chain rather than wedging it: the gate
	// excludes deleted rows. Deleted through the service, which also releases
	// the draft namespace's slug — a raw row delete would leave it squatting
	// and the next branch would fail on the namespace instead of the gate.
	require.NoError(t, svc.DeleteByID(ctx, rev2.ID))

	rev3, err := svc.CreateRevision(ctx, rev1.ID)
	require.NoError(t, err, "a discarded draft must not block the next branch")
	require.Equal(t, 2, rev3.Revision)
}

// TestProjectStatusIsNotClientWritable locks the other half of the split: a
// live project could be flipped back to draft with a plain update, which
// unlocked its schema for editing while its records were live. Status is now
// written only by the lifecycle endpoints, and archiving — the one status
// change a user makes directly — has its own field.
func TestProjectStatusIsNotClientWritable(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	p := seedRevisionProject(t, s, "project-revision-test-status")

	upd := *p
	upd.Status = types.ProjectStatusDraft
	upd.Meta.Short = "renamed"

	got, err := svc.Update(ctx, &upd)
	require.NoError(t, err)
	require.Equal(t, types.ProjectStatusActive, got.Status, "update must not move the lifecycle")
	require.Equal(t, "renamed", got.Meta.Short, "the rest of the update still applies")

	archived, err := svc.Archive(ctx, p.ID)
	require.NoError(t, err)
	require.NotNil(t, archived.ArchivedAt)
	require.Equal(t, types.ProjectStatusActive, archived.Status,
		"archiving is a shelf state; it must not overwrite the lifecycle status")

	restored, err := svc.Unarchive(ctx, p.ID)
	require.NoError(t, err)
	require.Nil(t, restored.ArchivedAt)
	require.Equal(t, types.ProjectStatusActive, restored.Status,
		"unarchive restores the real status because it was never lost")
}

// TestPublishRefusesDeletedRevisions covers the pair of holes that let a
// publish destroy a live project. loadProject returns deleted rows by design,
// and deleting a project soft-deletes its namespace with it — so publishing a
// discarded draft swapped a deleted namespace into place and soft-deleted the
// live one. The app 404'd and the chain showed only a deprecated parent whose
// namespace was already gone.
func TestPublishRefusesDeletedRevisions(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-test-deleted")

	draft, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	// Approved up front: the deleted-row refusals are what this test is about,
	// and an unapproved revision would never reach them.
	approveDraft(t, svc, s, draft)

	require.NoError(t, svc.DeleteByID(ctx, draft.ID))

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true})
	require.EqualError(t, err, "cannot publish a deleted revision; restore it first")

	// And the mirror case: the parent is where the records come from, so
	// publishing over a deleted one would migrate nothing and call it success.
	// Deleting a project takes its whole chain, so the parent alone is
	// deleted in the store.
	require.NoError(t, svc.UndeleteByID(ctx, draft.ID))
	gone, err := store.LookupProjectByID(ctx, s, parent.ID)
	require.NoError(t, err)
	gone.DeletedAt = now()
	require.NoError(t, store.UpdateProject(ctx, s, gone))

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true})
	require.EqualError(t, err, "cannot publish over a deleted revision; restore "+parent.Handle+" first")
}

// denyingProjectAccess refuses everything, for the tests that assert the
// lifecycle endpoints ask at all.
type denyingProjectAccess struct{ permissiveProjectAccess }

func (denyingProjectAccess) CanReadProject(context.Context, *types.Project) bool    { return false }
func (denyingProjectAccess) CanReviseProject(context.Context, *types.Project) bool  { return false }
func (denyingProjectAccess) CanPublishProject(context.Context, *types.Project) bool { return false }

// TestRevisionLifecycleChecksPermissions locks in the fix for the hole an
// unauthorized-user probe found on 2026-07-30: CreateRevision, Publish,
// DeploymentPlan and ListRevisions are hand-written rather than generated CRUD,
// so they inherited none of the generated wrapper's access checks — a user
// holding no roles at all could branch and publish any project in the system.
func TestRevisionLifecycleChecksPermissions(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "project-revision-test-denied")

	// Branch while allowed, so there is a draft to aim the publish checks at.
	draft, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	svc.ac = denyingProjectAccess{}

	_, err = svc.CreateRevision(ctx, parent.ID)
	require.EqualError(t, err, "not allowed to create a revision of this project")

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true})
	require.EqualError(t, err, "not allowed to publish this project")

	_, err = svc.DeploymentPlan(ctx, draft.ID)
	require.EqualError(t, err, "not allowed to read this project")

	_, err = svc.ListRevisions(ctx, parent.ID)
	require.EqualError(t, err, "not allowed to read this project")

	// The publish check has to come before the status check, or the error tells
	// a caller who may not read the project which statuses it is not in.
	_, err = svc.Publish(ctx, parent.ID, types.PublishRequest{Confirm: true})
	require.EqualError(t, err, "not allowed to publish this project")
}

// TestCreateRevision_EmptyHandleProjectsDoNotCollide is the exact scenario
// from the bug report: projects are routinely created with only a name and
// description, so their Handle is empty. CreateRevision used to build the
// first revision's handle as parent.Handle + "-rev1", which collapsed to the
// literal string "-rev1" for every empty-handle project — so only the first
// project ever revised in a database could succeed; every subsequent one hit
// a "not unique" error from checkProjectConstraints. Two distinct
// empty-handle projects must now each get a distinct, root-ID-derived handle
// and both revisions must succeed.
func TestCreateRevision_EmptyHandleProjectsDoNotCollide(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	p1 := seedRevisionProject(t, s, "")
	p2 := seedRevisionProject(t, s, "")

	rev1, err := svc.CreateRevision(ctx, p1.ID)
	require.NoError(t, err, "first project's first revision")

	rev2, err := svc.CreateRevision(ctx, p2.ID)
	require.NoError(t, err, "second project's first revision must not collide with the first")

	require.NotEmpty(t, rev1.Handle)
	require.NotEmpty(t, rev2.Handle)
	require.NotEqual(t, rev1.Handle, rev2.Handle, "handles must be derived per-project, not both collapse to \"-rev1\"")

	// Pin the exact fallback shape (rev-<rootID>-rev<n>) so a regression back
	// to the bare "-rev1" concatenation fails loudly here, not just via the
	// generic non-collision check above.
	require.Equal(t, "rev-"+strconv.FormatUint(p1.ID, 10)+"-rev1", rev1.Handle)
	require.Equal(t, "rev-"+strconv.FormatUint(p2.ID, 10)+"-rev1", rev2.Handle)
}

// TestCreateRevision_HandledProjectKeepsSuffixedHandle covers the non-empty
// path the fix must leave unchanged: a project with a real handle still
// derives "<handle>-rev<n>", not the root-ID fallback.
func TestCreateRevision_HandledProjectKeepsSuffixedHandle(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	// ConnectInMemory uses a fixed "cache=shared" DSN (see
	// store/adapters/rdbms/drivers/sqlite/connect.go), so every in-memory
	// store opened within this test binary shares one physical sqlite
	// database — including the one project_resolver_test.go's fixtures use.
	// Handle must be globally unique across the package's test fixtures, not
	// just within this test.
	p := seedRevisionProject(t, s, "project-revision-test-handled")

	rev, err := svc.CreateRevision(ctx, p.ID)
	require.NoError(t, err)
	require.Equal(t, "project-revision-test-handled-rev1", rev.Handle)
}

// TestDiffSourcesReportsWhatHappened guards the ambiguity this diff was
// reshaped to remove: with only {path, risk}, an added and a removed resource
// were indistinguishable, so the publish screen could not say which it had.
func TestDiffSourcesReportsWhatHappened(t *testing.T) {
	before := []*GraphSource{
		{Kind: "page", ID: 1, Name: "Claims", Handle: "claims"},
		{Kind: "automation", ID: 2, Name: "Notify", Handle: "notify"},
	}
	after := []*GraphSource{
		{Kind: "page", ID: 9, Name: "Claims", Handle: "claims"},
		{Kind: "page", ID: 10, Name: "Invoices", Handle: "invoices"},
	}

	require.Equal(t, []types.ProjectChange{
		{Op: types.ProjectChangeOpRemoved, Kind: "automation", Name: "Notify", Path: "automation.notify", Risk: types.ProjectChangeRiskSafe},
		{Op: types.ProjectChangeOpAdded, Kind: "page", Name: "Invoices", Path: "page.invoices", Risk: types.ProjectChangeRiskSafe},
	}, diffSources(before, after))
}

// A revision clone mints fresh IDs, so matching on ID would report every
// resource in the project as removed-and-re-added on every single publish.
func TestDiffSourcesMatchesOnHandleNotID(t *testing.T) {
	before := []*GraphSource{{Kind: "page", ID: 1, Name: "Claims", Handle: "claims"}}
	after := []*GraphSource{{Kind: "page", ID: 9999, Name: "Claims", Handle: "claims"}}

	require.Empty(t, diffSources(before, after))
}

// Modules are diffed field-by-field elsewhere; users are project membership
// rather than a deployment artefact.
func TestDiffSourcesSkipsKindsItDoesNotOwn(t *testing.T) {
	ss := []*GraphSource{
		{Kind: "module", ID: 1, Name: "Customer", Handle: "customer"},
		{Kind: "user", ID: 2, Name: "Ana"},
	}

	require.Empty(t, diffSources(ss, nil))
	require.Empty(t, diffSources(nil, ss))
}

// Knowledge bases are project resources, diffed on handle like the rest.
func TestDiffSourcesIncludesKnowledgeBases(t *testing.T) {
	before := []*GraphSource{{Kind: "knowledge-base", ID: 3, Name: "Handbook", Handle: "handbook"}}
	after := []*GraphSource{{Kind: "knowledge-base", ID: 9, Name: "Handbook", Handle: "handbook"}}

	require.Empty(t, diffSources(before, after))
	require.Equal(t, []types.ProjectChange{{
		Op:   types.ProjectChangeOpAdded,
		Kind: "knowledge-base",
		Name: "Handbook",
		Path: "knowledge-base.handbook",
		Risk: types.ProjectChangeRiskSafe,
	}}, diffSources(nil, after))
}

func TestDiffSourcesFallsBackToNameWithoutHandle(t *testing.T) {
	before := []*GraphSource{{Kind: "connection", ID: 1, Name: "Billing DB"}}

	require.Equal(t, []types.ProjectChange{{
		Op:   types.ProjectChangeOpRemoved,
		Kind: "connection",
		Name: "Billing DB",
		Path: "connection.Billing DB",
		Risk: types.ProjectChangeRiskSafe,
	}}, diffSources(before, nil))
}

// Map iteration order is random; this list is read by a person and must not
// reshuffle between two loads of the same screen.
func TestDiffSourcesIsDeterministic(t *testing.T) {
	after := []*GraphSource{
		{Kind: "page", ID: 1, Handle: "zeta", Name: "Zeta"},
		{Kind: "automation", ID: 2, Handle: "alpha", Name: "Alpha"},
		{Kind: "page", ID: 3, Handle: "mid", Name: "Mid"},
	}

	first := diffSources(nil, after)
	for i := 0; i < 25; i++ {
		require.Equal(t, first, diffSources(nil, after))
	}
	require.Equal(t,
		[]string{"automation.alpha", "page.mid", "page.zeta"},
		[]string{first[0].Path, first[1].Path, first[2].Path},
	)
}

func TestAddChangeRaisesPlanRisk(t *testing.T) {
	plan := &types.ProjectDeploymentPlan{Risk: types.ProjectChangeRiskSafe}

	addChange(plan, types.ProjectChange{Op: types.ProjectChangeOpAdded, Risk: types.ProjectChangeRiskSafe})
	require.Equal(t, types.ProjectChangeRiskSafe, plan.Risk)

	addChange(plan, types.ProjectChange{Op: types.ProjectChangeOpRemoved, Risk: types.ProjectChangeRiskDangerous})
	require.Equal(t, types.ProjectChangeRiskDangerous, plan.Risk)

	// One dangerous change is enough — a later safe one must not clear it.
	addChange(plan, types.ProjectChange{Op: types.ProjectChangeOpAdded, Risk: types.ProjectChangeRiskSafe})
	require.Equal(t, types.ProjectChangeRiskDangerous, plan.Risk)
	require.Len(t, plan.Changes, 3)
}

// --- publish approval ------------------------------------------------------

// asUser is a context carrying an authenticated identity. The approval cycle is
// entirely about WHO is asking — the two-person rule compares the submitter
// against the caller — so a bare context (identity 0) cannot exercise any of it.
func asUser(userID uint64) context.Context {
	return a.SetIdentityToContext(context.Background(), a.Authenticated(userID))
}

// seedProjectMember gives userID a role on the chain root, which is where
// members are stored (see onAddMember) and where callerAccess looks for them.
func seedProjectMember(t *testing.T, s store.Storer, rootProjectID, userID uint64, role types.ProjectMemberRole) {
	t.Helper()
	require.NoError(t, store.CreateProjectMember(context.Background(), s, &types.ProjectMember{
		ID:        nextID(),
		ProjectID: rootProjectID,
		UserID:    userID,
		Role:      role,
		CreatedAt: *now(),
	}))
}

// approveDraft walks a draft through the real cycle with two people, which is
// the only way it can be walked. Returns the approver so a caller can keep
// acting as them.
func approveDraft(t *testing.T, svc *project, s store.Storer, draft *types.Project) (submitter, approver uint64) {
	t.Helper()

	submitter, approver = nextID(), nextID()
	seedProjectMember(t, s, draft.RootProjectID(), submitter, types.ProjectMemberRoleBuilder)
	seedProjectMember(t, s, draft.RootProjectID(), approver, types.ProjectMemberRoleExecutiveAuthority)

	_, err := svc.RequestApproval(asUser(submitter), draft.ID, "ready for review")
	require.NoError(t, err)
	_, err = svc.GrantApproval(asUser(approver), draft.ID, "reviewed")
	require.NoError(t, err)

	return submitter, approver
}

// TestPublishRequiresAnApproval covers the gate itself. Publishing used to ask
// for nothing but confirm=true — the approval cycle lived in a browser ref, so
// it did not survive a reload and the server never saw it at all.
func TestPublishRequiresAnApproval(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	ctx := context.Background()

	root := seedRevisionProject(t, s, "project-approval-test-gate")
	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.Error(t, err, "an unapproved revision must not publish, however confirmed the request is")

	approveDraft(t, svc, s, draft)

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)
}

// TestFirstPublishNeedsApprovalToo — a project with no parent revision has an
// empty deployment plan, and an empty plan says nothing about risk: the first
// version is the one that puts a brand new system in front of real users.
func TestFirstPublishNeedsApprovalToo(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	nsID := nextID()
	require.NoError(t, store.CreateComposeNamespace(ctx, s, &composeTypes.Namespace{
		ID: nsID, Slug: "ns-first-publish", Name: "namespace",
	}))
	p := &types.Project{
		ID:             nextID(),
		Handle:         "project-approval-test-first",
		Status:         types.ProjectStatusDraft,
		ApprovalStatus: types.ProjectApprovalStatusDraft,
		Config:         types.ProjectConfig{NamespaceID: nsID},
	}
	require.NoError(t, store.CreateProject(ctx, s, p))

	_, err := svc.Publish(ctx, p.ID, types.PublishRequest{Confirm: true})
	require.Error(t, err, "a first publish is still a publish")

	approveDraft(t, svc, s, p)

	live, err := svc.Publish(ctx, p.ID, types.PublishRequest{Confirm: true})
	require.NoError(t, err)
	require.Equal(t, types.ProjectStatusActive, live.Status)
}

// TestApprovalNeedsTwoPeople — the submitter cannot sign off their own work,
// however many capabilities they hold. A governance owner holds BOTH request
// and grant on comply, which is exactly the case that would otherwise turn the
// whole gate into a formality.
func TestApprovalNeedsTwoPeople(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	root := seedRevisionProject(t, s, "project-approval-test-two-people")
	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	owner, other := nextID(), nextID()
	seedProjectMember(t, s, draft.RootProjectID(), owner, types.ProjectMemberRoleGovernanceOwner)
	seedProjectMember(t, s, draft.RootProjectID(), other, types.ProjectMemberRoleGovernanceOwner)

	_, err = svc.RequestApproval(asUser(owner), draft.ID, "mine")
	require.NoError(t, err)

	_, err = svc.GrantApproval(asUser(owner), draft.ID, "also mine")
	require.Error(t, err, "the submitter cannot grant their own approval")
	_, err = svc.RejectApproval(asUser(owner), draft.ID, "still mine")
	require.Error(t, err, "nor decide it the other way")

	_, err = svc.GrantApproval(asUser(other), draft.ID, "reviewed")
	require.NoError(t, err, "a second person with the capability can")
}

// TestApprovalRefusesCallersWithoutTheCapability — submitting takes request on
// some area, deciding takes grant on comply. Holding the other one is not
// enough in either direction.
func TestApprovalRefusesCallersWithoutTheCapability(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	root := seedRevisionProject(t, s, "project-approval-test-caps")
	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	exec, builder, owner, gov := nextID(), nextID(), nextID(), nextID()
	seedProjectMember(t, s, draft.RootProjectID(), exec, types.ProjectMemberRoleExecutiveAuthority)
	seedProjectMember(t, s, draft.RootProjectID(), builder, types.ProjectMemberRoleBuilder)
	seedProjectMember(t, s, draft.RootProjectID(), owner, types.ProjectMemberRoleProjectOwner)
	seedProjectMember(t, s, draft.RootProjectID(), gov, types.ProjectMemberRoleGovernanceOwner)

	_, err = svc.RequestApproval(asUser(exec), draft.ID, "")
	require.Error(t, err, "an executive authority grants but holds request nowhere")

	// A non-member holds nothing, so the same refusal.
	_, err = svc.RequestApproval(asUser(nextID()), draft.ID, "")
	require.Error(t, err, "a non-member has no standing in the project's review cycle")

	_, err = svc.RequestApproval(asUser(builder), draft.ID, "")
	require.NoError(t, err, "a builder holds request on context and build")

	_, err = svc.GrantApproval(asUser(builder), draft.ID, "")
	require.Error(t, err, "a builder submits; deciding is a different capability")

	_, err = svc.GrantApproval(asUser(owner), draft.ID, "")
	require.Error(t, err, "a project owner grants on setup, context and build, but not on comply")

	_, err = svc.GrantApproval(asUser(gov), draft.ID, "")
	require.NoError(t, err, "a governance owner holds grant on comply")
}

// TestApprovalReadsTheProjectsOwnMatrices — the capabilities are the ones the
// project set for its roles, not the defaults, and a person's roles add up.
func TestApprovalReadsTheProjectsOwnMatrices(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	root := seedRevisionProject(t, s, "project-approval-test-matrices")
	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	submitter, owner := nextID(), nextID()
	seedProjectMember(t, s, draft.RootProjectID(), submitter, types.ProjectMemberRoleBuilder)
	seedProjectMember(t, s, draft.RootProjectID(), owner, types.ProjectMemberRoleProjectOwner)

	_, err = svc.RequestApproval(asUser(submitter), draft.ID, "")
	require.NoError(t, err)

	_, err = svc.GrantApproval(asUser(owner), draft.ID, "")
	require.Error(t, err, "project-owner's default matrix has no grant on comply")

	// Customised through a revision: the matrix is held on the root.
	_, err = svc.UpdateRole(asUser(owner), draft.ID, types.ProjectMemberRoleProjectOwner, types.ProjectRoleMatrix{
		"comply": {types.ProjectCapabilityGrant, types.ProjectCapabilityRead},
	})
	require.NoError(t, err)

	_, err = svc.GrantApproval(asUser(owner), draft.ID, "")
	require.NoError(t, err, "the project's own matrix gives project-owner grant on comply")

	// A section entry does not stand in for its stage.
	_, err = svc.UpdateRole(asUser(owner), draft.ID, types.ProjectMemberRoleProjectOwner, types.ProjectRoleMatrix{
		"comply.euAiAct": {types.ProjectCapabilityGrant},
	})
	require.NoError(t, err)
	_, err = svc.RequestApproval(asUser(submitter), draft.ID, "again")
	require.NoError(t, err)
	_, err = svc.GrantApproval(asUser(owner), draft.ID, "")
	require.Error(t, err, "grant on a section of comply is not grant on comply")

	// A second role adds to the first.
	seedProjectMember(t, s, draft.RootProjectID(), owner, types.ProjectMemberRoleExecutiveAuthority)
	_, err = svc.GrantApproval(asUser(owner), draft.ID, "")
	require.NoError(t, err, "capabilities are the union of the caller's roles")
}

// TestApprovalBypassRoleHoldsEverything — organisation owners are not members
// and need not be: holding a bypass role is every capability on every project.
func TestApprovalBypassRoleHoldsEverything(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	bypassRoleID := withBypassRole(t)

	root := seedRevisionProject(t, s, "project-approval-test-bypass")
	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	admin, other := nextID(), nextID()
	adminCtx := a.SetIdentityToContext(context.Background(), a.Authenticated(admin, bypassRoleID))
	otherAdminCtx := a.SetIdentityToContext(context.Background(), a.Authenticated(other, bypassRoleID))

	_, err = svc.RequestApproval(adminCtx, draft.ID, "")
	require.NoError(t, err)

	_, err = svc.GrantApproval(adminCtx, draft.ID, "")
	require.Error(t, err, "the two-person rule holds for organisation owners too")

	_, err = svc.GrantApproval(otherAdminCtx, draft.ID, "")
	require.NoError(t, err)
}

// countingRecordSvc reports a record total the test can move. It stands in for
// ordinary use of the LIVE project: records piling up in the parent is the one
// thing the deployment plan reads that nobody publishing has touched.
type countingRecordSvc struct {
	fakeProjectPublishDeps
	total uint
}

func (c *countingRecordSvc) Search(context.Context, composeTypes.RecordFilter) (composeTypes.RecordSet, composeTypes.RecordFilter, error) {
	return nil, composeTypes.RecordFilter{Paging: filter.Paging{Total: c.total}}, nil
}

// TestApprovalIsRetiredByEditingTheDraft is the invalidation rule, and its
// second half is the harder one: the deployment plan is computed from LIVE data
// on BOTH revisions, so an approval must survive ordinary use of the parent.
func TestApprovalIsRetiredByEditingTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	records := &countingRecordSvc{}
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = records
	ctx := context.Background()

	root := seedRevisionProject(t, s, "project-approval-test-stale")

	// A module on the live parent, so the plan below carries a record count at
	// all — that count is only reported for a destructive change.
	require.NoError(t, store.CreateComposeModule(ctx, s, &composeTypes.Module{
		ID:          nextID(),
		NamespaceID: root.Config.NamespaceID,
		ProjectID:   root.ID,
		Handle:      "customers",
		Name:        "Customers",
	}))

	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	// The draft drops it: a dangerous change, and the only kind that makes the
	// plan ask the parent how many records are at stake.
	dropped, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{
		NamespaceID: draft.Config.NamespaceID,
	})
	require.NoError(t, err)
	require.Len(t, dropped, 1)
	require.NoError(t, store.DeleteComposeModule(ctx, s, dropped[0]))

	records.total = 2
	approveDraft(t, svc, s, draft)

	approved, err := loadProject(ctx, s, draft.ID)
	require.NoError(t, err)
	require.NotEmpty(t, approved.ApprovalPlan, "an approval records the shape it was granted against")

	// Confirm the count really is in the plan the approver saw, so the
	// assertion below is about an exclusion and not about an absence.
	plan, err := svc.DeploymentPlan(ctx, draft.ID)
	require.NoError(t, err)
	require.Equal(t, uint64(2), plan.Changes[0].Records)

	// Now people use the live app. The approval must not expire on its own.
	records.total = 4171
	unchanged, err := svc.approvalFingerprint(ctx, approved)
	require.NoError(t, err)
	require.Equal(t, approved.ApprovalPlan, unchanged,
		"records arriving in the LIVE parent must not retire an approval granted on the draft")

	// Editing the DRAFT is a different matter: that is what was approved.
	require.NoError(t, store.CreateComposeModule(ctx, s, &composeTypes.Module{
		ID:          nextID(),
		NamespaceID: draft.Config.NamespaceID,
		ProjectID:   draft.ID,
		Handle:      "invoices",
		Name:        "Invoices",
	}))
	moved, err := svc.approvalFingerprint(ctx, approved)
	require.NoError(t, err)
	require.NotEqual(t, approved.ApprovalPlan, moved,
		"editing the draft after approval retires the approval")

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.Error(t, err, "publish must refuse an approval that is no longer about this revision")

	// ...and resubmitting is the way out. A fresh cycle, still two people.
	resubmitter, approver := nextID(), nextID()
	seedProjectMember(t, s, draft.RootProjectID(), resubmitter, types.ProjectMemberRoleBuilder)
	seedProjectMember(t, s, draft.RootProjectID(), approver, types.ProjectMemberRoleExecutiveAuthority)
	_, err = svc.RequestApproval(asUser(resubmitter), draft.ID, "added a module")
	require.NoError(t, err)
	_, err = svc.GrantApproval(asUser(approver), draft.ID, "fine")
	require.NoError(t, err)

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)
}

// TestApprovalTransitionsAreLogged — there is no approval history table; the
// action log IS the history, so a compliance product has to be able to answer
// "who approved revision 3" from it.
func TestApprovalTransitionsAreLogged(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &recordingActionlog{}
	svc.actionlog = log
	ctx := context.Background()

	root := seedRevisionProject(t, s, "project-approval-test-log")
	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	dev, exec := nextID(), nextID()
	seedProjectMember(t, s, draft.RootProjectID(), dev, types.ProjectMemberRoleBuilder)
	seedProjectMember(t, s, draft.RootProjectID(), exec, types.ProjectMemberRoleExecutiveAuthority)

	_, err = svc.RequestApproval(asUser(dev), draft.ID, "please look")
	require.NoError(t, err)
	_, err = svc.RejectApproval(asUser(exec), draft.ID, "not yet")
	require.NoError(t, err)
	_, err = svc.RequestApproval(asUser(dev), draft.ID, "fixed")
	require.NoError(t, err)
	_, err = svc.GrantApproval(asUser(exec), draft.ID, "good")
	require.NoError(t, err)

	require.Equal(t,
		[]string{"requestApproval", "rejectApproval", "requestApproval", "grantApproval"},
		log.names())

	final, err := loadProject(ctx, s, draft.ID)
	require.NoError(t, err)
	require.Equal(t, types.ProjectApprovalStatusApproved, final.ApprovalStatus)
	require.Equal(t, dev, final.ApprovalSubmittedBy)
	require.Equal(t, exec, final.ApprovalDecidedBy)
	require.Equal(t, "good", final.ApprovalNote)
}
