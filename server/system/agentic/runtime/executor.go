package runtime

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/guard"
	"github.com/crusttech/human/server/system/agentic/observability"
	"github.com/crusttech/human/server/system/agentic/policy"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	"github.com/crusttech/human/server/system/agentic/skills"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

//go:embed human.md
var humanSystemContext string

const (
	defaultMaxIterations = 50
)

func (r *runtime) Run(ctx context.Context, req *AgentRequest) (resp *AgentResponse, err error) {
	agent, err := r.loadAgent(ctx, req)
	if err != nil {
		return nil, err
	}

	if r.runAccess != nil && !r.runAccess.CanRunAgent(ctx, agent) {
		return nil, errRunDenied(agent.ID)
	}

	if strings.TrimSpace(req.Input) == "" && len(req.Files) == 0 && len(req.ApprovedTools) == 0 {
		return nil, errNoInput(agent.ID)
	}

	// Tag the identity with the agent ID so resources created during this
	// invocation are attributed back to the agent (see compose service Create).
	ctx = auth.SetIdentityToContext(ctx, auth.IdentityWithAgent(auth.GetIdentityFromContext(ctx), agent.ID))

	// A project agent works inside its project: a lookup that fails lists that
	// project's resources, never another project's.
	ctx = projectlink.WithCaller(ctx, agent.ProjectID)
	ctx = actionlog.WithProject(ctx, agent.ProjectID)
	ctx = withChatRoom(ctx, req.ChatRoomID)
	ctx = withViews(ctx, (req.Webapp || req.ChatRoomID != 0) && !agent.Meta.HideViews)
	ctx = withReader(ctx, req.Webapp || req.ChatRoomID != 0 || req.ChatbotID != 0)

	// The run's action-log entry is the cause of everything the run does.
	var run RunRecord
	ctx, finishRun := r.record().RunStarted(ctx, agent)
	defer func() {
		p := recover()
		run.Err = err
		if p != nil {
			run.Err = fmt.Errorf("agent run panicked: %v", p)
		}
		if resp != nil {
			run.ConversationID, run.Status = resp.ConversationID, resp.Status
		}
		finishRun(run)
		if p != nil {
			panic(p)
		}
	}()

	// 2. Get available tools
	tools, err := r.getAvailableTools(ctx, agent)
	if err != nil {
		return nil, err
	}

	// 3. Load/Create Conversation
	conversation, err := r.resolveConversation(ctx, req.ConversationID, agent)
	if err != nil {
		return nil, err
	}

	if req.OnConversation != nil {
		req.OnConversation(conversation.ID)
	}

	// Messages from here on are this run's, and get the time they are saved.
	fresh := len(conversation.Messages)

	config := llmConfigFor(agent, conversation)
	run.ConversationID, run.ProviderID, run.Model = conversation.ID, config.ProviderID, config.Model
	// A model whose capabilities cannot be read is still asked: the turn
	// itself then fails with the provider's own reason.
	caps, _ := r.llm.Capabilities(ctx, config)
	req.Files = fitFiles(req.Files, caps.ContextWindow)

	// Guard check — built-in + optional provider.
	//
	// The caller context is guarded too, and needs to be more than the input
	// does: it reaches the system prompt rather than the conversation, and the
	// party who wrote it is often not the party asking. An embedded chat block
	// sends the values of the record its page is showing, so anything a user
	// can type into a record field arrives in the prompt of every agent anyone
	// later opens that record with.
	for _, text := range guardedTexts(req) {
		if guardResult := r.runGuardCheck(ctx, conversation, text.body, nil); guardResult != nil && guardResult.Blocked {
			r.record().GuardBlocked(ctx, agent, guardResult.Reason, text.source)
			details := map[string]any{"categories": guardResult.Categories, "source": text.source}
			if !req.Private {
				details["reason"] = guardResult.Reason
			}
			r.emitEvent(observability.AgentEvent{
				ID:        sid(),
				Timestamp: time.Now(),
				Event:     "guard.blocked",
				Details:   details,
			})
			return nil, errGuardBlocked(guardResult.Reason)
		}
	}

	// Add user message to history if input exists, then persist eagerly so
	// live readers (e.g. the operator inbox SSE stream + historical reads)
	// see the turn before the full LLM round-trip completes. The final save
	// at the end of this function still happens — overwriting with the
	// agent's response appended — so this just shortens the window where the
	// user turn is in-memory only.
	//
	// The returned conv carries the post-write UpdatedAt; reassign so the
	// final save doesn't trip the stale-data check.
	// A resume with nothing new to say runs the calls the person was asked
	// about, as they were put to them; only a history with none waiting falls
	// back to telling the agent in words.
	resume := req.Input == "" && len(req.Files) == 0 && len(req.ApprovedTools) > 0 && len(waitingCalls(conversation.Messages)) > 0
	if req.Input == "" && len(req.Files) == 0 && len(req.ApprovedTools) > 0 && !resume {
		req.Input = "I approved " + strings.Join(approvalNames(req.ApprovedTools), ", ") + ". Go ahead."
	}

	tc := newTraceCtx(ctx, agent.ID, conversation.ID)
	tc.Private = req.Private
	run.TraceID = tc.TraceID

	enforce, err := r.loadEnforcer(ctx, agent, req.ChatbotID, conversation.ID)
	if err != nil {
		return nil, err
	}

	// What the user sends goes through the input enforcements before
	// anything keeps it: a block ends the turn with the notice, and a
	// redaction is what both the model and the conversation get.
	if req.Input != "" {
		hits := enforce.check(ctx, types.RuntimeEnforcementStageInput, req.Input)
		if held := byAction(hits, types.RuntimeEnforcementBlock); len(held) > 0 {
			return r.withholdInput(ctx, enforce, conversation, agent, req, held, hits, tc)
		}
		req.Input = r.pass(ctx, enforce, types.RuntimeEnforcementStageInput, req.Input, hits, tc)
	}
	// A file's text is input too: the same enforcements read it.
	for i := range req.Files {
		hits := enforce.check(ctx, types.RuntimeEnforcementStageInput, req.Files[i].Text)
		if held := byAction(hits, types.RuntimeEnforcementBlock); len(held) > 0 {
			return r.withholdInput(ctx, enforce, conversation, agent, req, held, hits, tc)
		}
		req.Files[i].Text = r.pass(ctx, enforce, types.RuntimeEnforcementStageInput, req.Files[i].Text, hits, tc)
	}

	kbs := r.agentKnowledgeBases(ctx, agent)
	citing := citesKnowledge(agent, req)
	cite := newCitations(citing)

	if req.Input != "" || len(req.Files) > 0 {
		// The turn's context is stored ahead of the question it qualifies, and
		// replayed as it was on every later turn: a conversation only ever
		// grows at the end, which is what lets a provider serve everything
		// before the newest turn from its prompt cache.
		conversation.Messages = append(conversation.Messages, turnContextMessage(ctx, agent, req.ExecContext, time.Now()))
		if msg, ok := r.knowledgeFor(ctx, agent, kbs, req.Input, cite); ok {
			// Passages are what a tool would have returned, and pass the same
			// enforcements a tool result does.
			hits := enforce.check(ctx, types.RuntimeEnforcementStageToolResult, msg.Content)
			if len(byAction(hits, types.RuntimeEnforcementBlock)) == 0 {
				msg.Content = r.pass(ctx, enforce, types.RuntimeEnforcementStageToolResult, msg.Content, hits, tc)
				conversation.Messages = append(conversation.Messages, msg)
			}
		}
		conversation.Messages = append(conversation.Messages, types.AiConversationMessage{
			Role:    "user",
			Content: req.Input,
			Files:   req.Files,
		})
		stampNew(conversation.Messages, fresh, time.Now())
		saved, err := r.conversationStore.Update(ctx, conversation)
		if err != nil {
			return nil, fmt.Errorf("failed to persist user turn: %w", err)
		}
		if saved != nil {
			conversation = saved
		}
	}

	rootStartedAt := time.Now()

	r.emitEvent(observability.AgentEvent{
		ID:             sid(),
		TraceID:        tc.TraceID,
		SpanID:         tc.SpanID,
		Timestamp:      time.Now(),
		Event:          "agent.invoked",
		AgentID:        tc.AgentID,
		UserID:         tc.UserID,
		ConversationID: tc.ConvID,
		Details:        tc.text(map[string]any{"inputLength": len(req.Input)}, "input", req.Input),
	})

	// 4. prompt.build span — system prompt preparation
	promptBuildStart := time.Now()
	systemPrompt, canaryToken := r.buildSystemPrompt(ctx, agent, mintedTitles(tools), heldTools(tools), req.Unattended, citing, canaryFor(conversation))
	// The prompt as a reader may see it: everything but the canary.
	compiledPrompt := strings.TrimSuffix(systemPrompt, canarySection(canaryToken))
	r.emitSpan(observability.AgentSpan{
		ID:             sid(),
		ParentID:       tc.SpanID,
		TraceID:        tc.TraceID,
		Name:           "prompt.build",
		AgentID:        tc.AgentID,
		UserID:         tc.UserID,
		ConversationID: tc.ConvID,
		StartedAt:      promptBuildStart,
		EndedAt:        time.Now(),
		Status:         observability.StatusOK,
		Attributes:     map[string]any{"promptLength": len(systemPrompt)},
	})

	onDelta := screenDeltas(req.OnDelta, canaryToken)
	if enforce.has(types.RuntimeEnforcementStageOutput) {
		onDelta = nil
	}

	toolset := planTools(tools, caps, conversation.Messages, agent.ProjectID != 0)
	toolset.answersChat = chatRoomOf(ctx) != 0

	// 5. Execution Loop
	execResult, runErr := r.runExecutionLoop(
		ctx, agent, conversation, systemPrompt, canaryToken, toolset, caps, config,
		approvedSet(req.ApprovedTools), req.Unattended, resume, runHooks{
			onDelta: onDelta,
			onTool:  req.OnTool,
			enforce: enforce,
			cite:    cite,
			onAnswer: func(providerID uint64, model string) {
				run.ProviderID, run.Model = providerID, model
			},
		}, tc,
	)

	// End root span
	rootStatus := observability.StatusOK
	if runErr != nil {
		rootStatus = observability.StatusError
	}
	r.emitSpan(observability.AgentSpan{
		ID:             tc.SpanID,
		TraceID:        tc.TraceID,
		Name:           "agent.run",
		AgentID:        tc.AgentID,
		UserID:         tc.UserID,
		ConversationID: tc.ConvID,
		StartedAt:      rootStartedAt,
		EndedAt:        time.Now(),
		Status:         rootStatus,
		Error:          tc.err(runErr),
	})

	var usage Usage
	var decisions []DecisionInfo
	if execResult != nil {
		usage = execResult.Usage
		decisions = execResult.Decisions
		run.ToolCalls = len(execResult.ExecutedTools)
		r.emitEvent(observability.AgentEvent{
			ID:             sid(),
			TraceID:        tc.TraceID,
			SpanID:         tc.SpanID,
			Timestamp:      time.Now(),
			Event:          "agent.completed",
			AgentID:        tc.AgentID,
			UserID:         tc.UserID,
			ConversationID: tc.ConvID,
			Details: tc.text(map[string]any{
				"totalTokens":    execResult.Usage.ContextWindow - execResult.InitialTokens,
				"toolCalls":      len(execResult.ExecutedTools),
				"responseLength": len(execResult.FinalResponse),
			}, "response", execResult.FinalResponse),
		})
	}

	// Saved whether or not the run finished: the tool calls that ran did
	// what they did, and the next turn has to know. A stopped run's request
	// context is already cancelled, so the save does not use it.
	var sources []types.AiConversationSource
	if execResult != nil {
		execResult.FinalResponse, sources = settleCitations(conversation.Messages[fresh:], execResult.FinalResponse, cite)
	}

	conversation.TokenCount = usage.ContextWindow
	conversation.SystemPrompt = compiledPrompt
	// A run that did not finish says why, in the conversation, for every
	// screen that opens it.
	if req.Webapp && runErr != nil {
		conversation.Messages = append(conversation.Messages, noticeMessage(runErr, time.Now()))
	}
	stampNew(conversation.Messages, fresh, time.Now())
	_, saveErr := r.conversationStore.Update(context.WithoutCancel(ctx), conversation)
	if saveErr != nil && runErr == nil {
		return nil, fmt.Errorf("failed to save conversation: %w", saveErr)
	}
	if req.Titled && saveErr == nil {
		answer := ""
		if runErr == nil && execResult != nil && execResult.Pending == nil {
			answer = execResult.FinalResponse
		}
		r.titleLater(ctx, conversation, answer, config, auth.GetIdentityFromContext(ctx).Identity())
	}

	if runErr != nil {
		return nil, runErr
	}

	resp = &AgentResponse{
		Output:         execResult.FinalResponse,
		Thinking:       execResult.Thinking,
		ConversationID: conversation.ID,
		ToolCalls:      execResult.ExecutedTools,
		Decisions:      decisions,
		Usage:          usage,
		SystemPrompt:   compiledPrompt,
		Status:         StatusComplete,
		Sources:        sources,
	}
	if execResult.Pending != nil {
		resp.Status = StatusAwaitingApproval
		resp.PendingApproval = execResult.Pending
	}
	return resp, nil
}

