package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectPersonalDataGroup struct {
		projectPersonalDataGroup projectPersonalDataGroupService
		ac                       projectPersonalDataGroupAccessController
	}

	projectPersonalDataGroupPayload struct {
		*types.ProjectPersonalDataGroup

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectPersonalDataGroupSetPayload struct {
		Filter types.ProjectPersonalDataGroupFilter `json:"filter"`
		Set    []*projectPersonalDataGroupPayload   `json:"set"`
	}

	projectPersonalDataGroupService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectPersonalDataGroup, error)
		Search(ctx context.Context, f types.ProjectPersonalDataGroupFilter) (types.ProjectPersonalDataGroupSet, types.ProjectPersonalDataGroupFilter, error)
		Create(ctx context.Context, s *types.ProjectPersonalDataGroup) (*types.ProjectPersonalDataGroup, error)
		Update(ctx context.Context, s *types.ProjectPersonalDataGroup) (*types.ProjectPersonalDataGroup, error)
		DeleteByID(ctx context.Context, id uint64) error
	}

	projectPersonalDataGroupAccessController interface {
		CanGrant(context.Context) bool
		CanUpdateProjectPersonalDataGroup(context.Context, *types.ProjectPersonalDataGroup) bool
		CanDeleteProjectPersonalDataGroup(context.Context, *types.ProjectPersonalDataGroup) bool
	}
)

func (ProjectPersonalDataGroup) New() *ProjectPersonalDataGroup {
	return &ProjectPersonalDataGroup{
		projectPersonalDataGroup: service.DefaultProjectPersonalDataGroup,
		ac:                       service.DefaultAccessControl,
	}
}

func (ctrl *ProjectPersonalDataGroup) makeFilter(ctx context.Context, r *request.ProjectPersonalDataGroupList) (types.ProjectPersonalDataGroupFilter, error) {
	var (
		err error
		f   = types.ProjectPersonalDataGroupFilter{
			Query:     r.Query,
			ProjectID: r.ProjectID,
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
func (ctrl *ProjectPersonalDataGroup) beforeCreate(ctx context.Context, res *types.ProjectPersonalDataGroup, r *request.ProjectPersonalDataGroupCreate) error {
	res.ProjectID = r.ProjectID
	res.Meta = types.ProjectPersonalDataGroupMeta{Picks: r.Picks, Purposes: r.Purposes}
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectPersonalDataGroup) beforeUpdate(ctx context.Context, res *types.ProjectPersonalDataGroup, r *request.ProjectPersonalDataGroupUpdate) error {
	res.Meta = types.ProjectPersonalDataGroupMeta{Picks: r.Picks, Purposes: r.Purposes}
	return nil
}

func (ctrl *ProjectPersonalDataGroup) makePayload(ctx context.Context, s *types.ProjectPersonalDataGroup, err error) (*projectPersonalDataGroupPayload, error) {
	if err != nil || s == nil {
		return nil, err
	}

	return &projectPersonalDataGroupPayload{
		ProjectPersonalDataGroup: s,
		CanUpdate:                ctrl.ac.CanUpdateProjectPersonalDataGroup(ctx, s),
		CanDelete:                ctrl.ac.CanDeleteProjectPersonalDataGroup(ctx, s),
	}, nil
}

func (ctrl *ProjectPersonalDataGroup) makeFilterPayload(ctx context.Context, nn types.ProjectPersonalDataGroupSet, f types.ProjectPersonalDataGroupFilter, err error) (*projectPersonalDataGroupSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &projectPersonalDataGroupSetPayload{Filter: f, Set: make([]*projectPersonalDataGroupPayload, len(nn))}
	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}
