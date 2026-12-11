package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	automationService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	pkgAuth "github.com/crusttech/human/server/pkg/auth"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/agentic/observability"
	"github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/types"
)

type (
	chatbotSession struct {
		actionlog actionlog.Recorder
		store     store.Storer

		// Orchestration deps; wired post-init via WithDeps. nil-safe — methods
		// that need them no-op or error when unset.
		bus     *observability.Bus
		runtime previewAgenticRunner
		agent   previewAgentLookup
		conv    previewConvService

		// hooks runs hook TAQs; nil means automationService.DefaultNgAutomation
		hooks chatbotHookRunner
	}

	chatbotHookRunner interface {
		ExecAndWait(ctx context.Context, automationID uint64, p automationTypes.NgAutomationExecParams) (*execTypes.ExecutionResult, error)
	}
)

func ChatbotSession() *chatbotSession {
	return &chatbotSession{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
	}
}

// Create new chatbot session
func (svc *chatbotSession) Create(ctx context.Context, new *types.ChatbotSession) (*types.ChatbotSession, error) {
	err := func() error {
		if new.ID == 0 {
			new.ID = nextID()
		}
		new.CreatedAt = *now()
		new.Status = "active"
		new.CurrentStep = 0

		// A session is always started against a chatbot, so inherit that chatbot's
		// owning project. A missing chatbot is not fatal here (the session is still
		// valid); it just stays unattributed.
		if new.ProjectID == 0 && new.ChatbotID != 0 {
			if cb, err := store.LookupChatbotByID(ctx, svc.store, new.ChatbotID); err == nil && cb != nil {
				new.ProjectID = cb.ProjectID
			}
		}

		if err := store.CreateChatbotSession(ctx, svc.store, new); err != nil {
			return err
		}

		// This action is hand-built (it does not go through the generated
		// ToAction), so the resource's project has to be stamped explicitly.
		svc.actionlog.Record(ctx, &actionlog.Action{
			Resource:          "chatbot-session",
			Action:            "create",
			ResourceProjectID: new.ProjectID,
		})

		return nil
	}()

	return new, err
}

// FindByID load session by ID
func (svc *chatbotSession) FindByID(ctx context.Context, ID uint64) (*types.ChatbotSession, error) {
	return store.LookupChatbotSessionByID(ctx, svc.store, ID)
}

// FindByChatbotID find session by chatbot ID
func (svc *chatbotSession) FindByChatbotID(ctx context.Context, chatbotID uint64) (*types.ChatbotSession, error) {
	return store.LookupChatbotSessionByChatbotID(ctx, svc.store, chatbotID)
}

// Search sessions by filter
func (svc *chatbotSession) Search(ctx context.Context, f types.ChatbotSessionFilter) (types.ChatbotSessionSet, types.ChatbotSessionFilter, error) {
	return store.SearchChatbotSessions(ctx, svc.store, f)
}

// FindStepsBySession returns all steps for a session in order
func (svc *chatbotSession) FindStepsBySession(ctx context.Context, sessionID uint64) (types.ChatbotSessionStepSet, error) {
	set, _, err := store.SearchChatbotSessionSteps(ctx, svc.store, types.ChatbotSessionStepFilter{
		SessionID: sessionID,
	})
	return set, err
}

// UpdateStatus update session status
func (svc *chatbotSession) UpdateStatus(ctx context.Context, id uint64, status string) error {
	s, err := svc.FindByID(ctx, id)
	if err != nil {
		return err
	}

	s.Status = status
	s.UpdatedAt = now()

	return store.UpdateChatbotSession(ctx, svc.store, s)
}

// UpdateCurrentStep sets the session pointer to the given scenario index.
func (svc *chatbotSession) UpdateCurrentStep(ctx context.Context, id uint64, idx int) error {
	s, err := svc.FindByID(ctx, id)
	if err != nil {
		return err
	}
	s.CurrentStep = idx
	s.UpdatedAt = now()
	return store.UpdateChatbotSession(ctx, svc.store, s)
}

// CreateStep create new session step
func (svc *chatbotSession) CreateStep(ctx context.Context, step *types.ChatbotSessionStep) (*types.ChatbotSessionStep, error) {
	if step.ID == 0 {
		step.ID = nextID()
	}
	step.CreatedAt = *now()
	step.Status = "active"

	if err := store.CreateChatbotSessionStep(ctx, svc.store, step); err != nil {
		return nil, err
	}

	return step, nil
}

// FindStepByID find step by ID
func (svc *chatbotSession) FindStepByID(ctx context.Context, id uint64) (*types.ChatbotSessionStep, error) {
	return store.LookupChatbotSessionStepByID(ctx, svc.store, id)
}

// FindStepBySession find current active step in session (most recent active row).
func (svc *chatbotSession) FindStepBySession(ctx context.Context, sessionID uint64) (*types.ChatbotSessionStep, error) {
	steps, _, err := store.SearchChatbotSessionSteps(ctx, svc.store, types.ChatbotSessionStepFilter{
		SessionID: sessionID,
		Status:    "active",
		Paging:    filter.Paging{Limit: 1},
	})
	if err != nil {
		return nil, err
	}
	if len(steps) == 0 {
		return store.LookupChatbotSessionStepBySessionID(ctx, svc.store, sessionID)
	}
	return steps[0], nil
}

// FindStepBySessionAndIndex returns the step row for a (session, scenarioIndex) pair if one exists.
func (svc *chatbotSession) FindStepBySessionAndIndex(ctx context.Context, sessionID uint64, scenarioIndex int) (*types.ChatbotSessionStep, error) {
	steps, _, err := store.SearchChatbotSessionSteps(ctx, svc.store, types.ChatbotSessionStepFilter{
		SessionID: sessionID,
		Check: func(s *types.ChatbotSessionStep) (bool, error) {
			return s.ScenarioIndex == scenarioIndex, nil
		},
	})
	if err != nil {
		return nil, err
	}
	if len(steps) == 0 {
		return nil, nil
	}
	return steps[0], nil
}

