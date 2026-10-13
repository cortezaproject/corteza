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

type projectPolicyAccessController interface {
	CanCreateProjectPolicy(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectPolicys(context.Context) bool
	CanReadProjectPolicy(context.Context, *types.ProjectPolicy) bool
	CanUpdateProjectPolicy(context.Context, *types.ProjectPolicy) bool
	CanDeleteProjectPolicy(context.Context, *types.ProjectPolicy) bool
}

type projectPolicy struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectPolicyAccessController
}

type projectPolicyServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectPolicy) FindByID(ctx context.Context, ID uint64) (res *types.ProjectPolicy, err error) {
	var (
		aProps = &projectPolicyActionProps{projectPolicy: &types.ProjectPolicy{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectPolicy(ctx, svc.store, ID); err != nil {
			return ProjectPolicyErrInvalidID().Wrap(err)
		}

		aProps.setProjectPolicy(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanReadProjectPolicy(ctx, res) {
			return ProjectPolicyErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectPolicyActionLookup, err)
}

func (svc *projectPolicy) Search(ctx context.Context, filter types.ProjectPolicyFilter) (set types.ProjectPolicySet, f types.ProjectPolicyFilter, err error) {
	var (
		aProps = &projectPolicyActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectPolicy) (bool, error) {
		if !svc.ac.CanReadProjectPolicy(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectPolicys(ctx) {
			return ProjectPolicyErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectPolicys(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectPolicyActionSearch, err)
}

func (svc *projectPolicy) Create(ctx context.Context, new *types.ProjectPolicy) (res *types.ProjectPolicy, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectPolicyActionProps{projectPolicy: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectPolicy(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "context.policies") {
			return ProjectPolicyErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectPolicy(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectPolicyActionCreate, err)
}

func (svc *projectPolicy) Update(ctx context.Context, upd *types.ProjectPolicy) (res *types.ProjectPolicy, err error) {
	var (
		aProps = &projectPolicyActionProps{update: upd}
		old    *types.ProjectPolicy
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectPolicy(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectPolicy(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectPolicy(ctx, res) {
			return ProjectPolicyErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectPolicyErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Title = upd.Title
		res.Category = upd.Category
		res.Status = upd.Status
		res.Kind = upd.Kind
		res.OwnerID = upd.OwnerID
		res.Version = upd.Version
		res.Body = upd.Body
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectPolicy(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectPolicyActionUpdate, err, old, res)
}

func (svc *projectPolicy) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectPolicyActionProps{}
		res    *types.ProjectPolicy
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectPolicy(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectPolicy(res)

		if !svc.ac.CanDeleteProjectPolicy(ctx, res) {
			return ProjectPolicyErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectPolicy(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectPolicyActionDelete, err)
}

func loadProjectPolicy(ctx context.Context, s store.ProjectPolicys, ID uint64) (res *types.ProjectPolicy, err error) {
	if ID == 0 {
		return nil, ProjectPolicyErrInvalidID()
	}

	if res, err = store.LookupProjectPolicyByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectPolicyErrNotFound()
	}

	return
}

func (svc *projectPolicy) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectPolicy) scopeServices(ctx context.Context) *projectPolicyServices {
	return &projectPolicyServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
