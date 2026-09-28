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

func (ctrl *ProjectPolicy) List(ctx context.Context, r *request.ProjectPolicyList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectPolicy.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectPolicy) Create(ctx context.Context, r *request.ProjectPolicyCreate) (interface{}, error) {
	res := &types.ProjectPolicy{
		Title:    r.Title,
		Category: r.Category,
		Status:   r.Status,
		Kind:     r.Kind,
		Version:  r.Version,
		Body:     r.Body,
		OwnerID:  r.OwnerID,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectPolicy.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectPolicy) Read(ctx context.Context, r *request.ProjectPolicyRead) (interface{}, error) {
	res, err := ctrl.projectPolicy.FindByID(ctx, r.ProjectPolicyID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectPolicy) Update(ctx context.Context, r *request.ProjectPolicyUpdate) (interface{}, error) {
	res := &types.ProjectPolicy{
		ID:        r.ProjectPolicyID,
		Title:     r.Title,
		Category:  r.Category,
		Status:    r.Status,
		Kind:      r.Kind,
		Version:   r.Version,
		Body:      r.Body,
		OwnerID:   r.OwnerID,
		UpdatedAt: r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectPolicy.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectPolicy) Delete(ctx context.Context, r *request.ProjectPolicyDelete) (interface{}, error) {
	return api.OK(), ctrl.projectPolicy.DeleteByID(ctx, r.ProjectPolicyID)
}