// CompleteStep mark step as complete
func (svc *chatbotSession) CompleteStep(ctx context.Context, stepID uint64) error {
	step, err := svc.FindStepByID(ctx, stepID)
	if err != nil {
		return err
	}

	step.Status = "complete"
	step.UpdatedAt = now()

	return store.UpdateChatbotSessionStep(ctx, svc.store, step)
}

// StartStep creates a new step row (if not already present) for the given scenario
// index and runs the scenario's before-automation. Returns the step in "active"
// state on success, or "failed" if a synchronous before-automation errored.
func (svc *chatbotSession) StartStep(
	ctx context.Context,
	sessionID uint64,
	scenario *types.ChatbotScenario,
	conversationID uint64,
	scenarioIndex int,
) (*types.ChatbotSessionStep, error) {
	step, err := svc.FindStepBySessionAndIndex(ctx, sessionID, scenarioIndex)
	if err != nil {
		return nil, fmt.Errorf("lookup step: %w", err)
	}

	if step == nil {
		step, err = svc.CreateStep(ctx, &types.ChatbotSessionStep{
			SessionID:      sessionID,
			ScenarioIndex:  scenarioIndex,
			ConversationID: conversationID,
			Status:         "active",
		})
		if err != nil {
			return nil, fmt.Errorf("create step: %w", err)
		}
	}

	_ = svc.UpdateCurrentStep(ctx, sessionID, scenarioIndex)

	if scenario != nil {
		if err := svc.runStepHook(ctx, scenario.Automation.Before, scenario, sessionID, step.ID, "before"); err != nil {
			step.Status = "failed"
			_ = store.UpdateChatbotSessionStep(ctx, svc.store, step)
			return step, fmt.Errorf("before automation: %w", err)
		}
	}

	return step, nil
}

// FinalizeStep marks the step complete and runs the scenario's after-automation.
// After-automation errors are recorded but do not bubble up.
func (svc *chatbotSession) FinalizeStep(
	ctx context.Context,
	stepID uint64,
	sessionID uint64,
	scenario *types.ChatbotScenario,
) error {
	if err := svc.CompleteStep(ctx, stepID); err != nil {
		return fmt.Errorf("complete step: %w", err)
	}

	if scenario != nil {
		if err := svc.runStepHook(ctx, scenario.Automation.After, scenario, sessionID, stepID, "after"); err != nil {
			svc.actionlog.Record(ctx, &actionlog.Action{
				Resource: "chatbot-session-step",
				Action:   "automation-error",
				Error:    err.Error(),
			})
		}
	}
	return nil
}

// runHook dispatches a single automation hook as runAs, the user of the
// scenario it belongs to. Sync hooks block and surface errors to the caller;
// async hooks fire-and-forget and always return nil. An empty hook (no
// automation resource) is a no-op.
func (svc *chatbotSession) runHook(ctx context.Context, projectID, runAs uint64, hook types.ChatbotAutomationHook, vars *expr.Vars, phase string) error {
	if hook.Automation == "" {
		return nil
	}
	if hook.Async {
		svc.invokeAutomationAsync(ctx, projectID, runAs, hook.Automation, vars, phase)
		return nil
	}
	return svc.invokeAutomation(ctx, projectID, runAs, hook.Automation, vars, "", "")
}

// handoffRunAs is the run-as user of the scenario a handoff was raised in
func (svc *chatbotSession) handoffRunAs(ctx context.Context, cb *types.Chatbot, sessionID uint64, h *types.ChatbotSessionHandoff) uint64 {
	var step *types.ChatbotSessionStep
	if h != nil && h.StepID != 0 {
		step, _ = store.LookupChatbotSessionStepByID(ctx, svc.store, h.StepID)
	}
	if step == nil {
		step, _ = svc.FindStepBySession(ctx, sessionID)
	}
	if step == nil || step.ScenarioIndex < 0 || step.ScenarioIndex >= len(cb.Scenarios) {
		return 0
	}
	return cb.Scenarios[step.ScenarioIndex].RunAs
}

// RequestHandoff request handoff from AI to human
func (svc *chatbotSession) RequestHandoff(ctx context.Context, sessionID, stepID uint64) (*types.ChatbotSessionHandoff, error) {
	if err := svc.UpdateStatus(ctx, sessionID, "handoff_requested"); err != nil {
		return nil, err
	}

	h := &types.ChatbotSessionHandoff{
		ID:          nextID(),
		SessionID:   sessionID,
		StepID:      stepID,
		Status:      "requested",
		InitiatedAt: *now(),
		CreatedAt:   *now(),
	}

	if err := store.CreateChatbotSessionHandoff(ctx, svc.store, h); err != nil {
		return nil, err
	}

	svc.actionlog.Record(ctx, &actionlog.Action{
		Resource: "chatbot-session-handoff",
		Action:   "request",
	})

	svc.runHandoffHook(ctx, sessionID, h, "onRequested", func(hd *types.ChatbotHandoff) types.ChatbotAutomationHook {
		return hd.Automation.OnRequested
	})

	return h, nil
}

// ActivateHandoff mark handoff as active
func (svc *chatbotSession) ActivateHandoff(ctx context.Context, handoffID uint64) error {
	h, err := svc.FindHandoffByID(ctx, handoffID)
	if err != nil {
		return err
	}

	h.Status = "active"
	h.UpdatedAt = now()

	if err := store.UpdateChatbotSessionHandoff(ctx, svc.store, h); err != nil {
		return err
	}

	if err := svc.UpdateStatus(ctx, h.SessionID, "handoff_active"); err != nil {
		return err
	}

	svc.runHandoffHook(ctx, h.SessionID, h, "onAccepted", func(hd *types.ChatbotHandoff) types.ChatbotAutomationHook {
		return hd.Automation.OnAccepted
	})

	return nil
}