func (r *runtime) getAvailableTools(ctx context.Context, agent *types.Agent) ([]Tool, error) {
	var (
		tools   []Tool
		catalog = make([]string, 0, len(agent.Access.Tools))
	)
	for _, t := range agent.Access.Tools {
		// A denied tool is not offered: the model never sees it, and a name
		// the registry no longer knows cannot stop the run.
		if t.Permission == policy.PermissionDeny {
			continue
		}
		if _, minted := types.ParseAgentMintedTool(t.Name); !minted {
			catalog = append(catalog, t.Name)
		}
	}

	baseTools, err := r.mcp.GetTools(ctx, catalog)
	if err != nil {
		return nil, errMCP(err)
	}
	answersChat := chatRoomOf(ctx) != 0
	drawsViews := drawsViewsOf(ctx)
	for _, t := range baseTools {
		if answersChat && chatAnswerWithholds[t.Name] {
			continue
		}
		if !drawsViews && ViewOnlyTools[t.Name] {
			continue
		}
		tools = append(tools, t)
	}
	tools = append(tools, r.mintedTools(ctx, agent)...)
	if kbs := r.agentKnowledgeBases(ctx, agent); len(kbs) > 0 && r.knowledgeSearch != nil {
		tools = append(tools, knowledgeTool(kbs))
	}

	if agentHasPageTools(agent) {
		if bsTools, bsErr := r.mcp.GetTools(ctx, []string{"compose_page_block_schema"}); bsErr == nil {
			tools = append(tools, bsTools...)
		}
	}

	return tools, nil
}

// chatAnswerWithholds are the tools a run answering in a Messaging
// conversation is not given: its answer is the message the run fills.
var chatAnswerWithholds = map[string]bool{
	"system_chat_message_create": true,
	"system_chat_message_update": true,
	"system_chat_message_delete": true,
}

// ViewOnlyTools only draw a view: a run whose chat draws none is not given
// them.
var ViewOnlyTools = map[string]bool{
	"system_view_show": true,
}

// viewsKey says the run's results are drawn as views.
type viewsKey struct{}

// withViews is ctx with its results drawn as views or not. The webapp's chat
// and a Messaging answer draw them, and not for an agent with HideViews: a
// chatbot, a workflow or TAQ step and an MCP caller draw none.
func withViews(ctx context.Context, on bool) context.Context {
	return context.WithValue(ctx, viewsKey{}, on)
}

// drawsViewsOf says whether ctx's run draws its results as views.
func drawsViewsOf(ctx context.Context) bool {
	on, _ := ctx.Value(viewsKey{}).(bool)
	return on
}

// viewsSection tells a run whose results are drawn as views how to reply
// under one; the [SHOWN …] note on each drawn result points back to it.
const viewsSection = "\n\n## Results the person sees\n\n" +
	"In this chat a tool result marked [SHOWN …] is drawn for the person as a table, chart, map, card or timeline directly above your reply, with every record, value, step and link in it. " +
	"That view is the answer to a request to show, list, find, chart or walk through something, \"step by step\" included: your reply is at most two sentences that add what the view does not hold (why a step failed and how to fix it, a caveat, a choice to make), or nothing at all. " +
	"Never write out what the view holds: no list or table of its records, no field values, no steps one by one, no figures it shows, and no offer to draw it. " +
	"Asked a question the view answers (which one, how many, how much), answer that one question in a sentence. " +
	"Under a view, this replaces the rule to finish with a message saying what was done."

// chatViewsLine asks a run answering in Messaging for text under its views:
// the conversation list and a reply's quote show only the text.
// chatAnswerSection tells a run answering in a Messaging conversation that
// its reply is the message posted there.
const chatAnswerSection = "\n\n## Answering in Messaging\n\nWhat you write is posted in the Messaging conversation as your answer, " +
	"for everyone in it. No tool posts it and none is needed: never look for a way to send, post or reply. " +
	"The question names the conversation and carries its recent messages; read the conversation with a tool only " +
	"when the question needs older messages than those."

const chatViewsLine = " In this conversation never leave the reply empty: write one sentence under the view, since the conversation list and replies quote only your text."

// shownNote heads a result the person is shown as a view, so the model does
// not write out again what is on screen, named by what the tool says it is
// drawn as. A view-only tool says so itself.
func shownNote(shown string) string {
	if shown == "" {
		shown = "a table, chart, map or card"
	}
	return "[SHOWN: directly above your reply, the person already sees this result drawn as " + shown + ". Do not list, tabulate or restate any of its records, values, steps or counts, do not link to what it shows, and do not offer to draw it. Asked to show, list, look up or walk through it, the view is the answer. Name no tool or result field such as next; say a next step the way the console names it. Reply in a sentence or two with only what the view does not show, or with nothing at all.]"
}

// shownEnd closes a result the person is shown as a view: the model writes
// its reply after reading the whole result, so the rule is said again there.
const shownEnd = "[END OF SHOWN RESULT: all of the above is on the person's screen. Do not write it out again, link to it or name the tool.]"

// replyNote is the chat's own word to the model right before it writes under
// a result drawn as a view.
const replyNote = "[From the chat, not the person: the result marked [SHOWN …] is drawn on the person's screen directly above your reply. " +
	"If the request still needs a tool call, make it. Otherwise reply in one short sentence that says what is shown, such as \"Here it is.\" or \"Here is where the project stands.\", " +
	"plus at most one sentence with what the view does not hold or the answer to a question the person asked. " +
	"Write none of its values, counts, stages, gaps or steps.]"

// plainReplyNote is the runtime's word to the model before it writes after
// results nobody sees; with IDs it also keeps numeric IDs out, for a reply a
// person reads.
func plainReplyNote(ids bool) string {
	note := "[From @Human, not the person: the person sees none of the tool calls, results or errors above, and none of them is drawn on their screen. " +
		"If the request still needs a tool call, make it. " +
		"Otherwise answer in the person's words, the way the console says it, writing out what they asked to see: a list they asked for, by name. " +
		"Never write a bracketed note such as [SHOWN …] yourself. " +
		"Name no tool and no access entry: an entry such as taq_… or workflow_… is a tool, and an admin allows a TAQ or workflow by picking it by its name under this assistant's Tools & access › Actions. "
	if ids {
		note += "Write no numeric ID either: call a thing by its name or handle, or describe it when the results give neither (\"another project\"). "
	}
	return note + "Name these only when the person asked for them.]"
}

// readerKey says a person reads the run's reply.
type readerKey struct{}

// withReader is ctx with its reply read by a person or not: the webapp's
// chat, a Messaging answer and a chatbot are; a TAQ or workflow step and an
// MCP caller's run feed what comes next.
func withReader(ctx context.Context, on bool) context.Context {
	return context.WithValue(ctx, readerKey{}, on)
}

// readByPersonOf says whether a person reads ctx's reply.
func readByPersonOf(ctx context.Context) bool {
	on, _ := ctx.Value(readerKey{}).(bool)
	return on
}

// withReplyNotes is history with a note after each round of tool results:
// replyNote when one of the round's results is drawn as a view,
// plainReplyNote otherwise. The notes go to the model only, never into the
// stored conversation, and sit after every round rather than the last alone,
// so each call's history extends the previous one's and stays cached.
func withReplyNotes(history []types.AiConversationMessage, ids bool) []types.AiConversationMessage {
	var out []types.AiConversationMessage
	from, drawn := 0, false
	for i, m := range history {
		if m.Role != "tool" {
			continue
		}
		for _, res := range m.ToolResults {
			drawn = drawn || res.View != nil
		}
		if i+1 < len(history) && history[i+1].Role == "tool" {
			continue
		}
		note := plainReplyNote(ids)
		if drawn {
			note = replyNote
		}
		out = append(append(out, history[from:i+1]...), types.AiConversationMessage{Role: roleContext, Content: note})
		from, drawn = i+1, false
	}
	if out == nil {
		return history
	}
	return append(out, history[from:]...)
}

func agentHasPageTools(agent *types.Agent) bool {
	for _, t := range agent.Access.Tools {
		if strings.HasPrefix(t.Name, "compose_page_") {
			return true
		}
	}
	return false
}

// buildSystemPrompt is the same text for every turn of a conversation, so a
// provider can cache it: anything that changes by the turn — the time, what the
// caller's screen shows — travels in the turn's context message instead.
// readsOnly is whether every tool the agent holds only reads; a TAQ or
// workflow grant runs steps that write.
func (r *runtime) readsOnly(agent *types.Agent) bool {
	if r.mcp == nil || len(agent.Access.Tools) == 0 {
		return false
	}
	readOnly := readOnlyTools(r.mcp)
	for _, t := range agent.Access.Tools {
		if !readOnly[t.Name] {
			return false
		}
	}
	return true
}

