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

func (ctrl *ProjectPwa) List(ctx context.Context, r *request.ProjectPwaList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectPwa.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectPwa) Create(ctx context.Context, r *request.ProjectPwaCreate) (interface{}, error) {
	res := &types.ProjectPwa{
		Name:     r.Name,
		Access:   r.Access,
		ClientID: r.ClientID,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectPwa.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectPwa) Read(ctx context.Context, r *request.ProjectPwaRead) (interface{}, error) {
	res, err := ctrl.projectPwa.FindByID(ctx, r.ProjectPwaID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectPwa) Update(ctx context.Context, r *request.ProjectPwaUpdate) (interface{}, error) {
	res := &types.ProjectPwa{
		ID:        r.ProjectPwaID,
		Name:      r.Name,
		Access:    r.Access,
		ClientID:  r.ClientID,
		UpdatedAt: r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectPwa.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectPwa) Delete(ctx context.Context, r *request.ProjectPwaDelete) (interface{}, error) {
	return api.OK(), ctrl.projectPwa.DeleteByID(ctx, r.ProjectPwaID)
}
