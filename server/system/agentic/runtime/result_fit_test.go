package runtime

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func records(n int) []any {
	out := make([]any, n)
	for i := range out {
		out[i] = map[string]any{"recordID": fmt.Sprint(1000 + i), "values": strings.Repeat("x", 200)}
	}
	return out
}

func splitNote(t *testing.T, out string) (string, string) {
	t.Helper()
	note, body, ok := strings.Cut(out, "\n")
	require.True(t, ok, out)
	return note, body
}

// A list too big for the conversation keeps whole items, says how many of
// how many, how to get the rest, and drops the cursor that would skip them.
func TestFitToolResult_KeepsWholeItemsAndSaysWhatIsMissing(t *testing.T) {
	result := map[string]any{"records": records(300), "nextPageCursor": "abc", "refs": map[string]any{"1": "x"}}
	serialized, _ := json.Marshal(result)

	note, body := splitNote(t, fitToolResult(result, serialized, "compose_record_lookup", 32*1024, true))

	var got map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &got), "the body stays whole JSON")
	kept := len(got["records"].([]any))
	assert.Greater(t, kept, 50)
	assert.Less(t, kept, 300)
	assert.NotContains(t, got, "nextPageCursor")
	assert.Contains(t, got, "refs")
	assert.LessOrEqual(t, len(note)+1+len(body), 32*1024)
	assert.Equal(t, fmt.Sprintf(`[PARTIAL DATA: compose_record_lookup returned 300 items in "records"; only the first %d are below, to fit this conversation. The other %d are not in this result. Call it again with "limit": %d or fewer, or narrow it with a filter.]`, kept, 300-kept, kept), note)
}

func TestFitToolResult_TopLevelListWithoutLimit(t *testing.T) {
	result := records(300)
	serialized, _ := json.Marshal(result)

	note, body := splitNote(t, fitToolResult(result, serialized, "some_tool", 32*1024, false))

	var got []any
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Contains(t, note, "returned 300 items; only the first")
	assert.Contains(t, note, "Call it again for fewer at a time, or narrow it with a filter.")
}

// When every item fits once there is room for a note, nothing is cut and the
// cursor stays.
func TestFitToolResult_NothingLeftOut(t *testing.T) {
	result := map[string]any{"records": records(10), "nextPageCursor": strings.Repeat("c", 1000)}
	serialized, _ := json.Marshal(result)
	out := fitToolResult(result, serialized, "compose_record_lookup", len(serialized)-100, true)
	assert.Equal(t, string(serialized), out)
}

// Without a list to trim the text is cut on a whole character and says so.
func TestFitToolResult_NoListCutsOnACharacter(t *testing.T) {
	text := strings.Repeat("žš", 40*1024)
	serialized, _ := json.Marshal(text)

	note, body := splitNote(t, fitToolResult(text, serialized, "compose_page_lookup", 32*1024, false))
	assert.True(t, utf8.ValidString(body))
	assert.Contains(t, note, "[PARTIAL DATA: compose_page_lookup returned 160 KiB; only the first 31 KiB are below, cut mid-way, so the JSON is incomplete.")
}

func TestResultLimitFor(t *testing.T) {
	assert.Equal(t, 32*1024, resultLimitFor(0))
	assert.Equal(t, 32*1024, resultLimitFor(128000))
	assert.Equal(t, 125000, resultLimitFor(1000000))
}

// The runtime cuts a big result for the model and keeps it whole for people.
func TestRun_BigResultIsCutForTheModel(t *testing.T) {
	big := map[string]any{"records": records(300)}
	mcp := &mockMCP{tools: []Tool{{Name: "test_tool"}}, result: big}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "done"},
	}}
	rt := newRuntime(&mockRegistry{agent: activeAgent()}, llm, mcp)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "list"})
	require.NoError(t, err)
	data := lastToolResult(t, llm.captured[1])
	assert.True(t, strings.HasPrefix(data, `[PARTIAL DATA: test_tool returned 300 items in "records"`), data[:120])
	assert.LessOrEqual(t, len(data), 32*1024)
	assert.Len(t, resp.ToolCalls[0].Result.(map[string]any)["records"], 300)
}
