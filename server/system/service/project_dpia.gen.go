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

type projectDpiaAccessController interface {
	CanCreateProjectDpia(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectDpias(context.Context) bool
	CanReadProjectDpia(context.Context, *types.ProjectDpia) bool
	CanUpdateProjectDpia(context.Context, *types.ProjectDpia) bool
	CanDeleteProjectDpia(context.Context, *types.ProjectDpia) bool
}

type projectDpia struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectDpiaAccessController
}

type projectDpiaServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectDpia) FindByID(ctx context.Context, ID uint64) (res *types.ProjectDpia, err error) {
	var (
		aProps = &projectDpiaActionProps{projectDpia: &types.ProjectDpia{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectDpia(ctx, svc.store, ID); err != nil {
			return ProjectDpiaErrInvalidID().Wrap(err)
		}

		aProps.setProjectDpia(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanReadProjectDpia(ctx, res) {
			return ProjectDpiaErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectDpiaActionLookup, err)
}

func (svc *projectDpia) Search(ctx context.Context, filter types.ProjectDpiaFilter) (set types.ProjectDpiaSet, f types.ProjectDpiaFilter, err error) {
	var (
		aProps = &projectDpiaActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectDpia) (bool, error) {
		if !svc.ac.CanReadProjectDpia(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectDpias(ctx) {
			return ProjectDpiaErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectDpias(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectDpiaActionSearch, err)
}

func (svc *projectDpia) Create(ctx context.Context, new *types.ProjectDpia) (res *types.ProjectDpia, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectDpiaActionProps{projectDpia: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectDpia(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "govern.dpia") {
			return ProjectDpiaErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectDpia(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectDpiaActionCreate, err)
}

func (svc *projectDpia) Update(ctx context.Context, upd *types.ProjectDpia) (res *types.ProjectDpia, err error) {
	var (
		aProps = &projectDpiaActionProps{update: upd}
		old    *types.ProjectDpia
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectDpia(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectDpia(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectDpia(ctx, res) {
			return ProjectDpiaErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectDpiaErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Name = upd.Name
		res.Basis = upd.Basis
		res.Result = upd.Result
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectDpia(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectDpiaActionUpdate, err, old, res)
}

func (svc *projectDpia) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectDpiaActionProps{}
		res    *types.ProjectDpia
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectDpia(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectDpia(res)

		if !svc.ac.CanDeleteProjectDpia(ctx, res) {
			return ProjectDpiaErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectDpia(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectDpiaActionDelete, err)
}

func loadProjectDpia(ctx context.Context, s store.ProjectDpias, ID uint64) (res *types.ProjectDpia, err error) {
	if ID == 0 {
		return nil, ProjectDpiaErrInvalidID()
	}

	if res, err = store.LookupProjectDpiaByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectDpiaErrNotFound()
	}

	return
}

func (svc *projectDpia) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectDpia) scopeServices(ctx context.Context) *projectDpiaServices {
	return &projectDpiaServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
