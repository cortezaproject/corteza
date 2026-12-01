package llm

import (
	"context"
	stdErrors "errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	rt "github.com/crusttech/human/server/system/agentic/runtime"
	sysTypes "github.com/crusttech/human/server/system/types"
)

type (
	Service struct {
		store               store.Storer
		ac                  llmProviderAccessController
		anthropicAPIVersion string
	}

	llmProviderAccessController interface {
		CanCreateLlmProvider(ctx context.Context) bool
		CanSearchLlmProviders(ctx context.Context) bool
		CanBuildInSomeProject(ctx context.Context) bool
		CanReadLlmProvider(ctx context.Context, p *sysTypes.LlmProvider) bool
		CanUpdateLlmProvider(ctx context.Context, p *sysTypes.LlmProvider) bool
		CanDeleteLlmProvider(ctx context.Context, p *sysTypes.LlmProvider) bool
	}
)

func New(s store.Storer, ac llmProviderAccessController, anthropicAPIVersion string) (*Service, error) {
	return &Service{store: s, ac: ac, anthropicAPIVersion: anthropicAPIVersion}, nil
}

// Create stores a new provider and the credential holding its key, both or
// neither. The reason is why its first check did not make it active.
func (svc *Service) Create(ctx context.Context, p *sysTypes.LlmProvider, apiKey string) (_ *sysTypes.LlmProvider, reason string, err error) {
	if !svc.ac.CanCreateLlmProvider(ctx) {
		return nil, "", errors.Unauthorized("not allowed to create LLM providers")
	}

	if err = normalise(p); err != nil {
		return nil, "", err
	}

	if err = checkDefault(p); err != nil {
		return nil, "", err
	}

	p.ID = id.Next()
	p.CreatedAt = time.Now().Round(time.Second)
	p.CreatedBy = auth.GetIdentityFromContext(ctx).Identity()

	var checkErr error
	p.Status, checkErr = svc.check(ctx, p, apiKey)

	// The provider is written first: it carries the checks that can refuse
	// it, and a store without transactions must not keep a key for nothing.
	var cred *sysTypes.Credential
	if apiKey != "" {
		cred = newKey(p, apiKey)
		p.CredentialID = cred.ID
	}

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		if err := store.CreateLlmProvider(ctx, s, p); err != nil {
			return fmt.Errorf("could not create LLM provider: %w", err)
		}

		if cred != nil {
			if err := store.CreateCredential(ctx, s, cred); err != nil {
				return fmt.Errorf("could not create credential: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, "", err
	}

	if err = svc.settleDefault(ctx, p); err != nil {
		return nil, "", err
	}

	return p, reasonOf(checkErr), nil
}

func (svc *Service) FindByID(ctx context.Context, providerID uint64) (*sysTypes.LlmProvider, error) {
	if providerID == 0 {
		return nil, fmt.Errorf("invalid LLM provider ID")
	}

	return store.LookupLlmProviderByID(ctx, svc.store, providerID)
}

func (svc *Service) LookupByHandle(ctx context.Context, handle string) (*sysTypes.LlmProvider, error) {
	if handle == "" {
		return nil, fmt.Errorf("invalid LLM provider handle")
	}

	return store.LookupLlmProviderByHandle(ctx, svc.store, handle)
}

// Update stores a provider's changes and, with a key given, its credential,
// both or neither. The reason is why its check did not make it active.
func (svc *Service) Update(ctx context.Context, upd *sysTypes.LlmProvider, apiKey string) (_ *sysTypes.LlmProvider, reason string, err error) {
	existing, err := store.LookupLlmProviderByID(ctx, svc.store, upd.ID)
	if err != nil {
		return nil, "", err
	}

	if !svc.ac.CanUpdateLlmProvider(ctx, existing) {
		return nil, "", errors.Unauthorized("not allowed to update LLM provider")
	}

	existing.Handle = upd.Handle
	existing.Provider = upd.Provider
	existing.Meta = upd.Meta
	existing.Config = upd.Config

	if err = normalise(existing); err != nil {
		return nil, "", err
	}

	if err = checkDefault(existing); err != nil {
		return nil, "", err
	}

	var cred *sysTypes.Credential
	if existing.CredentialID != 0 {
		if cred, err = store.LookupCredentialByID(ctx, svc.store, existing.CredentialID); err != nil {
			return nil, "", fmt.Errorf("could not load credential: %w", err)
		}
	}

	key := keyOf(cred)
	if apiKey != "" {
		key = apiKey
	}

	var checkErr error
	existing.Status, checkErr = svc.check(ctx, existing, key)

	now := time.Now().Round(time.Second)
	existing.UpdatedAt = &now
	existing.UpdatedBy = auth.GetIdentityFromContext(ctx).Identity()

	// As on create, the provider is written before its key.
	fresh := apiKey != "" && cred == nil
	if fresh {
		cred = newKey(existing, apiKey)
		existing.CredentialID = cred.ID
	}

	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		if err := store.UpdateLlmProvider(ctx, s, existing); err != nil {
			return fmt.Errorf("could not update LLM provider: %w", err)
		}

		switch {
		case fresh:
			if err := store.CreateCredential(ctx, s, cred); err != nil {
				return fmt.Errorf("could not create credential: %w", err)
			}
		case apiKey != "":
			cred.Credentials = sysTypes.CredentialSecret(apiKey)
			if err := store.UpdateCredential(ctx, s, cred); err != nil {
				return fmt.Errorf("could not update credential: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, "", err
	}

	if err = svc.settleDefault(ctx, existing); err != nil {
		return nil, "", err
	}

	return existing, reasonOf(checkErr), nil
}

// newKey is the credential holding a provider's API key.
func newKey(p *sysTypes.LlmProvider, apiKey string) *sysTypes.Credential {
	name := p.Handle
	if name == "" {
		name = p.Meta.Short
	}
	return &sysTypes.Credential{
		ID:          id.Next(),
		Kind:        "api-key",
		Label:       strings.TrimSpace(name + " API Key"),
		Credentials: sysTypes.CredentialSecret(apiKey),
		CreatedAt:   time.Now().Round(time.Second),
	}
}

// kinds are the provider kinds the adapters speak; "other" is any
// OpenAI-compatible server.
var kinds = map[string]bool{"anthropic": true, "openai": true, "azure": true, "mistral": true, "other": true}

// normalise refuses a kind no adapter speaks and a timeout that is not a
// positive duration, and stores the prompt URL as the base the adapters append
// their paths to: no trailing slash, and for Anthropic no "/v1", which the
// adapter adds itself.
func normalise(p *sysTypes.LlmProvider) error {
	if !kinds[p.Provider] {
		return errors.InvalidData("unknown LLM provider kind %q; use anthropic, openai, azure, mistral or other", p.Provider)
	}

	p.Config.Timeout = strings.TrimSpace(p.Config.Timeout)
	if p.Config.Timeout != "" {
		if d, err := time.ParseDuration(p.Config.Timeout); err != nil || d <= 0 {
			return errors.InvalidData("LLM provider timeout %q is not a duration; use a number with a unit, e.g. \"90s\" or \"5m\", or leave it empty for %s", p.Config.Timeout, defaultTimeout)
		}
	}

	u := strings.TrimRight(strings.TrimSpace(p.Config.PromptURL), "/")
	if p.Provider == "anthropic" {
		u = strings.TrimRight(strings.TrimSuffix(u, "/v1"), "/")
	}
	p.Config.PromptURL = u
	return nil
}

// reasonOf is a failed check as the admin reads it, cut to a length a status
// line holds: a vendor's error body can run long.
func reasonOf(err error) string {
	if err == nil {
		return ""
	}
	r := err.Error()
	if len(r) > 300 {
		r = r[:300] + "…"
	}
	return r
}

// checkDefault refuses a dedicated guard as the default: it is no chat model.
func checkDefault(p *sysTypes.LlmProvider) error {
	if p.Config.Default && p.IsDedicatedGuard() {
		return errors.InvalidData("a guard provider cannot be the default for new agents")
	}
	return nil
}

// settleDefault keeps p the only default once it is one, and gives it to every
// shipped agent still naming no provider: those are created at first boot,
// before any provider exists.
func (svc *Service) settleDefault(ctx context.Context, p *sysTypes.LlmProvider) error {
	if !p.Config.Default {
		return nil
	}

	others, _, err := store.SearchLlmProviders(ctx, svc.store, sysTypes.LlmProviderFilter{
		Check: func(o *sysTypes.LlmProvider) (bool, error) {
			return o.Config.Default && o.ID != p.ID, nil
		},
	})
	if err != nil {
		return fmt.Errorf("could not list LLM providers: %w", err)
	}
	now := time.Now().Round(time.Second)
	for _, o := range others {
		o.Config.Default = false
		o.UpdatedAt = &now
		if err := store.UpdateLlmProvider(ctx, svc.store, o); err != nil {
			return fmt.Errorf("could not update LLM provider: %w", err)
		}
	}

	shipped, _, err := store.SearchAgents(ctx, svc.store, sysTypes.AgentFilter{
		Check: func(a *sysTypes.Agent) (bool, error) {
			return a.Meta.System != "" && a.Execution.Model.LLMProviderID == 0, nil
		},
	})
	if err != nil {
		return fmt.Errorf("could not list agents: %w", err)
	}
	for _, a := range shipped {
		a.Execution.Model.LLMProviderID = p.ID
		a.UpdatedAt = &now
		if err := store.UpdateAgent(ctx, svc.store, a); err != nil {
			return fmt.Errorf("could not update agent: %w", err)
		}
	}

	return nil
}

// DefaultProvider is the provider marked default, which a new agent naming
// none is given; nil when none is.
func DefaultProvider(ctx context.Context, s store.LlmProviders) (*sysTypes.LlmProvider, error) {
	set, _, err := store.SearchLlmProviders(ctx, s, sysTypes.LlmProviderFilter{
		Check: func(p *sysTypes.LlmProvider) (bool, error) {
			return p.Config.Default, nil
		},
	})
	if err != nil || len(set) == 0 {
		return nil, err
	}
	return set[0], nil
}

func (svc *Service) Delete(ctx context.Context, providerID uint64, deletedBy uint64) error {
	if providerID == 0 {
		return fmt.Errorf("invalid LLM provider ID")
	}

	existing, err := store.LookupLlmProviderByID(ctx, svc.store, providerID)
	if err != nil {
		return err
	}

	if !svc.ac.CanDeleteLlmProvider(ctx, existing) {
		return errors.Unauthorized("not allowed to delete LLM provider")
	}

	now := time.Now().Round(time.Second)
	existing.DeletedAt = &now
	existing.DeletedBy = deletedBy

	return store.UpdateLlmProvider(ctx, svc.store, existing)
}

func (svc *Service) Search(ctx context.Context, f sysTypes.LlmProviderFilter) (sysTypes.LlmProviderSet, sysTypes.LlmProviderFilter, error) {
	// A project's builders pick their agents' models, so they list providers too.
	if !svc.ac.CanSearchLlmProviders(ctx) && !svc.ac.CanBuildInSomeProject(ctx) {
		return nil, f, errors.Unauthorized("not allowed to search LLM providers")
	}

	// whoever searches providers lists those they may read; a project builder
	// without that lists them all to pick a model, as Lookup lets them read one
	if svc.ac.CanBuildInSomeProject(ctx) && !svc.ac.CanSearchLlmProviders(ctx) {
		return store.SearchLlmProviders(ctx, svc.store, f)
	}

	check := f.Check
	f.Check = func(p *sysTypes.LlmProvider) (bool, error) {
		if !svc.ac.CanReadLlmProvider(ctx, p) {
			return false, nil
		}
		if check != nil {
			return check(p)
		}
		return true, nil
	}

	return store.SearchLlmProviders(ctx, svc.store, f)
}

// Validate checks the provider again and stores the status that gives it. The
// reason is why it is not active.
func (svc *Service) Validate(ctx context.Context, providerID uint64) (_ *sysTypes.LlmProvider, reason string, err error) {
	provider, err := store.LookupLlmProviderByID(ctx, svc.store, providerID)
	if err != nil {
		return nil, "", fmt.Errorf("could not resolve LLM provider: %w", err)
	}

	if !svc.ac.CanUpdateLlmProvider(ctx, provider) {
		return nil, "", errors.Unauthorized("not allowed to update LLM provider")
	}

	apiKey, err := svc.apiKey(ctx, provider)
	if err != nil {
		return nil, "", fmt.Errorf("could not resolve credential: %w", err)
	}

	var checkErr error
	provider.Status, checkErr = svc.check(ctx, provider, apiKey)

	now := time.Now().Round(time.Second)
	provider.UpdatedAt = &now
	if err = store.UpdateLlmProvider(ctx, svc.store, provider); err != nil {
		return nil, "", fmt.Errorf("could not update provider status: %w", err)
	}

	return provider, reasonOf(checkErr), nil
}

// ListModels asks the provider for its models with the stored key. Whoever
// reads the provider, or builds in a project and so picks agents' models,
// may ask.
func (svc *Service) ListModels(ctx context.Context, providerID uint64) ([]string, error) {
	provider, err := store.LookupLlmProviderByID(ctx, svc.store, providerID)
	if err != nil {
		return nil, fmt.Errorf("could not resolve LLM provider: %w", err)
	}

	if !svc.ac.CanReadLlmProvider(ctx, provider) && !svc.ac.CanBuildInSomeProject(ctx) {
		return nil, errors.Unauthorized("not allowed to read LLM provider")
	}

	apiKey, err := svc.apiKey(ctx, provider)
	if err != nil {
		return nil, fmt.Errorf("could not resolve credential for LLM provider: %w", err)
	}
	if apiKey == "" && !keyless(provider) {
		return nil, fmt.Errorf("no credential configured for this provider")
	}

	return fetchModels(ctx, provider, apiKey, svc.anthropicAPIVersion)
}

// Provider statuses: a check that lists the models makes a provider active; a
// 401 or 403 makes it unauthorized, and any other failure unreachable.
const (
	StatusActive       = "active"
	StatusUnauthorized = "unauthorized"
	StatusUnreachable  = "unreachable"
)

// keyless reports whether a provider may be called without an API key: only
// "other", an OpenAI-compatible server such as a self-hosted Ollama.
func keyless(p *sysTypes.LlmProvider) bool {
	return p.Provider == "other"
}

// check lists the provider's models and returns the status that outcome
// gives it, with the error behind anything but active.
func (svc *Service) check(ctx context.Context, p *sysTypes.LlmProvider, apiKey string) (string, error) {
	if apiKey == "" && !keyless(p) {
		return StatusUnauthorized, fmt.Errorf("no credential configured for this provider")
	}

	_, err := fetchModels(ctx, p, apiKey, svc.anthropicAPIVersion)
	return statusOf(err), err
}

func statusOf(err error) string {
	var se *statusError
	switch {
	case err == nil:
		return StatusActive
	case stdErrors.As(err, &se) && (se.code == http.StatusUnauthorized || se.code == http.StatusForbidden):
		return StatusUnauthorized
	default:
		return StatusUnreachable
	}
}

// apiKey returns the provider's API key, or "" when it has no credential.
func (svc *Service) apiKey(ctx context.Context, p *sysTypes.LlmProvider) (string, error) {
	if p.CredentialID == 0 {
		return "", nil
	}
	cred, err := store.LookupCredentialByID(ctx, svc.store, p.CredentialID)
	if err != nil {
		return "", err
	}
	return string(cred.Credentials), nil
}

func keyOf(cred *sysTypes.Credential) string {
	if cred == nil {
		return ""
	}
	return string(cred.Credentials)
}

func fetchModels(ctx context.Context, provider *sysTypes.LlmProvider, apiKey string, anthropicAPIVersion string) ([]string, error) {
	switch provider.Provider {
	case "anthropic":
		return fetchAnthropicModels(ctx, provider, apiKey, anthropicAPIVersion)
	default:
		return fetchOpenAIModels(ctx, provider, apiKey)
	}
}

// resolveProvider finds the provider a request names. Naming none is an
// error, never a guess: the default provider is given to an agent when it is
// created, not when it runs.
func (svc *Service) resolveProvider(ctx context.Context, providerID uint64) (*sysTypes.LlmProvider, error) {
	if providerID == 0 {
		return nil, svc.noProvider(ctx)
	}

	provider, err := store.LookupLlmProviderByID(ctx, svc.store, providerID)
	if err != nil {
		return nil, fmt.Errorf("could not resolve LLM provider %d: %w", providerID, err)
	}

	if provider.DeletedAt != nil {
		return nil, fmt.Errorf("LLM provider %d (%s) was deleted", provider.ID, provider.Meta.Short)
	}

	if provider.Status != StatusActive {
		return nil, fmt.Errorf("LLM provider %q is not active", provider.Handle)
	}

	return provider, nil
}

// ErrNoProvider and ErrProviderNotChosen are why a run that names no provider
// cannot start: the instance has no active one to choose, or it has, and the
// agent names none of them.
var (
	ErrNoProvider        error = setupError{"no_provider", "no LLM provider is configured; add one before running an agent"}
	ErrProviderNotChosen error = setupError{"provider_not_chosen", "this agent names no LLM provider"}
)

// ChatProviders lists the active providers agents can run on: every active
// one except a dedicated guard.
func ChatProviders(ctx context.Context, s store.Storer) (sysTypes.LlmProviderSet, error) {
	set, _, err := store.SearchLlmProviders(ctx, s, sysTypes.LlmProviderFilter{
		Status: StatusActive,
		Check: func(p *sysTypes.LlmProvider) (bool, error) {
			return !p.IsDedicatedGuard(), nil
		},
	})
	return set, err
}

// noProvider is the error for a run naming no provider, listing the ones it
// could name.
func (svc *Service) noProvider(ctx context.Context) error {
	set, err := ChatProviders(ctx, svc.store)
	if err != nil {
		return fmt.Errorf("could not list LLM providers: %w", err)
	}

	if len(set) == 0 {
		return ErrNoProvider
	}

	names := make([]string, 0, len(set))
	for _, p := range set {
		names = append(names, fmt.Sprintf("%d (%s)", p.ID, p.Meta.Short))
	}
	return fmt.Errorf("%w; set execution.model.llmProviderID to one of: %s", ErrProviderNotChosen, strings.Join(names, ", "))
}

// defaultTimeout is how long a provider with no timeout of its own may stay
// silent, and bounds one model turn whose caller sets no deadline. A streamed
// turn of a reasoning model can run for minutes.
const defaultTimeout = 10 * time.Minute

// Chat sends one model turn through the adapter the model's profile names.
func (svc *Service) Chat(ctx context.Context, req rt.ChatRequest) (*rt.LLMResponse, error) {
	c, err := svc.prepare(ctx, req.Config)
	if err != nil {
		return nil, err
	}

	c.system = req.System
	c.systemTail = req.SystemTail
	c.history = sinceSummary(req.History)
	c.tools = req.Tools
	c.onDelta = req.OnDelta

	stream, err := adapterFor(c.profile.API)
	if err != nil {
		return nil, err
	}

	t, err := stream(ctx, c)
	if err != nil {
		return nil, err
	}

	usage := t.usage
	usage.ContextWindow = spend(usage, c.profile)

	model := t.model
	if model == "" {
		model = c.model
	}

	return &rt.LLMResponse{
		Text:       t.text,
		Reasoning:  t.reasoning,
		ToolCalls:  t.toolCalls,
		Usage:      usage,
		Native:     t.native,
		ProviderID: c.providerID,
		Model:      model,
	}, nil
}

// spend is what one model call counts against an agent's token budget: tokens
// weighted by what the model's profile says they cost against fresh input, so
// the budget is used at the rate money is.
func spend(u rt.Usage, p Profile) int {
	fresh := u.InputTokens - u.CacheReadTokens - u.CacheWriteTokens
	if fresh < 0 {
		fresh = 0
	}
	return int(math.Round(float64(fresh) +
		p.CacheReadWeight*float64(u.CacheReadTokens) +
		p.CacheWriteWeight*float64(u.CacheWriteTokens) +
		p.OutputWeight*float64(u.OutputTokens)))
}

// Capabilities are the parts of the model's profile the runtime builds its
// requests around.
func (svc *Service) Capabilities(ctx context.Context, config rt.LLMConfig) (rt.Capabilities, error) {
	provider, err := svc.resolveProvider(ctx, config.ProviderID)
	if err != nil {
		return rt.Capabilities{}, err
	}
	p := ResolveProfile(provider.Provider, modelFor(provider, config.Model), provider.Config.Profile)
	return rt.Capabilities{
		NativeToolSearch: p.NativeToolSearch,
		UpfrontTools:     p.UpfrontTools,
		RepairToolInput:  p.RepairToolInput,
		ContextWindow:    p.ContextWindow,
		NativeCompaction: p.NativeCompaction,
	}, nil
}

// prepare resolves everything about a call that comes from configuration:
// provider, credential, model and its profile, and the limits sent with it.
func (svc *Service) prepare(ctx context.Context, config rt.LLMConfig) (call, error) {
	provider, err := svc.resolveProvider(ctx, config.ProviderID)
	if err != nil {
		return call{}, err
	}

	apiKey, err := svc.apiKey(ctx, provider)
	if err != nil {
		return call{}, fmt.Errorf("could not resolve credential for LLM provider: %w", err)
	}

	// A provider is reached with no model when neither the caller nor the
	// provider names one, and every provider answers that the same unhelpful
	// way — a 400 after the round trip, naming a parameter the caller never
	// sent. Say which of the two places to set it instead.
	model := modelFor(provider, config.Model)
	if model == "" {
		return call{}, fmt.Errorf("no model named for LLM provider %d (%s), and @Human recommends none for that kind: set execution.model.model on the agent, or config.model on the provider", provider.ID, provider.Provider)
	}

	profile := withEffort(ResolveProfile(provider.Provider, model, provider.Config.Profile), config.Effort)

	timeout := defaultTimeout
	if provider.Config.Timeout != "" {
		if d, err := time.ParseDuration(provider.Config.Timeout); err == nil && d > 0 {
			timeout = d
		}
	}

	return call{
		providerID:       provider.ID,
		baseURL:          provider.Config.PromptURL,
		apiKey:           apiKey,
		providerKind:     provider.Provider,
		anthropicVersion: svc.anthropicAPIVersion,
		timeout:          timeout,
		model:            model,
		profile:          profile,
		temperature:      config.Temperature,
		maxTokens:        outputCap(config.OutputTokens, profile),
		cacheKey:         config.CacheKey,
	}, nil
}

// outputCap is the output token cap sent with a call: the agent's, else the
// profile's. The Messages API requires one, and every Claude model accepts
// 8192; elsewhere 0 sends none.
func outputCap(agentCap int, p Profile) int {
	switch {
	case agentCap > 0:
		return agentCap
	case p.MaxOutput > 0:
		return p.MaxOutput
	case p.API == APIAnthropicMessages:
		return 8192
	}
	return 0
}

// modelFor is the model a call goes to: the caller's, else the provider's,
// else the one @Human recommends for the provider's kind.
func modelFor(provider *sysTypes.LlmProvider, model string) string {
	switch {
	case model != "":
		return model
	case provider.Config.Model != "":
		return provider.Config.Model
	}
	return RecommendedModel(provider.Provider)
}