// runHandoffHook resolves the chatbot's handoff automation config for the
// session and dispatches the requested hook. No-op when the chatbot, session,
// or hook is missing, or when handoff is disabled on the chatbot.
func (svc *chatbotSession) runHandoffHook(
	ctx context.Context,
	sessionID uint64,
	h *types.ChatbotSessionHandoff,
	phase string,
	pick func(*types.ChatbotHandoff) types.ChatbotAutomationHook,
) {
	sess, err := svc.FindByID(ctx, sessionID)
	if err != nil || sess == nil {
		return
	}
	cb, err := store.LookupChatbotByID(ctx, svc.store, sess.ChatbotID)
	if err != nil || cb == nil || !cb.Handoff.Enabled {
		return
	}
	hook := pick(&cb.Handoff)
	if hook.Automation == "" {
		return
	}

	vars := &expr.Vars{}
	_ = vars.Set("chatbotID", strconv.FormatUint(cb.ID, 10))
	_ = vars.Set("sessionID", strconv.FormatUint(sessionID, 10))
	if h != nil {
		_ = vars.Set("handoffID", strconv.FormatUint(h.ID, 10))
		_ = vars.Set("stepID", strconv.FormatUint(h.StepID, 10))
	}

	if err := svc.runHook(ctx, cb.ProjectID, svc.handoffRunAs(ctx, cb, sessionID, h), hook, vars, phase); err != nil {
		svc.actionlog.Record(ctx, &actionlog.Action{
			Resource: "chatbot-session-handoff",
			Action:   "automation-error",
			Error:    fmt.Sprintf("%s: %v", phase, err),
		})
	}
}

// CloseHandoff terminates the handoff and resumes the session at the same step.
// Status flips back to "active" so the AI loop can pick up further user messages.
func (svc *chatbotSession) CloseHandoff(ctx context.Context, handoffID uint64) error {
	h, err := svc.FindHandoffByID(ctx, handoffID)
	if err != nil {
		return err
	}

	n := now()
	h.Status = "closed"
	h.ClosedAt = n
	h.UpdatedAt = n

	if err := store.UpdateChatbotSessionHandoff(ctx, svc.store, h); err != nil {
		return err
	}

	return svc.UpdateStatus(ctx, h.SessionID, "active")
}

// FindHandoffByID find handoff by ID
func (svc *chatbotSession) FindHandoffByID(ctx context.Context, id uint64) (*types.ChatbotSessionHandoff, error) {
	return store.LookupChatbotSessionHandoffByID(ctx, svc.store, id)
}

// findSessionHandoff returns the handoff only when it belongs to sessionID;
// a handoff of another session reads as not found.
func (svc *chatbotSession) findSessionHandoff(ctx context.Context, sessionID, handoffID uint64) (*types.ChatbotSessionHandoff, error) {
	h, err := svc.FindHandoffByID(ctx, handoffID)
	if err != nil || h == nil || h.SessionID != sessionID {
		return nil, ChatbotSessionErrHandoffNotFound()
	}
	return h, nil
}

// FindHandoffBySession find active handoff for session
func (svc *chatbotSession) FindHandoffBySession(ctx context.Context, sessionID uint64) (*types.ChatbotSessionHandoff, error) {
	return store.LookupChatbotSessionHandoffBySessionID(ctx, svc.store, sessionID)
}

// FindLiveHandoffBySession returns the live (requested or active) handoff for a
// session, preferring active over requested. Returns nil with no error when the
// session has no live handoff.
func (svc *chatbotSession) FindLiveHandoffBySession(ctx context.Context, sessionID uint64) (*types.ChatbotSessionHandoff, error) {
	hh, _, err := store.SearchChatbotSessionHandoffs(ctx, svc.store, types.ChatbotSessionHandoffFilter{
		SessionID: sessionID,
		Paging:    filter.Paging{Limit: 1000},
	})
	if err != nil {
		return nil, err
	}
	var requested *types.ChatbotSessionHandoff
	for _, h := range hh {
		if h.ClosedAt != nil {
			continue
		}
		switch h.Status {
		case "active":
			return h, nil
		case "requested":
			if requested == nil {
				requested = h
			}
		}
	}
	return requested, nil
}

// AppendOperatorMessage appends an operator turn to the conversation tied to
// the handoff's step. The handoff must be in "active" state. Returns the
// conversation ID so the caller can emit SSE without re-resolving the step.
// Used by the legacy operator console; the fat SendOperatorMessage below is
// the canonical path for the aggregated session API.
func (svc *chatbotSession) AppendOperatorMessage(ctx context.Context, handoffID uint64, message string) (uint64, error) {
	h, err := svc.FindHandoffByID(ctx, handoffID)
	if err != nil {
		return 0, err
	}
	if h == nil {
		return 0, fmt.Errorf("handoff not found")
	}
	if h.Status != "active" {
		return 0, fmt.Errorf("handoff not active")
	}

	step, err := svc.FindStepByID(ctx, h.StepID)
	if err != nil {
		return 0, fmt.Errorf("step lookup: %w", err)
	}
	if step == nil || step.ConversationID == 0 {
		return 0, fmt.Errorf("step has no conversation")
	}

	conv, err := store.LookupAiConversationByID(ctx, svc.store, step.ConversationID)
	if err != nil {
		return 0, fmt.Errorf("conversation lookup: %w", err)
	}
	if conv == nil {
		return 0, fmt.Errorf("conversation not found")
	}

	// Operator attribution is left empty here — AppendOperatorMessage is the
	// legacy ChatbotHandoffController path which doesn't carry an operator
	// label. Kept for compatibility; live callers use SendOperatorMessage.
	conv.Messages = append(conv.Messages, types.AiConversationMessage{
		Role:    "assistant",
		Content: message,
	})
	if err := store.UpdateAiConversation(ctx, svc.store, conv); err != nil {
		return 0, err
	}
	return conv.ID, nil
}

// FindPendingHandoffs find all pending handoffs (requested or active)
func (svc *chatbotSession) FindPendingHandoffs(ctx context.Context) ([]*types.ChatbotSessionHandoff, error) {
	f := types.ChatbotSessionHandoffFilter{
		Status: "requested",
		Paging: filter.Paging{Limit: 1000},
	}

	hh, _, err := store.SearchChatbotSessionHandoffs(ctx, svc.store, f)
	if err != nil {
		return nil, err
	}

	return hh, nil
}

