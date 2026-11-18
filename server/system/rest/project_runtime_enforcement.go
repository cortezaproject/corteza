package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectRuntimeEnforcement struct {
		projectRuntimeEnforcement projectRuntimeEnforcementService
		ac                        projectRuntimeEnforcementAccessController
	}

	projectRuntimeEnforcementPayload struct {
		*types.ProjectRuntimeEnforcement

		// Fires is how many hits the action log holds for it.
		Fires int `json:"fires"`

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectRuntimeEnforcementSetPayload struct {
		Filter types.ProjectRuntimeEnforcementFilter `json:"filter"`
		Set    []*projectRuntimeEnforcementPayload   `json:"set"`
	}

	projectRuntimeEnforcementService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectRuntimeEnforcement, error)
		Search(ctx context.Context, f types.ProjectRuntimeEnforcementFilter) (types.ProjectRuntimeEnforcementSet, types.ProjectRuntimeEnforcementFilter, error)
		Create(ctx context.Context, s *types.ProjectRuntimeEnforcement) (*types.ProjectRuntimeEnforcement, error)
		Update(ctx context.Context, s *types.ProjectRuntimeEnforcement) (*types.ProjectRuntimeEnforcement, error)
		DeleteByID(ctx context.Context, id uint64) error
		Fires(ctx context.Context, projectID uint64) (map[uint64]int, error)
	}

	projectRuntimeEnforcementAccessController interface {
		CanGrant(context.Context) bool
		CanUpdateProjectRuntimeEnforcement(context.Context, *types.ProjectRuntimeEnforcement) bool
		CanDeleteProjectRuntimeEnforcement(context.Context, *types.ProjectRuntimeEnforcement) bool
	}
)

func (ProjectRuntimeEnforcement) New() *ProjectRuntimeEnforcement {
	return &ProjectRuntimeEnforcement{
		projectRuntimeEnforcement: service.DefaultProjectRuntimeEnforcement,
		ac:                        service.DefaultAccessControl,
	}
}

func (ctrl *ProjectRuntimeEnforcement) makeFilter(ctx context.Context, r *request.ProjectRuntimeEnforcementList) (types.ProjectRuntimeEnforcementFilter, error) {
	var (
		err error
		f   = types.ProjectRuntimeEnforcementFilter{
			Query:          r.Query,
			ProjectID:      r.ProjectID,
			Status:         r.Status,
			AiSystemID:     r.AiSystemID,
			RiskScenarioID: r.RiskScenarioID,
			ResourceRef:    r.ResourceRef,
			OwnerID:        r.OwnerID,
			Deleted:        filter.State(r.Deleted),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

// beforeCreate maps the genHook params onto res.Meta and restores projectID,
// a scope id the endpoint drops under compound:false.
func (ctrl *ProjectRuntimeEnforcement) beforeCreate(ctx context.Context, res *types.ProjectRuntimeEnforcement, r *request.ProjectRuntimeEnforcementCreate) error {
	res.ProjectID = r.ProjectID
	res.Meta = types.ProjectRuntimeEnforcementMeta{
		Terms: r.Terms, Message: r.Message, RevealTerm: r.RevealTerm, Source: r.Source, FileName: r.FileName, Notes: r.Notes,
		Patterns: r.Patterns, Detectors: r.Detectors, ClassifierProviderID: r.ClassifierProviderID, ClassifierCategories: r.ClassifierCategories,
		Icon:  r.Icon,
		Color: r.Color,
	}
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectRuntimeEnforcement) beforeUpdate(ctx context.Context, res *types.ProjectRuntimeEnforcement, r *request.ProjectRuntimeEnforcementUpdate) error {
	res.Meta = types.ProjectRuntimeEnforcementMeta{
		Terms: r.Terms, Message: r.Message, RevealTerm: r.RevealTerm, Source: r.Source, FileName: r.FileName, Notes: r.Notes,
		Patterns: r.Patterns, Detectors: r.Detectors, ClassifierProviderID: r.ClassifierProviderID, ClassifierCategories: r.ClassifierCategories,
		Icon:  r.Icon,
		Color: r.Color,
	}
	return nil
}

func (ctrl *ProjectRuntimeEnforcement) makePayload(ctx context.Context, s *types.ProjectRuntimeEnforcement, err error) (*projectRuntimeEnforcementPayload, error) {
	if err != nil || s == nil {
		return nil, err
	}

	fires, _ := ctrl.projectRuntimeEnforcement.Fires(ctx, s.ProjectID)
	return ctrl.payload(ctx, s, fires), nil
}

func (ctrl *ProjectRuntimeEnforcement) payload(ctx context.Context, s *types.ProjectRuntimeEnforcement, fires map[uint64]int) *projectRuntimeEnforcementPayload {
	return &projectRuntimeEnforcementPayload{
		ProjectRuntimeEnforcement: s,
		Fires:                     fires[s.ID],
		CanUpdate:                 ctrl.ac.CanUpdateProjectRuntimeEnforcement(ctx, s),
		CanDelete:                 ctrl.ac.CanDeleteProjectRuntimeEnforcement(ctx, s),
	}
}

func (ctrl *ProjectRuntimeEnforcement) makeFilterPayload(ctx context.Context, nn types.ProjectRuntimeEnforcementSet, f types.ProjectRuntimeEnforcementFilter, err error) (*projectRuntimeEnforcementSetPayload, error) {
	if err != nil {
		return nil, err
	}

	fires := map[uint64]int{}
	if f.ProjectID != 0 {
		fires, _ = ctrl.projectRuntimeEnforcement.Fires(ctx, f.ProjectID)
	}

	msp := &projectRuntimeEnforcementSetPayload{Filter: f, Set: make([]*projectRuntimeEnforcementPayload, len(nn))}
	for i := range nn {
		msp.Set[i] = ctrl.payload(ctx, nn[i], fires)
	}

	return msp, nil
}
