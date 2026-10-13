package service

import (
	"context"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_risk_framework.gen.go from system/project_risk_framework.cue; this
// file holds the constructor, the service contract and the hooks the generated
// CRUD calls.

type (
	ProjectRiskFrameworkService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectRiskFramework, error)
		Search(ctx context.Context, f types.ProjectRiskFrameworkFilter) (types.ProjectRiskFrameworkSet, types.ProjectRiskFrameworkFilter, error)
		Create(ctx context.Context, s *types.ProjectRiskFramework) (*types.ProjectRiskFramework, error)
		Update(ctx context.Context, s *types.ProjectRiskFramework) (*types.ProjectRiskFramework, error)
		DeleteByID(ctx context.Context, id uint64) error
	}
)

func ProjectRiskFramework() *projectRiskFramework {
	return &projectRiskFramework{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's risk framework as it was published.
func (svc *projectRiskFramework) guard(ctx context.Context, res *types.ProjectRiskFramework) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate validates the handle and resolves the owning tenant from the
// project. An empty handle is a legal draft state; the framework cannot be
// named by a scenario until it has one.
func (svc *projectRiskFramework) beforeCreate(ctx context.Context, new *types.ProjectRiskFramework) error {
	if new.ProjectID == 0 {
		return ProjectRiskFrameworkErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	if err := svc.checkHandle(ctx, new.ID, new.ProjectID, new.Handle); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate replaces the meta blob wholesale. A handle change is refused
// while scenarios name the old one. The generated Update copies Handle, Name
// and UpdatedBy afterwards.
func (svc *projectRiskFramework) beforeUpdate(ctx context.Context, upd, existing *types.ProjectRiskFramework) error {
	if !strings.EqualFold(upd.Handle, existing.Handle) {
		if err := svc.checkHandle(ctx, existing.ID, existing.ProjectID, upd.Handle); err != nil {
			return err
		}

		if err := svc.checkUnused(ctx, existing); err != nil {
			return err
		}
	}

	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeDelete refuses while scenarios name the framework.
func (svc *projectRiskFramework) beforeDelete(ctx context.Context, res *types.ProjectRiskFramework) error {
	if err := svc.checkUnused(ctx, res); err != nil {
		return err
	}

	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectRiskFramework) checkHandle(ctx context.Context, id, projectID uint64, h string) error {
	if h == "" {
		return nil
	}

	if !handle.IsValid(h) {
		return ProjectRiskFrameworkErrInvalidHandle()
	}

	if strings.EqualFold(h, types.ProjectRiskFrameworkRights) {
		return ProjectRiskFrameworkErrHandleReserved()
	}

	e, err := store.LookupProjectRiskFrameworkByProjectIDHandle(ctx, svc.store, projectID, h)
	if err == nil && e != nil && e.ID != id {
		return ProjectRiskFrameworkErrHandleNotUnique()
	} else if err != nil && !errors.IsNotFound(err) {
		return err
	}

	return nil
}

// checkUnused refuses when any live scenario of the framework's project row
// names its handle.
func (svc *projectRiskFramework) checkUnused(ctx context.Context, fw *types.ProjectRiskFramework) error {
	if fw.Handle == "" {
		return nil
	}

	ss, _, err := store.SearchProjectFriaScenarios(ctx, svc.store, types.ProjectFriaScenarioFilter{
		ProjectID: fw.ProjectID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	for _, s := range ss {
		if strings.EqualFold(s.Meta.Framework, fw.Handle) {
			return ProjectRiskFrameworkErrInUse()
		}
	}

	return nil
}

// riskFrameworkExists reports whether a scenario may name the framework: the
// built-in "rights" (or none) always, a custom handle only when the project
// row holds a live framework with it.
func riskFrameworkExists(ctx context.Context, s store.ProjectRiskFrameworks, projectID uint64, h string) (bool, error) {
	if h == "" || strings.EqualFold(h, types.ProjectRiskFrameworkRights) {
		return true, nil
	}

	_, err := store.LookupProjectRiskFrameworkByProjectIDHandle(ctx, s, projectID, h)
	if errors.IsNotFound(err) {
		return false, nil
	}

	return err == nil, err
}
