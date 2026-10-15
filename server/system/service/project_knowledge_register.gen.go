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

type projectKnowledgeRegisterAccessController interface {
	CanCreateProjectKnowledgeRegister(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectKnowledgeRegisters(context.Context) bool
	CanReadProjectKnowledgeRegister(context.Context, *types.ProjectKnowledgeRegister) bool
	CanUpdateProjectKnowledgeRegister(context.Context, *types.ProjectKnowledgeRegister) bool
	CanDeleteProjectKnowledgeRegister(context.Context, *types.ProjectKnowledgeRegister) bool
}

type projectKnowledgeRegister struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectKnowledgeRegisterAccessController
}

type projectKnowledgeRegisterServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectKnowledgeRegister) FindByID(ctx context.Context, ID uint64) (res *types.ProjectKnowledgeRegister, err error) {
	var (
		aProps = &projectKnowledgeRegisterActionProps{projectKnowledgeRegister: &types.ProjectKnowledgeRegister{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectKnowledgeRegister(ctx, svc.store, ID); err != nil {
			return ProjectKnowledgeRegisterErrInvalidID().Wrap(err)
		}

		aProps.setProjectKnowledgeRegister(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanReadProjectKnowledgeRegister(ctx, res) {
			return ProjectKnowledgeRegisterErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectKnowledgeRegisterActionLookup, err)
}

func (svc *projectKnowledgeRegister) Search(ctx context.Context, filter types.ProjectKnowledgeRegisterFilter) (set types.ProjectKnowledgeRegisterSet, f types.ProjectKnowledgeRegisterFilter, err error) {
	var (
		aProps = &projectKnowledgeRegisterActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectKnowledgeRegister) (bool, error) {
		if !svc.ac.CanReadProjectKnowledgeRegister(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectKnowledgeRegisters(ctx) {
			return ProjectKnowledgeRegisterErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectKnowledgeRegisters(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectKnowledgeRegisterActionSearch, err)
}

func (svc *projectKnowledgeRegister) Create(ctx context.Context, new *types.ProjectKnowledgeRegister) (res *types.ProjectKnowledgeRegister, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectKnowledgeRegisterActionProps{projectKnowledgeRegister: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectKnowledgeRegister(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "govern.dataGovernance") {
			return ProjectKnowledgeRegisterErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectKnowledgeRegister(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectKnowledgeRegisterActionCreate, err)
}

func (svc *projectKnowledgeRegister) Update(ctx context.Context, upd *types.ProjectKnowledgeRegister) (res *types.ProjectKnowledgeRegister, err error) {
	var (
		aProps = &projectKnowledgeRegisterActionProps{update: upd}
		old    *types.ProjectKnowledgeRegister
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectKnowledgeRegister(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectKnowledgeRegister(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectKnowledgeRegister(ctx, res) {
			return ProjectKnowledgeRegisterErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectKnowledgeRegisterErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Name = upd.Name
		res.Status = upd.Status
		res.IntendedUse = upd.IntendedUse
		res.KnowledgeBaseID = upd.KnowledgeBaseID
		res.OwnerID = upd.OwnerID
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectKnowledgeRegister(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectKnowledgeRegisterActionUpdate, err, old, res)
}

func (svc *projectKnowledgeRegister) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectKnowledgeRegisterActionProps{}
		res    *types.ProjectKnowledgeRegister
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectKnowledgeRegister(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectKnowledgeRegister(res)

		if !svc.ac.CanDeleteProjectKnowledgeRegister(ctx, res) {
			return ProjectKnowledgeRegisterErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectKnowledgeRegister(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectKnowledgeRegisterActionDelete, err)
}

func loadProjectKnowledgeRegister(ctx context.Context, s store.ProjectKnowledgeRegisters, ID uint64) (res *types.ProjectKnowledgeRegister, err error) {
	if ID == 0 {
		return nil, ProjectKnowledgeRegisterErrInvalidID()
	}

	if res, err = store.LookupProjectKnowledgeRegisterByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectKnowledgeRegisterErrNotFound()
	}

	return
}

func (svc *projectKnowledgeRegister) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectKnowledgeRegister) scopeServices(ctx context.Context) *projectKnowledgeRegisterServices {
	return &projectKnowledgeRegisterServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
