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

type projectMonitoringRuleAccessController interface {
	CanCreateProjectMonitoringRule(context.Context) bool
	CanEditSectionInProject(context.Context, uint64, ...string) bool
	CanSearchProjectMonitoringRules(context.Context) bool
	CanReadProjectMonitoringRule(context.Context, *types.ProjectMonitoringRule) bool
	CanUpdateProjectMonitoringRule(context.Context, *types.ProjectMonitoringRule) bool
	CanDeleteProjectMonitoringRule(context.Context, *types.ProjectMonitoringRule) bool
}

type projectMonitoringRule struct {
	actionlog actionlog.Recorder
	store     store.Storer
	ac        projectMonitoringRuleAccessController
}

type projectMonitoringRuleServices struct {
	scope scope.Scope
	caps  scope.Capabilities
}

func (svc *projectMonitoringRule) FindByID(ctx context.Context, ID uint64) (res *types.ProjectMonitoringRule, err error) {
	var (
		aProps = &projectMonitoringRuleActionProps{projectMonitoringRule: &types.ProjectMonitoringRule{ID: ID}}
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectMonitoringRule(ctx, svc.store, ID); err != nil {
			return ProjectMonitoringRuleErrInvalidID().Wrap(err)
		}

		aProps.setProjectMonitoringRule(res)

		if !svc.ac.CanReadProjectMonitoringRule(ctx, res) {
			return ProjectMonitoringRuleErrNotAllowedToRead()
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectMonitoringRuleActionLookup, err)
}

func (svc *projectMonitoringRule) Search(ctx context.Context, filter types.ProjectMonitoringRuleFilter) (set types.ProjectMonitoringRuleSet, f types.ProjectMonitoringRuleFilter, err error) {
	var (
		aProps = &projectMonitoringRuleActionProps{search: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.ProjectMonitoringRule) (bool, error) {
		if !svc.ac.CanReadProjectMonitoringRule(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectMonitoringRules(ctx) {
			return ProjectMonitoringRuleErrNotAllowedToSearch()
		}

		if set, f, err = store.SearchProjectMonitoringRules(ctx, svc.store, filter); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectMonitoringRuleActionSearch, err)
}

func (svc *projectMonitoringRule) Create(ctx context.Context, new *types.ProjectMonitoringRule) (res *types.ProjectMonitoringRule, err error) {
	var (
		// set both the resource-named prop (action-log message templates
		// reference it by resource name) and the new prop
		aProps = &projectMonitoringRuleActionProps{projectMonitoringRule: new, new: new}
	)

	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if !svc.ac.CanCreateProjectMonitoringRule(ctx) && !svc.ac.CanEditSectionInProject(ctx, new.ProjectID, "govern.monitoringRules") {
			return ProjectMonitoringRuleErrNotAllowedToCreate()
		}

		if err = svc.beforeCreate(ctx, new); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()

		if err = store.CreateProjectMonitoringRule(ctx, svc.store, new); err != nil {
			return
		}

		res = new
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectMonitoringRuleActionCreate, err)
}

func (svc *projectMonitoringRule) Update(ctx context.Context, upd *types.ProjectMonitoringRule) (res *types.ProjectMonitoringRule, err error) {
	var (
		aProps = &projectMonitoringRuleActionProps{update: upd}
		old    *types.ProjectMonitoringRule
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectMonitoringRule(ctx, svc.store, upd.ID); err != nil {
			return
		}

		old = res.Clone()
		aProps.setProjectMonitoringRule(res)

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		if !svc.ac.CanUpdateProjectMonitoringRule(ctx, res) {
			return ProjectMonitoringRuleErrNotAllowedToUpdate()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectMonitoringRuleErrStaleData()
		}

		if err = svc.beforeUpdate(ctx, upd, res); err != nil {
			return err
		}
		res.Name = upd.Name
		res.Status = upd.Status
		res.Pattern = upd.Pattern
		res.RiskScenarioID = upd.RiskScenarioID
		res.OwnerID = upd.OwnerID
		res.UpdatedBy = upd.UpdatedBy
		res.UpdatedAt = now()

		if err = store.UpdateProjectMonitoringRule(ctx, svc.store, res); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectMonitoringRuleActionUpdate, err, old, res)
}

func (svc *projectMonitoringRule) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aProps = &projectMonitoringRuleActionProps{}
		res    *types.ProjectMonitoringRule
	)
	err = func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}

		if res, err = loadProjectMonitoringRule(ctx, svc.store, ID); err != nil {
			return
		}

		if err = svc.guard(ctx, res); err != nil {
			return err
		}

		aProps.setProjectMonitoringRule(res)

		if !svc.ac.CanDeleteProjectMonitoringRule(ctx, res) {
			return ProjectMonitoringRuleErrNotAllowedToDelete()
		}

		if err = svc.beforeDelete(ctx, res); err != nil {
			return err
		}

		res.DeletedAt = now()
		if err = store.UpdateProjectMonitoringRule(ctx, svc.store, res); err != nil {
			return
		}
		return nil
	}()

	return svc.recordAction(ctx, aProps, ProjectMonitoringRuleActionDelete, err)
}

func loadProjectMonitoringRule(ctx context.Context, s store.ProjectMonitoringRules, ID uint64) (res *types.ProjectMonitoringRule, err error) {
	if ID == 0 {
		return nil, ProjectMonitoringRuleErrInvalidID()
	}

	if res, err = store.LookupProjectMonitoringRuleByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectMonitoringRuleErrNotFound()
	}

	return
}

func (svc *projectMonitoringRule) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}
func (svc *projectMonitoringRule) scopeServices(ctx context.Context) *projectMonitoringRuleServices {
	return &projectMonitoringRuleServices{
		scope: scope.GetScopeFromContext(ctx),
		caps:  scope.GetCapabilitiesFromContext(ctx),
	}
}
