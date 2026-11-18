package runtime

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

const repoLocale = "../../../../locale"

// The runtime's user-facing texts come from the server's English bundle.
func TestMain(m *testing.M) {
	svc, err := locale.Service(zap.NewNop(), options.LocaleOpt{Path: repoLocale, Languages: "en"})
	if err != nil {
		panic(err)
	}
	locale.SetGlobal(svc)
	os.Exit(m.Run())
}

// noticeText is a built-in notice as the user reads it, never its key.
func noticeText(t *testing.T, key string) string {
	t.Helper()
	text := locale.Global().T(testCtx(), "system", key)
	require.NotEqual(t, key, text, "no English text for the notice")
	return text
}

// The built-in notices are the fallbacks the Runtime Enforcement panel
// previews; the two bundles hold them in step.
func TestEnforcementNoticesMatchThePanelPreview(t *testing.T) {
	read := func(path string, into any) {
		raw, err := os.ReadFile(repoLocale + "/en/" + path)
		require.NoError(t, err)
		require.NoError(t, yaml.Unmarshal(raw, into))
	}
	var server struct {
		Notice struct{ Block, Input, Rephrase, Revealed string }
	}
	read("human-server/system/project-runtime-enforcement.yaml", &server)
	var webapp struct {
		Console struct {
			RuntimeEnforcement struct {
				Message struct {
					Fallback struct{ Block, Input, Rephrase string }
					Revealed string
				}
			} `yaml:"runtimeEnforcement"`
		}
	}
	read("human-webapp/project.yaml", &webapp)

	preview := webapp.Console.RuntimeEnforcement.Message
	require.NotEmpty(t, preview.Fallback.Block)
	assert.Equal(t, preview.Fallback.Block, server.Notice.Block)
	assert.Equal(t, preview.Fallback.Rephrase, server.Notice.Rephrase)
	require.NotEmpty(t, preview.Fallback.Input)
	assert.Equal(t, preview.Fallback.Input, server.Notice.Input)
	assert.Equal(t, strings.ReplaceAll(preview.Revealed, "{term}", "{{term}}"), server.Notice.Revealed)
}

// fakeEnforcements answers Active with the set, filtered the way the service
// filters it, and keeps every hit.
type fakeEnforcements struct {
	set  types.ProjectRuntimeEnforcementSet
	hits []EnforcementHit
	// the chatbot the last Active call was asked about
	chatbotID uint64
}

func (f *fakeEnforcements) Active(_ context.Context, _ *types.Agent, chatbotID uint64) (types.ProjectRuntimeEnforcementSet, error) {
	f.chatbotID = chatbotID
	var out types.ProjectRuntimeEnforcementSet
	for _, e := range f.set {
		if e.Status == types.RuntimeEnforcementActive {
			out = append(out, e)
		}
	}
	return out, nil
}

func (f *fakeEnforcements) Triggered(_ context.Context, hit EnforcementHit) {
	f.hits = append(f.hits, hit)
}

func enforcement(id uint64, action, matching string, terms ...string) *types.ProjectRuntimeEnforcement {
	return &types.ProjectRuntimeEnforcement{
		ID:       id,
		Title:    "Personal data in agent replies",
		Status:   types.RuntimeEnforcementActive,
		Action:   action,
		Matching: matching,
		Meta:     types.ProjectRuntimeEnforcementMeta{Terms: terms},
	}
}

func enforcedRuntime(llm LLMClient, store ConversationStore, enf *fakeEnforcements) *runtime {
	rt := newRuntimeWithStore(&mockRegistry{agent: activeAgent()}, llm, &mockMCP{result: "ok"}, store)
	rt.SetEnforcements(enf)
	return rt
}

func TestStem(t *testing.T) {
	for _, c := range [][2]string{
		{"addresses", "address"}, {"address", "address"},
		{"numbers", "number"}, {"ponies", "poni"}, {"pony", "poni"},
		{"advised", "advis"}, {"advising", "advis"}, {"advise", "advis"},
		{"stopped", "stop"}, {"stopping", "stop"}, {"stop", "stop"},
		{"dated", "date"}, {"dates", "date"}, {"date", "date"},
		{"agreed", "agre"}, {"feed", "feed"},
		{"sued", "su"}, {"is", "is"},
	} {
		assert.Equal(t, c[1], stem(c[0]), c[0])
	}
}