// invokeAutomationAsync dispatches an automation in the background and logs
// failures via actionlog. The caller does not wait and errors do not surface
// to the step lifecycle.
func (svc *chatbotSession) invokeAutomationAsync(_ context.Context, projectID, runAs uint64, resourceID string, vars *expr.Vars, phase string) {
	// Snapshot the identity so the goroutine doesn't outlive the request ctx.
	svcCtx := pkgAuth.SetIdentityToContext(context.Background(), pkgAuth.ServiceUser())
	go func() {
		if err := svc.invokeAutomation(svcCtx, projectID, runAs, resourceID, vars, "", ""); err != nil {
			svc.actionlog.Record(svcCtx, &actionlog.Action{
				Resource: "chatbot-session-step",
				Action:   "automation-error",
				Error:    fmt.Sprintf("%s (async): %v", phase, err),
			})
		}
	}()
}

// invokeAutomation executes an automation by resource identifier synchronously, refusing one
// that belongs to a project other than projectID. It is invoked as runAs, the scenario's
// user, or without one as the TAQ's own run-as user, and only when that user may execute
// the TAQ; the TAQ's run-as user, when it has one, is who it runs as. A hook with neither
// does not run.
// Resource format: corteza::automation:ng-automation/{ID}
// eventType and resourceType are passed to the TAQ for trigger InputSchema validation;
// pass empty strings to fall back to first-trigger behaviour (used by handoff hooks).
func (svc *chatbotSession) invokeAutomation(ctx context.Context, projectID, runAs uint64, resourceID string, vars *expr.Vars, eventType, resourceType string) error {
	runner := svc.hooks
	if runner == nil {
		if automationService.DefaultNgAutomation == nil {
			return fmt.Errorf("automation service not available")
		}
		runner = automationService.DefaultNgAutomation
	}

	automationID, err := chatbotHookAutomationID(resourceID)
	if err != nil {
		return err
	}

	if vars == nil {
		vars = &expr.Vars{}
	}

	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())
	if err = checkChatbotHookProject(svcCtx, svc.store, projectID, "automation hook", automationID); err != nil {
		return err
	}
	p := automationTypes.NgAutomationExecParams{
		EventType:    eventType,
		ResourceType: resourceType,
		Input:        vars,
	}
	if runAs == 0 {
		atm, err := store.LookupAutomationNgAutomationByID(svcCtx, svc.store, automationID)
		if err != nil {
			return err
		}
		runAs = atm.RunAs
	}
	if runAs == 0 {
		return ChatbotSessionErrHookWithoutRunAs()
	}

	runCtx, err := ImpersonateServiceAccount(ctx, svc.store, runAs)
	if err != nil {
		return err
	}

	out, err := runner.ExecAndWait(runCtx, automationID, p)
	if err != nil {
		return err
	}

	// a hook TAQ that failed is recorded and the chat goes on
	if runErr := automationService.NgRunError(out); runErr != nil {
		svc.actionlog.Record(svcCtx, &actionlog.Action{
			Resource: "chatbot-session-step",
			Action:   "automation-error",
			Error:    fmt.Sprintf("hook automation %d: %v", automationID, runErr),
		})
	}

	return nil
}

func (svc *chatbotSession) runStepHook(ctx context.Context, hook types.ChatbotAutomationHook, scenario *types.ChatbotScenario, sessionID, stepID uint64, phase string) error {
	if hook.Automation == "" {
		return nil
	}

	session, err := svc.FindByID(ctx, sessionID)
	if err != nil || session == nil {
		return fmt.Errorf("load session for hook: %w", err)
	}

	var projectID uint64
	if cb, err := store.LookupChatbotByID(ctx, svc.store, session.ChatbotID); err == nil && cb != nil {
		projectID = cb.ProjectID
	}

	input := &expr.Vars{}

	// predefined properties — auto-injected if trigger declares them in InputSchema
	_ = input.Set("chatbotID", session.ChatbotID)
	_ = input.Set("sessionID", session.ID)
	_ = input.Set("stepID", stepID)
	_ = input.Set("agentID", scenario.AgentID)

	// user-defined mappings: resolved lazily via per-step-type provider
	for _, m := range hook.Mappings {
		if m.TriggerParam == "" {
			continue
		}
		e := m.StateExpression
		var val interface{}
		switch {
		case e.Source != "":
			v, err := resolveStepSource(e.Source, session, scenario.ID, phase)
			if err != nil {
				return fmt.Errorf("mapping %q source %q: %w", m.TriggerParam, e.Source, err)
			}
			val = v
		case e.Value != nil:
			val = e.Value
		default:
			continue
		}
		if err := input.Set(m.TriggerParam, val); err != nil {
			return fmt.Errorf("mapping %q: %w", m.TriggerParam, err)
		}
	}

	eventType := "onBeforeStep"
	if phase == "after" {
		eventType = "onAfterStep"
	}

	if hook.Async {
		svc.invokeAutomationAsync(ctx, projectID, scenario.RunAs, hook.Automation, input, phase)
		return nil
	}
	return svc.invokeAutomation(ctx, projectID, scenario.RunAs, hook.Automation, input, eventType, "corteza::system:chatbot")
}

// WithDeps wires orchestration deps (bus, runtime, agent svc, conv svc).
// Called once post-init from service.Initialize.
func (svc *chatbotSession) WithDeps(bus *observability.Bus, rt previewAgenticRunner, ag previewAgentLookup, cv previewConvService) *chatbotSession {
	svc.bus = bus
	svc.runtime = rt
	svc.agent = ag
	svc.conv = cv
	return svc
}

