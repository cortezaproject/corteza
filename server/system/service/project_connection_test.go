package service

import (
	"context"
	"fmt"
	labelsType "github.com/crusttech/human/server/pkg/label/types"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/api/cred_registry"
	"github.com/crusttech/human/server/system/types"
)

// builderConnectionAccess grants what the provisioned project-builder role
// grants on configured connections: build in the projects listed, and read,
// update and delete on those projects' configured connections. Nothing
// component-wide.
type builderConnectionAccess struct{ builds map[uint64]bool }

func (builderConnectionAccess) CanSearchConfiguredConnections(context.Context) bool { return true }
func (builderConnectionAccess) CanCreateConfiguredConnection(context.Context) bool  { return false }
func (a builderConnectionAccess) CanBuildInProject(_ context.Context, id uint64) bool {
	return a.builds[id]
}
func (a builderConnectionAccess) CanReadConfiguredConnection(_ context.Context, cc *types.ConfiguredConnection) bool {
	return a.builds[cc.ProjectID]
}
func (a builderConnectionAccess) CanUpdateConfiguredConnection(_ context.Context, cc *types.ConfiguredConnection) bool {
	return a.builds[cc.ProjectID]
}
func (a builderConnectionAccess) CanDeleteConfiguredConnection(_ context.Context, cc *types.ConfiguredConnection) bool {
	return a.builds[cc.ProjectID]
}

func seedConnector(t *testing.T, s store.Storer, name, status string) *types.Connection {
	t.Helper()
	id := nextID()
	c := &types.Connection{ID: id, Handle: fmt.Sprintf("%s-%d", name, id), Status: status, Source: "catalog", CreatedAt: *now(),
		Meta:    types.ConnectionMeta{Short: name},
		Service: types.ConnectionService{Headers: map[string]types.ConnectionTemplate{"X-Api-Key": {Value: "{{apikey}}"}}},
	}
	require.NoError(t, store.CreateConnection(context.Background(), s, c))
	return c
}

// seedUninstalledConnector is a connector an administrator installed and then
// uninstalled.
func seedUninstalledConnector(t *testing.T, s store.Storer, name string) *types.Connection {
	t.Helper()
	c := seedConnector(t, s, name, "active")
	c.DeletedAt = now()
	require.NoError(t, store.UpdateConnection(context.Background(), s, c))
	return c
}

// fakeConnectorCatalog is an app store holding entries; an install stores the
// entry as an installed connector, the way an import does.
type fakeConnectorCatalog struct {
	s        store.Storer
	entries  []*types.Connection
	installs []string

	// refuse is whether the person may not install connectors.
	refuse bool

	// updates is what a newer catalog definition changes, per installed
	// connector; refuseUpdate whether the person may not update connectors.
	updates      map[uint64][]types.ConnectionUpdateChange
	refuseUpdate bool
}

func (f *fakeConnectorCatalog) mayInstall(context.Context) bool { return !f.refuse }

func (f *fakeConnectorCatalog) markCatalogUpdate(c *types.Connection) {
	c.UpdateChanges = f.updates[c.ID]
	c.UpdateAvailable = len(c.UpdateChanges) > 0
}

func (f *fakeConnectorCatalog) mayUpdate(context.Context, *types.Connection) bool {
	return !f.refuseUpdate
}

func (f *fakeConnectorCatalog) catalogConnectors(context.Context) ([]*types.Connection, error) {
	return f.entries, nil
}

func (f *fakeConnectorCatalog) installForProject(ctx context.Context, catalogID string, projectID uint64) (*types.Connection, error) {
	f.installs = append(f.installs, catalogID)
	for _, e := range f.entries {
		if e.CatalogID != catalogID {
			continue
		}
		old, _, err := store.SearchConnections(ctx, f.s, types.ConnectionFilter{Handle: e.Handle, Deleted: filter.StateInclusive})
		if err != nil {
			return nil, err
		}
		if len(old) > 0 {
			old[0].DeletedAt = nil
			return old[0], store.UpdateConnection(ctx, f.s, old[0])
		}
		c := &types.Connection{ID: nextID(), Handle: e.Handle, CatalogID: catalogID, Source: "catalog", Status: "active",
			Meta: e.Meta, CreatedAt: *now()}
		return c, store.CreateConnection(ctx, f.s, c)
	}
	return nil, ConnectionErrNotFound()
}

