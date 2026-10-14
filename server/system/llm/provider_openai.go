package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	pkgHttp "github.com/crusttech/human/server/pkg/http"
	sysTypes "github.com/crusttech/human/server/system/types"
)

type (
	openaiRequest struct {
		Model       string          `json:"model"`
		Messages    []openaiMessage `json:"messages"`
		Tools       []openaiTool    `json:"tools,omitempty"`
		Temperature *float64        `json:"temperature,omitempty"`
		MaxTokens   *int            `json:"max_tokens,omitempty"`
	}

	openaiMessage struct {
		Role       string           `json:"role"`
		Content    *string          `json:"content"`
		ToolCalls  []openaiToolCall `json:"tool_calls,omitempty"`
		ToolCallID string           `json:"tool_call_id,omitempty"`
	}

	openaiToolCall struct {
		ID       string             `json:"id"`
		Type     string             `json:"type"`
		Function openaiToolCallFunc `json:"function"`
	}

	openaiToolCallFunc struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	}

	openaiTool struct {
		Type     string             `json:"type"`
		Function openaiToolFunction `json:"function"`
	}

	openaiToolFunction struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Parameters  any    `json:"parameters"`
	}

	openaiResponse struct {
		Choices []openaiChoice `json:"choices"`
		Usage   openaiUsage    `json:"usage"`
	}

	openaiChoice struct {
		Message      openaiMessage `json:"message"`
		FinishReason string        `json:"finish_reason"`
	}

	openaiUsage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	}
)

func promptOpenAI(ctx context.Context, provider *sysTypes.LlmProvider, cred *sysTypes.Credential, model string, temperature *float64, outputTokens int, messages []Message, tools []Tool) (*Response, error) {
	if model == "" {
		model = provider.Config.Model
	}

	req := openaiRequest{
		Model:    model,
		Messages: toOpenAIMessages(messages),
	}

	if len(tools) > 0 {
		req.Tools = toOpenAITools(tools)
	}

	if temperature != nil {
		req.Temperature = temperature
	}

	if outputTokens > 0 {
		req.MaxTokens = &outputTokens
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := provider.Config.PromptURL + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	apiKey := cred.Credentials
	switch provider.Provider {
	case "azure":
		httpReq.Header.Set("api-key", apiKey)
	default:
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}

	timeout := 5 * time.Minute
	if provider.Config.Timeout != "" {
		if d, err := time.ParseDuration(provider.Config.Timeout); err == nil {
			timeout = d
		}
	}

	httpResp, err := pkgHttp.RestrictedClientWithTimeout(timeout).Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if httpResp.StatusCode != http.StatusOK {
		var errResp struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
			Message string `json:"message"` // some providers put message at top level
		}
		if json.Unmarshal(respBody, &errResp) == nil {
			if errResp.Error.Message != "" {
				return nil, fmt.Errorf("%s (HTTP %d)", errResp.Error.Message, httpResp.StatusCode)
			}
			if errResp.Message != "" {
				return nil, fmt.Errorf("%s (HTTP %d)", errResp.Message, httpResp.StatusCode)
			}
		}
		return nil, fmt.Errorf("HTTP %d: %s", httpResp.StatusCode, string(respBody))
	}

	var oaiResp openaiResponse
	if err := json.Unmarshal(respBody, &oaiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(oaiResp.Choices) == 0 {
		return nil, fmt.Errorf("LLM returned no choices")
	}

	choice := oaiResp.Choices[0]
	return &Response{
		Message:      fromOpenAIMessage(choice.Message),
		FinishReason: choice.FinishReason,
		Usage: Usage{
			PromptTokens:     oaiResp.Usage.PromptTokens,
			CompletionTokens: oaiResp.Usage.CompletionTokens,
			TotalTokens:      oaiResp.Usage.TotalTokens,
		},
	}, nil
}

func fetchOpenAIModels(ctx context.Context, provider *sysTypes.LlmProvider, cred *sysTypes.Credential) ([]string, error) {
	url := provider.Config.PromptURL + "/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	switch provider.Provider {
	case "azure":
		req.Header.Set("api-key", cred.Credentials)
	default:
		req.Header.Set("Authorization", "Bearer "+cred.Credentials)
	}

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
		return nil, fmt.Errorf("provider returned status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse models response: %w", err)
	}

	models := make([]string, len(result.Data))
	for i, m := range result.Data {
		models[i] = m.ID
	}
	return models, nil
}

func toOpenAIMessages(messages []Message) []openaiMessage {
	out := make([]openaiMessage, len(messages))
	for i, m := range messages {
		msg := openaiMessage{
			Role:       m.Role,
			ToolCallID: m.ToolCallID,
		}

		c := m.Content
		msg.Content = &c

		if len(m.ToolCalls) > 0 {
			msg.ToolCalls = make([]openaiToolCall, len(m.ToolCalls))
			for j, tc := range m.ToolCalls {
				argsJSON, _ := json.Marshal(tc.Arguments)
				msg.ToolCalls[j] = openaiToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: openaiToolCallFunc{
						Name:      tc.Name,
						Arguments: string(argsJSON),
					},
				}
			}
		}

		out[i] = msg
	}
	return out
}

func toOpenAITools(tools []Tool) []openaiTool {
	out := make([]openaiTool, len(tools))
	for i, t := range tools {
		out[i] = openaiTool{
			Type: "function",
			Function: openaiToolFunction{
				Name:        t.Function.Name,
				Description: t.Function.Description,
				Parameters:  t.Function.Parameters,
			},
		}
	}
	return out
}

func fromOpenAIMessage(msg openaiMessage) Message {
	m := Message{
		Role: msg.Role,
	}

	if msg.Content != nil {
		m.Content = *msg.Content
	}

	if len(msg.ToolCalls) > 0 {
		m.ToolCalls = make([]ToolCall, len(msg.ToolCalls))
		for i, tc := range msg.ToolCalls {
			var args map[string]any
			_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)

			m.ToolCalls[i] = ToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: args,
			}
		}
	}

	return m
}
