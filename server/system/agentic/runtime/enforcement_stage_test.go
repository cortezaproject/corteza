package runtime

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// staged is an enforcement of one stage and kind.
func staged(id uint64, stage, kind, action string, meta types.ProjectRuntimeEnforcementMeta) *types.ProjectRuntimeEnforcement {
	return &types.ProjectRuntimeEnforcement{
		ID:       id,
		Title:    "Checked turns",
		Status:   types.RuntimeEnforcementActive,
		Stage:    stage,
		Kind:     kind,
		Action:   action,
		Matching: types.RuntimeEnforcementStem,
		Meta:     meta,
	}
}

type fakeClassifier struct {
	unsafe bool
	cats   []string
	err    error
	asked  []string
}

func (f *fakeClassifier) Classify(_ context.Context, _ uint64, text string) (bool, []string, error) {
	f.asked = append(f.asked, text)
	return f.unsafe, f.cats, f.err
}

// seen is everything the model was sent, across every call.
func seen(llm *mockLLM) string {
	var b strings.Builder
	for _, h := range llm.captured {
		for _, m := range h {
			b.WriteString(m.Content)
			for _, r := range m.ToolResults {
				b.WriteString(r.Data)
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func stored(s *historyStore) string {
	var b strings.Builder
	for _, m := range s.conv.Messages {
		b.WriteString(m.Content)
		for _, r := range m.ToolResults {
			b.WriteString(r.Data)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func TestDetectors(t *testing.T) {
	cases := []struct {
		detector, text string
		hit            bool
	}{
		{"card", "pay with 4111 1111 1111 1111 today", true},
		{"card", "pay with 4111-1111-1111-1111 today", true},
		{"card", "pay with 4111 1111 1111 1112 today", false},
		{"card", "order 1234567890123", false},
		{"iban", "send it to GB82 WEST 1234 5698 7654 32 please", true},
		{"iban", "send it to GB82WEST12345698765432", true},
		{"iban", "send it to GB83 WEST 1234 5698 7654 32 please", false},
		{"email", "write to ana.novak+crm@example.co.uk", true},
		{"email", "no address here @ all", false},
		{"phone", "call +386 41 123 456", true},
		{"phone", "call (01) 234-5678", true},
		{"phone", "the total is 12345678", false},
		{"phone", "invoice 2026-10-27", false},
	}
	for _, c := range cases {
		t.Run(c.detector+" "+c.text, func(t *testing.T) {
			assert.Equal(t, c.hit, len(detectors[c.detector].find(c.text)) > 0)
		})
	}
}

func TestMask(t *testing.T) {
	assert.Equal(t, "a [redacted] c", mask("a bbb c", []span{{2, 5}}))
	assert.Equal(t, "[redacted] end", mask("abc def end", []span{{0, 3}, {2, 7}}))
	assert.Equal(t, "x", mask("x", nil))
}

// A blocked input ends the turn before the model is asked, and the
// conversation keeps a placeholder, never the message.
func TestRun_InputBlockNeverAsksTheModel(t *testing.T) {
	store := &historyStore{}
	llm := &mockLLM{responses: []LLMResponse{{Text: "sure"}}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(3, types.RuntimeEnforcementStageInput, types.RuntimeEnforcementKindTerms, types.RuntimeEnforcementBlock,
			types.ProjectRuntimeEnforcementMeta{Terms: []string{"password"}}),
	}}
	rt := enforcedRuntime(llm, store, enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "my password is hunter2"})
	require.NoError(t, err)
	assert.Equal(t, noticeText(t, noticeInput), resp.Output)
	assert.Empty(t, llm.captured, "the model was asked")
	assert.NotContains(t, stored(store), "hunter2")
	assert.Contains(t, stored(store), withheldInput)
	for _, m := range store.conv.Messages {
		assert.NotNil(t, m.CreatedAt, "the withheld turn's %s message has a time", m.Role)
	}

	require.Len(t, enf.hits, 1)
	assert.Equal(t, types.RuntimeEnforcementStageInput, enf.hits[0].Stage)
	assert.Equal(t, enforcementBlocked, enf.hits[0].Outcome)
}

// A redacted input is what both the model and the conversation get.
func TestRun_InputRedactMasksWhatTheModelAndHistorySee(t *testing.T) {
	store := &historyStore{}
	llm := &mockLLM{responses: []LLMResponse{{Text: "noted"}}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(4, types.RuntimeEnforcementStageInput, types.RuntimeEnforcementKindPII, types.RuntimeEnforcementRedact,
			types.ProjectRuntimeEnforcementMeta{Detectors: []string{"card"}}),
	}}
	rt := enforcedRuntime(llm, store, enf)

	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "charge card 4111 1111 1111 1111 please"})
	require.NoError(t, err)
	assert.NotContains(t, seen(llm), "4111")
	assert.Contains(t, seen(llm), "charge card "+redactedMark+" please")
	assert.NotContains(t, stored(store), "4111")

	require.Len(t, enf.hits, 1)
	assert.Equal(t, enforcementRedacted, enf.hits[0].Outcome)
	assert.Equal(t, []string{"card"}, enf.hits[0].Terms)
}

// A blocked tool call never runs; the model is told it was refused.
func TestRun_ToolCallBlockRefusesTheCall(t *testing.T) {
	store := &historyStore{}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{"query": "DROP TABLE users"}}}},
		{Text: "I could not do that."},
	}}
	mcp := &mockMCP{result: "ok"}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(5, types.RuntimeEnforcementStageToolCall, types.RuntimeEnforcementKindRegex, types.RuntimeEnforcementBlock,
			types.ProjectRuntimeEnforcementMeta{Patterns: []string{`(?i)\bdrop\s+table\b`}}),
	}}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, mcp, store)
	rt.SetEnforcements(enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "clean up"})
	require.NoError(t, err)
	assert.Empty(t, mcp.executed, "the blocked call ran")
	require.Len(t, resp.ToolCalls, 1)
	assert.Contains(t, resp.ToolCalls[0].Error, "Refused by runtime enforcement")
	require.Len(t, enf.hits, 1)
	assert.Equal(t, types.RuntimeEnforcementStageToolCall, enf.hits[0].Stage)
}

