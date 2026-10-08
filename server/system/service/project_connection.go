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
// An administrator installs connectors; a project permits some of them
// (Setup › Connections) and configures its own connections of the permitted
// ones (Build › Connections). The permits are the version's
// Config.ResourceManagement.Connections, copied when a version is branched.

// ListConnections is every installed connector, each marked with whether the
// project permits it and how many configured connections the project has of
// it. A permit whose connector is no longer installed is listed as missing.
func (svc *project) ListConnections(ctx context.Context, projectID uint64) (types.ProjectConnectorSet, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return svc.projectConnectors(ctx, p)
}

// SetConnections replaces the connectors the project permits. It takes Edit
// on Setup › Connections and a draft; a new permit takes an installed
// connector, a permit the project already holds stays whether or not its
// connector is still installed, and a connector the project still has
// configured connections of cannot be withdrawn.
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

		used, err := configuredPerConnector(ctx, svc.store, p.ID)
		if err != nil {
			return nil, err
		}

		held := permittedConnectors(p)

		permits := make([]*types.ProjectPermittedConnection, 0, len(connectionIDs))
		keep := make(map[uint64]bool, len(connectionIDs))
		for _, raw := range connectionIDs {
			id, _ := strconv.ParseUint(raw, 10, 64)
			if keep[id] {
				continue
			}

			if c, ok := installed[id]; ok {
				permits = append(permits, &types.ProjectPermittedConnection{
					ID:        strconv.FormatUint(id, 10),
					Name:      connectorName(c),
					Connector: c.Handle,
				})
			} else if pc, ok := held[id]; ok {
				permits = append(permits, pc)
			} else {
				return nil, ProjectErrConnectorNotInstalled(aProps)
			}
			keep[id] = true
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

	out := make(types.ProjectConnectorSet, 0, len(installed))
	for _, c := range sortedConnectors(installed) {
		out = append(out, &types.ProjectConnector{
			Connection: publicConnector(c),
			Permitted:  permitted[c.ID] != nil,
			Configured: used[c.ID],
		})
	}

	for _, pc := range p.Config.ResourceManagement.Connections {
		id, _ := strconv.ParseUint(pc.ID, 10, 64)
		if _, ok := installed[id]; ok {
			continue
		}
		out = append(out, &types.ProjectConnector{
			Connection: &types.Connection{ID: id, Handle: pc.Connector, Meta: types.ConnectionMeta{Short: pc.Name}},
			Permitted:  true,
			Configured: used[id],
			Missing:    true,
		})
	}

	return out, nil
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

// installedConnectors are the connectors an administrator installed and
// enabled, by ID. Catalogue entries not yet installed are not among them.
func installedConnectors(ctx context.Context, s store.Connections) (map[uint64]*types.Connection, error) {
	set, _, err := store.SearchConnections(ctx, s, types.ConnectionFilter{
		Status:  []string{"active"},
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
