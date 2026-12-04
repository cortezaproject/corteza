package service

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// --- connectors ---
//
// A project permits connectors (Setup › Connections) and configures its own
// connections of the permitted ones (Build › Connections). Permitting an
// app-store connector nobody installed yet installs it. The permits are the
// version's Config.ResourceManagement.Connections, copied when a version is
// branched. Installing takes the person's own right to create connectors,
// the right Admin › Connections installs with.

// connectorInstalledByProjectLabel names the project an app-store connector
// was installed for.
const connectorInstalledByProjectLabel = "installedByProject"

// projectConnectorCatalog is the app store as Setup › Connections uses it.
type projectConnectorCatalog interface {
	catalogConnectors(ctx context.Context) ([]*types.Connection, error)
	installForProject(ctx context.Context, catalogID string, projectID uint64) (*types.Connection, error)
	mayInstall(ctx context.Context) bool
	markCatalogUpdate(c *types.Connection)
	mayUpdate(ctx context.Context, c *types.Connection) bool
}

// ListConnections is every installed connector and every app-store connector
// not installed yet, each marked with whether the project permits it and how
// many configured connections the project has of it. A permit whose connector
// is no longer installed is listed as missing. Its readers are those whose
// roles read either Connections section.
func (svc *project) ListConnections(ctx context.Context, projectID uint64) (types.ProjectConnectorSet, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !ReadsProjectSection(ctx, p.ID, types.ConfiguredConnectionSections...) {
		return nil, ProjectErrNotAllowedToRead()
	}

	return svc.projectConnectors(ctx, p)
}

// SetConnections replaces the connectors the project permits. It takes Edit
// on Setup › Connections and a draft; a new permit takes an installed
// connector or an app-store one, which it installs when the person may
// install connectors and refuses otherwise, a permit the project
// already holds stays whether or not its connector is still installed, and a
// connector the project still has configured connections of cannot be
// withdrawn.
func (svc *project) SetConnections(ctx context.Context, projectID uint64, connectionIDs []string) (types.ProjectConnectorSet, error) {
	var aProps = &projectActionProps{project: &types.Project{ID: projectID}}

	set, err := func() (types.ProjectConnectorSet, error) {
		p, err := svc.readableProject(ctx, projectID)
		if err != nil {
			return nil, err
		}
		aProps.setProject(p)

		acc, err := svc.callerAccess(ctx, p)
		if err != nil {
			return nil, err
		}
		if !acc.Can(types.ProjectStageSetup+".connections", types.ProjectCapabilityEdit) {
			return nil, ProjectErrNotAllowedToEditConnections(aProps)
		}

		if err = guardProjectWritable(ctx, svc.store, p.ID); err != nil {
			return nil, err
		}

		installed, err := installedConnectors(ctx, svc.store)
		if err != nil {
			return nil, err
		}

		held := permittedConnectors(p)

		var catalog map[uint64]*types.Connection
		permits := make([]*types.ProjectPermittedConnection, 0, len(connectionIDs))
		keep := make(map[uint64]bool, len(connectionIDs))
		var toInstall []*types.Connection
		for _, raw := range connectionIDs {
			id, _ := strconv.ParseUint(raw, 10, 64)
			if keep[id] {
				continue
			}

			if c, ok := installed[id]; ok {
				permits = append(permits, permitFor(c))
			} else if pc, ok := held[id]; ok {
				permits = append(permits, pc)
			} else {
				if catalog == nil {
					if catalog, err = svc.catalogConnectors(ctx); err != nil {
						return nil, err
					}
				}
				entry, ok := catalog[id]
				if !ok {
					return nil, ProjectErrConnectorNotInstalled(aProps)
				}
				toInstall = append(toInstall, entry)
			}
			keep[id] = true
		}

		if len(toInstall) > 0 && !svc.mayInstallConnectors(ctx) {
			return nil, ConnectionErrNotAllowedToCreate()
		}

		for _, entry := range toInstall {
			c, err := svc.services.connectors.installForProject(ctx, entry.CatalogID, p.RootProjectID())
			if err != nil {
				return nil, err
			}
			delete(keep, entry.ID)
			if keep[c.ID] {
				continue
			}
			permits = append(permits, permitFor(c))
			keep[c.ID] = true
		}

		used, err := configuredPerConnector(ctx, svc.store, p.ID)
		if err != nil {
			return nil, err
		}

		for id, n := range used {
			if n > 0 && !keep[id] {
				return nil, ProjectErrConnectorInUse(aProps)
			}
		}

		p.Config.ResourceManagement.Connections = permits
		p.UpdatedAt = now()
		if err = store.UpdateProject(ctx, svc.store, p); err != nil {
			return nil, err
		}

		return svc.projectConnectors(ctx, p)
	}()

	return set, svc.recordAction(ctx, aProps, ProjectActionUpdate, err)
}

