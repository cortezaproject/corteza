package types

import (
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
)

type (
	LlmProviderFilter struct {
		LlmProviderID id.Uint64s   `json:"llmProviderID"`
		Handle        string       `json:"handle"`
		Status        string       `json:"status"`
		Provider      string       `json:"provider"`
		Query         string       `json:"query"`
		Deleted       filter.State `json:"deleted"`

		Check func(*LlmProvider) (bool, error) `json:"-"`

		filter.Paging
		filter.Sorting
	}
)

// IsDedicatedGuard reports whether the provider exists to serve the input
// guard: its llama-guard config is enabled and its own model is the guard
// model. Such a provider is not a chat model for agents.
func (p *LlmProvider) IsDedicatedGuard() bool {
	g := p.Config.Guard
	return g != nil && g.Enabled && g.Provider == "llama-guard" &&
		p.Config.Model != "" && p.Config.Model == g.Model
}

// IsClassifier reports whether a Runtime Enforcement classifier may ask the
// provider: it carries a llama-guard config, enabled as the input guard or
// not.
func (p *LlmProvider) IsClassifier() bool {
	g := p.Config.Guard
	return g != nil && g.Provider == "llama-guard"
}
