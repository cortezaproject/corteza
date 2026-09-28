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

func (ctrl *ProjectRiskFramework) List(ctx context.Context, r *request.ProjectRiskFrameworkList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectRiskFramework.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectRiskFramework) Create(ctx context.Context, r *request.ProjectRiskFrameworkCreate) (interface{}, error) {
	res := &types.ProjectRiskFramework{
		Handle: r.Handle,
		Name:   r.Name,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectRiskFramework.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectRiskFramework) Read(ctx context.Context, r *request.ProjectRiskFrameworkRead) (interface{}, error) {
	res, err := ctrl.projectRiskFramework.FindByID(ctx, r.ProjectRiskFrameworkID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectRiskFramework) Update(ctx context.Context, r *request.ProjectRiskFrameworkUpdate) (interface{}, error) {
	res := &types.ProjectRiskFramework{
		ID:        r.ProjectRiskFrameworkID,
		Handle:    r.Handle,
		Name:      r.Name,
		UpdatedAt: r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectRiskFramework.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectRiskFramework) Delete(ctx context.Context, r *request.ProjectRiskFrameworkDelete) (interface{}, error) {
	return api.OK(), ctrl.projectRiskFramework.DeleteByID(ctx, r.ProjectRiskFrameworkID)
}