func catalogEntry(name string) *types.Connection {
	catalogID := fmt.Sprintf("cat-%s-%d", name, nextID())
	return &types.Connection{ID: catalogIDToSyntheticID(catalogID), Handle: catalogID, CatalogID: catalogID,
		Source: "catalog", Status: "draft", Meta: types.ConnectionMeta{Short: name}}
}

func seedConnectorProject(t *testing.T, s store.Storer, status types.ProjectStatus, permits ...*types.Connection) *types.Project {
	t.Helper()
	p := &types.Project{ID: nextID(), Handle: fmt.Sprintf("cc-%d", nextID()), Status: status}
	for _, c := range permits {
		p.Config.ResourceManagement.Connections = append(p.Config.ResourceManagement.Connections,
			&types.ProjectPermittedConnection{ID: strconv.FormatUint(c.ID, 10), Name: c.Meta.Short, Connector: c.Handle})
	}
	require.NoError(t, store.CreateProject(context.Background(), s, p))
	return p
}

// TL;DR: a builder makes, lists, changes and removes configured connections in
// their own draft, of the connectors the project permits, and nowhere else.
func TestConfiguredConnection_BuilderInTheirDraft(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	github := seedConnector(t, s, "github", "active")
	slack := seedConnector(t, s, "slack", "active")
	notInstalled := seedUninstalledConnector(t, s, "asana")
	local := seedConnector(t, s, "intranet", "draft")

	draft := seedConnectorProject(t, s, types.ProjectStatusDraft, github, notInstalled, local)
	other := seedConnectorProject(t, s, types.ProjectStatusDraft, github)
	live := seedConnectorProject(t, s, types.ProjectStatusActive, github)

	svc := &configuredConnection{
		store: s,
		ac:    builderConnectionAccess{builds: map[uint64]bool{draft.ID: true, live.ID: true}},
	}

	create := func(p *types.Project, c *types.Connection) (*types.ConfiguredConnection, error) {
		return svc.Create(ctx, &types.ConfiguredConnection{ProjectID: p.ID, ConnectionID: c.ID, Name: "mine"})
	}

	mine, err := create(draft, github)
	require.NoError(t, err, "a builder makes one of a permitted connector in their draft")
	require.Equal(t, draft.ID, mine.ProjectID)

	t.Run("a connector the project does not permit is refused", func(t *testing.T) {
		_, err := create(draft, slack)
		require.Equal(t, "notPermittedInProject", errType(err))
	})

	t.Run("a permitted connector that is not installed is refused", func(t *testing.T) {
		_, err := create(draft, notInstalled)
		require.Equal(t, "notPermittedInProject", errType(err))
	})

	t.Run("a permitted draft connector of an administrator's is allowed", func(t *testing.T) {
		_, err := create(draft, local)
		require.NoError(t, err)
	})

	t.Run("another project is refused", func(t *testing.T) {
		_, err := create(other, github)
		require.Equal(t, "notAllowedToCreate", errType(err))
	})

	t.Run("a published version is refused", func(t *testing.T) {
		_, err := create(live, github)
		require.Equal(t, "projectLocked", errType(err))
	})

	t.Run("lists only what the builder may read", func(t *testing.T) {
		require.NoError(t, store.CreateConfiguredConnection(ctx, s, &types.ConfiguredConnection{
			ID: nextID(), ProjectID: other.ID, ConnectionID: github.ID, Name: "theirs", CreatedAt: *now(),
		}))

		set, _, err := svc.Search(ctx, types.ConfiguredConnectionFilter{ConnectionID: github.ID})
		require.NoError(t, err)
		require.Len(t, set, 1)
		require.Equal(t, mine.ID, set[0].ID)
	})

	t.Run("changes its draft configuration", func(t *testing.T) {
		upd := mine.Clone()
		upd.Name = "renamed"
		res, err := svc.Update(ctx, upd)
		require.NoError(t, err)
		require.Equal(t, "renamed", res.Name)
	})

	t.Run("cannot change or remove one in a published version", func(t *testing.T) {
		liveCC := &types.ConfiguredConnection{ID: nextID(), ProjectID: live.ID, ConnectionID: github.ID, Name: "live", Status: "draft", CreatedAt: *now()}
		require.NoError(t, store.CreateConfiguredConnection(ctx, s, liveCC))

		_, err := svc.Update(ctx, liveCC.Clone())
		require.Equal(t, "projectLocked", errType(err))
		require.Equal(t, "projectLocked", errType(svc.DeleteByID(ctx, liveCC.ID)))

		_, err = svc.Enable(ctx, liveCC.ID)
		require.Equal(t, "projectLocked", errType(err))

		_, err = svc.OAuth2AuthorizeURL(ctx, liveCC.ID, "state", "verifier")
		require.Equal(t, "projectLocked", errType(err), "nor link an account to it")
	})

	t.Run("cannot touch another project's", func(t *testing.T) {
		theirs := &types.ConfiguredConnection{ID: nextID(), ProjectID: other.ID, ConnectionID: github.ID, Name: "theirs", Status: "draft", CreatedAt: *now()}
		require.NoError(t, store.CreateConfiguredConnection(ctx, s, theirs))

		_, err := svc.Update(ctx, theirs.Clone())
		require.Equal(t, "notAllowedToUpdate", errType(err))
		require.Equal(t, "notAllowedToDelete", errType(svc.DeleteByID(ctx, theirs.ID)))

		_, err = svc.Enable(ctx, theirs.ID)
		require.Equal(t, "notAllowedToUpdate", errType(err))
		_, err = svc.Check(ctx, theirs.ID)
		require.Equal(t, "notAllowedToRead", errType(err))
		_, err = svc.RefreshDiscovery(ctx, theirs.ID)
		require.Equal(t, "notAllowedToUpdate", errType(err))
		_, err = svc.OAuth2AuthorizeURL(ctx, theirs.ID, "state", "verifier")
		require.Equal(t, "notAllowedToRead", errType(err), "nor link their own account to it")
	})

	t.Run("cannot choose the credential, DAL connection or discovery", func(t *testing.T) {
		cc, err := svc.Create(ctx, &types.ConfiguredConnection{
			ProjectID: draft.ID, ConnectionID: github.ID, Name: "borrowed",
			Config: types.ConfiguredConnectionConfig{CredentialID: 4242, DalConnectionID: 4343},
		})
		require.NoError(t, err)
		require.Zero(t, cc.Config.CredentialID, "a credential is linked only by authorising")
		require.Zero(t, cc.Config.DalConnectionID, "a DAL connection is provisioned only by enabling")

		stored, err := loadConfiguredConnection(ctx, s, cc.ID)
		require.NoError(t, err)
		stored.Config.CredentialID = 777
		require.NoError(t, store.UpdateConfiguredConnection(ctx, s, stored))

		upd := stored.Clone()
		upd.Config.CredentialID = 4242
		upd.Config.DalConnectionID = 4343
		res, err := svc.Update(ctx, upd)
		require.NoError(t, err)
		require.Equal(t, uint64(777), res.Config.CredentialID, "an update keeps the linked credential")
		require.Zero(t, res.Config.DalConnectionID)
	})

	t.Run("removes its own", func(t *testing.T) {
		reg, err := cred_registry.New(s, zap.NewNop())
		require.NoError(t, err)
		cred_registry.SetDefault(reg)
		t.Cleanup(func() { _ = reg.Close(); cred_registry.SetDefault(nil) })

		require.NoError(t, store.CreateLabel(ctx, s, &labelsType.Label{Kind: mine.LabelResourceKind(), ResourceID: mine.ID, Name: "team", Value: labelsType.LabelValue{Val: "ops"}}))
		require.NoError(t, svc.DeleteByID(ctx, mine.ID))

		left, _, err := store.SearchLabels(ctx, s, labelsType.LabelFilter{Kind: mine.LabelResourceKind(), ResourceID: []uint64{mine.ID}})
		require.NoError(t, err)
		require.Empty(t, left, "its labels go with it")
	})
}

