package service

import (
	"context"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	composeTypes "github.com/crusttech/human/server/compose/types"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// seedProjectApp stores a custom application of projectID declaring ns and
// the modules given as handle → ID.
func seedProjectApp(t *testing.T, s store.Storer, projectID uint64, name string, ns uint64, slug string, modules map[string]uint64) *types.Application {
	t.Helper()

	meta := &types.ApplicationSourceMeta{Namespace: slug, NamespaceID: ns, ModuleIDs: map[string]string{}}
	for _, h := range sortedHandles(modules) {
		meta.Modules = append(meta.Modules, h)
		meta.ModuleIDs[h] = idStr(modules[h])
	}
	if len(meta.Modules) > 0 {
		meta.Writes = []string{meta.Modules[0]}
	}

	app := &types.Application{
		ID:         nextID(),
		ProjectID:  projectID,
		Name:       name,
		Enabled:    true,
		CreatedAt:  *now(),
		Unify:      &types.ApplicationUnify{Kind: ApplicationKindCustom, Listed: true},
		Source:     "<p>app</p>",
		SourceMeta: meta,
	}
	require.NoError(t, store.CreateApplication(context.Background(), s, app))
	return app
}

func sortedHandles(m map[string]uint64) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func newProjectApplicationService(s store.Storer) *application {
	return Application(s, allowAll{}, nil, quietBus{})
}

func loadApp(t *testing.T, s store.Storer, id uint64) *types.Application {
	t.Helper()
	app, err := store.LookupApplicationByID(context.Background(), s, id)
	require.NoError(t, err)
	return app
}

func TestApplicationFilterByProject(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)

	p := seedGuardedProject(t, s, types.ProjectStatusDraft)
	other := seedGuardedProject(t, s, types.ProjectStatusDraft)
	mine := seedProjectApp(t, s, p.project.ID, "Mine", p.ns.ID, p.ns.Slug, nil)
	seedProjectApp(t, s, other.project.ID, "Theirs", other.ns.ID, other.ns.Slug, nil)
	seedProjectApp(t, s, 0, "Global", 0, "", nil)

	set, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{ProjectID: p.project.ID})
	require.NoError(t, err)
	require.Len(t, set, 1)
	require.Equal(t, mine.ID, set[0].ID)

	all, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{})
	require.NoError(t, err)
	require.Greater(t, len(all), 1, "no project filter lists every project's applications")
}

// A published version's applications are read, never written.
func TestProjectApplicationIsReadOnlyOnAPublishedVersion(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)
	svc := newProjectApplicationService(s)

	live := seedGuardedProject(t, s, types.ProjectStatusActive)
	app := seedProjectApp(t, s, live.project.ID, "Live", live.ns.ID, live.ns.Slug, map[string]uint64{"orders": live.module})

	got, err := svc.FindByID(ctx, app.ID)
	require.NoError(t, err, "a published version's application is readable")
	require.Equal(t, app.ID, got.ID)

	upd := got.Clone()
	upd.Name = "Renamed"
	_, err = svc.Update(ctx, upd)
	require.Equal(t, "projectLocked", errType(err))

	require.Equal(t, "projectLocked", errType(svc.DeleteByID(ctx, app.ID)))
	require.Equal(t, "projectLocked", errType(svc.UndeleteByID(ctx, app.ID)))

	err = svc.SetSource(ctx, app, "<p>new</p>", &types.ApplicationSourceMeta{})
	require.Equal(t, "projectLocked", errType(err))

	_, err = svc.Unlink(ctx, app.ID)
	require.Equal(t, "projectLocked", errType(err))

	_, err = svc.Create(ctx, &types.Application{Name: "New", ProjectID: live.project.ID, Unify: &types.ApplicationUnify{Kind: ApplicationKindCustom}})
	require.Equal(t, "projectLocked", errType(err))

	require.Equal(t, "Live", loadApp(t, s, app.ID).Name)
}

