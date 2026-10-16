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

type projectSensitiveDataAccessController interface {
	CanCreateProjectSensitiveData(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectSensitiveDatas(context.Context) bool
	CanReadProjectSensitiveData(context.Context, *types.ProjectSensitiveData) bool
	CanUpdateProjectSensitiveData(context.Context, *types.ProjectSensitiveData) bool
	CanDeleteProjectSensitiveData(context.Context, *types.ProjectSensitiveData) bool
}

type projectSensitiveData struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectSensitiveDataAccessController
}

type projectSensitiveDataServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectSensitiveData) FindByID(ctx context.Context, ID uint64) (res *types.ProjectSensitiveData, err error) {
	var (
		aProps = &projectSensitiveDataActionProps{projectSensitiveData: &types.ProjectSensitiveData{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectSensitiveData(ctx, svc.store, ID); err != nil {
			return ProjectSensitiveDataErrInvalidID().Wrap(err)
		}

		aProps.setProjectSensitiveData(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanReadProjectSensitiveData(ctx, res) {
			return ProjectSensitiveDataErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectSensitiveDataActionLookup, err)
}

func (svc *projectSensitiveData) Search(ctx context.Context, filter types.ProjectSensitiveDataFilter) (set types.ProjectSensitiveDataSet, f types.ProjectSensitiveDataFilter, err error) {
	var (
		aProps = &projectSensitiveDataActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectSensitiveData) (bool, error) {
		if !svc.ac.CanReadProjectSensitiveData(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectSensitiveDatas(ctx) {
			return ProjectSensitiveDataErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectSensitiveDatas(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectSensitiveDataActionSearch, err)
}

func (svc *projectSensitiveData) Create(ctx context.Context, new *types.ProjectSensitiveData) (res *types.ProjectSensitiveData, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectSensitiveDataActionProps{projectSensitiveData: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectSensitiveData(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "context.sensitiveData", "govern.sensitiveData") {
			return ProjectSensitiveDataErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectSensitiveData(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectSensitiveDataActionCreate, err)
}

func (svc *projectSensitiveData) Update(ctx context.Context, upd *types.ProjectSensitiveData) (res *types.ProjectSensitiveData, err error) {
	var (
		aProps = &projectSensitiveDataActionProps{update: upd}
		old    *types.ProjectSensitiveData
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectSensitiveData(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectSensitiveData(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectSensitiveData(ctx, res) {
			return ProjectSensitiveDataErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectSensitiveDataErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Name = upd.Name
		res.Category = upd.Category
		res.Level = upd.Level
		res.Status = upd.Status
		res.OwnerID = upd.OwnerID
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectSensitiveData(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectSensitiveDataActionUpdate, err, old, res)
}

func (svc *projectSensitiveData) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectSensitiveDataActionProps{}
		res    *types.ProjectSensitiveData
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectSensitiveData(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectSensitiveData(res)

		if !svc.ac.CanDeleteProjectSensitiveData(ctx, res) {
			return ProjectSensitiveDataErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectSensitiveData(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectSensitiveDataActionDelete, err)
}

func loadProjectSensitiveData(ctx context.Context, s store.ProjectSensitiveDatas, ID uint64) (res *types.ProjectSensitiveData, err error) {
	if ID == 0 {
		return nil, ProjectSensitiveDataErrInvalidID()
	}

	if res, err = store.LookupProjectSensitiveDataByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectSensitiveDataErrNotFound()
	}

	return
}

func (svc *projectSensitiveData) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectSensitiveData) scopeServices(ctx context.Context) *projectSensitiveDataServices {
	return &projectSensitiveDataServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
