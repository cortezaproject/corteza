package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectFieldClassification struct {
		projectFieldClassification projectFieldClassificationService
		ac                         projectFieldClassificationAccessController
	}

	projectFieldClassificationPayload struct {
		*types.ProjectFieldClassification

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectFieldClassificationSetPayload struct {
		Filter types.ProjectFieldClassificationFilter `json:"filter"`
		Set    []*projectFieldClassificationPayload   `json:"set"`
	}

	projectFieldClassificationService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectFieldClassification, error)
		Search(ctx context.Context, f types.ProjectFieldClassificationFilter) (types.ProjectFieldClassificationSet, types.ProjectFieldClassificationFilter, error)
		Create(ctx context.Context, s *types.ProjectFieldClassification) (*types.ProjectFieldClassification, error)
		Update(ctx context.Context, s *types.ProjectFieldClassification) (*types.ProjectFieldClassification, error)
		DeleteByID(ctx context.Context, id uint64) error
	}

	projectFieldClassificationAccessController interface {
		CanGrant(context.Context) bool
		CanUpdateProjectFieldClassification(context.Context, *types.ProjectFieldClassification) bool
		CanDeleteProjectFieldClassification(context.Context, *types.ProjectFieldClassification) bool
	}
)

func (ProjectFieldClassification) New() *ProjectFieldClassification {
	return &ProjectFieldClassification{
		projectFieldClassification: service.DefaultProjectFieldClassification,
		ac:                         service.DefaultAccessControl,
	}
}

func (ctrl *ProjectFieldClassification) makeFilter(ctx context.Context, r *request.ProjectFieldClassificationList) (types.ProjectFieldClassificationFilter, error) {
	var (
		err error
		f   = types.ProjectFieldClassificationFilter{
			ProjectID: r.ProjectID,
			ModuleID:  r.ModuleID,
			FieldName: r.FieldName,
			Level:     r.Level,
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

// beforeCreate restores projectID, a scope id the endpoint drops under
// compound:false.
func (ctrl *ProjectFieldClassification) beforeCreate(ctx context.Context, res *types.ProjectFieldClassification, r *request.ProjectFieldClassificationCreate) error {
	res.ProjectID = r.ProjectID
	return nil
}

// beforeUpdate has nothing to map: the level and the stale-data guard are
// plain fields the generated Update assigns.
func (ctrl *ProjectFieldClassification) beforeUpdate(ctx context.Context, res *types.ProjectFieldClassification, r *request.ProjectFieldClassificationUpdate) error {
	return nil
}

func (ctrl *ProjectFieldClassification) makePayload(ctx context.Context, s *types.ProjectFieldClassification, err error) (*projectFieldClassificationPayload, error) {
	if err != nil || s == nil {
		return nil, err
	}

	return &projectFieldClassificationPayload{
		ProjectFieldClassification: s,
		CanUpdate:                  ctrl.ac.CanUpdateProjectFieldClassification(ctx, s),
		CanDelete:                  ctrl.ac.CanDeleteProjectFieldClassification(ctx, s),
	}, nil
}

func (ctrl *ProjectFieldClassification) makeFilterPayload(ctx context.Context, nn types.ProjectFieldClassificationSet, f types.ProjectFieldClassificationFilter, err error) (*projectFieldClassificationSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &projectFieldClassificationSetPayload{Filter: f, Set: make([]*projectFieldClassificationPayload, len(nn))}
	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}
