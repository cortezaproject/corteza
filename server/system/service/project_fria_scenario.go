package service

import (
	"context"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies (FindByID, Search, Create, Update, DeleteByID and
// loadProjectFriaScenario) plus the access-controller interface are generated
// in project_fria_scenario.gen.go from system/project_fria_scenario.cue.
//
// This file owns the constructor, the public service contract and the
// before-create / before-update / before-delete hooks the generated CRUD calls
// into.

type (
	ProjectFriaScenarioService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectFriaScenario, error)
		Search(ctx context.Context, f types.ProjectFriaScenarioFilter) (types.ProjectFriaScenarioSet, types.ProjectFriaScenarioFilter, error)
		Create(ctx context.Context, s *types.ProjectFriaScenario) (*types.ProjectFriaScenario, error)
		Update(ctx context.Context, s *types.ProjectFriaScenario) (*types.ProjectFriaScenario, error)
		DeleteByID(ctx context.Context, id uint64) error
	}
)

func ProjectFriaScenario() *projectFriaScenario {
	return &projectFriaScenario{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's fria scenario as it was published.
func (svc *projectFriaScenario) guard(ctx context.Context, res *types.ProjectFriaScenario) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate resolves the owning tenant from the project before the generated
// Create assigns the ID / timestamps and persists.
//
// Nothing else is required: a FRIA risk scenario is built up incrementally over
// several editing sessions, so an empty title, severity or meta blob is a legal
// intermediate state, not a validation failure.
func (svc *projectFriaScenario) beforeCreate(ctx context.Context, new *types.ProjectFriaScenario) error {
	if new.ProjectID == 0 {
		return ProjectFriaScenarioErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	if err = svc.checkFramework(ctx, new.ProjectID, new.Meta.Framework); err != nil {
		return err
	}
	if new.Meta.AiSystemIDs, err = svc.checkAiSystems(ctx, new.ProjectID, new.Meta.AiSystemIDs); err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate replaces the meta blob wholesale. Meta is omitSetter, so the
// generated Update does not copy it — and a field-by-field "only if non-empty"
// merge (the pattern project_ai_system uses for its prose-only meta) would make
// it impossible to CLEAR a taxonomy selection: deselecting every trigger type
// sends an empty list, which such a merge would read as "unchanged". The editor
// always submits the whole scenario, so a wholesale replace is both correct and
// consistent with how the plain columns are copied.
//
// The generated Update has already loaded `existing`, run the access check and
// the stale-data guard, and copies Title / Severity / UpdatedBy
// from `upd` afterwards.
func (svc *projectFriaScenario) beforeUpdate(ctx context.Context, upd, existing *types.ProjectFriaScenario) (err error) {
	if err = svc.checkFramework(ctx, existing.ProjectID, upd.Meta.Framework); err != nil {
		return err
	}
	if upd.Meta.AiSystemIDs, err = svc.checkAiSystems(ctx, existing.ProjectID, upd.Meta.AiSystemIDs); err != nil {
		return err
	}

	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectFriaScenario) beforeDelete(ctx context.Context, res *types.ProjectFriaScenario) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()

	// The runtime enforcements that mitigated it and the monitoring rules
	// that watched for it lose their scenario.
	err := detachRuntimeEnforcements(ctx, svc.store, res.ProjectID, func(r *types.ProjectRuntimeEnforcement) bool {
		if r.RiskScenarioID != res.ID {
			return false
		}
		r.RiskScenarioID = 0
		return true
	})
	if err != nil {
		return err
	}
	// A rule needs a scenario to be active; one that loses it waits as a draft.
	return detachMonitoringRules(ctx, svc.store, res.ProjectID, func(r *types.ProjectMonitoringRule) bool {
		if r.RiskScenarioID != res.ID {
			return false
		}
		r.RiskScenarioID = 0
		if r.Status == types.MonitoringRuleActive {
			r.Status = types.MonitoringRuleDraft
		}
		return true
	})
}

// checkAiSystems refuses an AI system that is not one of the project's own
// and drops repeats; none links the scenario to every system.
func (svc *projectFriaScenario) checkAiSystems(ctx context.Context, projectID uint64, ids id.Uint64s) (id.Uint64s, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	out := make(id.Uint64s, 0, len(ids))
	seen := make(map[uint64]bool, len(ids))
	for _, sysID := range ids {
		if seen[sysID] {
			continue
		}
		seen[sysID] = true
		sys, err := store.LookupProjectAiSystemByID(ctx, svc.store, sysID)
		if err != nil && !errors.IsNotFound(err) {
			return nil, err
		}
		if sys == nil || sys.DeletedAt != nil || sys.ProjectID != projectID {
			return nil, ProjectFriaScenarioErrUnknownAiSystem()
		}
		out = append(out, sysID)
	}
	return out, nil
}

// unlinkAiSystem takes a deleted AI system out of the version's scenarios.
func unlinkAiSystem(ctx context.Context, s store.Storer, projectID, aiSystemID uint64) error {
	set, _, err := store.SearchProjectFriaScenarios(ctx, s, types.ProjectFriaScenarioFilter{ProjectID: projectID})
	if err != nil {
		return err
	}
	for _, scn := range set {
		kept := make(id.Uint64s, 0, len(scn.Meta.AiSystemIDs))
		for _, v := range scn.Meta.AiSystemIDs {
			if v != aiSystemID {
				kept = append(kept, v)
			}
		}
		if len(kept) == len(scn.Meta.AiSystemIDs) {
			continue
		}
		if len(kept) == 0 {
			kept = nil
		}
		scn.Meta.AiSystemIDs = kept
		scn.UpdatedAt = now()
		scn.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
		if err = store.UpdateProjectFriaScenario(ctx, s, scn); err != nil {
			return err
		}
	}
	return nil
}

// checkFramework refuses a meta.framework handle that names neither the
// built-in "rights" framework nor a framework of the scenario's project row.
func (svc *projectFriaScenario) checkFramework(ctx context.Context, projectID uint64, h string) error {
	ok, err := riskFrameworkExists(ctx, svc.store, projectID, h)
	if err != nil {
		return err
	}

	if !ok {
		return ProjectFriaScenarioErrUnknownFramework()
	}

	return nil
}
