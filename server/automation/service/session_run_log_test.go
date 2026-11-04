package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/wfexec"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// an action log that keeps what it is given and the cause each was recorded under
type capturingActionlog struct {
	actionlog.Recorder
	recorded []*actionlog.Action
	parents  []uint64
}

func (c *capturingActionlog) Record(ctx context.Context, a *actionlog.Action) {
	c.recorded = append(c.recorded, a)
	c.parents = append(c.parents, actionlog.ParentFromContext(ctx))
}

// TL;DR: a workflow session leaves one "run" entry in the action log, however
// often the engine reports it finished.
// Example: a session fails, then its cancel arrives late; the log still shows
// one failed run, the way it shows one entry per TAQ run.
func TestSession_RecordsOneRunPerSession(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := require.New(t)
	id.Init(ctx)

	s, err := sqlite.ConnectInMemory(ctx)
	req.NoError(err)
	req.NoError(store.Upgrade(ctx, zap.NewNop(), s))

	log := &capturingActionlog{}
	prev := DefaultActionlog
	DefaultActionlog = log
	defer func() { DefaultActionlog = prev }()

	wf := wfexec.NewSession(ctx, wfexec.NewGraph())
	ses := &types.Session{
		ID: wf.ID(), WorkflowID: id.Next(), ProjectID: 42, TraceID: "7f", ParentActionID: 9, CreatedAt: *now(),
	}
	svc := &session{
		store: s,
		log:   zap.NewNop(),
		pool:  map[uint64]*types.Session{wf.ID(): ses},
	}

	handle := svc.stateChangeHandler(ctx)
	req.NoError(handle(wfexec.SessionPrompted, nil, wf))
	req.Empty(log.recorded, "a session still running has not run yet")

	req.NoError(handle(wfexec.SessionFailed, nil, wf))
	req.NoError(handle(wfexec.SessionCanceled, nil, wf))
	req.NoError(handle(wfexec.SessionCompleted, nil, wf))

	req.Len(log.recorded, 1)
	a := log.recorded[0]
	req.Equal(workflowRunResource, a.Resource)
	req.Equal(WorkflowRunAction, a.Action)
	req.Equal(actionlog.Error, a.Severity)
	req.Equal("failed", a.Meta["status"])
	req.Equal(uint64(42), a.ResourceProjectID, "the run is recorded against its workflow's version")
	req.Equal(uint64(9), log.parents[0], "the run hangs from what set it off")
}
