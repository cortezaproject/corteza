package llm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	rt "github.com/crusttech/human/server/system/agentic/runtime"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// The tool the Messages API searches deferred tools with.
var anthropicToolSearch = map[string]any{
	"type": "tool_search_tool_bm25_20251119",
	"name": "tool_search_tool_bm25",
}

const (
	anthropicFallbackBeta   = "server-side-fallback-2026-07-01"
	anthropicCompactionBeta = "compact-2026-01-12"
)

// anthropicMaxContinuations bounds how often a turn the API paused (a long
// server-side tool) is resumed before it is returned as it stands.
const anthropicMaxContinuations = 3

// anthropicRequest builds the Messages API request body for a call.
func anthropicRequest(c call) map[string]any {
	req := map[string]any{
		"model":      c.model,
		"max_tokens": c.maxTokens,
		"stream":     true,
		"messages":   anthropicMessages(c),
	}

	if c.system != "" {
		block := map[string]any{"type": "text", "text": c.system}
		if c.profile.Caching == "explicit" {
			block["cache_control"] = map[string]any{"type": "ephemeral"}
		}
		system := []any{block}
		if c.systemTail != "" {
			system = append(system, map[string]any{"type": "text", "text": c.systemTail})
		}
		req["system"] = system
	} else if c.systemTail != "" {
		req["system"] = []any{map[string]any{"type": "text", "text": c.systemTail}}
	}

	if tools := anthropicTools(c); len(tools) > 0 {
		req["tools"] = tools
	}

	if c.profile.SendTemperature && c.temperature != nil {
		req["temperature"] = *c.temperature
	}

	if c.profile.Thinking == "adaptive" {
		req["thinking"] = map[string]any{"type": "adaptive", "display": "summarized"}
	}
	if c.profile.Effort != "" {
		req["output_config"] = map[string]any{"effort": c.profile.Effort}
	}
	if c.profile.Fallbacks != "" {
		req["fallbacks"] = c.profile.Fallbacks
	}
	if c.profile.NativeCompaction {
		req["context_management"] = map[string]any{
			"edits": []any{map[string]any{"type": "compact_20260112"}},
		}
	}

	return req
}

// anthropicBetas are the beta features a call's profile uses.
func anthropicBetas(p Profile) string {
	var betas []string
	if p.Fallbacks != "" {
		betas = append(betas, anthropicFallbackBeta)
	}
	if p.NativeCompaction {
		betas = append(betas, anthropicCompactionBeta)
	}
	return strings.Join(betas, ",")
}

func anthropicTools(c call) []any {
	var (
		out      []any
		deferred bool
	)
	for _, t := range c.tools {
		def := map[string]any{
			"name":         t.Name,
			"description":  t.Description,
			"input_schema": inputSchema(t),
		}
		if t.Deferred && c.profile.NativeToolSearch {
			def["defer_loading"] = true
			deferred = true
		}
		out = append(out, def)
	}
	// The first breakpoint caches the tool definitions, which every
	// conversation of the agent shares, on the last one sent in full.
	if c.profile.Caching == "explicit" {
		for i := len(out) - 1; i >= 0; i-- {
			if def := out[i].(map[string]any); def["defer_loading"] == nil {
				def["cache_control"] = map[string]any{"type": "ephemeral"}
				break
			}
		}
	}
	if deferred {
		out = append(out, anthropicToolSearch)
	}
	return out
}

