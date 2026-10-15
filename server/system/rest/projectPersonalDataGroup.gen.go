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

func (ctrl *ProjectPersonalDataGroup) List(ctx context.Context, r *request.ProjectPersonalDataGroupList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectPersonalDataGroup.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectPersonalDataGroup) Create(ctx context.Context, r *request.ProjectPersonalDataGroupCreate) (interface{}, error) {
	res := &types.ProjectPersonalDataGroup{
		Name: r.Name,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectPersonalDataGroup.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectPersonalDataGroup) Read(ctx context.Context, r *request.ProjectPersonalDataGroupRead) (interface{}, error) {
	res, err := ctrl.projectPersonalDataGroup.FindByID(ctx, r.ProjectPersonalDataGroupID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectPersonalDataGroup) Update(ctx context.Context, r *request.ProjectPersonalDataGroupUpdate) (interface{}, error) {
	res := &types.ProjectPersonalDataGroup{
		ID:        r.ProjectPersonalDataGroupID,
		Name:      r.Name,
		UpdatedAt: r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectPersonalDataGroup.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectPersonalDataGroup) Delete(ctx context.Context, r *request.ProjectPersonalDataGroupDelete) (interface{}, error) {
	return api.OK(), ctrl.projectPersonalDataGroup.DeleteByID(ctx, r.ProjectPersonalDataGroupID)
}