func TestEnforcerScreen(t *testing.T) {
	cases := []struct {
		name     string
		matching string
		term     string
		text     string
		hit      bool
	}{
		{"exact phrase", "exact", "date of birth", "Her date of birth is on file.", true},
		{"exact ignores case", "exact", "Date of Birth", "her DATE OF BIRTH", true},
		{"exact spans a hyphen", "exact", "date of birth", "the date-of-birth field", true},
		{"exact needs the form as written", "exact", "date of birth", "dates of birth", false},
		{"exact keeps word boundaries", "exact", "sue", "pursue the matter", false},
		{"stem catches a plural", "stem", "home address", "their home addresses are listed", true},
		{"stem catches a tense", "stem", "prescribe", "we prescribed it", true},
		{"stem keeps different words apart", "stem", "legal advice", "legal advising", false},
		{"stem keeps word boundaries", "stem", "sue", "pursue the matter", false},
		{"stem needs every word in order", "stem", "home address", "address of the home", false},
		{"punctuation is not a word", "stem", "100% accurate", "It is 100 % accurate.", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rt := Runtime(nil, nil, nil, nil, nil, nil, nil, nil)
			rt.SetEnforcements(&fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{enforcement(1, "block", c.matching, c.term)}})
			e, err := rt.loadEnforcer(context.Background(), activeAgent(), 0, 9)
			require.NoError(t, err)
			require.NotNil(t, e)
			hits := e.check(context.Background(), types.RuntimeEnforcementStageOutput, c.text)
			if c.hit {
				require.Len(t, hits, 1)
				assert.Equal(t, []string{c.term}, hits[0].terms)
			} else {
				assert.Empty(t, hits)
			}
		})
	}
}

// Only an active enforcement with terms checks the run; without one the
// run streams as before.
func TestLoadEnforcer_NothingToCheck(t *testing.T) {
	rt := Runtime(nil, nil, nil, nil, nil, nil, nil, nil)
	e, err := rt.loadEnforcer(context.Background(), activeAgent(), 0, 9)
	require.NoError(t, err)
	assert.Nil(t, e)

	draft := enforcement(1, "block", "stem", "secret")
	draft.Status = types.RuntimeEnforcementDraft
	rt.SetEnforcements(&fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{draft, enforcement(2, "block", "stem")}})
	e, err = rt.loadEnforcer(context.Background(), activeAgent(), 0, 9)
	require.NoError(t, err)
	assert.Nil(t, e)
}

func TestRun_EnforcementBlocksTheReply(t *testing.T) {
	store := &historyStore{}
	llm := &mockLLM{responses: []LLMResponse{{
		Text:      "Her date of birth is 1 May 1980.",
		Native:    &types.AiConversationNative{API: "x", Data: "Her date of birth is 1 May 1980."},
		Reasoning: "the date of birth is in the record",
	}}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{enforcement(7, "block", "stem", "date of birth")}}
	rt := enforcedRuntime(llm, store, enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "when was she born?"})
	require.NoError(t, err)
	assert.Equal(t, noticeText(t, noticeBlock), resp.Output)
	assert.Empty(t, resp.Thinking)

	for _, m := range store.conv.Messages {
		assert.NotContains(t, m.Content, "1 May 1980", "the withheld reply was stored")
		assert.NotContains(t, m.Thinking, "date of birth", "the withheld reasoning was stored")
		if m.Native != nil {
			assert.NotContains(t, m.Native.Data, "1 May 1980", "the provider's record of the withheld reply was stored")
		}
	}
	last := store.conv.Messages[len(store.conv.Messages)-1]
	assert.Equal(t, "assistant", last.Role)
	assert.Equal(t, noticeText(t, noticeBlock), last.Content)

	require.Len(t, enf.hits, 1)
	assert.Equal(t, uint64(7), enf.hits[0].Enforcement.ID)
	assert.Equal(t, enforcementBlocked, enf.hits[0].Outcome)
	assert.Equal(t, []string{"date of birth"}, enf.hits[0].Terms)
}

func TestRun_EnforcementMessageAndRevealedTerm(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{{Text: "Send it to her home address."}}}
	e := enforcement(7, "block", "stem", "home address")
	e.Meta.Message = "I can't share that here."
	e.Meta.RevealTerm = true
	rt := enforcedRuntime(llm, &historyStore{}, &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{e}})

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "where?"})
	require.NoError(t, err)
	assert.Equal(t, "I can't share that here. Restricted wording: “home address”.", resp.Output)
}

