package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"slices"
	"strings"
	"time"

	pkgHttp "github.com/crusttech/human/server/pkg/http"
	sysTypes "github.com/crusttech/human/server/system/types"
)

type (
	// Model is one model a provider lists, with what the provider says about
	// it. Only ID is always set: OpenAI lists nothing else.
	Model struct {
		ID            string   `json:"id"`
		Label         string   `json:"label,omitempty"`
		Tier          string   `json:"tier,omitempty"`
		Description   string   `json:"description,omitempty"`
		ContextWindow int      `json:"contextWindow,omitempty"`
		MaxOutput     int      `json:"maxOutput,omitempty"`
		Capabilities  []string `json:"capabilities,omitempty"`
		Aliases       []string `json:"aliases,omitempty"`
		Deprecated    bool     `json:"deprecated,omitempty"`
		Replacement   string   `json:"replacement,omitempty"`

		// NotForAgents is a model the provider says cannot chat or call
		// tools. It stays listed, so an agent already on it is not reported
		// as on a model the provider lacks; a picker leaves it out.
		NotForAgents bool `json:"notForAgents,omitempty"`
	}

	anthropicSupport struct {
		Supported bool `json:"supported"`
	}

	anthropicModels struct {
		Data []struct {
			ID             string `json:"id"`
			DisplayName    string `json:"display_name"`
			Line           string `json:"line"`
			MaxInputTokens int    `json:"max_input_tokens"`
			MaxTokens      int    `json:"max_tokens"`
			Lifecycle      string `json:"lifecycle"`
			Capabilities   *struct {
				ImageInput anthropicSupport `json:"image_input"`
				Thinking   anthropicSupport `json:"thinking"`
			} `json:"capabilities"`
		} `json:"data"`
		HasMore bool   `json:"has_more"`
		LastID  string `json:"last_id"`
	}

	// openAIModels is the OpenAI listing: ids, and nothing else that every
	// OpenAI-compatible server agrees on.
	openAIModels struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}

	// mistralModels is Mistral's listing. The fields whose shape a provider
	// could vary are read raw, so one of them cannot fail the whole list.
	mistralModels struct {
		Data []struct {
			ID                          string                     `json:"id"`
			Name                        string                     `json:"name"`
			Description                 string                     `json:"description"`
			MaxContextLength            int                        `json:"max_context_length"`
			Aliases                     []string                   `json:"aliases"`
			Deprecation                 json.RawMessage            `json:"deprecation"`
			DeprecationReplacementModel json.RawMessage            `json:"deprecation_replacement_model"`
			Capabilities                map[string]json.RawMessage `json:"capabilities"`
		} `json:"data"`
	}
)

// anthropicMaxPages bounds the pages read from one Anthropic listing.
const anthropicMaxPages = 20

// Capabilities a Model may list.
const (
	CapabilityVision    = "vision"
	CapabilityReasoning = "reasoning"
	CapabilityTools     = "tools"
)

// Serves reports whether m answers to model, by its ID or an alias.
func (m Model) Serves(model string) bool {
	return m.ID == model || slices.Contains(m.Aliases, model)
}

func fetchAnthropicModels(ctx context.Context, provider *sysTypes.LlmProvider, apiKey string, anthropicAPIVersion string) ([]Model, error) {
	var (
		base   = strings.TrimRight(provider.Config.PromptURL, "/") + "/v1/models?limit=1000"
		models []Model
		after  string
	)
	for range anthropicMaxPages {
		url := base
		if after != "" {
			url += "&after_id=" + neturl.QueryEscape(after)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("x-api-key", apiKey)
		req.Header.Set("anthropic-version", anthropicAPIVersion)

		body, err := doModelsRequest(req)
		if err != nil {
			return nil, err
		}

		page, more, last, err := parseAnthropicModels(body)
		if err != nil {
			return nil, err
		}
		models = append(models, page...)
		if !more || last == "" {
			break
		}
		after = last
	}
	return models, nil
}

func fetchOpenAIModels(ctx context.Context, provider *sysTypes.LlmProvider, apiKey string) ([]Model, error) {
	url := strings.TrimRight(provider.Config.PromptURL, "/") + "/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	switch {
	case apiKey == "":
	case provider.Provider == "azure":
		req.Header.Set("api-key", apiKey)
	default:
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	body, err := doModelsRequest(req)
	if err != nil {
		return nil, err
	}

	if provider.Provider == "mistral" {
		return parseMistralModels(body)
	}
	return parseOpenAIModels(body)
}

func doModelsRequest(req *http.Request) ([]byte, error) {
	resp, err := pkgHttp.RestrictedClientWithTimeout(10 * time.Second).Do(req)
	if err != nil {
		return nil, fmt.Errorf("models request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, &statusError{code: resp.StatusCode, body: string(body)}
	}
	return body, nil
}

// parseAnthropicModels reads one page of an Anthropic listing, and whether
// another follows the last id on it. A retired model is left out: it no
// longer answers.
func parseAnthropicModels(body []byte) ([]Model, bool, string, error) {
	var result anthropicModels
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, false, "", fmt.Errorf("failed to parse models response: %w", err)
	}

	models := make([]Model, 0, len(result.Data))
	for _, d := range result.Data {
		if d.Lifecycle == "retired" {
			continue
		}

		m := Model{
			ID:            d.ID,
			Label:         d.DisplayName,
			Tier:          d.Line,
			ContextWindow: d.MaxInputTokens,
			MaxOutput:     d.MaxTokens,
			Deprecated:    d.Lifecycle == "deprecated",
		}
		if c := d.Capabilities; c != nil {
			if c.ImageInput.Supported {
				m.Capabilities = append(m.Capabilities, CapabilityVision)
			}
			if c.Thinking.Supported {
				m.Capabilities = append(m.Capabilities, CapabilityReasoning)
			}
		}
		models = append(models, m)
	}
	return models, result.HasMore, result.LastID, nil
}

// parseOpenAIModels reads an OpenAI-style listing: the ids only.
func parseOpenAIModels(body []byte) ([]Model, error) {
	var result openAIModels
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse models response: %w", err)
	}

	models := make([]Model, len(result.Data))
	for i, d := range result.Data {
		models[i] = Model{ID: d.ID}
	}
	return models, nil
}