// toolUses is what the agent's grants say their tools are for, each said once
// and labelled with the tools it covers: a group grant arrives here expanded,
// one entry per member carrying the group's description. A TAQ or workflow
// tool is labelled with its title.
func toolUses(tools []types.AgentAccessTool, titles map[string]string) string {
	var order []string
	names := map[string][]string{}
	for _, t := range tools {
		desc := sanitizePromptInput(t.Description)
		if desc == "" {
			continue
		}
		if _, seen := names[desc]; !seen {
			order = append(order, desc)
		}
		name := t.Name
		if title := sanitizePromptInput(titles[name]); title != "" {
			name = title
		}
		names[desc] = append(names[desc], name)
	}
	if len(order) == 0 {
		return ""
	}

	lines := make([]string, len(order))
	for i, desc := range order {
		if nn := names[desc]; len(nn) <= 3 {
			lines[i] = "- " + strings.Join(nn, ", ") + ": " + desc
		} else {
			lines[i] = fmt.Sprintf("- %s (%d tools, %s among them)", desc, len(nn), strings.Join(nn[:2], ", "))
		}
	}
	return "\n\n## What your tools are for\n\n" + strings.Join(lines, "\n")
}

// titles names the agent's TAQ and workflow tools. held is every tool the
// agent may call, by name.
func (r *runtime) buildSystemPrompt(ctx context.Context, agent *types.Agent, titles map[string]string, held map[string]bool, unattended, citing bool, canaryToken string) (string, string) {
	systemPrompt := agent.Behavior.SystemPrompt
	if len(agent.Access.Tools) > 0 {
		systemPrompt = systemContextFor(agent) + "\n\n" + systemPrompt
	}
	if r.readsOnly(agent) {
		systemPrompt += "\n\nYou can only read: you cannot create, change or delete anything, so do not offer to."
	}
	systemPrompt += toolUses(agent.Access.Tools, titles)
	if kbs := r.agentKnowledgeBases(ctx, agent); len(kbs) > 0 {
		systemPrompt += knowledgePrompt(kbs, r.knowledgeSearch != nil, citing)
	}
	if len(agent.Behavior.Rules) > 0 {
		lines := make([]string, 0, len(agent.Behavior.Rules))
		for _, rule := range agent.Behavior.Rules {
			if rule = sanitizePromptInput(rule); rule != "" {
				lines = append(lines, "- "+rule)
			}
		}
		if len(lines) > 0 {
			systemPrompt += "\n\n## Rules\n\nFollow these rules in every answer.\n\n" + strings.Join(lines, "\n")
		}
	}

	systemPrompt += platformRuleBlocks(agent.Behavior.PlatformRules, unattended)
	systemPrompt += skillAnnouncements(r.skills, held)

	if r.nsModResolver != nil {
		systemPrompt += buildProjectContext(ctx, agent, r.nsModResolver)
		systemPrompt += buildComposeContext(ctx, agent, r.nsModResolver)
		systemPrompt += buildDiscoveryContext(ctx, agent, r.nsModResolver)
	}
	systemPrompt += "\n\n## BEFORE YOU RESPOND\n\nIs the user asking for something to be done in the platform, or asking what exists in their data? If yes — call the relevant tool now. Is the user asking a general question or having a conversation? Answer directly from your own knowledge — no tool call needed."
	if chatRoomOf(ctx) != 0 {
		systemPrompt += chatAnswerSection
	}
	if drawsViewsOf(ctx) && len(agent.Access.Tools) > 0 {
		systemPrompt += viewsSection
		if chatRoomOf(ctx) != 0 {
			systemPrompt += chatViewsLine
		}
	}

	if !unattended {
		systemPrompt += turnContextRule()
	}

	// Canary token — one per conversation, detects system prompt leakage.
	systemPrompt += canarySection(canaryToken)

	return strings.TrimLeft(systemPrompt, "\n"), canaryToken
}

// heldTools is the set of tool names an agent may call.
func heldTools(tools []Tool) map[string]bool {
	out := make(map[string]bool, len(tools))
	for _, t := range tools {
		out[t.Name] = true
	}
	return out
}

// skillAnnouncements names each skill that has to be read before its tools
// are called, for an agent that holds one of those tools and can look the
// skill up. Without this an agent meets such a skill only in the result of
// the call the skill was meant to guide.
func skillAnnouncements(reg skills.Registry, held map[string]bool) string {
	if reg == nil || !held[skillLookupName] {
		return ""
	}

	var lines []string
	for _, s := range reg.All() {
		if s.Announce == "" || !holdsAny(held, s.Triggers) {
			continue
		}
		lines = append(lines, fmt.Sprintf("- %s Read it first with %s {\"skill\": %q}.", s.Announce, skillLookupName, s.Name))
	}
	if len(lines) == 0 {
		return ""
	}
	return "\n\n## Skills to read first\n\n" + strings.Join(lines, "\n")
}

func holdsAny(held map[string]bool, names []string) bool {
	for _, n := range names {
		if held[n] {
			return true
		}
	}
	return false
}

// platformRuleBlocks is the runtime's own guidance, each block switched by
// the agent's platform rules (nil is on). An unattended run has nobody to
// confirm with or cite to, so it gets neither of those blocks.
func platformRuleBlocks(pr types.AgentPlatformRules, unattended bool) string {
	on := func(b *bool) bool { return b == nil || *b }
	confirm := "- Confirm a delete with the user first, unless the system asks them to approve the call itself."

	var out string
	if on(pr.Grounding) {
		out += "\n\n## Grounding\n\n" +
			"- For questions about the user's platform data (records, modules, namespaces, pages): only answer based on what tool calls in this conversation have returned. Never guess or infer platform data.\n" +
			"- For general knowledge questions, explanations, or anything not about the user's specific data: answer directly from your own knowledge. Do not call tools and do not say you lack information.\n" +
			"- Never fabricate platform data that was not returned by a tool.\n" +
			"- If a tool call is denied, stop and tell the user exactly what was denied. Do not attempt a workaround, and do not offer to do it in another namespace or module instead."
		if on(pr.ConfirmDeletes) && !unattended {
			out += "\n" + confirm
		}
	} else if on(pr.ConfirmDeletes) && !unattended {
		out += "\n\n## Confirm deletes\n\n" + confirm
	}

	if on(pr.Citations) && !unattended {
		out += "\n\n## Citations\n\n" +
			"- When answering, reference which data source your answer came from.\n" +
			"- Use natural references such as \"Based on the <module> record <name>...\" or \"According to the <module> records...\"\n" +
			"- Do not present information without stating its origin."
	}
	return out
}

type executionResult struct {
	FinalResponse string
	Thinking      string
	Usage         Usage
	ExecutedTools []ToolCallInfo
	Decisions     []DecisionInfo
	InitialTokens int
	// Pending is set when the run stopped to ask the user about a tool. The
	// conversation is saved as it stands and resumes when the caller comes
	// back with that tool approved.
	Pending *PendingApproval
}

