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

func (ctrl *ProjectKnowledgeRegister) List(ctx context.Context, r *request.ProjectKnowledgeRegisterList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectKnowledgeRegister.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectKnowledgeRegister) Create(ctx context.Context, r *request.ProjectKnowledgeRegisterCreate) (interface{}, error) {
	res := &types.ProjectKnowledgeRegister{
		Name:            r.Name,
		Status:          r.Status,
		IntendedUse:     r.IntendedUse,
		KnowledgeBaseID: r.KnowledgeBaseID,
		OwnerID:         r.OwnerID,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectKnowledgeRegister.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectKnowledgeRegister) Read(ctx context.Context, r *request.ProjectKnowledgeRegisterRead) (interface{}, error) {
	res, err := ctrl.projectKnowledgeRegister.FindByID(ctx, r.ProjectKnowledgeRegisterID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectKnowledgeRegister) Update(ctx context.Context, r *request.ProjectKnowledgeRegisterUpdate) (interface{}, error) {
	res := &types.ProjectKnowledgeRegister{
		ID:              r.ProjectKnowledgeRegisterID,
		Name:            r.Name,
		Status:          r.Status,
		IntendedUse:     r.IntendedUse,
		KnowledgeBaseID: r.KnowledgeBaseID,
		OwnerID:         r.OwnerID,
		UpdatedAt:       r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectKnowledgeRegister.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectKnowledgeRegister) Delete(ctx context.Context, r *request.ProjectKnowledgeRegisterDelete) (interface{}, error) {
	return api.OK(), ctrl.projectKnowledgeRegister.DeleteByID(ctx, r.ProjectKnowledgeRegisterID)
}
