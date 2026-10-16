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

func (ctrl *ProjectDpia) List(ctx context.Context, r *request.ProjectDpiaList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectDpia.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectDpia) Create(ctx context.Context, r *request.ProjectDpiaCreate) (interface{}, error) {
	res := &types.ProjectDpia{
		Name:  r.Name,
		Basis: r.Basis,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectDpia.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectDpia) Read(ctx context.Context, r *request.ProjectDpiaRead) (interface{}, error) {
	res, err := ctrl.projectDpia.FindByID(ctx, r.ProjectDpiaID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectDpia) Update(ctx context.Context, r *request.ProjectDpiaUpdate) (interface{}, error) {
	res := &types.ProjectDpia{
		ID:        r.ProjectDpiaID,
		Name:      r.Name,
		Basis:     r.Basis,
		UpdatedAt: r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectDpia.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectDpia) Delete(ctx context.Context, r *request.ProjectDpiaDelete) (interface{}, error) {
	return api.OK(), ctrl.projectDpia.DeleteByID(ctx, r.ProjectDpiaID)
}