func TestProjectApplicationOnADraft(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)
	svc := newProjectApplicationService(s)

	draft := seedGuardedProject(t, s, types.ProjectStatusDraft)
	other := seedGuardedProject(t, s, types.ProjectStatusDraft)

	_, err := svc.Create(ctx, &types.Application{Name: "Link", ProjectID: draft.project.ID})
	require.ErrorIs(t, err, ApplicationErrNotLinkable(), "a project holds custom applications only")

	app, err := svc.Create(ctx, &types.Application{Name: "Board", ProjectID: draft.project.ID, Unify: &types.ApplicationUnify{Kind: ApplicationKindCustom}})
	require.NoError(t, err)
	require.Equal(t, draft.project.ID, app.ProjectID)

	err = svc.SetSource(ctx, app, "<p>x</p>", &types.ApplicationSourceMeta{
		Namespace: other.ns.Slug, NamespaceID: other.ns.ID,
		Modules: []string{"orders"}, ModuleIDs: map[string]string{"orders": idStr(other.module)},
	})
	require.ErrorIs(t, err, ApplicationErrNamespaceOutsideProject(), "a project application reads its own version's namespace only")

	require.NoError(t, svc.SetSource(ctx, app, "<p>x</p>", &types.ApplicationSourceMeta{
		Namespace: draft.ns.Slug, NamespaceID: draft.ns.ID,
		Modules: []string{"orders"}, ModuleIDs: map[string]string{"orders": idStr(draft.module)},
	}))

	upd := loadApp(t, s, app.ID)
	upd.Name = "Board 2"
	upd, err = svc.Update(ctx, upd)
	require.NoError(t, err)
	require.Equal(t, draft.project.ID, upd.ProjectID, "an update keeps the project")
}

func TestLinkAndUnlinkACustomApplication(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)
	svc := newProjectApplicationService(s)

	live := seedGuardedProject(t, s, types.ProjectStatusActive)
	draft := seedGuardedProject(t, s, types.ProjectStatusDraft)
	draft.project.ProjectID, draft.project.ParentRevisionID = live.project.ID, live.project.ID
	require.NoError(t, store.UpdateProject(ctx, s, draft.project))
	stranger := seedGuardedProject(t, s, types.ProjectStatusDraft)

	// Declared against the live version: linking to the draft moves it onto
	// the draft's namespace and module by handle.
	fromLive := seedProjectApp(t, s, 0, "From live", live.ns.ID, live.ns.Slug, map[string]uint64{"orders": live.module})

	_, err := svc.Link(ctx, fromLive.ID, live.project.ID)
	require.Equal(t, "projectLocked", errType(err), "only a draft takes an application")

	linked, err := svc.Link(ctx, fromLive.ID, draft.project.ID)
	require.NoError(t, err)
	require.Equal(t, draft.project.ID, linked.ProjectID)
	stored := loadApp(t, s, fromLive.ID)
	require.Equal(t, draft.ns.ID, stored.SourceMeta.NamespaceID)
	require.Equal(t, draft.ns.Slug, stored.SourceMeta.Namespace)
	require.Equal(t, map[string]string{"orders": idStr(draft.module)}, stored.SourceMeta.ModuleIDs)

	_, err = svc.Link(ctx, fromLive.ID, stranger.project.ID)
	require.ErrorIs(t, err, ApplicationErrLinkedElsewhere())

	outside := seedProjectApp(t, s, 0, "Outside", stranger.ns.ID, stranger.ns.Slug, map[string]uint64{"orders": stranger.module})
	_, err = svc.Link(ctx, outside.ID, draft.project.ID)
	require.ErrorIs(t, err, ApplicationErrNamespaceOutsideProject())
	require.Zero(t, loadApp(t, s, outside.ID).ProjectID)

	noData := seedProjectApp(t, s, 0, "No data", 0, "", nil)
	_, err = svc.Link(ctx, noData.ID, draft.project.ID)
	require.NoError(t, err, "an application declaring no namespace can join")

	plain := &types.Application{ID: nextID(), Name: "Section", CreatedAt: *now(), Unify: &types.ApplicationUnify{}}
	require.NoError(t, store.CreateApplication(ctx, s, plain))
	_, err = svc.Link(ctx, plain.ID, draft.project.ID)
	require.ErrorIs(t, err, ApplicationErrNotLinkable())

	unlinked, err := svc.Unlink(ctx, fromLive.ID)
	require.NoError(t, err)
	require.Zero(t, unlinked.ProjectID)
	require.Zero(t, loadApp(t, s, fromLive.ID).ProjectID)
}