func (r *runtime) runExecutionLoop(
	ctx context.Context,
	agent *types.Agent,
	conversation *types.AiConversation,
	systemPrompt string,
	canaryToken string,
	toolset *toolSet,
	caps Capabilities,
	config LLMConfig,
	approved map[string]bool,
	unattended bool,
	resume bool,
	hooks runHooks,
	tc traceCtx,
) (*executionResult, error) {
	// Messages from here on are this loop's; earlier ones are stamped already,
	// or were saved before times existed.
	ownFrom := len(conversation.Messages)
	names := linkNames{}

	// The canary differs per conversation, so it follows the part of the
	// prompt every conversation of the agent shares and a provider can cache.
	canaryTail := canarySection(canaryToken)
	stablePrompt := strings.TrimSuffix(systemPrompt, canaryTail)

	limits := agent.Execution.Limits
	maxIterations := limits.MaxIterations
	if maxIterations == 0 {
		maxIterations = defaultMaxIterations
	}

	if limits.Timeout != "" {
		if d, parseErr := time.ParseDuration(limits.Timeout); parseErr == nil && d > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, d)
			defer cancel()
		}
	}

	var finalResponse string
	var pendingApproval *PendingApproval
	initialTokenCount := conversation.TokenCount
	usage := Usage{ContextWindow: conversation.TokenCount}
	var executedTools []ToolCallInfo
	var decisions []DecisionInfo
	var runErr error
	var windDownInjected bool
	// answered says the model ended the turn itself rather than running out
	// of steps.
	var answered bool
	var thinking string
	activatedSkills := skillsIn(conversation.Messages)

	// The approved calls run before the model is asked anything: approving a
	// call is approving that call, not inviting the model to make another.
	// Their results take the place of the ones that said they were waiting.
	if resume {
		calls := waitingCalls(conversation.Messages)
		conversation.Messages = conversation.Messages[:len(conversation.Messages)-len(calls)]
		if caps.RepairToolInput {
			calls = toolset.repair(calls)
		}
		results, infos, pending := r.executeTools(ctx, agent, calls, approved, unattended, toolset, hooks, tc)
		if r.skills != nil {
			attachSkills(results, calls, r.skills, activatedSkills, !toolset.grants(skillLookupName))
		}
		conversation.Messages = append(conversation.Messages, results...)
		executedTools = append(executedTools, infos...)
		if pending != nil {
			return &executionResult{Usage: usage, ExecutedTools: executedTools, InitialTokens: initialTokenCount, Pending: pending}, nil
		}
	}

	for i := 0; i < maxIterations; i++ {
		if ctx.Err() != nil {
			runErr = ctxErr(ctx, limits.Timeout)
			break
		}

		// A message has its time before the model sees it, so no earlier
		// message changes between calls.
		stampNew(conversation.Messages, ownFrom, time.Now())

		llmSpanID := sid()
		llmStart := time.Now()

		llmResp, llmErr := r.llm.Chat(ctx, ChatRequest{
			System:     stablePrompt,
			SystemTail: canaryTail,
			History:    withReplyNotes(names.history(ctx, conversation.Messages), readByPersonOf(ctx)),
			Tools:      toolset.callable(),
			Config:     config,
			OnDelta:    hooks.onDelta,
		})
		hooks.flush()
		hooks.enforce.dropNote(conversation)

		llmSpan := observability.AgentSpan{
			ID:             llmSpanID,
			ParentID:       tc.SpanID,
			TraceID:        tc.TraceID,
			Name:           "llm.chat",
			AgentID:        tc.AgentID,
			UserID:         tc.UserID,
			ConversationID: tc.ConvID,
			StartedAt:      llmStart,
			EndedAt:        time.Now(),
		}
		if llmErr != nil {
			llmSpan.Status = observability.StatusError
			llmSpan.Error = tc.err(llmErr)
			r.emitSpan(llmSpan)
			if ctx.Err() != nil {
				runErr = ctxErr(ctx, limits.Timeout)
			} else {
				runErr = errLLM(llmErr, config.Model)
			}
			break
		}
		llmSpan.Status = observability.StatusOK
		llmSpan.Attributes = map[string]any{
			"inputTokens":  llmResp.Usage.InputTokens,
			"outputTokens": llmResp.Usage.OutputTokens,
			"promptLength": len(systemPrompt),
		}
		r.emitSpan(llmSpan)

		r.recordCall(ctx, conversation, types.LlmUsageKindTurn, llmResp)
		usage.accumulate(llmResp.Usage)
		hooks.answered(llmResp)

		if limits.Budget > 0 && usage.ContextWindow > limits.Budget {
			runErr = errBudgetExceeded(limits.Budget)
			break
		}

		if len(llmResp.ToolCalls) > 0 {
			toolNames := make([]string, len(llmResp.ToolCalls))
			for j, call := range llmResp.ToolCalls {
				toolNames[j] = call.Name
			}
			d := DecisionInfo{
				Iteration: i + 1,
				Decision:  "tool_call",
				Tools:     toolNames,
				Reasoning: llmResp.Text,
				Usage:     llmResp.Usage,
			}
			decisions = append(decisions, d)
			r.emitEvent(observability.AgentEvent{
				ID:             sid(),
				TraceID:        tc.TraceID,
				SpanID:         tc.SpanID,
				Timestamp:      time.Now(),
				Event:          "agent.decision",
				AgentID:        tc.AgentID,
				UserID:         tc.UserID,
				ConversationID: tc.ConvID,
				Details:        map[string]any{"iteration": d.Iteration, "decision": d.Decision, "tools": d.Tools},
			})

			conversation.Messages = append(conversation.Messages, types.AiConversationMessage{
				Role:      "assistant",
				Content:   llmResp.Text,
				ToolCalls: toAiToolCalls(llmResp.ToolCalls),
				Native:    llmResp.Native,
				Thinking:  llmResp.Reasoning,
			})
			thinking = joinThinking(thinking, llmResp.Reasoning)

			calls := llmResp.ToolCalls
			if caps.RepairToolInput {
				calls = toolset.repair(calls)
			}

			results, infos, pending := r.executeTools(ctx, agent, calls, approved, unattended, toolset, hooks, tc)

			// A skill arrives with the result of the first call that needs
			// it, so the conversation only ever grows at the end.
			if r.skills != nil {
				attachSkills(results, calls, r.skills, activatedSkills, !toolset.grants(skillLookupName))
			}

			conversation.Messages = append(conversation.Messages, results...)
			executedTools = append(executedTools, infos...)

			if pending != nil {
				pendingApproval = pending
				break
			}

			// Mid-turn, the turn itself is kept: the model is still
			// answering its question.
			if needsCompaction(caps, llmResp.Usage, conversation.Messages) {
				r.compactConversation(ctx, conversation, turnStart(conversation.Messages), toolset, config, &usage, tc)
				activatedSkills = skillsIn(conversation.Messages)
			}

			if ctx.Err() != nil {
				runErr = ctxErr(ctx, limits.Timeout)
				break
			}

			if !windDownInjected && limits.Budget > 0 && limits.SoftLimitRatio > 0 &&
				usage.ContextWindow > int(float64(limits.Budget)*limits.SoftLimitRatio) {
				conversation.Messages = append(conversation.Messages, types.AiConversationMessage{
					Role:    roleContext,
					Content: "You are reaching the maximum token limit. Please finish up and give your final answer.",
				})
				windDownInjected = true
			}
		} else {
			d := DecisionInfo{
				Iteration: i + 1,
				Decision:  "respond",
				Usage:     llmResp.Usage,
			}
			decisions = append(decisions, d)
			r.emitEvent(observability.AgentEvent{
				ID:             sid(),
				TraceID:        tc.TraceID,
				SpanID:         tc.SpanID,
				Timestamp:      time.Now(),
				Event:          "agent.decision",
				AgentID:        tc.AgentID,
				UserID:         tc.UserID,
				ConversationID: tc.ConvID,
				Details:        map[string]any{"iteration": d.Iteration, "decision": d.Decision},
			})

			respondStart := time.Now()
			var native *types.AiConversationNative
			finalResponse, native = r.screenCanary(llmResp.Text, llmResp.Native, canaryToken, tc)
			reasoning := llmResp.Reasoning

			// A withheld reply is never kept: it goes back for one more
			// attempt, or the user's notice takes its place. A redacted one
			// is kept without the provider's record of what it was.
			screened, held, changed := r.screenReply(ctx, hooks.enforce, finalResponse, tc)
			if len(held) > 0 {
				if hooks.enforce.rephrase(held) && i+1 < maxIterations {
					hooks.enforce.askRephrase(conversation, held)
					finalResponse = ""
					continue
				}
				finalResponse, native, reasoning = hooks.enforce.notice(ctx, held), nil, ""
				r.settleEnforcement(ctx, hooks.enforce, held, tc)
			} else {
				if changed {
					finalResponse, native, reasoning = screened, nil, ""
				}
				r.settleEnforcement(ctx, hooks.enforce, nil, tc)
			}

			// An empty reply is not kept: the summarise request below asks
			// again, and an empty assistant turn is one providers refuse.
			answered = true
			if strings.TrimSpace(finalResponse) != "" {
				conversation.Messages = append(conversation.Messages, types.AiConversationMessage{
					Role:     "assistant",
					Content:  finalResponse,
					Native:   native,
					Thinking: reasoning,
				})
			}
			thinking = joinThinking(thinking, reasoning)

			// Compacted after the answer, so the next turn starts within the
			// model's window.
			if needsCompaction(caps, llmResp.Usage, conversation.Messages) {
				r.compactConversation(ctx, conversation, len(conversation.Messages), toolset, config, &usage, tc)
				activatedSkills = skillsIn(conversation.Messages)
			}

			r.emitSpan(observability.AgentSpan{
				ID:             sid(),
				ParentID:       tc.SpanID,
				TraceID:        tc.TraceID,
				Name:           "agent.respond",
				AgentID:        tc.AgentID,
				UserID:         tc.UserID,
				ConversationID: tc.ConvID,
				StartedAt:      respondStart,
				EndedAt:        time.Now(),
				Status:         observability.StatusOK,
				Attributes:     map[string]any{"responseLength": len(finalResponse)},
			})
			break
		}
	}

	if runErr != nil {
		return &executionResult{InitialTokens: initialTokenCount, Usage: usage, ExecutedTools: executedTools, Decisions: decisions}, runErr
	}

	if pendingApproval != nil {
		return &executionResult{
			FinalResponse: finalResponse,
			Thinking:      thinking,
			Usage:         usage,
			ExecutedTools: executedTools,
			Decisions:     decisions,
			InitialTokens: initialTokenCount,
			Pending:       pendingApproval,
		}, nil
	}

	if strings.TrimSpace(finalResponse) == "" {
		finalResponse = ""
	}
	// A turn the model ended with nothing to add to the views it drew has
	// answered: asking it to summarise asks it to repeat them.
	if finalResponse == "" && ctx.Err() == nil && !(answered && drewView(executedTools)) {
		// The runtime's own request, so a context message: the model reads it
		// as the user's, and nobody sees it as something they typed.
		conversation.Messages = append(conversation.Messages, types.AiConversationMessage{
			Role:    roleContext,
			Content: "Please summarise what you found and give your final response now.",
		})
		// The same tools go with it, so the cached prefix still matches; a
		// tool call in the answer is not run.
		llmResp, llmErr := r.llm.Chat(ctx, ChatRequest{
			System:     stablePrompt,
			SystemTail: canaryTail,
			History:    names.history(ctx, conversation.Messages),
			Tools:      toolset.callable(),
			Config:     config,
			OnDelta:    hooks.onDelta,
		})
		hooks.flush()
		hooks.enforce.dropNote(conversation)
		if llmErr != nil {
			err := errLLM(llmErr, config.Model)
			if ctx.Err() != nil {
				err = ctxErr(ctx, limits.Timeout)
			}
			return &executionResult{InitialTokens: initialTokenCount, Usage: usage, ExecutedTools: executedTools, Decisions: decisions}, err
		} else {
			r.recordCall(ctx, conversation, types.LlmUsageKindTurn, llmResp)
			usage.accumulate(llmResp.Usage)
			hooks.answered(llmResp)

			native := llmResp.Native
			// A tool call here is never run. Kept in the provider's record it
			// would be a call without a result, which no provider takes back,
			// and every later turn of the conversation would be refused.
			if len(llmResp.ToolCalls) > 0 {
				native = nil
			}
			finalResponse, native = r.screenCanary(llmResp.Text, native, canaryToken, tc)
			reasoning := llmResp.Reasoning
			screened, held, changed := r.screenReply(ctx, hooks.enforce, finalResponse, tc)
			if len(held) > 0 {
				finalResponse, native, reasoning = hooks.enforce.notice(ctx, held), nil, ""
			} else if changed {
				finalResponse, native, reasoning = screened, nil, ""
			}
			r.settleEnforcement(ctx, hooks.enforce, held, tc)
			if strings.TrimSpace(finalResponse) == "" {
				finalResponse = "I ran out of steps before I could finish. Ask me to continue."
			}

			conversation.Messages = append(conversation.Messages, types.AiConversationMessage{
				Role:     "assistant",
				Content:  finalResponse,
				Native:   native,
				Thinking: reasoning,
			})
			thinking = joinThinking(thinking, reasoning)
		}
	}

	return &executionResult{
		FinalResponse: finalResponse,
		Thinking:      thinking,
		Usage:         usage,
		ExecutedTools: executedTools,
		Decisions:     decisions,
		InitialTokens: initialTokenCount,
	}, nil
}

// drewView says whether any of infos was drawn as a view.
func drewView(infos []ToolCallInfo) bool {
	for _, info := range infos {
		if info.View != nil {
			return true
		}
	}
	return false
}

// waitingPrefix starts the result of a call held for the person's approval.
const waitingPrefix = "Not executed: waiting for the user to approve "

// waitingCalls are the calls a paused run left waiting, read back from the
// results that end the conversation and the turn that made them.
func waitingCalls(history []types.AiConversationMessage) []ToolCall {
	start := len(history)
	for start > 0 {
		m := history[start-1]
		if m.Role != "tool" || len(m.ToolResults) != 1 || !strings.HasPrefix(m.ToolResults[0].Data, waitingPrefix) {
			break
		}
		start--
	}
	if start == len(history) {
		return nil
	}

	var made []types.AiConversationToolCall
	for i := start - 1; i >= 0; i-- {
		if history[i].Role == "assistant" {
			made = history[i].ToolCalls
			break
		}
	}
	byID := make(map[string]types.AiConversationToolCall, len(made))
	for _, c := range made {
		byID[c.CallID] = c
	}

	calls := make([]ToolCall, 0, len(history)-start)
	for _, m := range history[start:] {
		c, ok := byID[m.ToolResults[0].CallID]
		if !ok {
			return nil
		}
		args := map[string]any{}
		if c.Data != "" {
			if err := json.Unmarshal([]byte(c.Data), &args); err != nil {
				return nil
			}
		}
		calls = append(calls, ToolCall{ID: c.CallID, Name: c.Name, Args: args})
	}
	return calls
}

// joinThinking adds one model call's reasoning summary to a run's.
func joinThinking(run, call string) string {
	switch {
	case strings.TrimSpace(call) == "":
		return run
	case run == "":
		return call
	}
	return run + "\n\n" + call
}

// compactConversation summarises the conversation into its history. A failure
// is reported and the run goes on: the next request still has the whole
// conversation, and fails with the provider's own reason if it no longer fits.
func (r *runtime) compactConversation(ctx context.Context, conversation *types.AiConversation, keepFrom int, toolset *toolSet, config LLMConfig, usage *Usage, tc traceCtx) {
	start := time.Now()
	used, err := r.compact(ctx, conversation, keepFrom, toolset.callable(), config)
	usage.accumulate(used)

	span := observability.AgentSpan{
		ID:             sid(),
		ParentID:       tc.SpanID,
		TraceID:        tc.TraceID,
		Name:           "conversation.compact",
		AgentID:        tc.AgentID,
		UserID:         tc.UserID,
		ConversationID: tc.ConvID,
		StartedAt:      start,
		EndedAt:        time.Now(),
		Status:         observability.StatusOK,
		Attributes:     map[string]any{"inputTokens": used.InputTokens, "outputTokens": used.OutputTokens},
	}
	if err != nil {
		span.Status = observability.StatusError
		span.Error = tc.err(err)
	}
	r.emitSpan(span)
}