// parseMistralModels reads Mistral's listing. A model listed under several
// ids is one Model with the others as aliases. A listing whose details do not
// read falls back to its ids.
func parseMistralModels(body []byte) ([]Model, error) {
	var result mistralModels
	if err := json.Unmarshal(body, &result); err != nil {
		return parseOpenAIModels(body)
	}

	listed := make(map[string]bool, len(result.Data))
	for _, d := range result.Data {
		listed[d.ID] = true
	}

	var (
		models = make([]Model, 0, len(result.Data))
		// group is the index in models of every id and alias seen so far.
		group = map[string]int{}
	)
	for _, d := range result.Data {
		key := d.ID
		if d.Name != "" && listed[d.Name] {
			key = d.Name
		}

		ids := append([]string{key, d.ID}, d.Aliases...)
		if i, ok := joins(group, ids); ok {
			for _, id := range ids {
				if g, seen := group[id]; seen && g != i {
					continue
				}
				group[id] = i
				models[i].Aliases = addAliases(models[i].Aliases, models[i].ID, []string{id})
			}
			continue
		}

		var replacement string
		_ = json.Unmarshal(d.DeprecationReplacementModel, &replacement)

		m := Model{
			ID:            key,
			Description:   d.Description,
			ContextWindow: d.MaxContextLength,
			Aliases:       addAliases(nil, key, ids),
			Deprecated:    present(d.Deprecation),
			Replacement:   replacement,
		}
		if d.Capabilities != nil {
			chat, chatKnown := stated(d.Capabilities, "completion_chat")
			tools, toolsKnown := stated(d.Capabilities, "function_calling")
			m.NotForAgents = (chatKnown && !chat) || (toolsKnown && !tools)
			if tools {
				m.Capabilities = append(m.Capabilities, CapabilityTools)
			}
			if v, _ := stated(d.Capabilities, "vision"); v {
				m.Capabilities = append(m.Capabilities, CapabilityVision)
			}
			if r, _ := stated(d.Capabilities, "reasoning"); r {
				m.Capabilities = append(m.Capabilities, CapabilityReasoning)
			}
		}

		for _, id := range ids {
			group[id] = len(models)
		}
		models = append(models, m)
	}
	return models, nil
}

// present reports whether a raw field holds a value other than null.
func present(raw json.RawMessage) bool {
	v := strings.TrimSpace(string(raw))
	return v != "" && v != "null"
}

// stated reads a boolean capability, and whether the provider stated it.
func stated(caps map[string]json.RawMessage, key string) (bool, bool) {
	var v bool
	if raw, ok := caps[key]; !ok || json.Unmarshal(raw, &v) != nil {
		return false, false
	}
	return v, true
}

// joins is the group any of ids already belongs to.
func joins(group map[string]int, ids []string) (int, bool) {
	for _, id := range ids {
		if i, ok := group[id]; ok {
			return i, true
		}
	}
	return 0, false
}

// addAliases appends each of ids to aliases once, leaving out id itself.
func addAliases(aliases []string, id string, ids []string) []string {
	for _, a := range ids {
		if a != id && !slices.Contains(aliases, a) {
			aliases = append(aliases, a)
		}
	}
	return aliases
}

// statusError is a models listing the provider answered with a non-200 status.
type statusError struct {
	code int
	body string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("provider returned status %d: %s", e.code, e.body)
}
