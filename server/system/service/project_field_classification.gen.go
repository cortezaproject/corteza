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

type projectFieldClassificationAccessController interface {
	CanCreateProjectFieldClassification(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectFieldClassifications(context.Context) bool
	CanReadProjectFieldClassification(context.Context, *types.ProjectFieldClassification) bool
	CanUpdateProjectFieldClassification(context.Context, *types.ProjectFieldClassification) bool
	CanDeleteProjectFieldClassification(context.Context, *types.ProjectFieldClassification) bool
}

type projectFieldClassification struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectFieldClassificationAccessController
}

type projectFieldClassificationServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectFieldClassification) FindByID(ctx context.Context, ID uint64) (res *types.ProjectFieldClassification, err error) {
	var (
		aProps = &projectFieldClassificationActionProps{projectFieldClassification: &types.ProjectFieldClassification{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectFieldClassification(ctx, svc.store, ID); err != nil {
			return ProjectFieldClassificationErrInvalidID().Wrap(err)
		}

		aProps.setProjectFieldClassification(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanReadProjectFieldClassification(ctx, res) {
			return ProjectFieldClassificationErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectFieldClassificationActionLookup, err)
}

func (svc *projectFieldClassification) Search(ctx context.Context, filter types.ProjectFieldClassificationFilter) (set types.ProjectFieldClassificationSet, f types.ProjectFieldClassificationFilter, err error) {
	var (
		aProps = &projectFieldClassificationActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectFieldClassification) (bool, error) {
		if !svc.ac.CanReadProjectFieldClassification(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectFieldClassifications(ctx) {
			return ProjectFieldClassificationErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectFieldClassifications(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectFieldClassificationActionSearch, err)
}

func (svc *projectFieldClassification) Create(ctx context.Context, new *types.ProjectFieldClassification) (res *types.ProjectFieldClassification, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectFieldClassificationActionProps{projectFieldClassification: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectFieldClassification(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "context.sensitiveData", "govern.sensitiveData") {
			return ProjectFieldClassificationErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectFieldClassification(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectFieldClassificationActionCreate, err)
}

func (svc *projectFieldClassification) Update(ctx context.Context, upd *types.ProjectFieldClassification) (res *types.ProjectFieldClassification, err error) {
	var (
		aProps = &projectFieldClassificationActionProps{update: upd}
		old    *types.ProjectFieldClassification
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectFieldClassification(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectFieldClassification(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectFieldClassification(ctx, res) {
			return ProjectFieldClassificationErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectFieldClassificationErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Level = upd.Level
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectFieldClassification(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectFieldClassificationActionUpdate, err, old, res)
}

func (svc *projectFieldClassification) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectFieldClassificationActionProps{}
		res    *types.ProjectFieldClassification
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectFieldClassification(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectFieldClassification(res)

		if !svc.ac.CanDeleteProjectFieldClassification(ctx, res) {
			return ProjectFieldClassificationErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectFieldClassification(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectFieldClassificationActionDelete, err)
}

func loadProjectFieldClassification(ctx context.Context, s store.ProjectFieldClassifications, ID uint64) (res *types.ProjectFieldClassification, err error) {
	if ID == 0 {
		return nil, ProjectFieldClassificationErrInvalidID()
	}

	if res, err = store.LookupProjectFieldClassificationByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectFieldClassificationErrNotFound()
	}

	return
}

func (svc *projectFieldClassification) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectFieldClassification) scopeServices(ctx context.Context) *projectFieldClassificationServices {
	return &projectFieldClassificationServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