// anthropicMessages turns the stored conversation into Messages API turns.
//
// An assistant turn this API produced is sent back exactly as it came, thinking
// and server tool blocks included: the API checks thinking blocks against what
// it issued, and a rebuilt turn would also change the cached prefix. Turns of
// the same role in a row are merged, so a context message and the question it
// qualifies, or the results of parallel tool calls, arrive as one message.
func anthropicMessages(c call) []any {
	type msg struct {
		role   string
		blocks []any
	}
	var msgs []msg

	add := func(role string, blocks ...any) {
		if len(blocks) == 0 {
			return
		}
		if n := len(msgs); n > 0 && msgs[n-1].role == role {
			msgs[n-1].blocks = append(msgs[n-1].blocks, blocks...)
			return
		}
		msgs = append(msgs, msg{role: role, blocks: blocks})
	}

	searching := false
	for _, t := range c.tools {
		if t.Deferred && c.profile.NativeToolSearch {
			searching = true
		}
	}

	history := withoutNotices(c.history)
	for i, m := range history {
		switch m.Role {
		case roleAssistant:
			if m.Native != nil && m.Native.API == APIAnthropicMessages {
				var blocks []any
				if json.Unmarshal([]byte(m.Native.Data), &blocks) == nil {
					if kept := replayable(blocks, searching, c.profile.NativeCompaction); len(kept) > 0 {
						add(roleAssistant, kept...)
						continue
					}
				}
			}
			var blocks []any
			if strings.TrimSpace(m.Content) != "" {
				blocks = append(blocks, map[string]any{"type": "text", "text": m.Content})
			}
			for _, tc := range m.ToolCalls {
				blocks = append(blocks, map[string]any{
					"type":  "tool_use",
					"id":    tc.CallID,
					"name":  tc.Name,
					"input": toolArgs(tc.Data),
				})
			}
			add(roleAssistant, blocks...)

		case roleTool:
			var blocks []any
			for _, r := range m.ToolResults {
				b := map[string]any{
					"type":        "tool_result",
					"tool_use_id": r.CallID,
					"content":     toolResultText(r),
				}
				if r.Error != "" {
					b["is_error"] = true
				}
				blocks = append(blocks, b)
			}
			add(roleUser, blocks...)

		default:
			var blocks []any
			for _, img := range c.imagesAt(history, i) {
				blocks = append(blocks, map[string]any{
					"type": "image",
					"source": map[string]any{
						"type":       "base64",
						"media_type": img.MediaType,
						"data":       base64.StdEncoding.EncodeToString(img.Data),
					},
				})
			}
			if text := userText(m); strings.TrimSpace(text) != "" {
				blocks = append(blocks, map[string]any{"type": "text", "text": text})
			}
			add(roleUser, blocks...)
		}
	}

	out := make([]any, len(msgs))
	for i, m := range msgs {
		out[i] = map[string]any{"role": m.role, "content": m.blocks}
	}

	// The last breakpoint caches the conversation so far, so the next model
	// turn — after a tool call, or the person's next message — reads it back
	// instead of paying for it again.
	if c.profile.Caching == "explicit" && len(msgs) > 0 {
		last := msgs[len(msgs)-1].blocks
		if b, ok := last[len(last)-1].(map[string]any); ok && cacheableBlock(b) {
			b["cache_control"] = map[string]any{"type": "ephemeral"}
		}
	}

	return out
}

// replayable is what of a stored turn this request can take back. Tool search
// and compaction blocks belong to features the request has to switch on; sent
// to one that does not — the agent moved to an older model, or holds few
// enough tools that none are deferred — they are refused, so they are left out.
func replayable(blocks []any, searching, compacting bool) []any {
	out := make([]any, 0, len(blocks))
	for _, raw := range blocks {
		b, _ := raw.(map[string]any)
		switch str(b["type"]) {
		case "server_tool_use":
			if !searching && strings.HasPrefix(str(b["name"]), "tool_search") {
				continue
			}
		case "tool_search_tool_result":
			if !searching {
				continue
			}
		case "compaction":
			if !compacting {
				continue
			}
		}
		out = append(out, raw)
	}
	return out
}

func cacheableBlock(b map[string]any) bool {
	switch b["type"] {
	case "thinking", "redacted_thinking":
		return false
	}
	return true
}

func streamAnthropic(ctx context.Context, c call) (*turn, error) {
	var (
		blocks []map[string]any
		t      = &turn{}
	)

	for i := 0; i <= anthropicMaxContinuations; i++ {
		req := anthropicRequest(c)
		if len(blocks) > 0 {
			// Resuming a paused turn: what the model has said so far goes back
			// as the start of its answer.
			msgs := req["messages"].([]any)
			req["messages"] = append(msgs, map[string]any{"role": roleAssistant, "content": toAnySlice(blocks)})
		}

		part, err := anthropicRoundTrip(ctx, c, req, t)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, part...)

		if t.stop != "pause_turn" {
			break
		}
	}

	if t.stop == "pause_turn" {
		blocks = answeredOnly(blocks)
	}

	for _, b := range blocks {
		switch b["type"] {
		case "text":
			t.text += str(b["text"])
		case "thinking":
			t.reasoning += str(b["thinking"])
		case "tool_use":
			args, _ := b["input"].(map[string]any)
			if args == nil {
				args = map[string]any{}
			}
			t.toolCalls = append(t.toolCalls, rt.ToolCall{ID: str(b["id"]), Name: str(b["name"]), Args: args})
		}
	}

	if t.stop == "refusal" && strings.TrimSpace(t.text) == "" {
		t.text = "The model declined to answer this request."
	}

	raw, _ := json.Marshal(blocks)
	t.native = &sysTypes.AiConversationNative{API: APIAnthropicMessages, Model: c.model, Data: string(raw)}
	return t, nil
}