// TL;DR: whoever may edit Setup › Connections picks which installed connectors
// the draft may use; nobody else does, and the pick survives a plain update.
func TestProject_SetConnections(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	github := seedConnector(t, s, "github", "active")
	slack := seedConnector(t, s, "slack", "active")
	local := seedConnector(t, s, "intranet", "draft")
	notInstalled := seedUninstalledConnector(t, s, "asana")

	notion := catalogEntry("notion")
	slackEntry := catalogEntry("slack")
	slackEntry.Handle = slack.Handle
	catalog := &fakeConnectorCatalog{s: s, entries: []*types.Connection{notion, slackEntry}}

	svc := &project{store: s, ac: permissiveProjectAccess{}, services: &projectServices{connectors: catalog}}

	seeded := map[uint64]bool{github.ID: true, slack.ID: true, local.ID: true, notInstalled.ID: true, notion.ID: true, slackEntry.ID: true}

	draft := seedConnectorProject(t, s, types.ProjectStatusDraft)
	owner, builder := nextID(), nextID()
	seedProjectMember(t, s, draft.ID, owner, types.ProjectMemberRoleProjectOwner)
	seedProjectMember(t, s, draft.ID, builder, types.ProjectMemberRoleBuilder)

	ids := func(cc ...*types.Connection) (out []string) {
		for _, c := range cc {
			out = append(out, strconv.FormatUint(c.ID, 10))
		}
		return
	}
	permitted := func(set types.ProjectConnectorSet) (out []string) {
		for _, pc := range set {
			if pc.Permitted && seeded[pc.Connection.ID] {
				out = append(out, pc.Connection.Meta.Short)
			}
		}
		return
	}

	set, err := svc.SetConnections(asUser(owner), draft.ID, ids(github, github))
	require.NoError(t, err, "the project owner permits a connector")
	require.Equal(t, []string{"github"}, permitted(set), "once, however often it is named")

	t.Run("lists every installed connector, without its header templates", func(t *testing.T) {
		set, err := svc.ListConnections(asUser(builder), draft.ID)
		require.NoError(t, err)

		var installed, installable []string
		for _, pc := range set {
			if !seeded[pc.Connection.ID] {
				continue
			}
			if pc.Installable {
				installable = append(installable, pc.Connection.Meta.Short)
				continue
			}
			require.Nil(t, pc.Connection.Service.Headers)
			require.NotEmpty(t, pc.Connection.DerivedParams, "a configuration still learns which parameters to fill in")
			installed = append(installed, pc.Connection.Meta.Short)
		}
		require.Equal(t, []string{"github", "intranet", "slack"}, installed, "an administrator's draft is listed, an uninstalled connector is not")
		require.Equal(t, []string{"notion"}, installable, "the app store's connectors not yet installed, each once")
	})

	t.Run("an app-store connector says whether the person may install it", func(t *testing.T) {
		canInstall := func() bool {
			set, err := svc.ListConnections(asUser(owner), draft.ID)
			require.NoError(t, err)
			for _, pc := range set {
				if pc.Installable && pc.Connection.ID == notion.ID {
					return pc.CanInstall
				}
			}
			t.Fatal("notion is not listed as installable")
			return false
		}
		require.True(t, canInstall())

		catalog.refuse = true
		defer func() { catalog.refuse = false }()
		require.False(t, canInstall())
	})

	t.Run("an owner who may not install connectors installs nothing", func(t *testing.T) {
		catalog.refuse = true
		defer func() { catalog.refuse = false }()

		_, err := svc.SetConnections(asUser(owner), draft.ID, ids(github, notion))
		require.Equal(t, "notAllowedToCreate", errType(err))
		require.Empty(t, catalog.installs)

		p, err := loadProject(ctx, s, draft.ID)
		require.NoError(t, err)
		require.Len(t, p.Config.ResourceManagement.Connections, 1, "the permits are unchanged")

		set, err := svc.SetConnections(asUser(owner), draft.ID, ids(github, slack))
		require.NoError(t, err, "an installed connector is still permitted")
		require.ElementsMatch(t, []string{"github", "slack"}, permitted(set))
		_, err = svc.SetConnections(asUser(owner), draft.ID, ids(github))
		require.NoError(t, err)
	})

	t.Run("a builder picking an app-store connector installs nothing", func(t *testing.T) {
		_, err := svc.SetConnections(asUser(builder), draft.ID, ids(github, notion))
		require.Equal(t, "notAllowedToEditConnections", errType(err))
		require.Empty(t, catalog.installs)
	})

	t.Run("picking an app-store connector installs it", func(t *testing.T) {
		set, err := svc.SetConnections(asUser(owner), draft.ID, ids(github, notion))
		require.NoError(t, err)
		require.Equal(t, []string{notion.CatalogID}, catalog.installs)

		var got *types.ProjectConnector
		for _, pc := range set {
			if pc.Connection.Handle == notion.Handle {
				require.Nil(t, got, "listed once, as installed")
				got = pc
			}
		}
		require.NotNil(t, got)
		require.False(t, got.Installable)
		require.True(t, got.Permitted)
		require.NotEqual(t, notion.ID, got.Connection.ID, "the permit holds the installed connector")

		set, err = svc.SetConnections(asUser(owner), draft.ID, ids(github))
		require.NoError(t, err)
		require.Len(t, catalog.installs, 1)
	})

	t.Run("a builder may not change the permits", func(t *testing.T) {
		_, err := svc.SetConnections(asUser(builder), draft.ID, ids(github, slack))
		require.Equal(t, "notAllowedToEditConnections", errType(err))
	})

	t.Run("a connector that is not installed is refused", func(t *testing.T) {
		_, err := svc.SetConnections(asUser(owner), draft.ID, ids(github, notInstalled))
		require.Equal(t, "connectorNotInstalled", errType(err))
	})

	t.Run("a plain project update keeps the permits", func(t *testing.T) {
		p, err := loadProject(ctx, s, draft.ID)
		require.NoError(t, err)
		upd := p.Clone()
		upd.Config.ResourceManagement.Connections = nil
		require.NoError(t, svc.beforeUpdate(ctx, upd, p))
		require.Len(t, upd.Config.ResourceManagement.Connections, 1)
	})

	t.Run("a connector still in use cannot be withdrawn", func(t *testing.T) {
		require.NoError(t, store.CreateConfiguredConnection(ctx, s, &types.ConfiguredConnection{
			ID: nextID(), ProjectID: draft.ID, ConnectionID: github.ID, Name: "in use", CreatedAt: *now(),
		}))
		_, err := svc.SetConnections(asUser(owner), draft.ID, ids(slack))
		require.Equal(t, "connectorInUse", errType(err))
	})

	t.Run("an uninstalled permit is listed as missing", func(t *testing.T) {
		github.DeletedAt = now()
		require.NoError(t, store.UpdateConnection(ctx, s, github))

		set, err := svc.ListConnections(asUser(builder), draft.ID)
		require.NoError(t, err)

		var missing []string
		for _, pc := range set {
			if pc.Missing {
				missing = append(missing, pc.Connection.Meta.Short)
			}
		}
		require.Equal(t, []string{"github"}, missing)

		set, err = svc.SetConnections(asUser(owner), draft.ID, ids(github, slack))
		require.NoError(t, err, "a permit the project holds stays though its connector is gone")
		require.ElementsMatch(t, []string{"github", "slack"}, permitted(set))
	})

	t.Run("an uninstalled permit the app store still has can be installed again", func(t *testing.T) {
		entry := catalogEntry("github")
		entry.Handle = github.Handle
		catalog.entries = append(catalog.entries, entry)
		seeded[entry.ID] = true

		set, err := svc.ListConnections(asUser(builder), draft.ID)
		require.NoError(t, err)

		var rows []*types.ProjectConnector
		for _, pc := range set {
			if pc.Connection.Handle == github.Handle {
				rows = append(rows, pc)
			}
		}
		require.Len(t, rows, 1, "the permit and the app-store entry are one row")
		require.True(t, rows[0].Missing)
		require.Equal(t, strconv.FormatUint(entry.ID, 10), rows[0].InstallID)
		require.True(t, rows[0].CanInstall)

		set, err = svc.SetConnections(asUser(owner), draft.ID, []string{rows[0].InstallID, strconv.FormatUint(slack.ID, 10)})
		require.NoError(t, err)

		var back []*types.ProjectConnector
		for _, pc := range set {
			if pc.Connection.Handle == github.Handle {
				back = append(back, pc)
			}
		}
		require.Len(t, back, 1)
		require.Equal(t, github.ID, back[0].Connection.ID, "the same connector comes back, so its configured connections work again")
		require.True(t, back[0].Permitted)
		require.False(t, back[0].Missing)
	})

	t.Run("a published version is refused", func(t *testing.T) {
		live := seedConnectorProject(t, s, types.ProjectStatusActive)
		seedProjectMember(t, s, live.ID, owner, types.ProjectMemberRoleProjectOwner)
		_, err := svc.SetConnections(asUser(owner), live.ID, ids(slack))
		require.Equal(t, "projectLocked", errType(err))
	})
}

