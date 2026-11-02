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

type projectCdnAccessController interface {
	CanCreateProjectCdn(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectCdns(context.Context) bool
	CanReadProjectCdn(context.Context, *types.ProjectCdn) bool
	CanUpdateProjectCdn(context.Context, *types.ProjectCdn) bool
	CanDeleteProjectCdn(context.Context, *types.ProjectCdn) bool
}

type projectCdn struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectCdnAccessController
}

type projectCdnServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectCdn) FindByID(ctx context.Context, ID uint64) (res *types.ProjectCdn, err error) {
	var (
		aProps = &projectCdnActionProps{projectCdn: &types.ProjectCdn{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectCdn(ctx, svc.store, ID); err != nil {
			return ProjectCdnErrInvalidID().Wrap(err)
		}

		aProps.setProjectCdn(res)

		if !svc.ac.CanReadProjectCdn(ctx, res) {
			return ProjectCdnErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectCdnActionLookup, err)
}

func (svc *projectCdn) Search(ctx context.Context, filter types.ProjectCdnFilter) (set types.ProjectCdnSet, f types.ProjectCdnFilter, err error) {
	var (
		aProps = &projectCdnActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectCdn) (bool, error) {
		if !svc.ac.CanReadProjectCdn(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectCdns(ctx) {
			return ProjectCdnErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectCdns(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectCdnActionSearch, err)
}

func (svc *projectCdn) Create(ctx context.Context, new *types.ProjectCdn) (res *types.ProjectCdn, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectCdnActionProps{projectCdn: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectCdn(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "setup.cdn") {
			return ProjectCdnErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectCdn(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectCdnActionCreate, err)
}

func (svc *projectCdn) Update(ctx context.Context, upd *types.ProjectCdn) (res *types.ProjectCdn, err error) {
	var (
		aProps = &projectCdnActionProps{update: upd}
		old    *types.ProjectCdn
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectCdn(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectCdn(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectCdn(ctx, res) {
			return ProjectCdnErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectCdnErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Name = upd.Name
		res.Status = upd.Status
		res.AiSystemID = upd.AiSystemID
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectCdn(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectCdnActionUpdate, err, old, res)
}

func (svc *projectCdn) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectCdnActionProps{}
		res    *types.ProjectCdn
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectCdn(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectCdn(res)

		if !svc.ac.CanDeleteProjectCdn(ctx, res) {
			return ProjectCdnErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectCdn(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectCdnActionDelete, err)
}

func loadProjectCdn(ctx context.Context, s store.ProjectCdns, ID uint64) (res *types.ProjectCdn, err error) {
	if ID == 0 {
		return nil, ProjectCdnErrInvalidID()
	}

	if res, err = store.LookupProjectCdnByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectCdnErrNotFound()
	}

	return
}

func (svc *projectCdn) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectCdn) scopeServices(ctx context.Context) *projectCdnServices {
	return &projectCdnServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