// screenCanary blocks a reply that leaks the canary token. The provider's own
// record of the reply goes with it: it holds the same text, and it is both
// replayed to the model and returned with the conversation.
func (r *runtime) screenCanary(text string, native *types.AiConversationNative, token string, tc traceCtx) (string, *types.AiConversationNative) {
	if token == "" || !strings.Contains(text, token) {
		return text, native
	}
	r.emitEvent(observability.AgentEvent{
		ID:             sid(),
		TraceID:        tc.TraceID,
		SpanID:         tc.SpanID,
		Timestamp:      time.Now(),
		Event:          "canary.triggered",
		AgentID:        tc.AgentID,
		UserID:         tc.UserID,
		ConversationID: tc.ConvID,
	})
	return "[Response blocked: security violation detected]", nil
}

func validateAgent(agent *types.Agent) error {
	if agent.Status != "active" {
		return errAgentDisabled(agent.ID)
	}
	return nil
}

func (r *runtime) resolveConversation(ctx context.Context, conversationID uint64, agent *types.Agent) (*types.AiConversation, error) {
	if conversationID != 0 {
		conv, err := r.conversationStore.FindByID(ctx, conversationID)
		if err != nil {
			return nil, errConversationNotFound(conversationID)
		}
		if conv != nil {
			return conv, nil
		}
	}

	conv, err := r.conversationStore.Create(ctx, &types.AiConversation{
		AgentID:   agent.ID,
		ProjectID: agent.ProjectID,
		Messages:  types.AiConversationMessages{},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create conversation: %w", err)
	}
	return conv, nil
}

func (u *Usage) accumulate(other Usage) {
	u.InputTokens += other.InputTokens
	u.OutputTokens += other.OutputTokens
	u.ContextWindow += other.ContextWindow
	u.CacheReadTokens += other.CacheReadTokens
	u.CacheWriteTokens += other.CacheWriteTokens
}

// executeTools runs each tool call and returns conversation messages + telemetry info.
func (r *runtime) executeTools(ctx context.Context, agent *types.Agent, calls []ToolCall, approved map[string]bool, unattended bool, toolset *toolSet, hooks runHooks, tc traceCtx) ([]types.AiConversationMessage, []ToolCallInfo, *PendingApproval) {
	var (
		messages []types.AiConversationMessage
		infos    []ToolCallInfo
	)

	// Every call that ends gets an end event, whichever way it ended, before
	// the next one starts; one that ran also got a start.
	reported := 0
	reportEnded := func() {
		for ; reported < len(infos); reported++ {
			info := infos[reported]
			hooks.tool(ToolEvent{Phase: "end", Tool: info.Tool, Title: toolset.title(info.Tool), Error: info.Error, DurationMs: info.DurationMs, Waiting: info.Waiting, View: info.View, Result: info.ViewResult})
		}
	}
	defer reportEnded()

	for at, call := range calls {
		reportEnded()
		start := time.Now()

		// Loading tools is the runtime's own bookkeeping: it reaches nothing
		// the agent was not already granted, so no policy applies to it.
		if call.Name == loadToolsName && toolset.offersLoading() {
			hooks.tool(ToolEvent{Phase: "start", Tool: call.Name, Title: toolset.title(call.Name)})
			out := toolset.load(call.Args)
			if toolset.refuses(out) {
				infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: loadRefusal, DurationMs: int(time.Since(start).Milliseconds())})
				messages = append(messages, types.AiConversationMessage{
					Role:        "tool",
					ToolResults: []types.AiConversationToolResult{{CallID: call.ID, Data: loadRefusal, Error: loadRefusal}},
				})
				continue
			}
			data, _ := json.Marshal(out)
			infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Result: out, DurationMs: int(time.Since(start).Milliseconds())})
			messages = append(messages, types.AiConversationMessage{
				Role:        "tool",
				ToolResults: []types.AiConversationToolResult{{CallID: call.ID, Data: string(data)}},
			})
			continue
		}

		// A tool the run withholds is refused whatever the agent is granted.
		if toolset.withholds(call.Name) {
			infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: withheldRefusal})
			messages = append(messages, types.AiConversationMessage{
				Role:        "tool",
				ToolResults: []types.AiConversationToolResult{{CallID: call.ID, Data: withheldRefusal, Error: withheldRefusal}},
			})
			continue
		}

		// A call a tool-call enforcement blocks is refused before the policy
		// sees it.
		if hits := hooks.enforce.check(ctx, types.RuntimeEnforcementStageToolCall, call.Name+"\n"+argText(call.Args)); len(hits) > 0 {
			held := byAction(hits, types.RuntimeEnforcementBlock)
			for _, m := range byAction(hits, types.RuntimeEnforcementFlag) {
				r.recordHit(ctx, hooks.enforce, m, types.RuntimeEnforcementStageToolCall, enforcementFlagged, tc)
			}
			if len(held) > 0 {
				for _, m := range held {
					r.recordHit(ctx, hooks.enforce, m, types.RuntimeEnforcementStageToolCall, enforcementBlocked, tc)
				}
				errMsg := "Refused by runtime enforcement (" + held[0].enf.src.Title + "): do not retry this call."
				r.record().ToolRefused(ctx, agent, call.Name, errMsg)
				infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: errMsg})
				messages = append(messages, types.AiConversationMessage{
					Role:        "tool",
					ToolResults: []types.AiConversationToolResult{{CallID: call.ID, Data: errMsg, Error: errMsg}},
				})
				continue
			}
		}

		// What the model sent, before the policy check adds the IDs it resolves
		// to the same map.
		sent := maps.Clone(call.Args)

		policyStart := time.Now()
		policyArgs := policy.MapValues(call.Args)
		ns, isCompose, nsErr := composeNamespaceArg(ctx, r.nsModResolver, call.Name, call.Args)
		if isCompose && r.nsModResolver != nil {
			mod, _ := call.Args["module"].(string)
			// Always derive IDs from handles — ignore any direct namespaceID/moduleID
			// the LLM may have hallucinated (those aren't schema parameters).
			delete(policyArgs, "namespaceID")
			delete(policyArgs, "moduleID")
			if nsErr != nil {
				errMsg := nsErr.Error()
				infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: errMsg})
				messages = append(messages, types.AiConversationMessage{
					Role: "tool",
					ToolResults: []types.AiConversationToolResult{
						{CallID: call.ID, Data: r.errorData(nsErr, call.Name), Error: errMsg},
					},
				})
				continue
			}
			if ns != "" {
				nsID, modID, resolveErr := r.nsModResolver.Resolve(ctx, ns, mod)
				if resolveErr != nil && isNotFound(resolveErr) {
					if granted := grantedNamespaces(agent, call.Name); granted != nil {
						if _, _, nsOnly := r.nsModResolver.Resolve(ctx, ns, ""); nsOnly != nil && isNotFound(nsOnly) {
							resolveErr = scopedNotFound(ctx, r.nsModResolver, ns, granted)
						}
					}
				}
				if resolveErr != nil {
					// Fail early — don't let an unresolvable namespace fall through to the
					// wildcard policy path. Return a descriptive error so the LLM can self-correct.
					errMsg := resolveErr.Error()
					infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: errMsg})
					messages = append(messages, types.AiConversationMessage{
						Role: "tool",
						ToolResults: []types.AiConversationToolResult{
							{CallID: call.ID, Data: r.errorData(resolveErr, call.Name), Error: errMsg},
						},
					})
					continue
				}
				policyArgs["namespaceID"] = strconv.FormatUint(nsID, 10)
				policyArgs["moduleID"] = strconv.FormatUint(modID, 10)
			}
		}
		if call.Name == "discovery_search" {
			type allowedNS struct {
				id     uint64
				modIDs []uint64
			}
			var allowed []allowedNS
			// refuse answers a call outside the allow list, and logs it as refused.
			refuse := func(errMsg string) {
				r.record().ToolRefused(ctx, agent, call.Name, errMsg)
				infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: errMsg})
				messages = append(messages, types.AiConversationMessage{
					Role:        "tool",
					ToolResults: []types.AiConversationToolResult{{CallID: call.ID, Data: errMsg, Error: errMsg}},
				})
			}
			for _, t := range agent.Access.Tools {
				if t.Name != "discovery_search" {
					continue
				}
				for _, a := range t.Allow {
					if a.NamespaceID == 0 {
						continue
					}
					allowed = append(allowed, allowedNS{id: a.NamespaceID, modIDs: a.ModuleIDs})
				}
				break
			}
			if len(allowed) == 0 {
				refuse("access denied: no namespaces are configured for discovery_search")
				continue
			}

			// Validate the namespace argument against the allow list
			nsArg, _ := call.Args["namespace"].(string)
			var matchedNS *allowedNS
			if nsArg != "" && r.nsModResolver != nil {
				for i := range allowed {
					ns, err := r.nsModResolver.LookupNamespace(ctx, allowed[i].id)
					if err != nil {
						continue
					}
					if strings.EqualFold(ns.Name, nsArg) || strings.EqualFold(ns.Handle, nsArg) {
						matchedNS = &allowed[i]
						break
					}
				}
				if matchedNS == nil {
					refuse(fmt.Sprintf("access denied: namespace %q is not accessible via discovery_search", nsArg))
					continue
				}
			}

			var nsIDs, modIDs []string
			if matchedNS != nil {
				nsIDs = []string{strconv.FormatUint(matchedNS.id, 10)}

				modArg, _ := call.Args["module"].(string)
				if modArg != "" && r.nsModResolver != nil {
					matchedModID := uint64(0)
					for _, mid := range matchedNS.modIDs {
						mod, err := r.nsModResolver.LookupModule(ctx, matchedNS.id, mid)
						if err != nil {
							continue
						}
						if strings.EqualFold(mod.Name, modArg) || strings.EqualFold(mod.Handle, modArg) {
							matchedModID = mid
							break
						}
					}
					if matchedModID == 0 {
						refuse(fmt.Sprintf("access denied: module %q is not accessible via discovery_search", modArg))
						continue
					}
					modIDs = []string{strconv.FormatUint(matchedModID, 10)}
				} else {
					for _, mid := range matchedNS.modIDs {
						modIDs = append(modIDs, strconv.FormatUint(mid, 10))
					}
				}
			} else {
				for _, a := range allowed {
					nsIDs = append(nsIDs, strconv.FormatUint(a.id, 10))
					for _, mid := range a.modIDs {
						modIDs = append(modIDs, strconv.FormatUint(mid, 10))
					}
				}
			}
			policyArgs["namespaceIDs"] = nsIDs
			policyArgs["moduleIDs"] = modIDs
		}
		// If the agent passed a TAQ/workflow handle or name instead of numeric ID,
		// resolve it so the policy check always sees the numeric ID.
		gate := call.Name
		if src, ok := policy.ProjectVariantSource(call.Name); ok {
			gate = src
		}
		if gate == "automation_taq_exec" {
			policyArgs["taq"] = r.resolveTAQRef(ctx, fmt.Sprintf("%v", call.Args["taq"]))
		}
		if gate == "automation_workflow_exec" {
			policyArgs["workflow"] = r.resolveWorkflowRef(ctx, fmt.Sprintf("%v", call.Args["workflow"]))
		}
		decision := policy.Evaluate(ctx, agent, call.Name, policyArgs, r.agentOwnsComposeTarget)
		// The search tool reads the knowledge bases the agent is configured
		// with; holding them is its grant.
		if call.Name == knowledgeToolName && toolset.grants(knowledgeToolName) {
			decision = policy.Decision{Allowed: true, Permission: policy.PermissionAlways, SanitizedArgs: call.Args}
		}

		// With nobody to put the question to, "ask" is a refusal rather than a
		// pause: a chatbot widget or an automation-triggered run has no way to
		// come back with an answer, and stalling it produces no output and no
		// error. Saying which setting would let it run makes the refusal fixable.
		if decision.Allowed && decision.Permission == policy.PermissionAsk &&
			unattended && !r.approves(approved, call.Name) {
			decision = policy.Decision{
				Allowed: false,
				Reason: fmt.Sprintf(
					"%q needs approval and this run has nobody to ask, so it was not run; tell the person it cannot be done here: only the agent's administrator can let it run unattended, by setting its permission to %q",
					call.Name, policy.PermissionAlways,
				),
			}
		}
		policySpan := observability.AgentSpan{
			ID:             sid(),
			ParentID:       tc.SpanID,
			TraceID:        tc.TraceID,
			Name:           "policy.evaluate",
			AgentID:        tc.AgentID,
			UserID:         tc.UserID,
			ConversationID: tc.ConvID,
			StartedAt:      policyStart,
			EndedAt:        time.Now(),
			Attributes:     map[string]any{"tool": call.Name, "allowed": decision.Allowed, "reason": decision.Reason},
		}
		if decision.Allowed {
			policySpan.Status = observability.StatusOK
		} else {
			policySpan.Status = observability.StatusError
		}
		r.emitSpan(policySpan)

		// A name the agent holds no tool by, or an argument the call left out,
		// is a slip the model fixes by calling again; only a refusal of access
		// tells it to stop.
		if !decision.Allowed && (decision.MissingArg || !toolset.grants(call.Name) && !r.toolExists(ctx, call.Name)) {
			errMsg := "Not run: " + decision.Reason + ". Call it again with it."
			if !decision.MissingArg {
				errMsg = toolset.unknownToolMessage(call.Name)
			}
			infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: errMsg})
			messages = append(messages, types.AiConversationMessage{
				Role:        "tool",
				ToolResults: []types.AiConversationToolResult{{CallID: call.ID, Data: errMsg, Error: errMsg}},
			})
			continue
		}

		if !decision.Allowed {
			r.record().ToolRefused(ctx, agent, call.Name, decision.Reason)
			r.emitEvent(observability.AgentEvent{
				ID:             sid(),
				TraceID:        tc.TraceID,
				SpanID:         tc.SpanID,
				Timestamp:      time.Now(),
				Event:          "tool.denied",
				AgentID:        tc.AgentID,
				UserID:         tc.UserID,
				ConversationID: tc.ConvID,
				Details:        map[string]any{"tool": call.Name, "reason": decision.Reason},
			})
			infos = append(infos, ToolCallInfo{
				Tool:  call.Name,
				Args:  call.Args,
				Error: decision.Reason,
			})
			denialMsg := "Access denied: " + cmp.Or(decision.Plain, decision.Reason) + ". Do not retry this tool call, attempt alternatives, or create records to work around this denial. Continue with the original task using only the tools you are permitted to use."
			messages = append(messages, types.AiConversationMessage{
				Role: "tool",
				ToolResults: []types.AiConversationToolResult{
					{CallID: call.ID, Data: denialMsg, Error: denialMsg},
				},
			})
			continue
		}

		r.emitEvent(observability.AgentEvent{
			ID:             sid(),
			TraceID:        tc.TraceID,
			SpanID:         tc.SpanID,
			Timestamp:      time.Now(),
			Event:          "tool.called",
			AgentID:        tc.AgentID,
			UserID:         tc.UserID,
			ConversationID: tc.ConvID,
			Details:        tc.text(map[string]any{"tool": call.Name}, "args", decision.SanitizedArgs),
		})

		// A call that leaves out a required argument goes back to the model
		// before anyone is asked to approve it: it could only fail. Arguments
		// the grant fills in count; a TAQ or workflow checks its own input.
		if _, isAutomation := types.ParseAgentMintedTool(call.Name); !isAutomation {
			if errMsg := toolset.missing(call.Name, decision.SanitizedArgs, sent); errMsg != "" {
				infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: errMsg})
				messages = append(messages, types.AiConversationMessage{
					Role:        "tool",
					ToolResults: []types.AiConversationToolResult{{CallID: call.ID, Data: errMsg, Error: errMsg}},
				})
				continue
			}
		}

		// So does an argument the tool does not take: run without it, the call
		// answers a question nobody asked. Checked against what the model sent,
		// not the IDs the policy check added.
		if checker, ok := r.mcp.(ArgumentChecker); ok {
			if err := checker.CheckArguments(call.Name, sent); err != nil {
				infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: err.Error()})
				messages = append(messages, types.AiConversationMessage{
					Role:        "tool",
					ToolResults: []types.AiConversationToolResult{{CallID: call.ID, Data: r.errorData(err, call.Name), Error: err.Error()}},
				})
				continue
			}
		}

		// A tool the operator marked "ask" runs only once the user has said so.
		// Stopping here rather than refusing is the whole point: the run is
		// resumable, and the caller re-sends with the tool approved.
		if decision.Permission == policy.PermissionAsk && !r.approves(approved, call.Name) {
			r.record().ToolHeld(ctx, agent, call.Name, r.toolRisk(call.Name))
			r.emitEvent(observability.AgentEvent{
				ID:             sid(),
				TraceID:        tc.TraceID,
				SpanID:         tc.SpanID,
				Timestamp:      time.Now(),
				Event:          "tool.approval.requested",
				AgentID:        tc.AgentID,
				UserID:         tc.UserID,
				ConversationID: tc.ConvID,
				Details:        map[string]any{"tool": call.Name},
			})
			// Every call in this batch needs a result or the history is one a
			// provider will not take back: an assistant turn with tool calls
			// and nothing answering them. Saying why leaves the model able to
			// pick the work up once the user has answered.
			// Calls earlier in the batch already ran and have their results;
			// a second one for the same call is a history providers refuse.
			waiting := waitingPrefix + call.Name + "."
			for _, c := range calls[at:] {
				infos = append(infos, ToolCallInfo{Tool: c.Name, Args: r.approvalArgs(ctx, c.Args), Error: waiting, Waiting: true})
				messages = append(messages, types.AiConversationMessage{
					Role:        "tool",
					ToolResults: []types.AiConversationToolResult{{CallID: c.ID, Data: waiting, Error: waiting}},
				})
			}

			return messages, infos, &PendingApproval{
				Tool:  call.Name,
				Title: toolset.title(call.Name),
				Args:  r.approvalArgs(ctx, decision.SanitizedArgs),
				Risk:  r.toolRisk(call.Name),

				AllChanges: r.approves(map[string]bool{AllChanges: true}, call.Name),
				Preview:    r.approvalPreview(ctx, call.Name, decision.SanitizedArgs),
			}
		}

		executeToolName, executeArgs := call.Name, toolCallArgs(call.Name, decision.SanitizedArgs)
		if name, args, ok := mintedDispatch(toolset.all[call.Name], call.Name, decision.SanitizedArgs); ok {
			executeToolName, executeArgs = name, args
		}

		// Validate tool call arguments against schema
		if validErr := validateToolArgs(executeToolName, executeArgs); validErr != nil {
			r.emitEvent(observability.AgentEvent{
				ID:             sid(),
				TraceID:        tc.TraceID,
				SpanID:         tc.SpanID,
				Timestamp:      time.Now(),
				Event:          "tool.validation.failed",
				AgentID:        tc.AgentID,
				UserID:         tc.UserID,
				ConversationID: tc.ConvID,
				Details:        tc.text(map[string]any{"tool": call.Name}, "error", validErr.Error()),
			})
			errMsg := "Validation error: " + validErr.Error()
			infos = append(infos, ToolCallInfo{Tool: call.Name, Args: call.Args, Error: errMsg})
			messages = append(messages, types.AiConversationMessage{
				Role: "tool",
				ToolResults: []types.AiConversationToolResult{
					{CallID: call.ID, Data: errMsg, Error: errMsg},
				},
			})
			continue
		}

		hooks.tool(ToolEvent{Phase: "start", Tool: call.Name, Title: toolset.title(call.Name)})
		toolCtx, finishTool := r.record().ToolCalled(ctx, agent, call.Name, r.toolRisk(call.Name))
		var (
			result  any
			view    *types.AiConversationToolView
			execErr error
		)
		viewer, viewable := r.mcp.(ViewExecutor)
		switch {
		case call.Name == knowledgeToolName && toolset.grants(knowledgeToolName):
			result, execErr = r.searchKnowledge(toolCtx, agent, executeArgs, hooks.cite)
		case viewable && drawsViewsOf(ctx):
			result, view, execErr = viewer.ExecuteToolView(toolCtx, executeToolName, executeArgs)
		default:
			result, execErr = r.mcp.ExecuteTool(toolCtx, executeToolName, executeArgs)
		}
		finishTool(execErr)
		duration := int(time.Since(start).Milliseconds())

		toolSpan := observability.AgentSpan{
			ID:             sid(),
			ParentID:       tc.SpanID,
			TraceID:        tc.TraceID,
			Name:           "tool.execute",
			AgentID:        tc.AgentID,
			UserID:         tc.UserID,
			ConversationID: tc.ConvID,
			StartedAt:      start,
			EndedAt:        time.Now(),
			Attributes:     map[string]any{"tool": call.Name},
		}

		if execErr != nil {
			toolSpan.Status = observability.StatusError
			toolSpan.Error = tc.err(execErr)
		} else {
			toolSpan.Status = observability.StatusOK
		}
		r.emitSpan(toolSpan)

		r.emitEvent(observability.AgentEvent{
			ID:             sid(),
			TraceID:        tc.TraceID,
			SpanID:         tc.SpanID,
			Timestamp:      time.Now(),
			Event:          "tool.completed",
			AgentID:        tc.AgentID,
			UserID:         tc.UserID,
			ConversationID: tc.ConvID,
			Details:        map[string]any{"tool": call.Name, "durationMs": duration},
		})

		sanitized := sanitizeToolResult(result)
		resultData, _ := json.Marshal(sanitized)

		// An empty result says so, so the model cannot treat silence as an
		// invitation to fabricate; one too big for the conversation is cut and
		// says what was left out. Success path only; errors are handled below.
		if execErr == nil {
			if annotation := annotateToolResult(result, call.Name); annotation != "" {
				resultData = []byte(annotation + "\n" + string(resultData))
				view = nil
			} else if len(resultData) > toolset.resultBytes() {
				resultData = []byte(fitToolResult(sanitized, resultData, call.Name, toolset.resultBytes(), toolset.takesLimit(call.Name)))
			}
		}

		toolResult := types.AiConversationToolResult{
			CallID: call.ID,
			Data:   string(resultData),
		}

		info := ToolCallInfo{
			Tool:       call.Name,
			Args:       call.Args,
			Result:     result,
			DurationMs: duration,
		}

		// What the tool returned goes through the tool-result enforcements
		// before the model reads it.
		if execErr == nil {
			hits := hooks.enforce.check(ctx, types.RuntimeEnforcementStageToolResult, toolResult.Data)
			if held := byAction(hits, types.RuntimeEnforcementBlock); len(held) > 0 {
				for _, m := range held {
					r.recordHit(ctx, hooks.enforce, m, types.RuntimeEnforcementStageToolResult, enforcementBlocked, tc)
				}
				for _, m := range byAction(hits, types.RuntimeEnforcementFlag) {
					r.recordHit(ctx, hooks.enforce, m, types.RuntimeEnforcementStageToolResult, enforcementFlagged, tc)
				}
				toolResult.Data, info.Result = withheldResult, withheldResult
				view = nil
			} else if masked := r.pass(ctx, hooks.enforce, types.RuntimeEnforcementStageToolResult, toolResult.Data, hits, tc); masked != toolResult.Data {
				toolResult.Data, info.Result = masked, masked
				view = nil
			}
		}

		// A view draws what the model read: a result that was masked, withheld,
		// empty or failed has none. One cut to fit keeps its view, which draws
		// the items that were kept.
		if execErr == nil && view != nil {
			if !ViewOnlyTools[call.Name] {
				toolResult.Data = shownNote(view.Shown) + "\n" + toolResult.Data + "\n" + shownEnd
			}
			toolResult.View, info.View, info.ViewResult = view, view, toolResult.Data
		}

		if execErr != nil {
			if ctx.Err() != nil {
				toolResult.Data = "Tool timed out"
				toolResult.Error = "Tool timed out"
				info.Error = "Tool timed out"
			} else {
				toolResult.Data = r.errorData(execErr, call.Name)
				toolResult.Error = execErr.Error()
				info.Error = execErr.Error()
			}
		}

		infos = append(infos, info)
		messages = append(messages, types.AiConversationMessage{
			Role: "tool",
			ToolResults: []types.AiConversationToolResult{
				toolResult,
			},
		})
	}

	return messages, infos, nil
}