func (svc *project) projectConnectors(ctx context.Context, p *types.Project) (types.ProjectConnectorSet, error) {
	installed, err := installedConnectors(ctx, svc.store)
	if err != nil {
		return nil, err
	}

	used, err := configuredPerConnector(ctx, svc.store, p.ID)
	if err != nil {
		return nil, err
	}

	permitted := permittedConnectors(p)
	mayInstall := svc.mayInstallConnectors(ctx)

	// Without the app store, only what is installed is listed.
	catalog, err := svc.catalogConnectors(ctx)
	if err != nil {
		catalog = nil
	}

	// An app-store connector is listed by its installed one, or by the
	// permit of the one it was installed as, whenever there is either.
	listedHandles := make(map[string]bool, len(installed)+len(permitted))
	for _, c := range installed {
		listedHandles[c.Handle] = true
	}
	catalogByHandle := make(map[string]*types.Connection, len(catalog))
	for _, e := range catalog {
		catalogByHandle[e.Handle] = e
	}

	out := make(types.ProjectConnectorSet, 0, len(installed)+len(catalog))
	for _, c := range sortedConnectors(installed) {
		auth, _ := findOAuthOption(c)
		app := auth.OAuthApp
		_, _, ready := CurrentSettings.ConnectionOAuthApp(app)
		row := &types.ProjectConnector{
			Connection: publicConnector(c),
			Permitted:  permitted[c.ID] != nil,
			Configured: used[c.ID],
			OAuthApp:   app,
			OAuthReady: app != "" && ready,
		}
		if svc.services != nil && svc.services.connectors != nil && c.Source == "catalog" {
			svc.services.connectors.markCatalogUpdate(row.Connection)
			row.CanUpdate = row.Connection.UpdateAvailable && svc.services.connectors.mayUpdate(ctx, c)
		}
		out = append(out, row)
	}

	for _, pc := range p.Config.ResourceManagement.Connections {
		id, _ := strconv.ParseUint(pc.ID, 10, 64)
		if _, ok := installed[id]; ok {
			continue
		}
		row := &types.ProjectConnector{
			Connection: &types.Connection{ID: id, Handle: pc.Connector, Meta: types.ConnectionMeta{Short: pc.Name}},
			Permitted:  true,
			Configured: used[id],
			Missing:    true,
		}
		if e, ok := catalogByHandle[pc.Connector]; ok && !listedHandles[pc.Connector] {
			row.InstallID = strconv.FormatUint(e.ID, 10)
			row.CanInstall = mayInstall
		}
		listedHandles[pc.Connector] = true
		out = append(out, row)
	}

	for _, e := range sortedConnectors(catalog) {
		if listedHandles[e.Handle] {
			continue
		}
		out = append(out, &types.ProjectConnector{Connection: e, Installable: true, CanInstall: mayInstall})
	}

	return out, nil
}

// mayInstallConnectors is whether the person may install an app-store
// connector on the instance.
func (svc *project) mayInstallConnectors(ctx context.Context) bool {
	return svc.services != nil && svc.services.connectors != nil && svc.services.connectors.mayInstall(ctx)
}

// catalogConnectors are the app store's connectors by their synthetic ID;
// none when there is no app store.
func (svc *project) catalogConnectors(ctx context.Context) (map[uint64]*types.Connection, error) {
	out := map[uint64]*types.Connection{}
	if svc.services == nil || svc.services.connectors == nil {
		return out, nil
	}

	set, err := svc.services.connectors.catalogConnectors(ctx)
	if err != nil {
		return nil, err
	}
	for _, e := range set {
		out[e.ID] = e
	}
	return out, nil
}

func permitFor(c *types.Connection) *types.ProjectPermittedConnection {
	return &types.ProjectPermittedConnection{
		ID:        strconv.FormatUint(c.ID, 10),
		Name:      connectorName(c),
		Connector: c.Handle,
	}
}

// permittedConnectors are the project's permits, by connector ID.
func permittedConnectors(p *types.Project) map[uint64]*types.ProjectPermittedConnection {
	out := make(map[uint64]*types.ProjectPermittedConnection, len(p.Config.ResourceManagement.Connections))
	for _, pc := range p.Config.ResourceManagement.Connections {
		if id, err := strconv.ParseUint(pc.ID, 10, 64); err == nil && id > 0 {
			out[id] = pc
		}
	}
	return out
}

// installedConnectors are the connectors installed and not uninstalled, by
// ID, an administrator's own drafts among them. App-store connectors not yet
// installed are not.
func installedConnectors(ctx context.Context, s store.Connections) (map[uint64]*types.Connection, error) {
	set, _, err := store.SearchConnections(ctx, s, types.ConnectionFilter{
		Deleted: filter.StateExcluded,
	})
	if err != nil {
		return nil, err
	}

	out := make(map[uint64]*types.Connection, len(set))
	for _, c := range filterDBConnections(set) {
		out[c.ID] = c
	}
	return out, nil
}

// configuredPerConnector counts the project's live configured connections per
// connector.
func configuredPerConnector(ctx context.Context, s store.ConfiguredConnections, projectID uint64) (map[uint64]int, error) {
	set, _, err := store.SearchConfiguredConnections(ctx, s, types.ConfiguredConnectionFilter{
		ProjectID: projectID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return nil, err
	}

	out := make(map[uint64]int, len(set))
	for _, cc := range set {
		out[cc.ConnectionID]++
	}
	return out, nil
}

func sortedConnectors(m map[uint64]*types.Connection) types.ConnectionSet {
	out := make(types.ConnectionSet, 0, len(m))
	for _, c := range m {
		out = append(out, c)
	}
	sortConnectionSet(out, nil)
	return out
}

func connectorName(c *types.Connection) string {
	if c.Meta.Short != "" {
		return c.Meta.Short
	}
	return c.Handle
}

// publicConnector is c with the parameters a configuration fills in, and
// without the header templates, which can carry an administrator's fixed
// credentials.
func publicConnector(c *types.Connection) *types.Connection {
	out := c.Clone()
	(&connection{}).deriveParams(out)
	out.Service.Headers = nil
	return out
}
