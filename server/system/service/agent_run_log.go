package service

import (
	"context"

	agenticRuntime "github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/types"
)

// The agent service is where the agentic runtime records what agents do.

func (svc *agent) RunStarted(ctx context.Context, a *types.Agent) (context.Context, func(agenticRuntime.RunRecord)) {
	props := &agentActionProps{agent: a, revision: a.Revision}
	runCtx := props.begin(ctx)

	return runCtx, func(run agenticRuntime.RunRecord) {
		props.setConversationID(run.ConversationID)
		props.setRunTraceID(run.TraceID)
		props.setProviderID(run.ProviderID)
		props.setModel(run.Model)
		props.setToolCalls(run.ToolCalls)
		props.setStatus(run.Status)
		_ = svc.recordAction(ctx, props, AgentActionRun, run.Err)
	}
}

func (svc *agent) ToolCalled(ctx context.Context, a *types.Agent, tool, risk string) (context.Context, func(error)) {
	props := &agentActionProps{agent: a, tool: tool, risk: risk}
	toolCtx := props.begin(ctx)

	return toolCtx, func(err error) {
		_ = svc.recordAction(ctx, props, AgentActionToolCall, err)
	}
}

func (svc *agent) ToolRefused(ctx context.Context, a *types.Agent, tool, reason string) {
	_ = svc.recordAction(ctx, &agentActionProps{agent: a, tool: tool, reason: reason}, AgentActionToolRefused, nil)
}

func (svc *agent) ToolHeld(ctx context.Context, a *types.Agent, tool, risk string) {
	_ = svc.recordAction(ctx, &agentActionProps{agent: a, tool: tool, risk: risk}, AgentActionToolHeld, nil)
}

func (svc *agent) GuardBlocked(ctx context.Context, a *types.Agent, reason, source string) {
	_ = svc.recordAction(ctx, &agentActionProps{agent: a, reason: reason, source: source}, AgentActionGuardBlocked, nil)
}
