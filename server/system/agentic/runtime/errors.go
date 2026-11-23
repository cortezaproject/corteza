package runtime

import (
	"context"
	stderrors "errors"
	"fmt"

	"github.com/crusttech/human/server/pkg/errors"
)

func errAgentNotFound(id uint64) error {
	return errors.New(errors.KindNotFound, "agent not found",
		errors.Meta("code", "agent_not_found"),
		errors.Meta("agentID", id),
	)
}

// errNoInput refuses a run that asks nothing and approves nothing: its
// context would be dropped and the agent would answer to no question.
func errNoInput(id uint64) error {
	return errors.New(errors.KindInvalidData, "The run has no input. Send what the agent should answer or do.",
		errors.Meta("code", "no_input"),
		errors.Meta("agentID", id),
	)
}

func errAgentDisabled(id uint64) error {
	return errors.New(errors.KindUnauthenticated, "agent is disabled",
		errors.Meta("code", "agent_disabled"),
		errors.Meta("agentID", id),
	)
}

func errRunDenied(id uint64) error {
	return errors.New(errors.KindUnauthorized, "You're not allowed to run this agent. Ask an administrator for the Run permission on it.",
		errors.Meta("code", "run_denied"),
		errors.Meta("agentID", id),
	)
}

func errRBACDenied() error {
	return errors.New(errors.KindUnauthenticated, "access denied",
		errors.Meta("code", "rbac_denied"),
	)
}

func errConversationNotFound(id uint64) error {
	return errors.New(errors.KindNotFound, "conversation not found",
		errors.Meta("code", "conversation_not_found"),
		errors.Meta("conversationID", id),
	)
}

func errLLM(err error, model string) error {
	return errors.New(errors.KindExternal, "LLM request failed: "+err.Error(),
		errors.Meta("code", "llm_error"),
		errors.Meta("model", model),
		errors.Wrap(err),
	)
}

func errMCP(err error) error {
	return errors.New(errors.KindExternal, "MCP error: "+err.Error(),
		errors.Meta("code", "mcp_error"),
		errors.Wrap(err),
	)
}

func errBudgetExceeded(budget int) error {
	return errors.New(errors.KindInvalidData, fmt.Sprintf("limit exceeded: conversation token budget of %d exceeded", budget),
		errors.Meta("code", "limit_exceeded"),
		errors.Meta("budget", budget),
	)
}

func errTimeout(limit string) error {
	return errors.New(errors.KindExternal, "agent execution timed out",
		errors.Meta("code", "timeout"),
		errors.Meta("limit", limit),
	)
}

func errStopped() error {
	return errors.New(errors.KindExternal, "agent execution was stopped",
		errors.Meta("code", "stopped"),
	)
}

// ctxErr is why a run's context ended: the person stopped it, or its time
// limit ran out.
func ctxErr(ctx context.Context, limit string) error {
	if stderrors.Is(ctx.Err(), context.Canceled) {
		return errStopped()
	}
	return errTimeout(limit)
}

func errGuardBlocked(reason string) error {
	return errors.New(errors.KindInvalidData, "input blocked by guard: "+reason,
		errors.Meta("code", "guard_blocked"),
		errors.Meta("reason", reason),
	)
}

func errCanaryTriggered() error {
	return errors.New(errors.KindInternal, "canary token detected in output",
		errors.Meta("code", "canary_triggered"),
	)
}
