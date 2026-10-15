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

func (ctrl *ProjectFieldClassification) List(ctx context.Context, r *request.ProjectFieldClassificationList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectFieldClassification.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectFieldClassification) Create(ctx context.Context, r *request.ProjectFieldClassificationCreate) (interface{}, error) {
	res := &types.ProjectFieldClassification{
		ModuleID:  r.ModuleID,
		FieldName: r.FieldName,
		Level:     r.Level,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectFieldClassification.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectFieldClassification) Read(ctx context.Context, r *request.ProjectFieldClassificationRead) (interface{}, error) {
	res, err := ctrl.projectFieldClassification.FindByID(ctx, r.ProjectFieldClassificationID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectFieldClassification) Update(ctx context.Context, r *request.ProjectFieldClassificationUpdate) (interface{}, error) {
	res := &types.ProjectFieldClassification{
		ID:        r.ProjectFieldClassificationID,
		Level:     r.Level,
		UpdatedAt: r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectFieldClassification.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectFieldClassification) Delete(ctx context.Context, r *request.ProjectFieldClassificationDelete) (interface{}, error) {
	return api.OK(), ctrl.projectFieldClassification.DeleteByID(ctx, r.ProjectFieldClassificationID)
}
