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

func (ctrl *ProjectMonitoringRule) List(ctx context.Context, r *request.ProjectMonitoringRuleList) (interface{}, error) {
	f, err := ctrl.makeFilter(ctx, r)
	if err != nil {
		return nil, err
	}

	set, filter, err := ctrl.projectMonitoringRule.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, filter, err)
}

func (ctrl *ProjectMonitoringRule) Create(ctx context.Context, r *request.ProjectMonitoringRuleCreate) (interface{}, error) {
	res := &types.ProjectMonitoringRule{
		Name:           r.Name,
		Status:         r.Status,
		Pattern:        r.Pattern,
		RiskScenarioID: r.RiskScenarioID,
		OwnerID:        r.OwnerID,
	}

	if err := ctrl.beforeCreate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectMonitoringRule.Create(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectMonitoringRule) Read(ctx context.Context, r *request.ProjectMonitoringRuleRead) (interface{}, error) {
	res, err := ctrl.projectMonitoringRule.FindByID(ctx, r.ProjectMonitoringRuleID)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectMonitoringRule) Update(ctx context.Context, r *request.ProjectMonitoringRuleUpdate) (interface{}, error) {
	res := &types.ProjectMonitoringRule{
		ID:             r.ProjectMonitoringRuleID,
		Name:           r.Name,
		Status:         r.Status,
		Pattern:        r.Pattern,
		RiskScenarioID: r.RiskScenarioID,
		OwnerID:        r.OwnerID,
		UpdatedAt:      r.UpdatedAt,
	}

	if err := ctrl.beforeUpdate(ctx, res, r); err != nil {
		return nil, err
	}

	res, err := ctrl.projectMonitoringRule.Update(ctx, res)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl *ProjectMonitoringRule) Delete(ctx context.Context, r *request.ProjectMonitoringRuleDelete) (interface{}, error) {
	return api.OK(), ctrl.projectMonitoringRule.DeleteByID(ctx, r.ProjectMonitoringRuleID)
}
