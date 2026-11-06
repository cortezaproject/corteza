package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectSensitiveData struct {
		projectSensitiveData projectSensitiveDataService
		ac                   projectSensitiveDataAccessController
	}

	projectSensitiveDataPayload struct {
		*types.ProjectSensitiveData

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectSensitiveDataSetPayload struct {
		Filter types.ProjectSensitiveDataFilter `json:"filter"`
		Set    []*projectSensitiveDataPayload   `json:"set"`
	}

	projectSensitiveDataService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectSensitiveData, error)
		Search(ctx context.Context, f types.ProjectSensitiveDataFilter) (types.ProjectSensitiveDataSet, types.ProjectSensitiveDataFilter, error)
		Create(ctx context.Context, s *types.ProjectSensitiveData) (*types.ProjectSensitiveData, error)
		Update(ctx context.Context, s *types.ProjectSensitiveData) (*types.ProjectSensitiveData, error)
		DeleteByID(ctx context.Context, id uint64) error
	}

	projectSensitiveDataAccessController interface {
		CanGrant(context.Context) bool
		CanUpdateProjectSensitiveData(context.Context, *types.ProjectSensitiveData) bool
		CanDeleteProjectSensitiveData(context.Context, *types.ProjectSensitiveData) bool
	}
)

func (ProjectSensitiveData) New() *ProjectSensitiveData {
	return &ProjectSensitiveData{
		projectSensitiveData: service.DefaultProjectSensitiveData,
		ac:                   service.DefaultAccessControl,
	}
}

func (ctrl *ProjectSensitiveData) makeFilter(ctx context.Context, r *request.ProjectSensitiveDataList) (types.ProjectSensitiveDataFilter, error) {
	var (
		err error
		f   = types.ProjectSensitiveDataFilter{
			Query:     r.Query,
			ProjectID: r.ProjectID,
			Category:  r.Category,
			Level:     r.Level,
			Status:    r.Status,
			OwnerID:   r.OwnerID,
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
func (ctrl *ProjectSensitiveData) beforeCreate(ctx context.Context, res *types.ProjectSensitiveData, r *request.ProjectSensitiveDataCreate) error {
	res.ProjectID = r.ProjectID
	res.Meta = types.ProjectSensitiveDataMeta{
		Subject:     r.Subject,
		Description: r.Description,
		Purpose:     r.Purpose,
		Source:      r.Source,
		ReviewedAt:  r.ReviewedAt,
		Locations:   r.Locations,
		Roles:       r.Roles,
		Retention:   r.Retention,
		Deletion:    r.Deletion,
		Controls:    r.Controls,
		Recipients:  r.Recipients,
		Countries:   r.Countries,
		Icon:        r.Icon,
		Color:       r.Color,
	}
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectSensitiveData) beforeUpdate(ctx context.Context, res *types.ProjectSensitiveData, r *request.ProjectSensitiveDataUpdate) error {
	res.Meta = types.ProjectSensitiveDataMeta{
		Subject:     r.Subject,
		Description: r.Description,
		Purpose:     r.Purpose,
		Source:      r.Source,
		ReviewedAt:  r.ReviewedAt,
		Locations:   r.Locations,
		Roles:       r.Roles,
		Retention:   r.Retention,
		Deletion:    r.Deletion,
		Controls:    r.Controls,
		Recipients:  r.Recipients,
		Countries:   r.Countries,
		Icon:        r.Icon,
		Color:       r.Color,
	}
	return nil
}

func (ctrl *ProjectSensitiveData) makePayload(ctx context.Context, s *types.ProjectSensitiveData, err error) (*projectSensitiveDataPayload, error) {
	if err != nil || s == nil {
		return nil, err
	}

	return &projectSensitiveDataPayload{
		ProjectSensitiveData: s,
		CanUpdate:            ctrl.ac.CanUpdateProjectSensitiveData(ctx, s),
		CanDelete:            ctrl.ac.CanDeleteProjectSensitiveData(ctx, s),
	}, nil
}

func (ctrl *ProjectSensitiveData) makeFilterPayload(ctx context.Context, nn types.ProjectSensitiveDataSet, f types.ProjectSensitiveDataFilter, err error) (*projectSensitiveDataSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &projectSensitiveDataSetPayload{Filter: f, Set: make([]*projectSensitiveDataPayload, len(nn))}
	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}
