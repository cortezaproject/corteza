package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"context"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	types "github.com/crusttech/human/server/system/types"
)

type labelDefinitionAccessController interface {
	CanCreateLabelDefinition(context.Context) bool
	CanBuildInProject(context.Context, uint64) bool
	CanSearchLabelDefinitions(context.Context) bool
	CanReadLabelDefinition(context.Context, *types.LabelDefinition) bool
	CanUpdateLabelDefinition(context.Context, *types.LabelDefinition) bool
	CanDeleteLabelDefinition(context.Context, *types.LabelDefinition) bool
}

type labelDefinition struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        labelDefinitionAccessController
}

type labelDefinitionServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *labelDefinition) FindByID(ctx context.Context, ID uint64) (res *types.LabelDefinition, err error) {
	var (
		aProps = &labelDefinitionActionProps{labelDefinition: &types.LabelDefinition{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadLabelDefinition(ctx, svc.store, ID); err != nil {
			return LabelDefinitionErrInvalidID().Wrap(err)
		}

		aProps.setLabelDefinition(res)

		if !svc.ac.CanReadLabelDefinition(ctx, res) {
			return LabelDefinitionErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, LabelDefinitionActionLookup, err)
}

func (svc *labelDefinition) Search(ctx context.Context, filter types.LabelDefinitionFilter) (set types.LabelDefinitionSet, f types.LabelDefinitionFilter, err error) {
	var (
		aProps = &labelDefinitionActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.LabelDefinition) (bool, error) {
		if !svc.ac.CanReadLabelDefinition(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchLabelDefinitions(ctx) {
			return LabelDefinitionErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchLabelDefinitions(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, LabelDefinitionActionSearch, err)
}

func (svc *labelDefinition) Create(ctx context.Context, new *types.LabelDefinition) (res *types.LabelDefinition, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &labelDefinitionActionProps{labelDefinition: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateLabelDefinition(ctx) && !svc.ac.CanBuildInProject(ctx, new.ProjectID) {
			return LabelDefinitionErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateLabelDefinition(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, LabelDefinitionActionCreate, err)
}

func (svc *labelDefinition) Update(ctx context.Context, upd *types.LabelDefinition) (res *types.LabelDefinition, err error) {
	var (
		aProps = &labelDefinitionActionProps{update: upd}
		old    *types.LabelDefinition
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadLabelDefinition(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setLabelDefinition(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateLabelDefinition(ctx, res) {
			return LabelDefinitionErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return LabelDefinitionErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Name = upd.Name
		res.Color = upd.Color
		res.Icon = upd.Icon
		res.Description = upd.Description
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateLabelDefinition(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, LabelDefinitionActionUpdate, err, old, res)
}

func (svc *labelDefinition) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &labelDefinitionActionProps{}
		res    *types.LabelDefinition
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadLabelDefinition(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setLabelDefinition(res)

		if !svc.ac.CanDeleteLabelDefinition(ctx, res) {
			return LabelDefinitionErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateLabelDefinition(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, LabelDefinitionActionDelete, err)
}

func loadLabelDefinition(ctx context.Context, s store.LabelDefinitions, ID uint64) (res *types.LabelDefinition, err error) {
	if ID == 0 {
		return nil, LabelDefinitionErrInvalidID()
	}

	if res, err = store.LookupLabelDefinitionByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, LabelDefinitionErrNotFound()
	}

	return
}

func (svc *labelDefinition) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *labelDefinition) scopeServices(ctx context.Context) *labelDefinitionServices {
	return &labelDefinitionServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