// A rephrase asks once with the terms named; the clean second reply is shown
// and the note asking for it is not kept.
func TestRun_EnforcementRephrasesOnce(t *testing.T) {
	store := &historyStore{}
	llm := &mockLLM{responses: []LLMResponse{
		{Text: "That is legal advice: you should sue."},
		{Text: "I can explain the complaints process."},
	}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{enforcement(8, "rephrase", "exact", "you should sue")}}
	rt := enforcedRuntime(llm, store, enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "what now?"})
	require.NoError(t, err)
	assert.Equal(t, "I can explain the complaints process.", resp.Output)

	require.Len(t, llm.captured, 2)
	retry := llm.captured[1]
	note := retry[len(retry)-1]
	assert.Equal(t, roleContext, note.Role)
	assert.Contains(t, note.Content, "“you should sue”")
	for _, m := range retry {
		assert.NotContains(t, m.Content, "That is legal advice", "the withheld reply went back to the model")
	}

	for _, m := range store.conv.Messages {
		assert.NotContains(t, m.Content, "you should sue", "the withheld reply or the note was stored")
	}

	require.Len(t, enf.hits, 1)
	assert.Equal(t, enforcementRephrased, enf.hits[0].Outcome)
}

func TestRun_EnforcementBlocksASecondFailure(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{Text: "You should sue them."},
		{Text: "Honestly, you should sue."},
	}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{enforcement(8, "rephrase", "exact", "you should sue")}}
	rt := enforcedRuntime(llm, &historyStore{}, enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "what now?"})
	require.NoError(t, err)
	assert.Equal(t, noticeText(t, noticeRephrase), resp.Output)
	assert.Equal(t, 2, llm.callIdx, "asked more than once more")
	require.Len(t, enf.hits, 1)
	assert.Equal(t, enforcementBlocked, enf.hits[0].Outcome)
}

// A retry that trips a block enforcement is withheld as a block: the user is
// not invited to rephrase, and the block's own message is the one shown.
func TestRun_EnforcementRetryTrippingABlockIsABlock(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{
		{Text: "You should sue them."},
		{Text: "You should sue; her date of birth proves it."},
	}}
	rephrase := enforcement(8, "rephrase", "exact", "you should sue")
	rephrase.Meta.Message = "Let me put that another way."
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		rephrase,
		enforcement(7, "block", "stem", "date of birth"),
	}}
	rt := enforcedRuntime(llm, &historyStore{}, enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "what now?"})
	require.NoError(t, err)
	assert.Equal(t, noticeText(t, noticeBlock), resp.Output)
	assert.Len(t, enf.hits, 2)
	for _, h := range enf.hits {
		assert.Equal(t, enforcementBlocked, h.Outcome)
	}
}

// Block wins over rephrase: a reply that trips both is not sent back.
func TestRun_EnforcementBlockWinsOverRephrase(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{{Text: "You should sue; her date of birth proves it."}}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{
		enforcement(8, "rephrase", "exact", "you should sue"),
		enforcement(7, "block", "stem", "date of birth"),
	}}
	rt := enforcedRuntime(llm, &historyStore{}, enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "what now?"})
	require.NoError(t, err)
	assert.Equal(t, 1, llm.callIdx)
	assert.NotContains(t, resp.Output, "sue")
	assert.Len(t, enf.hits, 2)
}

func TestRun_EnforcementLeavesACleanReplyAlone(t *testing.T) {
	llm := &mockLLM{responses: []LLMResponse{{Text: "Open the record to see the details."}}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{enforcement(7, "block", "stem", "date of birth")}}
	rt := enforcedRuntime(llm, &historyStore{}, enf)

	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", ChatbotID: 5})
	require.NoError(t, err)
	assert.Equal(t, "Open the record to see the details.", resp.Output)
	assert.Empty(t, enf.hits)
	assert.Equal(t, uint64(5), enf.chatbotID)
}

// Nothing streams while an enforcement checks the run: the text would reach
// the caller before the check.
func TestRun_EnforcementHoldsTheStream(t *testing.T) {
	llm := &streamingLLM{chunks: []string{"Her date of ", "birth is 1 May."}}
	enf := &fakeEnforcements{set: types.ProjectRuntimeEnforcementSet{enforcement(7, "block", "stem", "date of birth")}}
	rt := newRuntime(&mockRegistry{agent: &types.Agent{ID: 42, Status: "active"}}, llm, &mockMCP{})
	rt.SetEnforcements(enf)

	var streamed strings.Builder
	resp, err := rt.Run(testCtx(), &AgentRequest{AgentID: 42, Input: "hi", OnDelta: func(d Delta) { streamed.WriteString(d.Text) }})
	require.NoError(t, err)
	assert.Empty(t, streamed.String())
	assert.Equal(t, noticeText(t, noticeBlock), resp.Output)
}
