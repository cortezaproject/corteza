package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectPolicy struct {
		projectPolicy projectPolicyService
		ac            projectPolicyAccessController
	}

	projectPolicyPayload struct {
		*types.ProjectPolicy

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectPolicySetPayload struct {
		Filter types.ProjectPolicyFilter `json:"filter"`
		Set    []*projectPolicyPayload   `json:"set"`
	}

	projectPolicyService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectPolicy, error)
		Search(ctx context.Context, f types.ProjectPolicyFilter) (types.ProjectPolicySet, types.ProjectPolicyFilter, error)
		Create(ctx context.Context, s *types.ProjectPolicy) (*types.ProjectPolicy, error)
		Update(ctx context.Context, s *types.ProjectPolicy) (*types.ProjectPolicy, error)
		DeleteByID(ctx context.Context, id uint64) error
	}

	projectPolicyAccessController interface {
		CanGrant(context.Context) bool
		CanUpdateProjectPolicy(context.Context, *types.ProjectPolicy) bool
		CanDeleteProjectPolicy(context.Context, *types.ProjectPolicy) bool
	}
)

func (ProjectPolicy) New() *ProjectPolicy {
	return &ProjectPolicy{
		projectPolicy: service.DefaultProjectPolicy,
		ac:            service.DefaultAccessControl,
	}
}

func (ctrl *ProjectPolicy) makeFilter(ctx context.Context, r *request.ProjectPolicyList) (types.ProjectPolicyFilter, error) {
	var (
		err error
		f   = types.ProjectPolicyFilter{
			Query:     r.Query,
			ProjectID: r.ProjectID,
			Category:  r.Category,
			Status:    r.Status,
			Kind:      r.Kind,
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
func (ctrl *ProjectPolicy) beforeCreate(ctx context.Context, res *types.ProjectPolicy, r *request.ProjectPolicyCreate) error {
	res.ProjectID = r.ProjectID
	res.Meta = types.ProjectPolicyMeta{
		AppVersion: r.AppVersion,
		Clauses:    r.Clauses,
		History:    r.History,
		FileName:   r.FileName,
		FileSize:   r.FileSize,
		Icon:       r.Icon,
		Color:      r.Color,
	}
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectPolicy) beforeUpdate(ctx context.Context, res *types.ProjectPolicy, r *request.ProjectPolicyUpdate) error {
	res.Meta = types.ProjectPolicyMeta{
		AppVersion: r.AppVersion,
		Clauses:    r.Clauses,
		History:    r.History,
		FileName:   r.FileName,
		FileSize:   r.FileSize,
		Icon:       r.Icon,
		Color:      r.Color,
	}
	return nil
}

func (ctrl *ProjectPolicy) makePayload(ctx context.Context, s *types.ProjectPolicy, err error) (*projectPolicyPayload, error) {
	if err != nil || s == nil {
		return nil, err
	}

	return &projectPolicyPayload{
		ProjectPolicy: s,
		CanUpdate:     ctrl.ac.CanUpdateProjectPolicy(ctx, s),
		CanDelete:     ctrl.ac.CanDeleteProjectPolicy(ctx, s),
	}, nil
}

func (ctrl *ProjectPolicy) makeFilterPayload(ctx context.Context, nn types.ProjectPolicySet, f types.ProjectPolicyFilter, err error) (*projectPolicySetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &projectPolicySetPayload{Filter: f, Set: make([]*projectPolicyPayload, len(nn))}
	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}
