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

func (ctrl *ProjectExternalForm) List(ctx context.Context, r *request.ProjectExternalFormList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectExternalForm.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectExternalForm) Create(ctx context.Context, r *request.ProjectExternalFormCreate) (interface{}, error) {
	res := &types.ProjectExternalForm{
		Name:     r.Name,
		Access:   r.Access,
		ClientID: r.ClientID,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectExternalForm.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectExternalForm) Read(ctx context.Context, r *request.ProjectExternalFormRead) (interface{}, error) {
	res, err := ctrl.projectExternalForm.FindByID(ctx, r.ProjectExternalFormID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectExternalForm) Update(ctx context.Context, r *request.ProjectExternalFormUpdate) (interface{}, error) {
	res := &types.ProjectExternalForm{
		ID:        r.ProjectExternalFormID,
		Name:      r.Name,
		Access:    r.Access,
		ClientID:  r.ClientID,
		UpdatedAt: r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectExternalForm.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectExternalForm) Delete(ctx context.Context, r *request.ProjectExternalFormDelete) (interface{}, error) {
	return api.OK(), ctrl.projectExternalForm.DeleteByID(ctx, r.ProjectExternalFormID)
}
