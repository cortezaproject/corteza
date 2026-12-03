package service

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/types"
)

// Codes of what keeps an agent from running.
const (
	AgentProblemProviderMissing      = "provider_missing"
	AgentProblemProviderGone         = "provider_gone"
	AgentProblemProviderUnauthorized = "provider_unauthorized"
	AgentProblemModelUnavailable     = "model_unavailable"
	AgentProblemNamespaceGone        = "namespace_gone"
)

const (
	// modelListTTL is how long a provider's model list is trusted.
	modelListTTL = 10 * time.Minute
	// modelListFailTTL is how long a failed fetch is remembered, so a list of
	// agents on a provider that is down asks it once, not once per agent.
	modelListFailTTL = time.Minute
	// modelListTimeout bounds one fetch; a slow provider skips the check.
	modelListTimeout = 5 * time.Second
)

type (
	// AgentProblem is one thing that keeps an agent from running. Provider,
	// Model and NamespaceID name what it is about, where it is about one.
	AgentProblem struct {
		Code        string `json:"code"`
		Provider    string `json:"provider,omitempty"`
		Model       string `json:"model,omitempty"`
		NamespaceID uint64 `json:"namespaceID,string,omitempty"`
	}

	agentProblems struct {
		provider  func(ctx context.Context, id uint64) (*types.LlmProvider, error)
		namespace func(ctx context.Context, id uint64) (*composeTypes.Namespace, error)
		models    func(ctx context.Context, providerID uint64) ([]llm.Model, error)
		now       func() time.Time

		mu    sync.Mutex
		lists map[modelListKey]modelList
	}

	modelListKey struct {
		providerID uint64
		updatedAt  time.Time
	}

	modelList struct {
		models  []llm.Model
		failed  bool
		expires time.Time
	}
)

// AgentProblems checks agents against the store and the providers' model
// lists.
func AgentProblems(s store.Storer, lister func(ctx context.Context, providerID uint64) ([]llm.Model, error)) *agentProblems {
	return &agentProblems{
		provider: func(ctx context.Context, id uint64) (*types.LlmProvider, error) {
			return store.LookupLlmProviderByID(ctx, s, id)
		},
		namespace: func(ctx context.Context, id uint64) (*composeTypes.Namespace, error) {
			return store.LookupComposeNamespaceByID(ctx, s, id)
		},
		models: lister,
		now:    time.Now,
		lists:  map[modelListKey]modelList{},
	}
}

// Of is what keeps a from running; none means nothing this can see. A check
// it cannot make — a model list the provider does not give, or one the
// person may not read — is left out rather than guessed.
func (p *agentProblems) Of(ctx context.Context, a *types.Agent) []AgentProblem {
	if p == nil || a == nil {
		return nil
	}

	var out []AgentProblem
	out = append(out, p.providerProblems(ctx, a.Execution.Model)...)

	for _, id := range allowedNamespaceIDs(a) {
		ns, err := p.namespace(ctx, id)
		if (err != nil && errors.IsNotFound(err)) || (err == nil && ns.DeletedAt != nil) {
			out = append(out, AgentProblem{Code: AgentProblemNamespaceGone, NamespaceID: id})
		}
	}

	return out
}

func (p *agentProblems) providerProblems(ctx context.Context, m types.AgentExecutionModel) []AgentProblem {
	if m.LLMProviderID == 0 {
		return []AgentProblem{{Code: AgentProblemProviderMissing}}
	}

	prov, err := p.provider(ctx, m.LLMProviderID)
	if err != nil {
		if errors.IsNotFound(err) {
			return []AgentProblem{{Code: AgentProblemProviderGone}}
		}
		return nil
	}
	name := prov.Meta.Short
	if name == "" {
		name = prov.Handle
	}
	switch {
	case prov.DeletedAt != nil:
		return []AgentProblem{{Code: AgentProblemProviderGone, Provider: name}}
	case prov.Status == llm.StatusUnauthorized:
		return []AgentProblem{{Code: AgentProblemProviderUnauthorized, Provider: name}}
	}

	if m.Model == "" || p.models == nil {
		return nil
	}
	models, ok := p.modelList(ctx, prov)
	if ok && !offers(models, m.Model) {
		return []AgentProblem{{Code: AgentProblemModelUnavailable, Provider: name, Model: m.Model}}
	}
	return nil
}

// modelList is prov's models, from the cache when it is fresh; ok is false
// when the provider did not give them.
func (p *agentProblems) modelList(ctx context.Context, prov *types.LlmProvider) ([]llm.Model, bool) {
	key := modelListKey{providerID: prov.ID}
	if prov.UpdatedAt != nil {
		key.updatedAt = *prov.UpdatedAt
	}

	p.mu.Lock()
	cached, hit := p.lists[key]
	p.mu.Unlock()
	if hit && p.now().Before(cached.expires) {
		return cached.models, !cached.failed
	}

	fetchCtx, cancel := context.WithTimeout(ctx, modelListTimeout)
	defer cancel()
	models, err := p.models(fetchCtx, prov.ID)

	// A refusal is about the person asking, not the provider: remembering it
	// would skip the check for the next person, who may read it.
	if err != nil && errors.IsUnauthorized(err) {
		return nil, false
	}

	entry := modelList{models: models, expires: p.now().Add(modelListTTL)}
	if err != nil {
		entry = modelList{failed: true, expires: p.now().Add(modelListFailTTL)}
	}
	p.mu.Lock()
	p.lists[key] = entry
	p.mu.Unlock()

	return entry.models, !entry.failed
}

// offers says whether a provider listing models serves model: by a listed
// id or alias, or as the undated name of a dated release ("claude-x" for
// "claude-x-20250929"), which some providers list only dated.
func offers(models []llm.Model, model string) bool {
	for _, m := range models {
		for _, id := range append([]string{m.ID}, m.Aliases...) {
			if id == model || datedRelease(id, model) {
				return true
			}
		}
	}
	return false
}

// datedRelease reports whether id is model with a date after it.
func datedRelease(id, model string) bool {
	date, ok := strings.CutPrefix(id, model+"-")
	if !ok || date == "" {
		return false
	}
	for _, r := range date {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// allowedNamespaceIDs is every namespace a's scope or a tool grant names.
func allowedNamespaceIDs(a *types.Agent) []uint64 {
	var out []uint64
	add := func(aa []types.AgentAccessAllow) {
		for _, al := range aa {
			if al.NamespaceID != 0 && !slices.Contains(out, al.NamespaceID) {
				out = append(out, al.NamespaceID)
			}
		}
	}
	add(a.Access.Allow)
	for _, t := range a.Access.Tools {
		add(t.Allow)
	}
	return out
}