// A published version's application can still be operated by its public
// settings — its link switched off and on again, its key replaced, its limits
// changed — while who visitors run as is a change only a draft makes.
func TestPublicSettingsOperateALiveApplication(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)
	svc := newProjectApplicationService(s)

	runAs := &types.User{ID: nextID(), Email: "visitor@example.com", CreatedAt: *now()}
	other := &types.User{ID: nextID(), Email: "other@example.com", CreatedAt: *now()}
	require.NoError(t, store.CreateUser(ctx, s, runAs, other))

	live := seedGuardedProject(t, s, types.ProjectStatusActive)
	app := seedProjectApp(t, s, live.project.ID, "Live", live.ns.ID, live.ns.Slug, map[string]uint64{"orders": live.module})
	app.Public = &types.ApplicationPublic{Enabled: true, RunAs: runAs.ID, CallsPerMinute: 30, WritesPerMinute: 10}
	app.PublicKey = "live-link"
	require.NoError(t, store.UpdateApplication(ctx, s, app))

	off, err := svc.SetPublic(ctx, app, &types.ApplicationPublic{RunAs: runAs.ID}, false)
	require.NoError(t, err, "switching the link off")
	require.False(t, off.Public.Enabled)

	on, err := svc.SetPublic(ctx, app, &types.ApplicationPublic{Enabled: true, RunAs: runAs.ID, CallsPerMinute: 5, WritesPerMinute: 1}, true)
	require.NoError(t, err, "switching it on again, with a new key and new limits")
	require.True(t, on.Public.Enabled)
	require.Equal(t, 5, on.Public.CallsPerMinute)
	require.NotEqual(t, "live-link", on.PublicKey)

	_, err = svc.SetPublic(ctx, app, &types.ApplicationPublic{Enabled: true, RunAs: other.ID}, false)
	require.Equal(t, "projectLocked", errType(err), "another run-as user is for a draft")

	closed := seedProjectApp(t, s, live.project.ID, "Never public", live.ns.ID, live.ns.Slug, map[string]uint64{"orders": live.module})
	_, err = svc.SetPublic(ctx, closed, &types.ApplicationPublic{Enabled: true, RunAs: runAs.ID}, false)
	require.Equal(t, "projectLocked", errType(err), "naming a run-as user for the first time is for a draft")
}

// A branch copies the version's applications onto the draft's namespace and
// modules; publishing hands the copies the live slug and the parent's state.
func TestCustomApplicationsFollowBranchAndPublish(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	withRecordingTAQRuntime(t, s)
	withRecordingWorkflowRuntime(t, s)
	ctx := context.Background()

	root := seedRevisionProject(t, s, "apps-chain")
	setNamespaceSlug(t, s, root.Config.NamespaceID, root.Handle)
	orders := seedCloneModule(t, s, root.ID, root.Config.NamespaceID, "orders", "Orders")
	gone := uint64(424242)

	board := seedProjectApp(t, s, root.ID, "Board", root.Config.NamespaceID, root.Handle,
		map[string]uint64{"orders": orders.ID, "zz_gone": gone})
	board.Unify.Home = true
	board.Public = &types.ApplicationPublic{Enabled: true, RunAs: 7, CallsPerMinute: 30, WritesPerMinute: 10}
	board.PublicKey = "board-link"
	require.NoError(t, store.UpdateApplication(ctx, s, board))
	shared := seedProjectApp(t, s, 0, "Shared", 0, "", nil)

	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	copies, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{ProjectID: draft.ID})
	require.NoError(t, err)
	require.Len(t, copies, 1, "only the version's own application is copied")
	cp := copies[0]

	draftMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: draft.Config.NamespaceID})
	require.NoError(t, err)
	require.Len(t, draftMods, 1)

	require.NotEqual(t, board.ID, cp.ID)
	require.Equal(t, "Board", cp.Name)
	require.False(t, cp.Enabled, "a copy waits for publish")
	require.False(t, cp.Unify.Home)
	require.Equal(t, CustomApplicationPath(cp.ID), cp.Unify.Url)
	require.Equal(t, "<p>app</p>", cp.Source)
	require.Equal(t, draft.Config.NamespaceID, cp.SourceMeta.NamespaceID)
	require.Equal(t, root.Handle+"-rev1", cp.SourceMeta.Namespace)
	require.Equal(t, []string{"orders"}, cp.SourceMeta.Modules, "a module with no copy is dropped")
	require.Equal(t, map[string]string{"orders": idStr(draftMods[0].ID)}, cp.SourceMeta.ModuleIDs)
	require.Equal(t, []string{"orders"}, cp.SourceMeta.Writes)
	require.Equal(t, board.Public.RunAs, cp.Public.RunAs, "the public settings travel with the copy")
	require.Empty(t, cp.PublicKey, "the link's key stays with the live application until publish")

	parent := loadApp(t, s, board.ID)
	require.Equal(t, root.Config.NamespaceID, parent.SourceMeta.NamespaceID, "the parent's declaration is untouched")
	require.Equal(t, root.Handle, parent.SourceMeta.Namespace)
	require.Len(t, parent.SourceMeta.Modules, 2)
	require.True(t, parent.Enabled)

	approveDraft(t, svc, s, draft)
	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)

	incoming := loadApp(t, s, cp.ID)
	require.Equal(t, root.Handle, incoming.SourceMeta.Namespace, "the copy takes the live slug")
	require.Equal(t, draft.Config.NamespaceID, incoming.SourceMeta.NamespaceID)
	require.True(t, incoming.Enabled, "the copy takes the outgoing application's state")
	require.True(t, incoming.Unify.Home)
	require.Equal(t, "board-link", incoming.PublicKey, "the public link follows the application going live")

	outgoing := loadApp(t, s, board.ID)
	require.False(t, outgoing.Enabled, "the outgoing application is retired")
	require.False(t, outgoing.Unify.Home)
	require.Empty(t, outgoing.PublicKey)

	require.True(t, loadApp(t, s, shared.ID).Enabled, "an application outside the project is left alone")
}