// TL;DR: a project learns, per connector, which OAuth app its sign-in uses
// and whether that app is registered on the instance.
func TestProject_ListConnectionsSignIn(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &project{store: s, ac: permissiveProjectAccess{}}

	withApp := func(name, app string) *types.Connection {
		c := seedConnector(t, s, name, "active")
		c.Service.AuthOptions = []types.ConnectionAuth{
			{Method: "oauth2_authorization_code", OAuthApp: app},
			{Method: "service_account"},
		}
		require.NoError(t, store.UpdateConnection(ctx, s, c))
		return c
	}
	gmail := withApp("gmail", "google")
	slack := withApp("slack", "slack")
	plain := seedConnector(t, s, "plain", "active")

	saved := CurrentSettings.Connection.OAuth.Apps
	CurrentSettings.Connection.OAuth.Apps = types.ConnectionOAuthAppSet{{Handle: "google"}}
	t.Cleanup(func() { CurrentSettings.Connection.OAuth.Apps = saved })

	p := seedConnectorProject(t, s, types.ProjectStatusDraft)
	owner := nextID()
	seedProjectMember(t, s, p.ID, owner, types.ProjectMemberRoleProjectOwner)

	set, err := svc.ListConnections(asUser(owner), p.ID)
	require.NoError(t, err)

	byID := map[uint64]*types.ProjectConnector{}
	for _, pc := range set {
		byID[pc.Connection.ID] = pc
	}
	require.Equal(t, "google", byID[gmail.ID].OAuthApp)
	require.True(t, byID[gmail.ID].OAuthReady, "google is registered")
	require.Equal(t, "slack", byID[slack.ID].OAuthApp)
	require.False(t, byID[slack.ID].OAuthReady, "slack is not")
	require.Empty(t, byID[plain.ID].OAuthApp, "no sign-in to speak of")
}

