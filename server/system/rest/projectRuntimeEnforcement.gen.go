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

func (ctrl *ProjectRuntimeEnforcement) List(ctx context.Context, r *request.ProjectRuntimeEnforcementList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectRuntimeEnforcement.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectRuntimeEnforcement) Create(ctx context.Context, r *request.ProjectRuntimeEnforcementCreate) (interface{}, error) {
	res := &types.ProjectRuntimeEnforcement{
		Title:          r.Title,
		Status:         r.Status,
		Stage:          r.Stage,
		Kind:           r.Kind,
		Action:         r.Action,
		Matching:       r.Matching,
		AiSystemID:     r.AiSystemID,
		RiskScenarioID: r.RiskScenarioID,
		ResourceRef:    r.ResourceRef,
		OwnerID:        r.OwnerID,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectRuntimeEnforcement.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectRuntimeEnforcement) Read(ctx context.Context, r *request.ProjectRuntimeEnforcementRead) (interface{}, error) {
	res, err := ctrl.projectRuntimeEnforcement.FindByID(ctx, r.ProjectRuntimeEnforcementID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectRuntimeEnforcement) Update(ctx context.Context, r *request.ProjectRuntimeEnforcementUpdate) (interface{}, error) {
	res := &types.ProjectRuntimeEnforcement{
		ID:             r.ProjectRuntimeEnforcementID,
		Title:          r.Title,
		Status:         r.Status,
		Stage:          r.Stage,
		Kind:           r.Kind,
		Action:         r.Action,
		Matching:       r.Matching,
		AiSystemID:     r.AiSystemID,
		RiskScenarioID: r.RiskScenarioID,
		ResourceRef:    r.ResourceRef,
		OwnerID:        r.OwnerID,
		UpdatedAt:      r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectRuntimeEnforcement.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectRuntimeEnforcement) Delete(ctx context.Context, r *request.ProjectRuntimeEnforcementDelete) (interface{}, error) {
	return api.OK(), ctrl.projectRuntimeEnforcement.DeleteByID(ctx, r.ProjectRuntimeEnforcementID)
}
