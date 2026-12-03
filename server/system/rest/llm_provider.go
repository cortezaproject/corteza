package rest

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	LlmProvider struct {
		svc        llmProviderService
		ac         llmProviderAccessController
		tokenUsage llmProviderTokenUsage
	}

	llmProviderTokenUsage interface {
		ForProvider(ctx context.Context, providerID uint64, req service.StatisticsRequest) (*service.TokenUsage, error)
		ProviderTotals(ctx context.Context, req service.StatisticsRequest) (*service.TokenUsageProviderTotals, error)
	}

	llmProviderPayload struct {
		*types.LlmProvider

		CanGrant             bool `json:"canGrant"`
		CanUpdateLlmProvider bool `json:"canUpdateLlmProvider"`
		CanDeleteLlmProvider bool `json:"canDeleteLlmProvider"`

		// IsGuard marks a dedicated guard provider, which is no chat model.
		IsGuard bool `json:"isGuard"`

		// StatusReason is why the check made by this call left the provider
		// inactive; it is not stored.
		StatusReason string `json:"statusReason,omitempty"`
	}

	llmProviderSetPayload struct {
		Filter types.LlmProviderFilter `json:"filter"`
		Set    []*llmProviderPayload   `json:"set"`
	}

	llmProviderService interface {
		Create(ctx context.Context, p *types.LlmProvider, apiKey string) (*types.LlmProvider, string, error)
		FindByID(ctx context.Context, id uint64) (*types.LlmProvider, error)
		Update(ctx context.Context, p *types.LlmProvider, apiKey string) (*types.LlmProvider, string, error)
		Delete(ctx context.Context, id uint64, deletedBy uint64) error
		Search(ctx context.Context, f types.LlmProviderFilter) (types.LlmProviderSet, types.LlmProviderFilter, error)
		ListModels(ctx context.Context, providerID uint64) ([]llm.Model, error)
		Validate(ctx context.Context, providerID uint64) (*types.LlmProvider, string, error)
	}

	llmProviderAccessController interface {
		CanGrant(ctx context.Context) bool
		CanReadLlmProvider(ctx context.Context, p *types.LlmProvider) bool
		CanUpdateLlmProvider(ctx context.Context, p *types.LlmProvider) bool
		CanDeleteLlmProvider(ctx context.Context, p *types.LlmProvider) bool
	}
)

func (LlmProvider) New() LlmProvider {
	return LlmProvider{svc: service.DefaultLlmService, ac: service.DefaultAccessControl, tokenUsage: service.DefaultLlmUsage}
}

func (ctrl LlmProvider) TokenUsage(ctx context.Context, r *request.LlmProviderTokenUsage) (interface{}, error) {
	return ctrl.tokenUsage.ForProvider(ctx, r.LlmProviderID, service.StatisticsRequest{From: r.From, To: r.To, Bucket: r.Bucket})
}

func (ctrl LlmProvider) TokenUsageTotals(ctx context.Context, r *request.LlmProviderTokenUsageTotals) (interface{}, error) {
	return ctrl.tokenUsage.ProviderTotals(ctx, service.StatisticsRequest{From: r.From, To: r.To})
}

func (ctrl LlmProvider) List(ctx context.Context, r *request.LlmProviderList) (interface{}, error) {
	f, err := ctrl.makeFilter(r)
	if err != nil {
		return nil, err
	}

	set, f, err := ctrl.svc.Search(ctx, f)
	return ctrl.makeFilterPayload(ctx, set, f, err)
}

func (ctrl LlmProvider) makeFilter(r *request.LlmProviderList) (f types.LlmProviderFilter, err error) {
	f = types.LlmProviderFilter{
		Provider: r.Provider,
		Status:   r.Status,
		Query:    r.Query,
	}

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

func (ctrl LlmProvider) Create(ctx context.Context, r *request.LlmProviderCreate) (interface{}, error) {
	p := &types.LlmProvider{
		Handle:   r.Handle,
		Provider: r.Provider,
		Status:   r.Status,
		Meta:     r.Meta,
		Config:   r.Config,
	}
	res, reason, err := ctrl.svc.Create(ctx, p, r.ApiKey)
	return ctrl.checkedPayload(ctx, res, reason, err)
}

func (ctrl LlmProvider) Read(ctx context.Context, r *request.LlmProviderRead) (interface{}, error) {
	p, err := ctrl.svc.FindByID(ctx, r.LlmProviderID)
	if err != nil {
		return nil, err
	}
	if !ctrl.ac.CanReadLlmProvider(ctx, p) {
		return nil, fmt.Errorf("not allowed to read LLM provider")
	}
	return ctrl.makePayload(ctx, p, nil)
}

func (ctrl LlmProvider) Update(ctx context.Context, r *request.LlmProviderUpdate) (interface{}, error) {
	p := &types.LlmProvider{
		ID:       r.LlmProviderID,
		Handle:   r.Handle,
		Provider: r.Provider,
		Status:   r.Status,
		Meta:     r.Meta,
		Config:   r.Config,
	}
	res, reason, err := ctrl.svc.Update(ctx, p, r.ApiKey)
	return ctrl.checkedPayload(ctx, res, reason, err)
}

func (ctrl LlmProvider) Delete(ctx context.Context, r *request.LlmProviderDelete) (interface{}, error) {
	return nil, ctrl.svc.Delete(ctx, r.LlmProviderID, auth.GetIdentityFromContext(ctx).Identity())
}

func (ctrl LlmProvider) Models(ctx context.Context, r *request.LlmProviderModels) (interface{}, error) {
	return ctrl.svc.ListModels(ctx, r.LlmProviderID)
}

func (ctrl LlmProvider) Validate(ctx context.Context, r *request.LlmProviderValidate) (interface{}, error) {
	res, reason, err := ctrl.svc.Validate(ctx, r.LlmProviderID)
	return ctrl.checkedPayload(ctx, res, reason, err)
}

// checkedPayload is a provider just checked, with why the check left it
// inactive.
func (ctrl LlmProvider) checkedPayload(ctx context.Context, p *types.LlmProvider, reason string, err error) (*llmProviderPayload, error) {
	pp, err := ctrl.makePayload(ctx, p, err)
	if pp != nil {
		pp.StatusReason = reason
	}
	return pp, err
}

func (ctrl LlmProvider) makePayload(ctx context.Context, p *types.LlmProvider, err error) (*llmProviderPayload, error) {
	if err != nil || p == nil {
		return nil, err
	}

	return &llmProviderPayload{
		LlmProvider: p,

		CanGrant:             ctrl.ac.CanGrant(ctx),
		CanUpdateLlmProvider: ctrl.ac.CanUpdateLlmProvider(ctx, p),
		CanDeleteLlmProvider: ctrl.ac.CanDeleteLlmProvider(ctx, p),

		IsGuard: p.IsDedicatedGuard(),
	}, nil
}

func (ctrl LlmProvider) makeFilterPayload(ctx context.Context, set types.LlmProviderSet, f types.LlmProviderFilter, err error) (*llmProviderSetPayload, error) {
	if err != nil {
		return nil, err
	}

	pp := &llmProviderSetPayload{Filter: f, Set: make([]*llmProviderPayload, len(set))}
	for i := range set {
		pp.Set[i], _ = ctrl.makePayload(ctx, set[i], nil)
	}

	return pp, nil
}