// Publishing closes every public link of the retired version, also those of
// applications the draft renamed or removed.
func TestPublishClosesTheRetiredVersionsPublicLinks(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	withRecordingTAQRuntime(t, s)
	withRecordingWorkflowRuntime(t, s)
	ctx := context.Background()

	root := seedRevisionProject(t, s, "apps-links")
	setNamespaceSlug(t, s, root.Config.NamespaceID, root.Handle)

	public := func(name, key string) *types.Application {
		app := seedProjectApp(t, s, root.ID, name, root.Config.NamespaceID, root.Handle, nil)
		app.Public = &types.ApplicationPublic{Enabled: true, RunAs: 7}
		app.PublicKey = key
		require.NoError(t, store.UpdateApplication(ctx, s, app))
		return app
	}
	renamed := public("Board", "renamed-board-link")
	removed := public("Intake", "removed-intake-link")

	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)

	copies, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{ProjectID: draft.ID})
	require.NoError(t, err)
	require.Len(t, copies, 2)
	for _, cp := range copies {
		switch cp.Name {
		case "Board":
			cp.Name = "Board v2"
			require.NoError(t, store.UpdateApplication(ctx, s, cp))
		case "Intake":
			cp.DeletedAt = now()
			require.NoError(t, store.UpdateApplication(ctx, s, cp))
		}
	}

	approveDraft(t, svc, s, draft)
	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)

	for _, app := range []*types.Application{renamed, removed} {
		out := loadApp(t, s, app.ID)
		require.Empty(t, out.PublicKey, "%s: the retired version's link is closed", app.Name)
		require.False(t, out.Enabled, "%s: the retired version's application is retired", app.Name)
	}
}

func TestProjectGraphHasCustomApplications(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)
	p := seedGuardedProject(t, s, types.ProjectStatusDraft)
	app := seedProjectApp(t, s, p.project.ID, "Board", p.ns.ID, p.ns.Slug, map[string]uint64{"orders": p.module})

	g := ProjectGraph(s)
	_, sources, err := g.fetch(ctx, p.project.ID)
	require.NoError(t, err)

	var found *GraphSource
	for _, src := range sources {
		if src.Kind == "app" {
			found = src
		}
	}
	require.NotNil(t, found, "the application is a graph source")
	require.Equal(t, app.ID, found.ID)
	require.Equal(t, []resourceref.Ref{resourceref.Make(resourceref.KindComposeModule, p.module, resourceref.ReasonApplicationModule)}, found.Refs)

	graph, err := assembleProjectGraph(ctx, filterSources(sources), g.loadExternal)
	require.NoError(t, err)
	edge := false
	for _, e := range graph.Edges {
		if e.SourceID == app.ID && e.TargetID == p.module {
			edge = true
		}
	}
	require.True(t, edge, "the application is linked to the module it reads")

	changes := diffSources(nil, sources)
	added := false
	for _, c := range changes {
		if c.Kind == "app" && c.Name == "Board" && c.Op == types.ProjectChangeOpAdded {
			added = true
		}
	}
	require.True(t, added, "the publish plan reports an added application")
}

