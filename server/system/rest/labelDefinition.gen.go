package rest

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
//

import (
	"context"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/types"
)

func (ctrl *LabelDefinition) List(ctx context.Context, r *request.LabelDefinitionList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.svc.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *LabelDefinition) Create(ctx context.Context, r *request.LabelDefinitionCreate) (interface{}, error) {
	res := &types.LabelDefinition{
		ProjectID:   r.ProjectID,
		Name:        r.Name,
		Key:         r.Key,
		Color:       r.Color,
		Icon:        r.Icon,
		Description: r.Description,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.svc.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *LabelDefinition) Read(ctx context.Context, r *request.LabelDefinitionRead) (interface{}, error) {
	res, err := ctrl.svc.FindByID(ctx, r.LabelDefinitionID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *LabelDefinition) Update(ctx context.Context, r *request.LabelDefinitionUpdate) (interface{}, error) {
	res := &types.LabelDefinition{
		ID:          r.LabelDefinitionID,
		Name:        r.Name,
		Color:       r.Color,
		Icon:        r.Icon,
		Description: r.Description,
		UpdatedAt:   r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.svc.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *LabelDefinition) Delete(ctx context.Context, r *request.LabelDefinitionDelete) (interface{}, error) {
	return api.OK(), ctrl.svc.DeleteByID(ctx, r.LabelDefinitionID)
}