// Open validates the chatbot has scenarios, creates a fresh AiConversation
// and ChatbotSession in "active" state. JWT mint stays in REST.
func (svc *chatbotSession) Open(ctx context.Context, cb *types.Chatbot) (*types.ChatbotSession, *types.AiConversation, error) {
	if cb == nil || len(cb.Scenarios) == 0 {
		return nil, nil, ChatbotSessionErrChatbotNoScenarios()
	}
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	conv, err := svc.conv.Create(svcCtx, &types.AiConversation{})
	if err != nil {
		return nil, nil, err
	}

	session, err := svc.Create(svcCtx, &types.ChatbotSession{
		ChatbotID: cb.ID,
		Status:    "active",
	})
	if err != nil {
		return nil, nil, err
	}
	return session, conv, nil
}

// Start runs the scenario's before-automation, persists the new step row, and
// broadcasts step_start. If the index is beyond the last scenario, emits
// session_closed instead.
func (svc *chatbotSession) Start(ctx context.Context, cb *types.Chatbot, sessionID, convID uint64, scenarioIndex int) {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	if scenarioIndex >= len(cb.Scenarios) {
		_ = svc.UpdateStatus(svcCtx, sessionID, "closed")
		svc.emit(convID, "session_closed", map[string]any{})
		return
	}

	scenario := &cb.Scenarios[scenarioIndex]
	step, err := svc.StartStep(svcCtx, sessionID, scenario, convID, scenarioIndex)
	if err != nil {
		svc.emit(convID, "step_error", map[string]any{
			"scenarioID":    scenario.ID,
			"scenarioIndex": scenarioIndex,
			"phase":         "before",
			"error":         err.Error(),
		})
		return
	}

	svc.stateInit(svcCtx, sessionID, scenario.ID, scenario.Type, convID)

	svc.emit(convID, "step_start", map[string]any{
		"scenarioID":    scenario.ID,
		"scenarioIndex": scenarioIndex,
		"type":          scenario.Type,
		"config":        ChatbotScenarioConfig(scenario),
		"stepID":        strconv.FormatUint(step.ID, 10),
	})
}

// SubmitMessage handles a user message turn for a persisted widget session.
// Active session → agent runtime; handoff_active/requested → bypass agent.
func (svc *chatbotSession) SubmitMessage(ctx context.Context, cb *types.Chatbot, sessionID, convID uint64, input string) error {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	session, err := svc.FindByID(svcCtx, sessionID)
	if err != nil || session == nil {
		return ChatbotSessionErrSessionNotFound()
	}

	switch session.Status {
	case "handoff_requested", "handoff_active":
		msg := types.AiConversationMessage{Role: "user", Content: input}
		svc.appendConversationMessage(svcCtx, convID, msg)
		if sid := svc.scenarioIDForActiveStep(svcCtx, cb, sessionID); sid != "" {
			svc.stateAppendHistory(svcCtx, sessionID, sid, msg)
		}
		svc.emit(convID, "user_message", map[string]any{"content": input})
		return nil
	case "active":
		// fall through
	default:
		return ChatbotSessionErrSessionNotActive()
	}

	step, err := svc.FindStepBySession(svcCtx, sessionID)
	if err != nil || step == nil {
		return ChatbotSessionErrNoActiveStep()
	}
	if step.ScenarioIndex < 0 || step.ScenarioIndex >= len(cb.Scenarios) {
		return ChatbotSessionErrScenarioOutOfRange()
	}
	scenario := &cb.Scenarios[step.ScenarioIndex]
	if scenario.Type != "conversation" || scenario.AgentID == 0 {
		return ChatbotSessionErrScenarioNotMessage()
	}

	agent, err := svc.resolveAgent(ctx, scenario.AgentID)
	if err != nil || agent == nil {
		return ChatbotSessionErrAgentUnavailable()
	}
	if scenario.RunAs == 0 {
		return ChatbotSessionErrAgentNotConfigured()
	}
	saCtx, err := ImpersonateServiceAccount(context.Background(), svc.store, scenario.RunAs)
	if err != nil {
		return ChatbotSessionErrAgentUnavailable().Wrap(err)
	}

	// The service user opens the conversation before any scenario runs; it is
	// held by the account the agent answers as, which reads and continues it.
	if conv, err := store.LookupAiConversationByID(svcCtx, svc.store, convID); err == nil && conv != nil && (conv.AgentID == 0 || conv.CreatedBy != scenario.RunAs) {
		if conv.AgentID == 0 {
			conv.AgentID = agent.ID
		}
		conv.CreatedBy = scenario.RunAs
		_ = store.UpdateAiConversation(svcCtx, svc.store, conv)
	}

	svc.stateAppendHistory(svcCtx, sessionID, scenario.ID, types.AiConversationMessage{
		Role:    "user",
		Content: input,
	})

	// Broadcast the user turn so live SSE subscribers (operator inbox) see
	// the visitor's input during the bot phase, not just the agent's reply.
	// The runtime persists the user message to the conversation for history;
	// this event covers the live-watch case where loadSessionMessages has
	// already run.
	svc.emit(convID, "user_message", map[string]any{"content": input})

	agentID := agent.ID
	chatbotID := cb.ID
	scenarioID := scenario.ID
	go func() {
		resp, err := svc.runtime.Run(saCtx, &runtime.AgentRequest{
			AgentID:        agentID,
			ChatbotID:      chatbotID,
			Unattended:     true,
			Input:          input,
			ConversationID: convID,
			Titled:         true,
		})
		if err != nil {
			svc.emit(convID, "agent_error", map[string]any{"error": err.Error()})
		} else if resp != nil && resp.Output != "" {
			svc.stateAppendHistory(saCtx, sessionID, scenarioID, types.AiConversationMessage{
				Role:    "assistant",
				Content: resp.Output,
			})
			svc.emit(convID, "token", map[string]any{"text": resp.Output})
		}
		svc.emit(convID, "done", map[string]any{})
	}()
	return nil
}