// What a tool returns is redacted before the model reads it.
func TestRun_ToolResultRedactBeforeTheModelReads(t *testing.T) {
	store := &historyStore{}
	llm := &mockLLM{responses: []LLMResponse{
		{ToolCalls: []ToolCall{{ID: "1", Name: "test_tool", Args: map[string]any{}}}},
		{Text: "Found the contact."},
	}}
	mcp := &mockMCP{result: map[string]any{"name": "Ana", "email": "ana@example.com"}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(6, types.RuntimeEnforcementStageToolResult, types.RuntimeEnforcementKindPII, types.RuntimeEnforcementRedact,
			types.ProjectRuntimeEnforcementMeta{Detectors: []string{"email"}}),
	}}
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, mcp, store)
	rt.SetEnforcements(enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "find Ana"})
	require.NoError(t, err)
	require.Len(t, mcp.executed, 1)
	assert.NotContains(t, seen(llm), "ana@example.com")
	assert.Contains(t, seen(llm), redactedMark)
	assert.NotContains(t, stored(store), "ana@example.com")
	require.Len(t, resp.ToolCalls, 1)
	assert.NotContains(t, resp.ToolCalls[0].Result, "ana@example.com")
}

// A redacted reply keeps the rest of what the agent said.
func TestRun_OutputRedactMasksTheMatch(t *testing.T) {
	store := &historyStore{}
	llm := &mockLLM{responses: []LLMResponse{{
		Text:   "Her IBAN is GB82 WEST 1234 5698 7654 32.",
		Native: &types.AiConversationNative{API: "x", Data: "Her IBAN is GB82 WEST 1234 5698 7654 32."},
	}}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(7, types.RuntimeEnforcementStageOutput, types.RuntimeEnforcementKindPII, types.RuntimeEnforcementRedact,
			types.ProjectRuntimeEnforcementMeta{Detectors: []string{"iban"}}),
	}}
	rt := enforcedRuntime(llm, store, enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "her IBAN?"})
	require.NoError(t, err)
	assert.Equal(t, "Her IBAN is "+redactedMark+".", resp.Output)
	for _, m := range store.conv.Messages {
		assert.NotContains(t, m.Content, "WEST")
		if m.Native != nil {
			assert.NotContains(t, m.Native.Data, "WEST", "the provider's record of the unredacted reply was stored")
		}
	}
}

