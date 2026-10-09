package service

import (
	"context"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// runnableInProject refuses a configured connection that belongs to a
// different project than the automation running it. A project's automations
// use only the project's own configured connections, and an automation outside
// projects only the ones outside projects.
func runnableInProject(ctx context.Context, cc *types.ConfiguredConnection) error {
	if cc.ProjectID != projectrun.From(ctx) {
		return ConfiguredConnectionErrOtherProject(&configuredConnectionActionProps{connection: cc})
	}
	return nil
}

// projectConnector is the connector a configured connection of project
// projectID is made from: installed, and permitted by the project.
func (svc *configuredConnection) projectConnector(ctx context.Context, projectID, connectionID uint64) (*types.Connection, error) {
	p, err := store.LookupProjectByID(ctx, svc.store, projectID)
	if errors.IsNotFound(err) || (err == nil && p.DeletedAt != nil) {
		return nil, ConfiguredConnectionErrProjectNotFound()
	} else if err != nil {
		return nil, err
	}

	if err = guardProjectWritable(ctx, svc.store, p.ID); err != nil {
		return nil, err
	}

	if permittedConnectors(p)[connectionID] == nil {
		return nil, ConfiguredConnectionErrNotPermittedInProject()
	}

	installed, err := installedConnectors(ctx, svc.store)
	if err != nil {
		return nil, err
	}

	conn, ok := installed[connectionID]
	if !ok {
		return nil, ConfiguredConnectionErrNotPermittedInProject()
	}

	return conn, nil
}

// keepServerOwnedConfig puts back what only the server writes into a
// configuration: the credential an authorisation linked, the DAL connection
// enabling provisioned and the discovered resources.
func keepServerOwnedConfig(cfg *types.ConfiguredConnectionConfig, stored types.ConfiguredConnectionConfig) {
	cfg.CredentialID = stored.CredentialID
	cfg.DalConnectionID = stored.DalConnectionID
	cfg.Discovery = stored.Discovery
}