// SubmitForm validates and processes a form scenario submission. Non-empty
// returned errors map signals rejected input without state change.
func (svc *chatbotSession) SubmitForm(ctx context.Context, cb *types.Chatbot, sessionID, convID uint64, fields map[string]string) (map[string]string, error) {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	session, err := svc.FindByID(svcCtx, sessionID)
	if err != nil || session == nil {
		return nil, ChatbotSessionErrSessionNotFound()
	}
	if session.Status != "active" {
		return nil, ChatbotSessionErrSessionNotActive()
	}

	step, err := svc.FindStepBySession(svcCtx, sessionID)
	if err != nil || step == nil {
		return nil, ChatbotSessionErrNoActiveStep()
	}
	if step.ScenarioIndex < 0 || step.ScenarioIndex >= len(cb.Scenarios) {
		return nil, ChatbotSessionErrScenarioOutOfRange()
	}
	scenario := &cb.Scenarios[step.ScenarioIndex]
	if scenario.Type != "form" {
		return nil, ChatbotSessionErrScenarioNotForm()
	}

	errs := ValidateChatbotFormFields(scenario.Config, fields)
	if len(errs) > 0 {
		svc.emit(convID, "form_error", map[string]any{
			"scenarioID": scenario.ID,
			"errors":     errs,
		})
		return errs, nil
	}

	msg := types.AiConversationMessage{
		Role:    "user",
		Content: EncodeChatbotFormSubmission(fields),
	}
	svc.appendConversationMessage(svcCtx, convID, msg)
	svc.stateRecordFormSubmit(svcCtx, sessionID, scenario.ID, fields)

	if err := svc.FinalizeStep(svcCtx, step.ID, session.ID, scenario); err != nil {
		return nil, err
	}
	svc.emit(convID, "step_complete", map[string]any{
		"scenarioID":    scenario.ID,
		"scenarioIndex": step.ScenarioIndex,
	})

	svc.Start(svcCtx, cb, sessionID, convID, step.ScenarioIndex+1)
	return nil, nil
}

// SubmitConsent records the visitor's accept/reject decision on a consent
// step. Accept advances to the next scenario; reject closes the session
// (after persisting the decision for audit). The decision is final per step.
func (svc *chatbotSession) SubmitConsent(ctx context.Context, cb *types.Chatbot, sessionID, convID uint64, accepted bool) error {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	session, err := svc.FindByID(svcCtx, sessionID)
	if err != nil || session == nil {
		return ChatbotSessionErrSessionNotFound()
	}
	if session.Status != "active" {
		return ChatbotSessionErrSessionNotActive()
	}

	step, err := svc.FindStepBySession(svcCtx, sessionID)
	if err != nil || step == nil {
		return ChatbotSessionErrNoActiveStep()
	}
	if step.ScenarioIndex < 0 || step.ScenarioIndex >= len(cb.Scenarios) {
		return ChatbotSessionErrScenarioOutOfRange()
	}
	scenario := &cb.Scenarios[step.ScenarioIndex]
	if scenario.Type != "consent" {
		return ChatbotSessionErrScenarioNotConsent()
	}

	svc.stateRecordConsentDecision(svcCtx, sessionID, scenario.ID, accepted)

	if !accepted {
		// Reject path: close session after persisting the decision. The
		// existing CloseSession emits step_complete + session_closed.
		return svc.CloseSession(svcCtx, cb, sessionID, convID)
	}

	if err := svc.FinalizeStep(svcCtx, step.ID, sessionID, scenario); err != nil {
		return err
	}
	svc.emit(convID, "step_complete", map[string]any{
		"scenarioID":    scenario.ID,
		"scenarioIndex": step.ScenarioIndex,
	})

	svc.Start(svcCtx, cb, sessionID, convID, step.ScenarioIndex+1)
	return nil
}

// AdvanceStep is the visitor's move to the next scenario: it finalizes the
// current step (after-automation) and starts the next one. A consent or form
// step moves on only through SubmitConsent or SubmitForm, and a closed
// session is refused.
func (svc *chatbotSession) AdvanceStep(ctx context.Context, cb *types.Chatbot, sessionID, convID uint64) error {
	return svc.advanceStep(ctx, cb, sessionID, convID, false)
}

// ForceAdvanceStep is an operator's advance: it passes any step type of a
// session that is not closed.
func (svc *chatbotSession) ForceAdvanceStep(ctx context.Context, cb *types.Chatbot, sessionID, convID uint64) error {
	return svc.advanceStep(ctx, cb, sessionID, convID, true)
}

// advanceStep finalizes the current step and starts the next scenario, closing
// any open handoff first.
func (svc *chatbotSession) advanceStep(ctx context.Context, cb *types.Chatbot, sessionID, convID uint64, force bool) error {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	session, err := svc.FindByID(svcCtx, sessionID)
	if err != nil || session == nil {
		return ChatbotSessionErrSessionNotFound()
	}
	if session.Status == "closed" {
		return ChatbotSessionErrSessionNotActive()
	}

	step, err := svc.FindStepBySession(svcCtx, sessionID)
	if err != nil || step == nil {
		return ChatbotSessionErrNoActiveStep()
	}
	if step.ScenarioIndex < 0 || step.ScenarioIndex >= len(cb.Scenarios) {
		return ChatbotSessionErrScenarioOutOfRange()
	}
	scenario := &cb.Scenarios[step.ScenarioIndex]
	if !force && (scenario.Type == "consent" || scenario.Type == "form") {
		return ChatbotSessionErrScenarioNeedsSubmit()
	}

	if h, _ := svc.FindHandoffBySession(svcCtx, sessionID); h != nil && h.ClosedAt == nil {
		_ = svc.CloseHandoff(svcCtx, h.ID)
		svc.emit(convID, "handoff_complete", map[string]any{
			"handoffID": strconv.FormatUint(h.ID, 10),
		})
	}

	if err := svc.FinalizeStep(svcCtx, step.ID, sessionID, scenario); err != nil {
		return err
	}
	svc.emit(convID, "step_complete", map[string]any{
		"scenarioID":    scenario.ID,
		"scenarioIndex": step.ScenarioIndex,
	})

	svc.Start(svcCtx, cb, sessionID, convID, step.ScenarioIndex+1)
	return nil
}