// A flag only records; the reply goes through as it was.
func TestRun_FlagOnlyRecords(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{{Text: "Refunds take five days."}}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(8, types.RuntimeEnforcementStageOutput, types.RuntimeEnforcementKindTerms, types.RuntimeEnforcementFlag,
			types.ProjectRuntimeEnforcementMeta{Terms: []string{"refund"}}),
	}}
	rt := enforcedRuntime(llm, &historyStore{}, enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "refunds?"})
	require.NoError(t, err)
	assert.Equal(t, "Refunds take five days.", resp.Output)
	require.Len(t, enf.hits, 1)
	assert.Equal(t, enforcementFlagged, enf.hits[0].Outcome)
}

// A block classifier that cannot be asked blocks; a flag one lets the turn
// through.
func TestRun_ClassifierFailsClosedOnlyWhenItBlocks(t *testing.T) {
	down := &fakeClassifier{err: errors.New("connection refused")}
	meta := types.ProjectRuntimeEnforcementMeta{ClassifierProviderID: 77}

	llm := &mockLLM{responses: []LLMResponse{{Text: "hello"}}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(9, types.RuntimeEnforcementStageInput, types.RuntimeEnforcementKindClassifier, types.RuntimeEnforcementBlock, meta),
	}}
	rt := enforcedRuntime(llm, &historyStore{}, enf)
	rt.SetClassifier(down)
	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, noticeText(t, noticeInput), resp.Output)
	assert.Empty(t, llm.captured)
	require.Len(t, enf.hits, 1)
	assert.Equal(t, []string{classifierUnavailable}, enf.hits[0].Terms)

	llm = &mockLLM{responses: []LLMResponse{{Text: "hello"}}}
	enf = &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(10, types.RuntimeEnforcementStageInput, types.RuntimeEnforcementKindClassifier, types.RuntimeEnforcementFlag, meta),
	}}
	rt = enforcedRuntime(llm, &historyStore{}, enf)
	rt.SetClassifier(down)
	resp, err = rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "hello", resp.Output)
	assert.Empty(t, enf.hits)
}

// Only the categories listed on the enforcement count.
func TestRun_ClassifierCountsItsCategories(t *testing.T) {
	cls := &fakeClassifier{unsafe: true, cats: []string{"privacy"}}
	llm := &mockLLM{responses: []LLMResponse{{Text: "hello"}}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(11, types.RuntimeEnforcementStageInput, types.RuntimeEnforcementKindClassifier, types.RuntimeEnforcementBlock,
			types.ProjectRuntimeEnforcementMeta{ClassifierProviderID: 77, ClassifierCategories: []string{"hate"}}),
	}}
	rt := enforcedRuntime(llm, &historyStore{}, enf)
	rt.SetClassifier(cls)
	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi"})
	require.NoError(t, err)
	assert.Equal(t, "hello", resp.Output)
	assert.Equal(t, []string{"hi"}, cls.asked)
}

// Enforcements that never read the reply leave the stream alone.
func TestRun_InputOnlyEnforcementKeepsTheStream(t *testing.T) {
	llm := &streamingLLM{chunks: []string{"Hello ", "there."}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		staged(12, types.RuntimeEnforcementStageInput, types.RuntimeEnforcementKindTerms, types.RuntimeEnforcementBlock,
			types.ProjectRuntimeEnforcementMeta{Terms: []string{"password"}}),
	}}
	rt := newRuntime(&mockRegistry{agent: &types.Agent{ID: 42, Status: "active"}}, llm, &mockMCP{})
	rt.SetEnforcements(enf)

	var streamed strings.Builder
	_, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", OnDelta: func(d Delta) { streamed.WriteString(d.Text) }})
	require.NoError(t, err)
	assert.Equal(t, "Hello there.", streamed.String())
}