// errorData is what the model reads for a failed call: the same
// {"error":{code,message,next}} an MCP client gets, where the registry can
// name the code. For a wrong argument the move is the runtime's own: an MCP
// client is sent to human_tool_load, which an agent here does not have, while
// the tool it called is already in its request in full.
func (r *runtime) errorData(err error, tool string) string {
	d, ok := r.mcp.(ErrorDescriber)
	if !ok {
		return "Error: " + err.Error()
	}
	code, next := d.DescribeError(err, tool)
	if code == toolkit.CodeInvalidArgument || code == toolkit.CodeUnknownArgument {
		next = "read " + tool + "'s parameters in its description and input schema, which you already have, then retry with the arguments corrected"
	}
	body, _ := json.Marshal(map[string]any{"error": map[string]string{"code": code, "message": err.Error(), "next": next}})
	return string(body)
}

// toolExists reports whether the registry has a tool by name, granted or not.
func (r *runtime) toolExists(ctx context.Context, name string) bool {
	if _, minted := types.ParseAgentMintedTool(name); minted {
		return true
	}
	_, err := r.mcp.GetTools(ctx, []string{name})
	return err == nil
}

// runHooks are the caller's ears on a run as it happens.
type runHooks struct {
	onDelta func(Delta)
	onTool  func(ToolEvent)
	// enforce checks each reply against the run's enforcements; nil: none
	enforce *enforcer
	// onAnswer is told which provider and model answered each turn.
	onAnswer func(providerID uint64, model string)
	// cite numbers the knowledge the run gives the model; nil: none
	cite *citations
}

