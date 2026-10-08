package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ChartColorScheme struct {
		svc chartColorSchemeService
	}

	chartColorSchemeService interface {
		List(context.Context, service.ChartColorSchemeFilter) ([]types.ChartColorScheme, error)
		Create(context.Context, types.ChartColorScheme) (*types.ChartColorScheme, error)
		Update(context.Context, types.ChartColorScheme) (*types.ChartColorScheme, error)
		Delete(context.Context, string) error
	}
)

func (ChartColorScheme) New() *ChartColorScheme {
	return &ChartColorScheme{svc: service.DefaultChartColorScheme}
}

func (ctrl *ChartColorScheme) List(ctx context.Context, r *request.ChartColorSchemeList) (interface{}, error) {
	return ctrl.svc.List(ctx, service.ChartColorSchemeFilter{ProjectID: r.ProjectID})
}

func (ctrl *ChartColorScheme) Create(ctx context.Context, r *request.ChartColorSchemeCreate) (interface{}, error) {
	return ctrl.svc.Create(ctx, types.ChartColorScheme{Name: r.Name, Colors: r.Colors, ProjectID: r.ProjectID})
}

func (ctrl *ChartColorScheme) Update(ctx context.Context, r *request.ChartColorSchemeUpdate) (interface{}, error) {
	return ctrl.svc.Update(ctx, types.ChartColorScheme{ID: r.SchemeID, Name: r.Name, Colors: r.Colors})
}

func (ctrl *ChartColorScheme) Delete(ctx context.Context, r *request.ChartColorSchemeDelete) (interface{}, error) {
	return api.OK(), ctrl.svc.Delete(ctx, r.SchemeID)
}