func TestProjectRuleGuardOnApplications(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)
	guard := projectRuleGuard(s)

	p := seedGuardedProject(t, s, types.ProjectStatusDraft)
	other := seedGuardedProject(t, s, types.ProjectStatusDraft)
	own := seedProjectApp(t, s, p.project.ID, "Own", p.ns.ID, p.ns.Slug, nil)
	theirs := seedProjectApp(t, s, other.project.ID, "Theirs", other.ns.ID, other.ns.Slug, nil)
	global := seedProjectApp(t, s, 0, "Namespaces", 0, "", nil)

	res := func(id uint64) string { return types.ApplicationRbacResource(id) }

	require.NoError(t, guard(ctx, allow(p.role.ID, res(own.ID), "access")))
	require.NoError(t, guard(ctx, allow(p.role.ID, res(global.ID), "access")), "a global application stays grantable")
	require.Equal(t, "ruleOutsideProject", errType(guard(ctx, allow(p.role.ID, res(theirs.ID), "access"))))
	require.Equal(t, "ruleOutsideProject", errType(guard(ctx, allow(p.role.ID, "corteza::system:application/*", "access"))))
	require.NoError(t, guard(ctx, &rbac.Rule{RoleID: p.role.ID, Resource: res(theirs.ID), Operation: "access", Access: rbac.Inherit}))
}

// A project's application may name and load only the hosts its version
// approves, and cdnjs while it is on; one outside a project may name any.
func TestProjectApplicationLoadsFromApprovedCdnsOnly(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)
	svc := newProjectApplicationService(s)

	draft := seedGuardedProject(t, s, types.ProjectStatusDraft)
	app, err := svc.Create(ctx, &types.Application{Name: "Board", ProjectID: draft.project.ID, Unify: &types.ApplicationUnify{Kind: ApplicationKindCustom}})
	require.NoError(t, err)

	set := func(source string, origins ...string) error {
		return svc.SetSource(ctx, app, source, &types.ApplicationSourceMeta{Origins: origins})
	}

	require.ErrorContains(t, set("<p>x</p>", "https://cdn.jsdelivr.net"), "https://cdn.jsdelivr.net is not an approved content delivery network")

	require.NoError(t, store.CreateProjectCdn(ctx, s, &types.ProjectCdn{
		ID: nextID(), ProjectID: draft.project.ID, Name: "jsDelivr", Status: types.CdnStatusApproved,
		Meta: types.ProjectCdnMeta{Hosts: []string{"https://cdn.jsdelivr.net"}},
	}))
	require.NoError(t, set("<p>x</p>", "https://cdn.jsdelivr.net"))

	cdnjs := `<script src="https://cdnjs.cloudflare.com/ajax/libs/chart.js/4.4.1/chart.umd.min.js"></script>`
	require.NoError(t, set(cdnjs), "cdnjs is on by default")

	p, err := store.LookupProjectByID(ctx, s, draft.project.ID)
	require.NoError(t, err)
	p.Config.CdnjsOff = true
	require.NoError(t, store.UpdateProject(ctx, s, p))
	require.ErrorContains(t, set(cdnjs), "https://cdnjs.cloudflare.com is switched off")

	loose, err := svc.Create(ctx, &types.Application{Name: "Loose", Unify: &types.ApplicationUnify{Kind: ApplicationKindCustom}})
	require.NoError(t, err)
	require.NoError(t, svc.SetSource(ctx, loose, "<p>x</p>", &types.ApplicationSourceMeta{Origins: []string{"https://unpkg.com"}}), "outside a project the page sets its origins")
}

func TestApplicationLabelsAreReadAndReplaced(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)
	svc := newProjectApplicationService(s)
	draft := seedGuardedProject(t, s, types.ProjectStatusDraft)

	app, err := svc.Create(ctx, &types.Application{
		Name:      "Board",
		ProjectID: draft.project.ID,
		Unify:     &types.ApplicationUnify{Kind: ApplicationKindCustom},
		Labels:    map[string]labelTypes.LabelValue{"gdpr": {}, "human/origin": {Val: "x"}},
	})
	require.NoError(t, err)

	read, err := svc.FindByID(ctx, app.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]labelTypes.LabelValue{"gdpr": {}, "human/origin": {Val: "x"}}, read.Labels, "a read carries the labels")

	read.Labels = map[string]labelTypes.LabelValue{"human/origin": {Val: "x"}}
	_, err = svc.Update(ctx, read)
	require.NoError(t, err)
	read, err = svc.FindByID(ctx, app.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]labelTypes.LabelValue{"human/origin": {Val: "x"}}, read.Labels, "an update with labels replaces them")

	read.Labels = nil
	read.Name = "Board 2"
	_, err = svc.Update(ctx, read)
	require.NoError(t, err)
	read, err = svc.FindByID(ctx, app.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]labelTypes.LabelValue{"human/origin": {Val: "x"}}, read.Labels, "an update without labels keeps them")

	read.Labels = map[string]labelTypes.LabelValue{}
	_, err = svc.Update(ctx, read)
	require.NoError(t, err)
	read, err = svc.FindByID(ctx, app.ID)
	require.NoError(t, err)
	require.Empty(t, read.Labels, "an update with no labels clears them")
}
