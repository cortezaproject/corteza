package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	rt "github.com/crusttech/human/server/system/agentic/runtime"
)

// chatRequest builds an OpenAI-compatible Chat Completions request body: the
// common ground of Mistral, self-hosted servers and the many APIs that copy
// OpenAI's original shape.
func chatRequest(c call) map[string]any {
	req := map[string]any{
		"model":    c.model,
		"messages": chatMessages(c),
		"stream":   true,
	}
	if c.profile.StreamUsage {
		req["stream_options"] = map[string]any{"include_usage": true}
	}

	if len(c.tools) > 0 {
		tools := make([]any, 0, len(c.tools))
		for _, t := range c.tools {
			tools = append(tools, map[string]any{
				"type": "function",
				"function": map[string]any{
					"name":        t.Name,
					"description": t.Description,
					"parameters":  inputSchema(t),
				},
			})
		}
		req["tools"] = tools
	}

	if c.profile.SendTemperature && c.temperature != nil {
		req["temperature"] = *c.temperature
	}
	if c.maxTokens > 0 {
		req["max_tokens"] = c.maxTokens
	}
	if c.profile.Caching == "key" && c.cacheKey != "" {
		req["prompt_cache_key"] = c.cacheKey
	}
	return req
}

// chatMessages turns the stored conversation into chat messages. User turns in
// a row are joined into one: several compatible servers refuse two user
// messages back to back. An assistant turn with neither text nor tool calls is
// left out, as those servers refuse it too.
func chatMessages(c call) []any {
	var out []any
	if s := c.fullSystem(); s != "" {
		out = append(out, map[string]any{"role": "system", "content": s})
	}

	var pendingUser []string
	flushUser := func() {
		if len(pendingUser) > 0 {
			out = append(out, map[string]any{"role": roleUser, "content": strings.Join(pendingUser, "\n\n")})
			pendingUser = nil
		}
	}

	history := withoutNotices(c.history)
	for i, m := range history {
		switch m.Role {
		case roleAssistant:
			if strings.TrimSpace(m.Content) == "" && len(m.ToolCalls) == 0 {
				continue
			}
			flushUser()
			msg := map[string]any{"role": roleAssistant}
			if m.Content != "" {
				msg["content"] = m.Content
			} else {
				msg["content"] = nil
			}
			if len(m.ToolCalls) > 0 {
				calls := make([]any, 0, len(m.ToolCalls))
				for _, tc := range m.ToolCalls {
					args := tc.Data
					if args == "" {
						args = "{}"
					}
					calls = append(calls, map[string]any{
						"id":   tc.CallID,
						"type": "function",
						"function": map[string]any{
							"name":      tc.Name,
							"arguments": args,
						},
					})
				}
				msg["tool_calls"] = calls
			}
			out = append(out, msg)

		case roleTool:
			flushUser()
			for _, r := range m.ToolResults {
				out = append(out, map[string]any{
					"role":         roleTool,
					"tool_call_id": r.CallID,
					"content":      toolResultText(r),
				})
			}

		default:
			if text := userText(m); strings.TrimSpace(text) != "" {
				pendingUser = append(pendingUser, text)
			}
			// Images need the content as parts, with the text after them.
			if images := c.imagesAt(history, i); len(images) > 0 {
				var parts []any
				for _, img := range images {
					parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]any{"url": img.dataURL()}})
				}
				if len(pendingUser) > 0 {
					parts = append(parts, map[string]any{"type": "text", "text": strings.Join(pendingUser, "\n\n")})
					pendingUser = nil
				}
				out = append(out, map[string]any{"role": roleUser, "content": parts})
			}
		}
	}
	flushUser()
	return out
}

