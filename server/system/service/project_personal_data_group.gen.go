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

type projectPersonalDataGroupAccessController interface {
	CanCreateProjectPersonalDataGroup(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectPersonalDataGroups(context.Context) bool
	CanReadProjectPersonalDataGroup(context.Context, *types.ProjectPersonalDataGroup) bool
	CanUpdateProjectPersonalDataGroup(context.Context, *types.ProjectPersonalDataGroup) bool
	CanDeleteProjectPersonalDataGroup(context.Context, *types.ProjectPersonalDataGroup) bool
}

type projectPersonalDataGroup struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectPersonalDataGroupAccessController
}

type projectPersonalDataGroupServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectPersonalDataGroup) FindByID(ctx context.Context, ID uint64) (res *types.ProjectPersonalDataGroup, err error) {
	var (
		aProps = &projectPersonalDataGroupActionProps{projectPersonalDataGroup: &types.ProjectPersonalDataGroup{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectPersonalDataGroup(ctx, svc.store, ID); err != nil {
			return ProjectPersonalDataGroupErrInvalidID().Wrap(err)
		}

		aProps.setProjectPersonalDataGroup(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanReadProjectPersonalDataGroup(ctx, res) {
			return ProjectPersonalDataGroupErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectPersonalDataGroupActionLookup, err)
}

func (svc *projectPersonalDataGroup) Search(ctx context.Context, filter types.ProjectPersonalDataGroupFilter) (set types.ProjectPersonalDataGroupSet, f types.ProjectPersonalDataGroupFilter, err error) {
	var (
		aProps = &projectPersonalDataGroupActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectPersonalDataGroup) (bool, error) {
		if !svc.ac.CanReadProjectPersonalDataGroup(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectPersonalDataGroups(ctx) {
			return ProjectPersonalDataGroupErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectPersonalDataGroups(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectPersonalDataGroupActionSearch, err)
}

func (svc *projectPersonalDataGroup) Create(ctx context.Context, new *types.ProjectPersonalDataGroup) (res *types.ProjectPersonalDataGroup, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectPersonalDataGroupActionProps{projectPersonalDataGroup: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectPersonalDataGroup(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "context.sensitiveData", "govern.sensitiveData") {
			return ProjectPersonalDataGroupErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectPersonalDataGroup(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectPersonalDataGroupActionCreate, err)
}

func (svc *projectPersonalDataGroup) Update(ctx context.Context, upd *types.ProjectPersonalDataGroup) (res *types.ProjectPersonalDataGroup, err error) {
	var (
		aProps = &projectPersonalDataGroupActionProps{update: upd}
		old    *types.ProjectPersonalDataGroup
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectPersonalDataGroup(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectPersonalDataGroup(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectPersonalDataGroup(ctx, res) {
			return ProjectPersonalDataGroupErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectPersonalDataGroupErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Name = upd.Name
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectPersonalDataGroup(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectPersonalDataGroupActionUpdate, err, old, res)
}

func (svc *projectPersonalDataGroup) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectPersonalDataGroupActionProps{}
		res    *types.ProjectPersonalDataGroup
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectPersonalDataGroup(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectPersonalDataGroup(res)

		if !svc.ac.CanDeleteProjectPersonalDataGroup(ctx, res) {
			return ProjectPersonalDataGroupErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectPersonalDataGroup(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectPersonalDataGroupActionDelete, err)
}

func loadProjectPersonalDataGroup(ctx context.Context, s store.ProjectPersonalDataGroups, ID uint64) (res *types.ProjectPersonalDataGroup, err error) {
	if ID == 0 {
		return nil, ProjectPersonalDataGroupErrInvalidID()
	}

	if res, err = store.LookupProjectPersonalDataGroupByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectPersonalDataGroupErrNotFound()
	}

	return
}

func (svc *projectPersonalDataGroup) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectPersonalDataGroup) scopeServices(ctx context.Context) *projectPersonalDataGroupServices {
	return &projectPersonalDataGroupServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
