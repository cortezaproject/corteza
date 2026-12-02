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
	LabelDefinition struct {
		svc service.LabelDefinitionService
		ac  labelDefinitionAccessController
	}

	labelDefinitionPayload struct {
		*types.LabelDefinition

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
		CanGrant  bool `json:"canGrant"`
	}

	labelDefinitionSetPayload struct {
		Filter types.LabelDefinitionFilter `json:"filter"`
		Set    []*labelDefinitionPayload   `json:"set"`
	}

	labelDefinitionAccessController interface {
		CanUpdateLabelDefinition(context.Context, *types.LabelDefinition) bool
		CanDeleteLabelDefinition(context.Context, *types.LabelDefinition) bool
		CanGrant(context.Context) bool
	}
)

func (LabelDefinition) New() *LabelDefinition {
	return &LabelDefinition{
		svc: service.DefaultLabelDefinition,
		ac:  service.DefaultAccessControl,
	}
}

func (ctrl *LabelDefinition) makeFilter(ctx context.Context, r *request.LabelDefinitionList) (types.LabelDefinitionFilter, error) {
	var (
		err error
		f   = types.LabelDefinitionFilter{
			Query:         r.Query,
			ProjectID:     r.ProjectID,
			IncludeGlobal: r.IncludeGlobal,
			GlobalOnly:    r.GlobalOnly,
			Key:           r.Key,
			Deleted:       filter.State(r.Deleted),

			LabelDefinitionID: payload.ParseUint64s(r.LabelDefinitionID),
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

func (ctrl *LabelDefinition) beforeCreate(context.Context, *types.LabelDefinition, *request.LabelDefinitionCreate) error {
	return nil
}

func (ctrl *LabelDefinition) beforeUpdate(context.Context, *types.LabelDefinition, *request.LabelDefinitionUpdate) error {
	return nil
}

func (ctrl *LabelDefinition) makePayload(ctx context.Context, d *types.LabelDefinition, err error) (*labelDefinitionPayload, error) {
	if err != nil || d == nil {
		return nil, err
	}

	return &labelDefinitionPayload{
		LabelDefinition: d,
		CanUpdate:       ctrl.ac.CanUpdateLabelDefinition(ctx, d),
		CanDelete:       ctrl.ac.CanDeleteLabelDefinition(ctx, d),
		CanGrant:        ctrl.ac.CanGrant(ctx),
	}, nil
}

func (ctrl *LabelDefinition) makeFilterPayload(ctx context.Context, set types.LabelDefinitionSet, f types.LabelDefinitionFilter, err error) (*labelDefinitionSetPayload, error) {
	if err != nil {
		return nil, err
	}

	out := &labelDefinitionSetPayload{Filter: f, Set: make([]*labelDefinitionPayload, len(set))}
	for i := range set {
		out.Set[i], _ = ctrl.makePayload(ctx, set[i], nil)
	}

	return out, nil
}