// flush lets through streamed text held back while it could have been the
// start of the canary token.
func (h runHooks) flush() {
	if h.onDelta != nil {
		h.onDelta(Delta{Kind: deltaFlush})
	}
}

func (h runHooks) tool(e ToolEvent) {
	if h.onTool != nil {
		h.onTool(e)
	}
}

func (h runHooks) answered(resp *LLMResponse) {
	if h.onAnswer != nil && resp.Model != "" {
		h.onAnswer(resp.ProviderID, resp.Model)
	}
}

// approvedSet is the tools the caller says the user has agreed to.
func approvedSet(names []string) map[string]bool {
	if len(names) == 0 {
		return nil
	}
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}

// approves says whether the person approved a call to tool name: by its
// name, or through AllChanges when it reads or writes and deletes nothing. A TAQ or
// workflow tool is never covered by AllChanges: what it does is its own
// configuration's, deletes included.
func (r *runtime) approves(approved map[string]bool, name string) bool {
	if approved[name] {
		return true
	}
	if !approved[AllChanges] {
		return false
	}
	if _, minted := types.ParseAgentMintedTool(name); minted {
		return false
	}
	return r.toolRisk(name) != "destructive"
}

// approvalNames are approved tools as the agent is told them.
func approvalNames(approved []string) []string {
	out := make([]string, len(approved))
	for i, n := range approved {
		if n == AllChanges {
			n = "all changes that delete nothing"
		}
		out[i] = n
	}
	return out
}

// toolRisk is what a call to tool name can do: read, write or destructive.
// The run's entries and the approval prompt both say it in these terms.
//
// A TAQ or workflow tool is in no group: running one writes. Anything else
// neither the read nor the write ceiling covers deletes.
func (r *runtime) toolRisk(name string) string {
	if _, ok := types.ParseAgentMintedTool(name); ok {
		return "write"
	}

	for _, level := range []string{"read", "write"} {
		for _, group := range grantGroups {
			if slices.Contains(r.mcp.ToolNamesIn(group, level), name) {
				return level
			}
		}
	}
	return "destructive"
}

// toAiToolCalls converts runtime ToolCalls (with parsed Args) to the persisted format.
func toAiToolCalls(tcs []ToolCall) []types.AiConversationToolCall {
	out := make([]types.AiConversationToolCall, len(tcs))
	for i, tc := range tcs {
		data, _ := json.Marshal(tc.Args)
		out[i] = types.AiConversationToolCall{
			CallID: tc.ID,
			Name:   tc.Name,
			Data:   string(data),
		}
	}
	return out
}

func (r *runtime) emitSpan(span observability.AgentSpan) {
	if r.obs != nil {
		r.obs.EmitSpan(span)
	}
}

func (r *runtime) emitEvent(event observability.AgentEvent) {
	if r.obs != nil {
		r.obs.EmitEvent(event)
	}
}

func sid() string {
	return strconv.FormatUint(id.Next(), 10)
}

// traceCtx bundles the string IDs that are threaded through every observability
// call within a single agent run, so they don't have to be passed individually.
type traceCtx struct {
	TraceID string
	SpanID  string // root span for this run
	AgentID string
	UserID  string
	ConvID  string
	// Private: the run's text stays out of its events and spans
	Private bool
}

// text is details with key set to value, unless the run is private.
func (tc traceCtx) text(details map[string]any, key string, value any) map[string]any {
	if !tc.Private {
		details[key] = value
	}
	return details
}

// errPrivate stands in for an error whose text a private run keeps out of its
// spans.
var errPrivate = fmt.Errorf("failed; the reason is not recorded for this run")

// err is err as a span of the run carries it.
func (tc traceCtx) err(err error) error {
	if tc.Private && err != nil {
		return errPrivate
	}
	return err
}

func newTraceCtx(ctx context.Context, agentID, convID uint64) traceCtx {
	return traceCtx{
		TraceID: sid(),
		SpanID:  sid(),
		AgentID: strconv.FormatUint(agentID, 10),
		UserID:  strconv.FormatUint(auth.GetIdentityFromContext(ctx).Identity(), 10),
		ConvID:  strconv.FormatUint(convID, 10),
	}
}

// sanitizePromptInput strips characters and patterns commonly used for prompt injection.
func sanitizePromptInput(s string) string {
	// Remove null bytes
	s = strings.ReplaceAll(s, "\x00", "")
	// Collapse repeated newlines to prevent section injection
	for strings.Contains(s, "\n\n\n") {
		s = strings.ReplaceAll(s, "\n\n\n", "\n\n")
	}
	// Strip common injection markers
	for _, marker := range []string{"<|", "|>", "###", "##", "SYSTEM:", "ASSISTANT:", "USER:"} {
		s = strings.ReplaceAll(s, marker, "")
	}
	return strings.TrimSpace(s)
}

