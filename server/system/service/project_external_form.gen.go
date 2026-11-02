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

type projectExternalFormAccessController interface {
	CanCreateProjectExternalForm(context.Context) bool
	CanBuildInProject(context.Context, uint64) bool
	CanSearchProjectExternalForms(context.Context) bool
	CanReadProjectExternalForm(context.Context, *types.ProjectExternalForm) bool
	CanUpdateProjectExternalForm(context.Context, *types.ProjectExternalForm) bool
	CanDeleteProjectExternalForm(context.Context, *types.ProjectExternalForm) bool
}

type projectExternalForm struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectExternalFormAccessController
}

type projectExternalFormServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectExternalForm) FindByID(ctx context.Context, ID uint64) (res *types.ProjectExternalForm, err error) {
	var (
		aProps = &projectExternalFormActionProps{projectExternalForm: &types.ProjectExternalForm{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectExternalForm(ctx, svc.store, ID); err != nil {
			return ProjectExternalFormErrInvalidID().Wrap(err)
		}

		aProps.setProjectExternalForm(res)

		if !svc.ac.CanReadProjectExternalForm(ctx, res) {
			return ProjectExternalFormErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectExternalFormActionLookup, err)
}

func (svc *projectExternalForm) Search(ctx context.Context, filter types.ProjectExternalFormFilter) (set types.ProjectExternalFormSet, f types.ProjectExternalFormFilter, err error) {
	var (
		aProps = &projectExternalFormActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectExternalForm) (bool, error) {
		if !svc.ac.CanReadProjectExternalForm(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectExternalForms(ctx) {
			return ProjectExternalFormErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectExternalForms(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectExternalFormActionSearch, err)
}

func (svc *projectExternalForm) Create(ctx context.Context, new *types.ProjectExternalForm) (res *types.ProjectExternalForm, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectExternalFormActionProps{projectExternalForm: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectExternalForm(ctx) && !svc.ac.CanBuildInProject(ctx, new.ProjectID) {
			return ProjectExternalFormErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectExternalForm(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectExternalFormActionCreate, err)
}

func (svc *projectExternalForm) Update(ctx context.Context, upd *types.ProjectExternalForm) (res *types.ProjectExternalForm, err error) {
	var (
		aProps = &projectExternalFormActionProps{update: upd}
		old    *types.ProjectExternalForm
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectExternalForm(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectExternalForm(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectExternalForm(ctx, res) {
			return ProjectExternalFormErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectExternalFormErrStaleData()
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

		if err = store.UpdateProjectExternalForm(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectExternalFormActionUpdate, err, old, res)
}

func (svc *projectExternalForm) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectExternalFormActionProps{}
		res    *types.ProjectExternalForm
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectExternalForm(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectExternalForm(res)

		if !svc.ac.CanDeleteProjectExternalForm(ctx, res) {
			return ProjectExternalFormErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectExternalForm(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectExternalFormActionDelete, err)
}

func loadProjectExternalForm(ctx context.Context, s store.ProjectExternalForms, ID uint64) (res *types.ProjectExternalForm, err error) {
	if ID == 0 {
		return nil, ProjectExternalFormErrInvalidID()
	}

	if res, err = store.LookupProjectExternalFormByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectExternalFormErrNotFound()
	}

	return
}

func (svc *projectExternalForm) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectExternalForm) scopeServices(ctx context.Context) *projectExternalFormServices {
	return &projectExternalFormServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
