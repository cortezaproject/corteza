package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectDpia struct {
		projectDpia projectDpiaService
		ac          projectDpiaAccessController
	}

	projectDpiaPayload struct {
		*types.ProjectDpia

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectDpiaSetPayload struct {
		Filter types.ProjectDpiaFilter `json:"filter"`
		Set    []*projectDpiaPayload   `json:"set"`
	}

	projectDpiaService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectDpia, error)
		Search(ctx context.Context, f types.ProjectDpiaFilter) (types.ProjectDpiaSet, types.ProjectDpiaFilter, error)
		Create(ctx context.Context, d *types.ProjectDpia) (*types.ProjectDpia, error)
		Update(ctx context.Context, d *types.ProjectDpia) (*types.ProjectDpia, error)
		DeleteByID(ctx context.Context, id uint64) error
	}

	projectDpiaAccessController interface {
		CanGrant(context.Context) bool
		CanUpdateProjectDpia(context.Context, *types.ProjectDpia) bool
		CanDeleteProjectDpia(context.Context, *types.ProjectDpia) bool
	}
)

func (ProjectDpia) New() *ProjectDpia {
	return &ProjectDpia{
		projectDpia: service.DefaultProjectDpia,
		ac:          service.DefaultAccessControl,
	}
}

func (ctrl *ProjectDpia) makeFilter(ctx context.Context, r *request.ProjectDpiaList) (types.ProjectDpiaFilter, error) {
	var (
		err error
		f   = types.ProjectDpiaFilter{
			ProjectDpiaID: payload.ParseUint64s(r.ProjectDpiaID),
			Query:         r.Query,
			ProjectID:     r.ProjectID,
			Result:        r.Result,
			Deleted:       filter.State(r.Deleted),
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
func (ctrl *ProjectDpia) beforeCreate(ctx context.Context, res *types.ProjectDpia, r *request.ProjectDpiaCreate) error {
	res.ProjectID = r.ProjectID
	res.Meta = types.ProjectDpiaMeta{
		Purpose:        r.Purpose,
		Subjects:       r.Subjects,
		Resources:      r.Resources,
		Classification: r.Classification,
		Icon:           r.Icon,
		Color:          r.Color,
	}
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectDpia) beforeUpdate(ctx context.Context, res *types.ProjectDpia, r *request.ProjectDpiaUpdate) error {
	res.Meta = types.ProjectDpiaMeta{
		Purpose:        r.Purpose,
		Subjects:       r.Subjects,
		Resources:      r.Resources,
		Classification: r.Classification,
		Icon:           r.Icon,
		Color:          r.Color,
	}
	return nil
}

func (ctrl *ProjectDpia) makePayload(ctx context.Context, d *types.ProjectDpia, err error) (*projectDpiaPayload, error) {
	if err != nil || d == nil {
		return nil, err
	}

	return &projectDpiaPayload{
		ProjectDpia: d,
		CanUpdate:   ctrl.ac.CanUpdateProjectDpia(ctx, d),
		CanDelete:   ctrl.ac.CanDeleteProjectDpia(ctx, d),
	}, nil
}

func (ctrl *ProjectDpia) makeFilterPayload(ctx context.Context, nn types.ProjectDpiaSet, f types.ProjectDpiaFilter, err error) (*projectDpiaSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &projectDpiaSetPayload{Filter: f, Set: make([]*projectDpiaPayload, len(nn))}
	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}