// CloseSession finalizes the current step (if any) and marks the session
// closed. A session already closed is left as it is, its step hooks not run
// again.
func (svc *chatbotSession) CloseSession(ctx context.Context, cb *types.Chatbot, sessionID, convID uint64) error {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	if session, err := svc.FindByID(svcCtx, sessionID); err == nil && session != nil && session.Status == "closed" {
		return nil
	}

	if step, err := svc.FindStepBySession(svcCtx, sessionID); err == nil && step != nil {
		if step.ScenarioIndex >= 0 && step.ScenarioIndex < len(cb.Scenarios) {
			scenario := &cb.Scenarios[step.ScenarioIndex]
			_ = svc.FinalizeStep(svcCtx, step.ID, sessionID, scenario)
			svc.emit(convID, "step_complete", map[string]any{
				"scenarioID":    scenario.ID,
				"scenarioIndex": step.ScenarioIndex,
			})
		}
	}

	if err := svc.UpdateStatus(svcCtx, sessionID, "closed"); err != nil {
		return err
	}
	svc.emit(convID, "session_closed", map[string]any{})
	return nil
}

// AcceptHandoffByID activates a requested handoff and emits handoff_active.
// Idempotent when already active. operatorID/operatorName are recorded on
// the per-scenario session State for the active conversation step.
func (svc *chatbotSession) AcceptHandoffByID(ctx context.Context, cb *types.Chatbot, sessionID, convID, handoffID uint64, operatorID uint64, operatorName string) error {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	h, err := svc.findSessionHandoff(svcCtx, sessionID, handoffID)
	if err != nil {
		return err
	}
	if h.Status == "active" {
		return nil
	}
	if h.Status != "requested" {
		return ChatbotSessionErrHandoffNotRequested()
	}
	if err := svc.ActivateHandoff(svcCtx, handoffID); err != nil {
		return err
	}

	if cb != nil {
		if sid := svc.scenarioIDForActiveStep(svcCtx, cb, sessionID); sid != "" {
			svc.stateRecordHandoffOperator(svcCtx, sessionID, sid, operatorID, operatorName)
		}
	}

	svc.emit(convID, "handoff_active", map[string]any{
		"handoffID":    strconv.FormatUint(handoffID, 10),
		"operatorID":   strconv.FormatUint(operatorID, 10),
		"operatorName": operatorName,
	})
	return nil
}

// SendOperatorMessage persists an operator message and emits operator_message.
// Requires the handoff to be active.
func (svc *chatbotSession) SendOperatorMessage(ctx context.Context, cb *types.Chatbot, sessionID, convID, handoffID uint64, msg, operator string) error {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	h, err := svc.findSessionHandoff(svcCtx, sessionID, handoffID)
	if err != nil {
		return err
	}
	if h.Status != "active" {
		return ChatbotSessionErrHandoffNotActive()
	}

	// Persist with the operator attribution as a structured field so a
	// historical reload reconstructs the same `{operator, content}` shape the
	// SSE `operator_message` event carries. Avoids the old "[operator] "
	// content-prefix hack that diverged from live-stream rendering.
	m := types.AiConversationMessage{
		Role:     "assistant",
		Content:  msg,
		Operator: operator,
	}
	svc.appendConversationMessage(svcCtx, convID, m)
	if cb != nil {
		if sid := svc.scenarioIDForActiveStep(svcCtx, cb, sessionID); sid != "" {
			svc.stateAppendHistory(svcCtx, sessionID, sid, m)
		}
	}
	svc.emit(convID, "operator_message", map[string]any{
		"content":  msg,
		"operator": operator,
	})
	return nil
}

// RequestHandoffPublic wraps RequestHandoff and emits handoff_requested for
// widget-driven flows.
func (svc *chatbotSession) RequestHandoffPublic(ctx context.Context, sessionID, convID uint64, reason string) (*types.ChatbotSessionHandoff, error) {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())

	step, err := svc.FindStepBySession(svcCtx, sessionID)
	if err != nil || step == nil {
		return nil, ChatbotSessionErrNoActiveStep()
	}

	h, err := svc.RequestHandoff(svcCtx, sessionID, step.ID)
	if err != nil {
		return nil, err
	}

	svc.emit(convID, "handoff_requested", map[string]any{
		"handoffID": strconv.FormatUint(h.ID, 10),
		"reason":    reason,
	})
	return h, nil
}

// CloseHandoffPublic wraps CloseHandoff with the operator_message-style emission.
func (svc *chatbotSession) CloseHandoffPublic(ctx context.Context, sessionID, convID, handoffID uint64) error {
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())
	if _, err := svc.findSessionHandoff(svcCtx, sessionID, handoffID); err != nil {
		return err
	}
	if err := svc.CloseHandoff(svcCtx, handoffID); err != nil {
		return err
	}
	svc.emit(convID, "handoff_complete", map[string]any{
		"handoffID": strconv.FormatUint(handoffID, 10),
	})
	return nil
}

// emit broadcasts an SSE event for the conversation. No-op when bus is nil.
func (svc *chatbotSession) emit(convID uint64, name string, details map[string]any) {
	if svc.bus == nil {
		return
	}
	svc.bus.EmitEvent(observability.AgentEvent{
		ConversationID: strconv.FormatUint(convID, 10),
		Event:          name,
		Details:        details,
	})
}

// appendConversationMessage appends a message to the AiConversation. Best-effort.
func (svc *chatbotSession) appendConversationMessage(ctx context.Context, convID uint64, msg types.AiConversationMessage) {
	conv, err := store.LookupAiConversationByID(ctx, svc.store, convID)
	if err != nil || conv == nil {
		return
	}
	conv.Messages = append(conv.Messages, msg)
	_ = store.UpdateAiConversation(ctx, svc.store, conv)
}

