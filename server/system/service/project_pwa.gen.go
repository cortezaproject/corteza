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

type projectPwaAccessController interface {
	CanCreateProjectPwa(context.Context) bool
	CanBuildInProject(context.Context, uint64) bool
	CanSearchProjectPwas(context.Context) bool
	CanReadProjectPwa(context.Context, *types.ProjectPwa) bool
	CanUpdateProjectPwa(context.Context, *types.ProjectPwa) bool
	CanDeleteProjectPwa(context.Context, *types.ProjectPwa) bool
}

type projectPwa struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectPwaAccessController
}

type projectPwaServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectPwa) FindByID(ctx context.Context, ID uint64) (res *types.ProjectPwa, err error) {
	var (
		aProps = &projectPwaActionProps{projectPwa: &types.ProjectPwa{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectPwa(ctx, svc.store, ID); err != nil {
			return ProjectPwaErrInvalidID().Wrap(err)
		}

		aProps.setProjectPwa(res)

		if !svc.ac.CanReadProjectPwa(ctx, res) {
			return ProjectPwaErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectPwaActionLookup, err)
}

func (svc *projectPwa) Search(ctx context.Context, filter types.ProjectPwaFilter) (set types.ProjectPwaSet, f types.ProjectPwaFilter, err error) {
	var (
		aProps = &projectPwaActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectPwa) (bool, error) {
		if !svc.ac.CanReadProjectPwa(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectPwas(ctx) {
			return ProjectPwaErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectPwas(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectPwaActionSearch, err)
}

func (svc *projectPwa) Create(ctx context.Context, new *types.ProjectPwa) (res *types.ProjectPwa, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectPwaActionProps{projectPwa: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectPwa(ctx) && !svc.ac.CanBuildInProject(ctx, new.ProjectID) {
			return ProjectPwaErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectPwa(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectPwaActionCreate, err)
}

func (svc *projectPwa) Update(ctx context.Context, upd *types.ProjectPwa) (res *types.ProjectPwa, err error) {
	var (
		aProps = &projectPwaActionProps{update: upd}
		old    *types.ProjectPwa
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectPwa(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectPwa(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectPwa(ctx, res) {
			return ProjectPwaErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectPwaErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Name = upd.Name
		res.URL = upd.URL
		res.Access = upd.Access
		res.ClientID = upd.ClientID
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectPwa(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectPwaActionUpdate, err, old, res)
}

func (svc *projectPwa) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectPwaActionProps{}
		res    *types.ProjectPwa
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectPwa(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectPwa(res)

		if !svc.ac.CanDeleteProjectPwa(ctx, res) {
			return ProjectPwaErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectPwa(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectPwaActionDelete, err)
}

func loadProjectPwa(ctx context.Context, s store.ProjectPwas, ID uint64) (res *types.ProjectPwa, err error) {
	if ID == 0 {
		return nil, ProjectPwaErrInvalidID()
	}

	if res, err = store.LookupProjectPwaByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectPwaErrNotFound()
	}

	return
}

func (svc *projectPwa) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectPwa) scopeServices(ctx context.Context) *projectPwaServices {
	return &projectPwaServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
