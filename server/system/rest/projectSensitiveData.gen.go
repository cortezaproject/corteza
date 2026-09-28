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

func (ctrl *ProjectSensitiveData) List(ctx context.Context, r *request.ProjectSensitiveDataList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectSensitiveData.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectSensitiveData) Create(ctx context.Context, r *request.ProjectSensitiveDataCreate) (interface{}, error) {
	res := &types.ProjectSensitiveData{
		Name:     r.Name,
		Category: r.Category,
		Level:    r.Level,
		Status:   r.Status,
		OwnerID:  r.OwnerID,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectSensitiveData.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectSensitiveData) Read(ctx context.Context, r *request.ProjectSensitiveDataRead) (interface{}, error) {
	res, err := ctrl.projectSensitiveData.FindByID(ctx, r.ProjectSensitiveDataID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectSensitiveData) Update(ctx context.Context, r *request.ProjectSensitiveDataUpdate) (interface{}, error) {
	res := &types.ProjectSensitiveData{
		ID:        r.ProjectSensitiveDataID,
		Name:      r.Name,
		Category:  r.Category,
		Level:     r.Level,
		Status:    r.Status,
		OwnerID:   r.OwnerID,
		UpdatedAt: r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectSensitiveData.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectSensitiveData) Delete(ctx context.Context, r *request.ProjectSensitiveDataDelete) (interface{}, error) {
	return api.OK(), ctrl.projectSensitiveData.DeleteByID(ctx, r.ProjectSensitiveDataID)
}
