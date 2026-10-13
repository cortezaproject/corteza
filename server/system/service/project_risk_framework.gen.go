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
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	types "github.com/crusttech/human/server/system/types"
)

type projectRiskFrameworkAccessController interface {
	CanCreateProjectRiskFramework(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectRiskFrameworks(context.Context) bool
	CanReadProjectRiskFramework(context.Context, *types.ProjectRiskFramework) bool
	CanUpdateProjectRiskFramework(context.Context, *types.ProjectRiskFramework) bool
	CanDeleteProjectRiskFramework(context.Context, *types.ProjectRiskFramework) bool
}

type projectRiskFramework struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectRiskFrameworkAccessController
}

type projectRiskFrameworkServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectRiskFramework) FindByID(ctx context.Context, ID uint64) (res *types.ProjectRiskFramework, err error) {
	var (
		aProps = &projectRiskFrameworkActionProps{projectRiskFramework: &types.ProjectRiskFramework{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectRiskFramework(ctx, svc.store, ID); err != nil {
			return ProjectRiskFrameworkErrInvalidID().Wrap(err)
		}

		aProps.setProjectRiskFramework(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanReadProjectRiskFramework(ctx, res) {
			return ProjectRiskFrameworkErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectRiskFrameworkActionLookup, err)
}

func (svc *projectRiskFramework) Search(ctx context.Context, filter types.ProjectRiskFrameworkFilter) (set types.ProjectRiskFrameworkSet, f types.ProjectRiskFrameworkFilter, err error) {
	var (
		aProps = &projectRiskFrameworkActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectRiskFramework) (bool, error) {
		if !svc.ac.CanReadProjectRiskFramework(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectRiskFrameworks(ctx) {
			return ProjectRiskFrameworkErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectRiskFrameworks(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectRiskFrameworkActionSearch, err)
}

func (svc *projectRiskFramework) Create(ctx context.Context, new *types.ProjectRiskFramework) (res *types.ProjectRiskFramework, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectRiskFrameworkActionProps{projectRiskFramework: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectRiskFramework(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "context.riskScenarios", "govern.riskScenarios") {
			return ProjectRiskFrameworkErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectRiskFramework(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectRiskFrameworkActionCreate, err)
}

func (svc *projectRiskFramework) Update(ctx context.Context, upd *types.ProjectRiskFramework) (res *types.ProjectRiskFramework, err error) {
	var (
		aProps = &projectRiskFrameworkActionProps{update: upd}
		old    *types.ProjectRiskFramework
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectRiskFramework(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectRiskFramework(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if upd.Handle != res.Handle && !handle.IsValid(upd.Handle) {
			return ProjectRiskFrameworkErrInvalidHandle()
		}

		if !svc.ac.CanUpdateProjectRiskFramework(ctx, res) {
			return ProjectRiskFrameworkErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectRiskFrameworkErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Handle = upd.Handle
		res.Name = upd.Name
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectRiskFramework(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectRiskFrameworkActionUpdate, err, old, res)
}

func (svc *projectRiskFramework) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectRiskFrameworkActionProps{}
		res    *types.ProjectRiskFramework
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectRiskFramework(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectRiskFramework(res)

		if !svc.ac.CanDeleteProjectRiskFramework(ctx, res) {
			return ProjectRiskFrameworkErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectRiskFramework(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectRiskFrameworkActionDelete, err)
}

func loadProjectRiskFramework(ctx context.Context, s store.ProjectRiskFrameworks, ID uint64) (res *types.ProjectRiskFramework, err error) {
	if ID == 0 {
		return nil, ProjectRiskFrameworkErrInvalidID()
	}

	if res, err = store.LookupProjectRiskFrameworkByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectRiskFrameworkErrNotFound()
	}

	return
}

func (svc *projectRiskFramework) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectRiskFramework) scopeServices(ctx context.Context) *projectRiskFrameworkServices {
	return &projectRiskFrameworkServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