func streamChatCompletions(ctx context.Context, c call) (*turn, error) {
	headers := map[string]string{}
	switch {
	case c.apiKey == "":
	case c.providerKind == "azure":
		headers["api-key"] = c.apiKey
	default:
		headers["Authorization"] = "Bearer " + c.apiKey
	}

	resp, err := postStream(ctx, strings.TrimRight(c.baseURL, "/")+"/chat/completions", headers, chatRequest(c), c.timeout)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	type pendingCall struct {
		id, name string
		args     strings.Builder
	}
	var (
		t     = &turn{}
		text  strings.Builder
		think strings.Builder
		calls = map[int]*pendingCall{}
	)

	err = readSSE(resp.Body, func(ev sseEvent) error {
		var chunk map[string]any
		if err := json.Unmarshal([]byte(ev.Data), &chunk); err != nil {
			return fmt.Errorf("unreadable stream chunk: %w", err)
		}
		if e, ok := chunk["error"].(map[string]any); ok {
			return fmt.Errorf("stream error: %s", str(e["message"]))
		}

		if m := str(chunk["model"]); m != "" {
			t.model = m
		}

		if u, _ := chunk["usage"].(map[string]any); u != nil {
			in, out := num(u["prompt_tokens"]), num(u["completion_tokens"])
			details, _ := u["prompt_tokens_details"].(map[string]any)
			t.usage = rt.Usage{
				InputTokens:     in,
				OutputTokens:    out,
				CacheReadTokens: num(details["cached_tokens"]),
			}
		}

		choices, _ := chunk["choices"].([]any)
		if len(choices) == 0 {
			return nil
		}
		choice, _ := choices[0].(map[string]any)
		if fr := str(choice["finish_reason"]); fr != "" {
			t.stop = fr
		}
		delta, _ := choice["delta"].(map[string]any)
		if delta == nil {
			return nil
		}

		say, thought := chatContent(delta["content"])
		if say != "" {
			text.WriteString(say)
			c.delta("text", say)
		}
		if thought != "" {
			think.WriteString(thought)
			c.delta("reasoning", thought)
		}
		// Reasoning models behind compatible servers stream their thinking
		// under one of these names.
		for _, k := range []string{"reasoning_content", "reasoning"} {
			if s := str(delta[k]); s != "" {
				think.WriteString(s)
				c.delta("reasoning", s)
			}
		}

		tcs, _ := delta["tool_calls"].([]any)
		for pos, raw := range tcs {
			tc, _ := raw.(map[string]any)
			// Some servers send every call whole in one chunk and leave index
			// out; their position stands in for it.
			idx := pos
			if v, ok := tc["index"]; ok {
				idx = num(v)
			}
			pc := calls[idx]
			if pc == nil {
				pc = &pendingCall{}
				calls[idx] = pc
			}
			if id := str(tc["id"]); id != "" {
				pc.id = id
			}
			if fn, _ := tc["function"].(map[string]any); fn != nil {
				if n := str(fn["name"]); n != "" {
					pc.name = n
				}
				switch a := fn["arguments"].(type) {
				case string:
					pc.args.WriteString(a)
				case map[string]any:
					b, _ := json.Marshal(a)
					pc.args.Write(b)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	idxs := make([]int, 0, len(calls))
	for i := range calls {
		idxs = append(idxs, i)
	}
	sort.Ints(idxs)
	for _, i := range idxs {
		pc := calls[i]
		t.toolCalls = append(t.toolCalls, rt.ToolCall{ID: pc.id, Name: pc.name, Args: toolArgs(pc.args.String())})
	}

	t.text = text.String()
	t.reasoning = think.String()
	return t, nil
}

// chatContent reads a streamed content delta: a string, or a list of typed
// parts, the way Mistral streams a reasoning model's output. A text part is
// the answer and a thinking part, itself a list of text parts, is reasoning;
// one chunk may carry both.
func chatContent(v any) (text, thinking string) {
	switch c := v.(type) {
	case string:
		return c, ""
	case []any:
		var t, th strings.Builder
		for _, raw := range c {
			part, _ := raw.(map[string]any)
			switch str(part["type"]) {
			case "text":
				t.WriteString(str(part["text"]))
			case "thinking":
				inner, _ := part["thinking"].([]any)
				for _, r := range inner {
					ip, _ := r.(map[string]any)
					th.WriteString(str(ip["text"]))
				}
			}
		}
		return t.String(), th.String()
	}
	return "", ""
}