// answeredOnly leaves out every server tool call no later block answers. A
// turn still paused at the continuation limit can end in one, and a stored
// call without its result is refused when the conversation is sent again.
func answeredOnly(blocks []map[string]any) []map[string]any {
	answered := map[string]bool{}
	for _, b := range blocks {
		if id := str(b["tool_use_id"]); id != "" {
			answered[id] = true
		}
	}

	out := make([]map[string]any, 0, len(blocks))
	for _, b := range blocks {
		if str(b["type"]) == "server_tool_use" && !answered[str(b["id"])] {
			continue
		}
		out = append(out, b)
	}
	return out
}

// anthropicRoundTrip sends one request and assembles the content blocks the
// stream delivers, adding its usage to t.
func anthropicRoundTrip(ctx context.Context, c call, req map[string]any, t *turn) ([]map[string]any, error) {
	headers := map[string]string{
		"x-api-key":         c.apiKey,
		"anthropic-version": c.anthropicVersion,
	}
	if betas := anthropicBetas(c.profile); betas != "" {
		headers["anthropic-beta"] = betas
	}

	resp, err := postStream(ctx, strings.TrimRight(c.baseURL, "/")+"/v1/messages", headers, req, c.timeout)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var (
		blocks  []map[string]any
		partial = map[int]*strings.Builder{}
	)

	block := func(i int) map[string]any {
		if i >= 0 && i < len(blocks) {
			return blocks[i]
		}
		return nil
	}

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
		case "message_start":
			msg, _ := data["message"].(map[string]any)
			t.model = str(msg["model"])
			u, _ := msg["usage"].(map[string]any)
			in, read, write := num(u["input_tokens"]), num(u["cache_read_input_tokens"]), num(u["cache_creation_input_tokens"])
			t.usage.InputTokens += in + read + write
			t.usage.CacheReadTokens += read
			t.usage.CacheWriteTokens += write

		case "content_block_start":
			idx := int(num(data["index"]))
			b, _ := data["content_block"].(map[string]any)
			if b == nil {
				b = map[string]any{}
			}
			for len(blocks) <= idx {
				blocks = append(blocks, nil)
			}
			blocks[idx] = b

		case "content_block_delta":
			idx := int(num(data["index"]))
			b := block(idx)
			d, _ := data["delta"].(map[string]any)
			if b == nil || d == nil {
				return nil
			}
			switch d["type"] {
			case "text_delta":
				s := str(d["text"])
				b["text"] = str(b["text"]) + s
				c.delta("text", s)
			case "thinking_delta":
				s := str(d["thinking"])
				b["thinking"] = str(b["thinking"]) + s
				c.delta("reasoning", s)
			case "signature_delta":
				b["signature"] = str(b["signature"]) + str(d["signature"])
			case "input_json_delta":
				if partial[idx] == nil {
					partial[idx] = &strings.Builder{}
				}
				partial[idx].WriteString(str(d["partial_json"]))
			}

		case "content_block_stop":
			idx := int(num(data["index"]))
			if b := block(idx); b != nil && partial[idx] != nil && partial[idx].Len() > 0 {
				if input, err := decodeArgs(partial[idx].String()); err == nil {
					b["input"] = input
				}
			}

		case "message_delta":
			if d, _ := data["delta"].(map[string]any); d != nil {
				if s := str(d["stop_reason"]); s != "" {
					t.stop = s
				}
			}
			if u, _ := data["usage"].(map[string]any); u != nil {
				t.usage.OutputTokens += num(u["output_tokens"])
			}

		case "error":
			e, _ := data["error"].(map[string]any)
			return fmt.Errorf("%s: %s", str(e["type"]), str(e["message"]))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	out := blocks[:0]
	for _, b := range blocks {
		if b != nil {
			out = append(out, b)
		}
	}
	return out, nil
}

func toAnySlice(mm []map[string]any) []any {
	out := make([]any, len(mm))
	for i, m := range mm {
		out[i] = m
	}
	return out
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func num(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	}
	return 0
}