// TestProject_ListConnectionsNeedsAConnectionsSection — the connectors are read
// by those whose roles read either Connections section, Setup's or Build's.
func TestProject_ListConnectionsNeedsAConnectionsSection(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &project{store: s, ac: permissiveProjectAccess{}}
	x := useProjectAccess(t, s)

	seedConnector(t, s, "plain", "active")
	p := seedConnectorProject(t, s, types.ProjectStatusDraft)
	builder := nextID()
	seedProjectMember(t, s, p.ID, builder, types.ProjectMemberRoleBuilder)

	_, err := svc.ListConnections(asUser(builder), p.ID)
	require.NoError(t, err, "on the default matrix a builder reads them")

	m := types.ProjectMemberRoleBuilder.DefaultMatrix()
	m["setup.connections"] = []types.ProjectCapability{}
	m["build.connections"] = []types.ProjectCapability{}
	p.Config.Roles = map[types.ProjectMemberRole]types.ProjectRoleMatrix{types.ProjectMemberRoleBuilder: m}
	require.NoError(t, store.UpdateProject(ctx, s, p))
	x.forget()
	_, err = svc.ListConnections(asUser(builder), p.ID)
	require.ErrorContains(t, err, "not allowed to read", "neither section read")

	m["build.connections"] = []types.ProjectCapability{types.ProjectCapabilityRead}
	require.NoError(t, store.UpdateProject(ctx, s, p))
	x.forget()
	_, err = svc.ListConnections(asUser(builder), p.ID)
	require.NoError(t, err, "Build's is enough")
}

