package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	agenticRuntime "github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

type agentRunLog struct{ recorded []*actionlog.Action }

func (l *agentRunLog) Record(_ context.Context, a *actionlog.Action) {
	l.recorded = append(l.recorded, a)
}

func (l *agentRunLog) Find(context.Context, actionlog.Filter) (actionlog.ActionSet, actionlog.Filter, error) {
	return nil, actionlog.Filter{}, nil
}

func (l *agentRunLog) Report(context.Context, actionlog.ReportRequest) (actionlog.ReportRowSet, error) {
	return nil, nil
}

// A run's entry and a tool call's entry are the parents of what they cause,
// and are logged at the time they began.
func TestAgent_RecordsRunsAsTheCauseOfTheirWork(t *testing.T) {
	req := require.New(t)
	log := &agentRunLog{}
	svc := &agent{actionlog: log}
	a := &types.Agent{ID: 7, Handle: "triage"}

	runCtx, finishRun := svc.RunStarted(context.Background(), a)
	toolCtx, finishTool := svc.ToolCalled(runCtx, a, "compose_record_lookup", "read")
	finishTool(nil)
	finishRun(agenticRuntime.RunRecord{ConversationID: 3, Status: "complete"})

	req.Len(log.recorded, 2)
	tool, run := log.recorded[0], log.recorded[1]

	req.Equal("run", run.Action)
	req.NotZero(run.ID)
	req.Equal(run.ID, actionlog.ParentFromContext(runCtx))
	req.Equal("toolCall", tool.Action)
	req.Equal(tool.ID, actionlog.ParentFromContext(toolCtx))
	req.True(run.Timestamp.Before(tool.Timestamp), "the run began before its tool call")
	req.Equal("3", run.Meta["conversationID"])
	req.Equal("read", tool.Meta["risk"])
}
