package service

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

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
	notInstalled := seedConnector(t, s, "asana", "draft")

	draft := seedConnectorProject(t, s, types.ProjectStatusDraft, github, notInstalled)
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

		require.NoError(t, svc.DeleteByID(ctx, mine.ID))
	})
}

// TL;DR: whoever may edit Setup › Connections picks which installed connectors
// the draft may use; nobody else does, and the pick survives a plain update.
func TestProject_SetConnections(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &project{store: s, ac: permissiveProjectAccess{}}

	github := seedConnector(t, s, "github", "active")
	slack := seedConnector(t, s, "slack", "active")
	notInstalled := seedConnector(t, s, "asana", "draft")

	seeded := map[uint64]bool{github.ID: true, slack.ID: true, notInstalled.ID: true}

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

		var listed []string
		for _, pc := range set {
			require.Nil(t, pc.Connection.Service.Headers)
			require.NotEmpty(t, pc.Connection.DerivedParams, "a configuration still learns which parameters to fill in")
			if seeded[pc.Connection.ID] {
				listed = append(listed, pc.Connection.Meta.Short)
			}
		}
		require.Equal(t, []string{"github", "slack"}, listed, "a connector that is not installed is not listed")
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
		github.Status = "draft"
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

	t.Run("a published version is refused", func(t *testing.T) {
		live := seedConnectorProject(t, s, types.ProjectStatusActive)
		seedProjectMember(t, s, live.ID, owner, types.ProjectMemberRoleProjectOwner)
		_, err := svc.SetConnections(asUser(owner), live.ID, ids(slack))
		require.Equal(t, "projectLocked", errType(err))
	})
}
