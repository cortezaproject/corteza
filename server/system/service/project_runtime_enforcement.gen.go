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

type projectRuntimeEnforcementAccessController interface {
	CanCreateProjectRuntimeEnforcement(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectRuntimeEnforcements(context.Context) bool
	CanReadProjectRuntimeEnforcement(context.Context, *types.ProjectRuntimeEnforcement) bool
	CanUpdateProjectRuntimeEnforcement(context.Context, *types.ProjectRuntimeEnforcement) bool
	CanDeleteProjectRuntimeEnforcement(context.Context, *types.ProjectRuntimeEnforcement) bool
}

type projectRuntimeEnforcement struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectRuntimeEnforcementAccessController
}

type projectRuntimeEnforcementServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectRuntimeEnforcement) FindByID(ctx context.Context, ID uint64) (res *types.ProjectRuntimeEnforcement, err error) {
	var (
		aProps = &projectRuntimeEnforcementActionProps{projectRuntimeEnforcement: &types.ProjectRuntimeEnforcement{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectRuntimeEnforcement(ctx, svc.store, ID); err != nil {
			return ProjectRuntimeEnforcementErrInvalidID().Wrap(err)
		}

		aProps.setProjectRuntimeEnforcement(res)

		if !svc.ac.CanReadProjectRuntimeEnforcement(ctx, res) {
			return ProjectRuntimeEnforcementErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectRuntimeEnforcementActionLookup, err)
}

func (svc *projectRuntimeEnforcement) Search(ctx context.Context, filter types.ProjectRuntimeEnforcementFilter) (set types.ProjectRuntimeEnforcementSet, f types.ProjectRuntimeEnforcementFilter, err error) {
	var (
		aProps = &projectRuntimeEnforcementActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectRuntimeEnforcement) (bool, error) {
		if !svc.ac.CanReadProjectRuntimeEnforcement(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectRuntimeEnforcements(ctx) {
			return ProjectRuntimeEnforcementErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectRuntimeEnforcements(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectRuntimeEnforcementActionSearch, err)
}

func (svc *projectRuntimeEnforcement) Create(ctx context.Context, new *types.ProjectRuntimeEnforcement) (res *types.ProjectRuntimeEnforcement, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectRuntimeEnforcementActionProps{projectRuntimeEnforcement: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectRuntimeEnforcement(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "govern.runtimeEnforcement") {
			return ProjectRuntimeEnforcementErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectRuntimeEnforcement(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectRuntimeEnforcementActionCreate, err)
}

func (svc *projectRuntimeEnforcement) Update(ctx context.Context, upd *types.ProjectRuntimeEnforcement) (res *types.ProjectRuntimeEnforcement, err error) {
	var (
		aProps = &projectRuntimeEnforcementActionProps{update: upd}
		old    *types.ProjectRuntimeEnforcement
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectRuntimeEnforcement(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectRuntimeEnforcement(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectRuntimeEnforcement(ctx, res) {
			return ProjectRuntimeEnforcementErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectRuntimeEnforcementErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Title = upd.Title
		res.Status = upd.Status
		res.Stage = upd.Stage
		res.Kind = upd.Kind
		res.Action = upd.Action
		res.Matching = upd.Matching
		res.AiSystemID = upd.AiSystemID
		res.RiskScenarioID = upd.RiskScenarioID
		res.ResourceRef = upd.ResourceRef
		res.OwnerID = upd.OwnerID
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectRuntimeEnforcement(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectRuntimeEnforcementActionUpdate, err, old, res)
}

func (svc *projectRuntimeEnforcement) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectRuntimeEnforcementActionProps{}
		res    *types.ProjectRuntimeEnforcement
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectRuntimeEnforcement(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectRuntimeEnforcement(res)

		if !svc.ac.CanDeleteProjectRuntimeEnforcement(ctx, res) {
			return ProjectRuntimeEnforcementErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectRuntimeEnforcement(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectRuntimeEnforcementActionDelete, err)
}

func loadProjectRuntimeEnforcement(ctx context.Context, s store.ProjectRuntimeEnforcements, ID uint64) (res *types.ProjectRuntimeEnforcement, err error) {
	if ID == 0 {
		return nil, ProjectRuntimeEnforcementErrInvalidID()
	}

	if res, err = store.LookupProjectRuntimeEnforcementByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectRuntimeEnforcementErrNotFound()
	}

	return
}

func (svc *projectRuntimeEnforcement) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectRuntimeEnforcement) scopeServices(ctx context.Context) *projectRuntimeEnforcementServices {
	return &projectRuntimeEnforcementServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