// scenarioIDForActiveStep returns the scenario ID of the active step for a
// session, or "" if it cannot be resolved. Used to key State writes.
func (svc *chatbotSession) scenarioIDForActiveStep(ctx context.Context, cb *types.Chatbot, sessionID uint64) string {
	step, err := svc.FindStepBySession(ctx, sessionID)
	if err != nil || step == nil {
		return ""
	}
	if step.ScenarioIndex < 0 || step.ScenarioIndex >= len(cb.Scenarios) {
		return ""
	}
	return cb.Scenarios[step.ScenarioIndex].ID
}

// stateInit ensures a per-scenario state entry exists and seeds the typed
// sub-struct. Idempotent — re-running on an existing entry leaves data intact.
func (svc *chatbotSession) stateInit(ctx context.Context, sessionID uint64, scenarioID, scenarioType string, convID uint64) {
	if sessionID == 0 || scenarioID == "" {
		return
	}
	session, err := svc.FindByID(ctx, sessionID)
	if err != nil || session == nil {
		return
	}
	entry := session.State.Upsert(scenarioID, scenarioType)
	switch scenarioType {
	case "conversation":
		if entry.Conversation == nil {
			entry.Conversation = &types.ChatbotConversationStepState{ConversationID: convID}
		} else if entry.Conversation.ConversationID == 0 {
			entry.Conversation.ConversationID = convID
		}
	case "form":
		if entry.Form == nil {
			entry.Form = &types.ChatbotFormStepState{}
		}
	}
	_ = store.UpdateChatbotSession(ctx, svc.store, session)
}

// stateAppendHistory mirrors a conversation message into the per-scenario
// State.Conversation.History. Best-effort.
func (svc *chatbotSession) stateAppendHistory(ctx context.Context, sessionID uint64, scenarioID string, msg types.AiConversationMessage) {
	if sessionID == 0 || scenarioID == "" {
		return
	}
	session, err := svc.FindByID(ctx, sessionID)
	if err != nil || session == nil {
		return
	}
	entry := session.State.ForScenario(scenarioID)
	if entry == nil {
		return
	}
	if entry.Conversation == nil {
		entry.Conversation = &types.ChatbotConversationStepState{}
	}
	entry.Conversation.History = append(entry.Conversation.History, msg)
	_ = store.UpdateChatbotSession(ctx, svc.store, session)
}

// stateRecordFormSubmit persists submitted form fields into per-scenario state.
func (svc *chatbotSession) stateRecordFormSubmit(ctx context.Context, sessionID uint64, scenarioID string, fields map[string]string) {
	if sessionID == 0 || scenarioID == "" {
		return
	}
	session, err := svc.FindByID(ctx, sessionID)
	if err != nil || session == nil {
		return
	}
	entry := session.State.Upsert(scenarioID, "form")
	if entry.Form == nil {
		entry.Form = &types.ChatbotFormStepState{}
	}
	entry.Form.Fields = fields
	entry.Form.Submitted = true
	_ = store.UpdateChatbotSession(ctx, svc.store, session)
}

// stateRecordConsentDecision persists the visitor's accept/reject decision
// into per-scenario session state for audit purposes.
func (svc *chatbotSession) stateRecordConsentDecision(ctx context.Context, sessionID uint64, scenarioID string, accepted bool) {
	if sessionID == 0 || scenarioID == "" {
		return
	}
	session, err := svc.FindByID(ctx, sessionID)
	if err != nil || session == nil {
		return
	}
	entry := session.State.Upsert(scenarioID, "consent")
	entry.Consent = &types.ChatbotConsentStepState{
		Accepted: accepted,
		At:       time.Now(),
	}
	_ = store.UpdateChatbotSession(ctx, svc.store, session)
}

// stateRecordHandoffOperator stores operator identity on the active
// conversation step's handoff state. No-op if no active conversation entry.
func (svc *chatbotSession) stateRecordHandoffOperator(ctx context.Context, sessionID uint64, scenarioID string, operatorID uint64, operatorName string) {
	if sessionID == 0 || scenarioID == "" {
		return
	}
	session, err := svc.FindByID(ctx, sessionID)
	if err != nil || session == nil {
		return
	}
	entry := session.State.ForScenario(scenarioID)
	if entry == nil || entry.Conversation == nil {
		return
	}
	entry.Conversation.Handoff = &types.ChatbotConversationHandoffState{
		OperatorID:   operatorID,
		OperatorName: operatorName,
	}
	_ = store.UpdateChatbotSession(ctx, svc.store, session)
}

// resolveAgent loads an Agent by ID under service identity.
func (svc *chatbotSession) resolveAgent(ctx context.Context, agentID uint64) (*types.Agent, error) {
	if agentID == 0 {
		return nil, ChatbotSessionErrAgentUnavailable()
	}
	svcCtx := pkgAuth.SetIdentityToContext(ctx, pkgAuth.ServiceUser())
	return store.LookupAgentByID(svcCtx, svc.store, agentID)
}

// loadChatbotSession loads a ChatbotSession by ID for RBAC checks.
func loadChatbotSession(ctx context.Context, s store.Storer, ID uint64) (*types.ChatbotSession, error) {
	if ID == 0 {
		return nil, fmt.Errorf("invalid chatbot session ID")
	}
	return store.LookupChatbotSessionByID(ctx, s, ID)
}

// loadChatbotSessionStep loads a ChatbotSessionStep by ID for RBAC checks.
func loadChatbotSessionStep(ctx context.Context, s store.Storer, ID uint64) (*types.ChatbotSessionStep, error) {
	if ID == 0 {
		return nil, fmt.Errorf("invalid chatbot session step ID")
	}
	return store.LookupChatbotSessionStepByID(ctx, s, ID)
}

// loadChatbotSessionHandoff loads a ChatbotSessionHandoff by ID for RBAC checks.
func loadChatbotSessionHandoff(ctx context.Context, s store.Storer, ID uint64) (*types.ChatbotSessionHandoff, error) {
	if ID == 0 {
		return nil, fmt.Errorf("invalid chatbot session handoff ID")
	}
	return store.LookupChatbotSessionHandoffByID(ctx, s, ID)
}