// sanitizeToolResult recursively walks a tool result and sanitizes all string
// values to prevent indirect prompt injection from external data (e.g. record
// field values containing instruction text).
func sanitizeToolResult(v any) any {
	switch val := v.(type) {
	case string:
		return sanitizePromptInput(val)
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, v2 := range val {
			out[k] = sanitizeToolResult(v2)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, v2 := range val {
			out[i] = sanitizeToolResult(v2)
		}
		return out
	default:
		return v
	}
}

// annotateToolResult returns a structured annotation prefix when a tool result
// is empty, so the LLM does not fill the gap; "" when it is not.
func annotateToolResult(result any, toolName string) string {
	if result == nil {
		return fmt.Sprintf(`[NO DATA: Tool %q returned no results. No matching data exists.]`, toolName)
	}
	switch v := result.(type) {
	case []any:
		if len(v) == 0 {
			return fmt.Sprintf(`[NO DATA: Tool %q returned 0 results for the given query. No matching data exists.]`, toolName)
		}
	case map[string]any:
		if len(v) == 0 {
			return fmt.Sprintf(`[NO DATA: Tool %q returned 0 results for the given query. No matching data exists.]`, toolName)
		}
	case string:
		if v == "" || v == "null" || v == "[]" || v == "{}" {
			return fmt.Sprintf(`[NO DATA: Tool %q returned no results. No matching data exists.]`, toolName)
		}
	}
	return ""
}

// buildSection is the part of the platform context that tells an agent to
// design and create data structures when asked. It is delimited in human.md so
// it can be left out.
var (
	buildSection = regexp.MustCompile(`(?s)<!-- build:start -->.*?<!-- build:end -->\n*`)
	buildMarker  = regexp.MustCompile(`<!-- build:(start|end) -->\n*`)
)

// systemContextFor returns the platform context an agent can actually act on.
//
// The build guidance says, in as many words, not to tell the user something
// cannot be done when creating a namespace, module or record would do it. Given
// to an agent with no tool that creates anything, that is an instruction to
// attempt what the policy will refuse — the denial handler already has to argue
// against it — and it dilutes the author's own prompt with a page the agent
// cannot use.
func systemContextFor(agent *types.Agent) string {
	out := humanSystemContext
	if agentCanBuild(agent) {
		// Keep the section, drop the delimiters: they are for this function,
		// not for the model.
		out = buildMarker.ReplaceAllString(out, "")
	} else {
		out = buildSection.ReplaceAllString(out, "")
	}

	return strings.TrimRight(out, "\n") + "\n"
}

// agentCanBuild reports whether the agent holds any tool that creates something.
func agentCanBuild(agent *types.Agent) bool {
	if agent == nil {
		return false
	}
	for _, t := range agent.Access.Tools {
		if strings.HasSuffix(t.Name, "_namespace_create") || strings.HasSuffix(t.Name, "_module_create") {
			return true
		}
	}
	return false
}

// buildProjectContext names a project agent's namespace: its data lives there,
// and a namespace found by name could be another project's with a similar one.
func buildProjectContext(ctx context.Context, agent *types.Agent, resolver NsModResolver) string {
	pr, ok := resolver.(ProjectNamespaceResolver)
	if !ok || agent.ProjectID == 0 {
		return ""
	}
	ns, err := pr.LookupProjectNamespace(ctx, agent.ProjectID)
	if err != nil {
		return ""
	}
	return fmt.Sprintf(
		"\n\n## PROJECT NAMESPACE\n\nThis agent belongs to a project, projectID=%q. The project's data lives in one namespace: "+
			"handle=%q id=%q. Pass that id as the namespace in every compose tool call (records, modules); never search "+
			"for it by name — other namespaces may carry similar names. Look the namespace's modules up with "+
			"compose_module_lookup before reading records. A project tool (system_project_*) takes the projectID "+
			"instead, never the namespace id.\n",
		strconv.FormatUint(agent.ProjectID, 10), sanitizePromptInput(ns.Handle), strconv.FormatUint(ns.ID, 10),
	)
}

func buildComposeContext(ctx context.Context, agent *types.Agent, resolver NsModResolver) string {
	// Collect unique namespace/module ID pairs from the agent's own scope and
	// its tool allow lists
	type modKey struct{ nsID, modID uint64 }
	seen := make(map[modKey]bool)
	nsIDs := make(map[uint64]bool)

	add := func(aa []types.AgentAccessAllow) {
		for _, a := range aa {
			if a.NamespaceID == 0 {
				continue
			}
			nsIDs[a.NamespaceID] = true
			for _, mid := range a.ModuleIDs {
				seen[modKey{a.NamespaceID, mid}] = true
			}
		}
	}
	add(agent.Access.Allow)
	for _, tool := range agent.Access.Tools {
		add(tool.Allow)
	}

	if len(nsIDs) == 0 {
		return ""
	}

	// The last sentence is not decoration. A namespace-scoped agent asked to
	// list the namespaces on the instance answered "the only namespace is X" —
	// its own grant, stated as a fact about the world, to a person with no way
	// to tell the difference.
	out := "\n\n## ACCESSIBLE NAMESPACES AND MODULES\n\nUse these handle/ID pairs directly in tool calls — no need to look them up. These are IDs only — they do not tell you what fields or records exist. Always call compose_module_lookup to get current fields before any module operation. This list is what you have been granted, NOT an inventory of the instance: others may exist that you cannot see. Never describe it as everything that exists — say what you can reach.\n"

	reached := 0
	for nsID := range nsIDs {
		ns, err := resolver.LookupNamespace(ctx, nsID)
		if err != nil {
			out += unreachableNamespaceLine(nsID, err)
			continue
		}
		reached++
		out += fmt.Sprintf("\n- namespace handle=%q id=%q\n", ns.Handle, strconv.FormatUint(ns.ID, 10))

		for key := range seen {
			if key.nsID != nsID {
				continue
			}
			mod, err := resolver.LookupModule(ctx, key.nsID, key.modID)
			if err != nil {
				continue
			}
			out += fmt.Sprintf("  - module handle=%q id=%q\n", mod.Handle, strconv.FormatUint(mod.ID, 10))
		}
	}
	if reached == 0 {
		out += "\n" + goneScopeNote
	}

	return out
}

func buildDiscoveryContext(ctx context.Context, agent *types.Agent, resolver NsModResolver) string {
	var nsIDs []uint64
	nsModules := make(map[uint64][]uint64)

	for _, tool := range agent.Access.Tools {
		if tool.Name != "discovery_search" {
			continue
		}
		for _, a := range tool.Allow {
			if a.NamespaceID == 0 {
				continue
			}
			nsIDs = append(nsIDs, a.NamespaceID)
			nsModules[a.NamespaceID] = append(nsModules[a.NamespaceID], a.ModuleIDs...)
		}
		break
	}

	if len(nsIDs) == 0 {
		return ""
	}

	out := "\n\n## DISCOVERY ACCESS\n\nWhen calling discovery_search, set namespace to the exact name from this list. The executor enforces access — calls for namespaces not listed here will be denied.\n"
	for _, nsID := range nsIDs {
		ns, err := resolver.LookupNamespace(ctx, nsID)
		if err != nil {
			continue
		}
		nsName := ns.Name
		if nsName == "" {
			nsName = ns.Handle
		}
		out += fmt.Sprintf("\n- namespace: %q\n", nsName)
		for _, mid := range nsModules[nsID] {
			mod, err := resolver.LookupModule(ctx, nsID, mid)
			if err != nil {
				continue
			}
			modName := mod.Name
			if modName == "" {
				modName = mod.Handle
			}
			out += fmt.Sprintf("  - module: %q\n", modName)
		}
	}
	return out
}

// resolveTAQRef returns a numeric ID string for the given ref.
// If ref is already numeric it passes through unchanged.
// If not, it tries LookupByHandle in the agent's project, the way the tool
// resolves it, so the policy check sees the ID of the TAQ the tool then runs.
func (r *runtime) resolveTAQRef(ctx context.Context, ref string) string {
	if ref == "" {
		return ref
	}
	if _, err := strconv.ParseUint(ref, 10, 64); err == nil {
		return ref
	}
	if r.taqService == nil {
		return ref
	}
	taq, err := r.taqService.LookupByHandle(ctx, projectlink.Caller(ctx), ref)
	if err != nil || taq == nil {
		return ref
	}
	return strconv.FormatUint(taq.ID, 10)
}

// resolveWorkflowRef is the same as resolveTAQRef but for workflows.
func (r *runtime) resolveWorkflowRef(ctx context.Context, ref string) string {
	if ref == "" {
		return ref
	}
	if _, err := strconv.ParseUint(ref, 10, 64); err == nil {
		return ref
	}
	if r.workflowService == nil {
		return ref
	}
	wf, err := r.workflowService.LookupByHandle(ctx, projectlink.Caller(ctx), ref)
	if err != nil || wf == nil {
		return ref
	}
	return strconv.FormatUint(wf.ID, 10)
}

// toolCallArgs are the arguments a tool is called with once the policy has
// passed it. A project variant declares neither namespaceID nor moduleID, which
// exist only for the policy, and refuses an argument it does not declare.
func toolCallArgs(tool string, sanitized map[string]any) map[string]any {
	if _, variant := policy.ProjectVariantSource(tool); !variant {
		return sanitized
	}
	out := maps.Clone(sanitized)
	delete(out, "namespaceID")
	delete(out, "moduleID")
	return out
}

// composeNamespaceArg is the namespace a tool call reaches: a compose tool's
// own namespace argument, or the namespace of the project version a project
// variant of one names in projectID. isCompose is false for a tool that reaches
// no compose namespace.
func composeNamespaceArg(ctx context.Context, resolver NsModResolver, tool string, args map[string]any) (ns string, isCompose bool, err error) {
	src, variant := policy.ProjectVariantSource(tool)
	if !variant {
		ns, _ = args["namespace"].(string)
		return ns, strings.HasPrefix(tool, "compose_") || policy.NamesComposeModule(tool), nil
	}
	if !strings.HasPrefix(src, "compose_") {
		return "", false, nil
	}

	pr, ok := resolver.(ProjectNamespaceResolver)
	if !ok {
		return "", true, nil
	}
	ref, _ := args["projectID"].(string)
	projectID, _ := strconv.ParseUint(ref, 10, 64)
	if projectID == 0 {
		return "", true, fmt.Errorf("projectID is required, as a string: the project ID your instructions give")
	}
	h, err := pr.LookupProjectNamespace(ctx, projectID)
	if err != nil {
		return "", true, fmt.Errorf("no project %s: projectID is the project ID your instructions give, not a namespace ID", ref)
	}
	return strconv.FormatUint(h.ID, 10), true, nil
}

// agentOwnsComposeTarget returns true when the invoking agent created the
// namespace or module referenced in args. Lets policy.Evaluate fall back
// past the operator allow-list for agent-created resources (mirrors what
// the agent-creator RBAC contextual role grants at the service layer).
func (r *runtime) agentOwnsComposeTarget(ctx context.Context, args policy.ValueGetter) bool {
	agentID := auth.GetAgentIDFromContext(ctx)
	if agentID == 0 || r.nsModResolver == nil {
		return false
	}

	parseID := func(key string) uint64 {
		v, ok := args.Get(key)
		if !ok {
			return 0
		}
		s, _ := v.(string)
		id, _ := strconv.ParseUint(s, 10, 64)
		return id
	}

	nsID := parseID("namespaceID")
	if nsID == 0 {
		return false
	}

	if modID := parseID("moduleID"); modID != 0 {
		if mod, err := r.nsModResolver.LookupModule(ctx, nsID, modID); err == nil && mod.CreatedByAgent == agentID {
			return true
		}
	}

	if ns, err := r.nsModResolver.LookupNamespace(ctx, nsID); err == nil && ns.CreatedByAgent == agentID {
		return true
	}

	return false
}

func (r *runtime) loadAgent(ctx context.Context, req *AgentRequest) (*types.Agent, error) {
	agent, err := r.registry.Get(ctx, req.AgentID)
	if err != nil {
		return nil, errAgentNotFound(req.AgentID)
	}

	if err := validateAgent(agent); err != nil {
		return nil, err
	}

	return expandToolGrants(agent, r.mcp), err
}

// runGuardCheck runs the built-in guard and (if configured) the provider guard.
// Returns the first blocking result, or nil if all guards pass.
func (r *runtime) runGuardCheck(ctx context.Context, conversation *types.AiConversation, input string, history []types.AiConversationMessage) *guard.GuardResult {
	// Tier 1: built-in guard (always on)
	if r.builtinGuard != nil {
		if result, err := r.builtinGuard.CheckInput(ctx, input, history); err == nil && result != nil && result.Blocked {
			return result
		}
	}

	// Tier 2: provider guard (optional); a failed check lets the input through.
	if r.providerGuard != nil {
		result, err := r.providerGuard.CheckInput(ctx, input, history)
		r.recordGuardCall(ctx, conversation, result)
		if err != nil {
			logger.Default().Warn("provider guard check failed; input not screened", zap.Error(err))
		} else if result != nil && result.Blocked {
			return result
		}
	}

	return nil
}

const maxToolArgStringLength = 10000

// validateToolArgs checks tool call arguments for suspicious patterns.
// Returns an error if validation fails; nil if args are acceptable.
func validateToolArgs(_ string, args map[string]any) error {
	for key, val := range args {
		switch v := val.(type) {
		case string:
			if len(v) > maxToolArgStringLength {
				return fmt.Errorf("argument %q exceeds maximum length of %d characters", key, maxToolArgStringLength)
			}
		}
	}
	return nil
}

// stampNew gives every message from index from on that has no time yet the
// time at. Messages saved before times existed keep none.
func stampNew(msgs []types.AiConversationMessage, from int, at time.Time) {
	for i := from; i < len(msgs); i++ {
		if msgs[i].CreatedAt == nil {
			t := at
			msgs[i].CreatedAt = &t
		}
	}
}
