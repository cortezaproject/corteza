package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectRiskFramework struct {
		projectRiskFramework projectRiskFrameworkService
		ac                   projectRiskFrameworkAccessController
	}

	projectRiskFrameworkPayload struct {
		*types.ProjectRiskFramework

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectRiskFrameworkSetPayload struct {
		Filter types.ProjectRiskFrameworkFilter `json:"filter"`
		Set    []*projectRiskFrameworkPayload   `json:"set"`
	}

	projectRiskFrameworkService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectRiskFramework, error)
		Search(ctx context.Context, f types.ProjectRiskFrameworkFilter) (types.ProjectRiskFrameworkSet, types.ProjectRiskFrameworkFilter, error)
		Create(ctx context.Context, s *types.ProjectRiskFramework) (*types.ProjectRiskFramework, error)
		Update(ctx context.Context, s *types.ProjectRiskFramework) (*types.ProjectRiskFramework, error)
		DeleteByID(ctx context.Context, id uint64) error
	}

	projectRiskFrameworkAccessController interface {
		CanGrant(context.Context) bool
		CanUpdateProjectRiskFramework(context.Context, *types.ProjectRiskFramework) bool
		CanDeleteProjectRiskFramework(context.Context, *types.ProjectRiskFramework) bool
	}
)

func (ProjectRiskFramework) New() *ProjectRiskFramework {
	return &ProjectRiskFramework{
		projectRiskFramework: service.DefaultProjectRiskFramework,
		ac:                   service.DefaultAccessControl,
	}
}

func (ctrl *ProjectRiskFramework) makeFilter(ctx context.Context, r *request.ProjectRiskFrameworkList) (types.ProjectRiskFrameworkFilter, error) {
	var (
		err error
		f   = types.ProjectRiskFrameworkFilter{
			Query:     r.Query,
			ProjectID: r.ProjectID,
			Handle:    r.Handle,
			Deleted:   filter.State(r.Deleted),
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
func (ctrl *ProjectRiskFramework) beforeCreate(ctx context.Context, res *types.ProjectRiskFramework, r *request.ProjectRiskFrameworkCreate) error {
	res.ProjectID = r.ProjectID
	res.Meta = types.ProjectRiskFrameworkMeta{
		Short:           r.Short,
		Subtitle:        r.Subtitle,
		Icon:            r.Icon,
		Color:           r.Color,
		Chapters:        r.Chapters,
		Values:          r.Values,
		Parties:         r.Parties,
		Groups:          r.Groups,
		TriggersHarm:    r.TriggersHarm,
		VectorsHarm:     r.VectorsHarm,
		TriggersBenefit: r.TriggersBenefit,
		VectorsBenefit:  r.VectorsBenefit,
		FramingHarm:     r.FramingHarm,
		FramingBenefit:  r.FramingBenefit,
		Labels:          r.Labels,
	}
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectRiskFramework) beforeUpdate(ctx context.Context, res *types.ProjectRiskFramework, r *request.ProjectRiskFrameworkUpdate) error {
	res.Meta = types.ProjectRiskFrameworkMeta{
		Short:           r.Short,
		Subtitle:        r.Subtitle,
		Icon:            r.Icon,
		Color:           r.Color,
		Chapters:        r.Chapters,
		Values:          r.Values,
		Parties:         r.Parties,
		Groups:          r.Groups,
		TriggersHarm:    r.TriggersHarm,
		VectorsHarm:     r.VectorsHarm,
		TriggersBenefit: r.TriggersBenefit,
		VectorsBenefit:  r.VectorsBenefit,
		FramingHarm:     r.FramingHarm,
		FramingBenefit:  r.FramingBenefit,
		Labels:          r.Labels,
	}
	return nil
}

func (ctrl *ProjectRiskFramework) makePayload(ctx context.Context, s *types.ProjectRiskFramework, err error) (*projectRiskFrameworkPayload, error) {
	if err != nil || s == nil {
		return nil, err
	}

	return &projectRiskFrameworkPayload{
		ProjectRiskFramework: s,
		CanUpdate:            ctrl.ac.CanUpdateProjectRiskFramework(ctx, s),
		CanDelete:            ctrl.ac.CanDeleteProjectRiskFramework(ctx, s),
	}, nil
}

func (ctrl *ProjectRiskFramework) makeFilterPayload(ctx context.Context, nn types.ProjectRiskFrameworkSet, f types.ProjectRiskFrameworkFilter, err error) (*projectRiskFrameworkSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &projectRiskFrameworkSetPayload{Filter: f, Set: make([]*projectRiskFrameworkPayload, len(nn))}
	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}