// TestProject_ListConnectionsUpdate — a connector with a newer catalog
// definition is listed with what it changes, and with whether the person may
// update it.
func TestProject_ListConnectionsUpdate(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	stale := seedConnector(t, s, "calendar", "active")
	current := seedConnector(t, s, "tasks", "active")
	changes := []types.ConnectionUpdateChange{{Change: "added", Part: "operations", Names: []string{"Find Events"}}}
	catalog := &fakeConnectorCatalog{s: s, updates: map[uint64][]types.ConnectionUpdateChange{stale.ID: changes}}
	svc := &project{store: s, ac: permissiveProjectAccess{}, services: &projectServices{connectors: catalog}}

	p := seedConnectorProject(t, s, types.ProjectStatusDraft, stale, current)
	owner := nextID()
	seedProjectMember(t, s, p.ID, owner, types.ProjectMemberRoleProjectOwner)

	byID := func() map[uint64]*types.ProjectConnector {
		set, err := svc.ListConnections(asUser(owner), p.ID)
		require.NoError(t, err)
		out := map[uint64]*types.ProjectConnector{}
		for _, pc := range set {
			out[pc.Connection.ID] = pc
		}
		return out
	}

	got := byID()
	require.True(t, got[stale.ID].Connection.UpdateAvailable)
	require.Equal(t, changes, got[stale.ID].Connection.UpdateChanges)
	require.True(t, got[stale.ID].CanUpdate, "the person may update connectors")
	require.False(t, got[current.ID].Connection.UpdateAvailable)
	require.False(t, got[current.ID].CanUpdate, "nothing to update")

	catalog.refuseUpdate = true
	got = byID()
	require.True(t, got[stale.ID].Connection.UpdateAvailable, "the notice shows to everyone")
	require.False(t, got[stale.ID].CanUpdate, "the update only to who may make it")
	_ = ctx
}
