package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	rt "github.com/crusttech/human/server/system/agentic/runtime"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// responsesRequest builds the OpenAI Responses API request body for a call.
//
// Nothing is stored on the provider (store: false), so reasoning is carried
// across turns the stateless way: encrypted reasoning items come back with
// each response and are sent again with the next.
func responsesRequest(c call) map[string]any {
	req := map[string]any{
		"model":  c.model,
		"input":  responsesInput(c),
		"stream": true,
		"store":  false,
	}
	if s := c.fullSystem(); s != "" {
		req["instructions"] = s
	}

	if len(c.tools) > 0 {
		tools := make([]any, 0, len(c.tools))
		for _, t := range c.tools {
			// strict defaults to true here, and a strict schema must close
			// every object and require every property; @Human's tools do not.
			tools = append(tools, map[string]any{
				"type":        "function",
				"name":        t.Name,
				"description": t.Description,
				"parameters":  inputSchema(t),
				"strict":      false,
			})
		}
		req["tools"] = tools
	}

	if c.maxTokens > 0 {
		req["max_output_tokens"] = c.maxTokens
	}
	if c.profile.SendTemperature && c.temperature != nil {
		req["temperature"] = *c.temperature
	}
	if c.profile.Thinking == "reasoning" {
		reasoning := map[string]any{"summary": "auto"}
		if c.profile.Effort != "" {
			reasoning["effort"] = c.profile.Effort
		}
		req["reasoning"] = reasoning
		req["include"] = []any{"reasoning.encrypted_content"}
	}
	if c.profile.Caching == "key" && c.cacheKey != "" {
		req["prompt_cache_key"] = c.cacheKey
	}

	return req
}

// responsesInput turns the stored conversation into Responses input items. An
// assistant turn this model produced goes back as the output items it came as,
// reasoning included; any other is rebuilt from its text and tool calls.
func responsesInput(c call) []any {
	var items []any
	history := withoutNotices(c.history)
	for i, m := range history {
		switch m.Role {
		case roleAssistant:
			if m.Native != nil && m.Native.API == APIOpenAIResponses && m.Native.Model == c.model {
				var native []any
				if json.Unmarshal([]byte(m.Native.Data), &native) == nil && len(native) > 0 {
					items = append(items, native...)
					continue
				}
			}
			if strings.TrimSpace(m.Content) != "" {
				items = append(items, map[string]any{
					"role":    roleAssistant,
					"content": []any{map[string]any{"type": "output_text", "text": m.Content}},
				})
			}
			for _, tc := range m.ToolCalls {
				args := tc.Data
				if args == "" {
					args = "{}"
				}
				items = append(items, map[string]any{
					"type":      "function_call",
					"call_id":   tc.CallID,
					"name":      tc.Name,
					"arguments": args,
				})
			}

		case roleTool:
			for _, r := range m.ToolResults {
				items = append(items, map[string]any{
					"type":    "function_call_output",
					"call_id": r.CallID,
					"output":  toolResultText(r),
				})
			}

		default:
			var content []any
			for _, img := range c.imagesAt(history, i) {
				content = append(content, map[string]any{"type": "input_image", "image_url": img.dataURL()})
			}
			if text := userText(m); strings.TrimSpace(text) != "" {
				content = append(content, map[string]any{"type": "input_text", "text": text})
			}
			if len(content) > 0 {
				items = append(items, map[string]any{"role": roleUser, "content": content})
			}
		}
	}
	return items
}

func streamResponses(ctx context.Context, c call) (*turn, error) {
	headers := map[string]string{"Authorization": "Bearer " + c.apiKey}
	resp, err := postStream(ctx, strings.TrimRight(c.baseURL, "/")+"/responses", headers, responsesRequest(c), c.timeout)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	t := &turn{}
	var final map[string]any

	err = readSSE(resp.Body, func(ev sseEvent) error {
		var data map[string]any
		if err := json.Unmarshal([]byte(ev.Data), &data); err != nil {
			return fmt.Errorf("unreadable stream event: %w", err)
		}
		name := ev.Name
		if name == "" {
			name = str(data["type"])
		}

		switch name {
		case "response.output_text.delta":
			c.delta("text", str(data["delta"]))
		case "response.reasoning_summary_text.delta":
			c.delta("reasoning", str(data["delta"]))
		case "response.completed", "response.incomplete":
			final, _ = data["response"].(map[string]any)
		case "response.failed":
			r, _ := data["response"].(map[string]any)
			e, _ := r["error"].(map[string]any)
			return fmt.Errorf("response failed: %s", str(e["message"]))
		case "error":
			msg := str(data["message"])
			if e, ok := data["error"].(map[string]any); ok && msg == "" {
				msg = str(e["message"])
			}
			return fmt.Errorf("stream error: %s", msg)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if final == nil {
		return nil, fmt.Errorf("the stream ended without a completed response")
	}

	output, _ := final["output"].([]any)
	for _, item := range output {
		it, _ := item.(map[string]any)
		switch it["type"] {
		case "message":
			parts, _ := it["content"].([]any)
			for _, p := range parts {
				pm, _ := p.(map[string]any)
				switch pm["type"] {
				case "output_text":
					t.text += str(pm["text"])
				case "refusal":
					t.text += str(pm["refusal"])
				}
			}
		case "function_call":
			t.toolCalls = append(t.toolCalls, rt.ToolCall{
				ID:   str(it["call_id"]),
				Name: str(it["name"]),
				Args: toolArgs(str(it["arguments"])),
			})
		case "reasoning":
			summary, _ := it["summary"].([]any)
			for _, s := range summary {
				sm, _ := s.(map[string]any)
				t.reasoning = joinNonEmpty([]string{t.reasoning, str(sm["text"])}, "\n\n")
			}
		}
	}

	t.model = str(final["model"])

	if u, _ := final["usage"].(map[string]any); u != nil {
		in, out := num(u["input_tokens"]), num(u["output_tokens"])
		details, _ := u["input_tokens_details"].(map[string]any)
		t.usage = rt.Usage{
			InputTokens:     in,
			OutputTokens:    out,
			CacheReadTokens: num(details["cached_tokens"]),
		}
	}

	if d, _ := final["incomplete_details"].(map[string]any); d != nil {
		t.stop = str(d["reason"])
	}

	raw, _ := json.Marshal(output)
	t.native = &sysTypes.AiConversationNative{API: APIOpenAIResponses, Model: c.model, Data: string(raw)}
	return t, nil
}
