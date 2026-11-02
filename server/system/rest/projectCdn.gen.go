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

func (ctrl *ProjectCdn) List(ctx context.Context, r *request.ProjectCdnList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectCdn.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectCdn) Create(ctx context.Context, r *request.ProjectCdnCreate) (interface{}, error) {
	res := &types.ProjectCdn{
		Name:       r.Name,
		Status:     r.Status,
		AiSystemID: r.AiSystemID,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectCdn.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectCdn) Read(ctx context.Context, r *request.ProjectCdnRead) (interface{}, error) {
	res, err := ctrl.projectCdn.FindByID(ctx, r.ProjectCdnID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectCdn) Update(ctx context.Context, r *request.ProjectCdnUpdate) (interface{}, error) {
	res := &types.ProjectCdn{
		ID:         r.ProjectCdnID,
		Name:       r.Name,
		Status:     r.Status,
		AiSystemID: r.AiSystemID,
		UpdatedAt:  r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectCdn.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectCdn) Delete(ctx context.Context, r *request.ProjectCdnDelete) (interface{}, error) {
	return api.OK(), ctrl.projectCdn.DeleteByID(ctx, r.ProjectCdnID)
}
