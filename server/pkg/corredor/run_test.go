package corredor

import (
	"context"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// fakeScripts answers Exec as Corredor would: a result or an error, with the
// script's log lines in the trailer either way
type fakeScripts struct {
	ServerScriptsClient
	result map[string]string
	err    error
	logs   []string
	stack  []string
	class  string
}

func (f fakeScripts) Exec(_ context.Context, _ *ExecRequest, opts ...grpc.CallOption) (*ExecResponse, error) {
	for _, o := range opts {
		if t, ok := o.(grpc.TrailerCallOption); ok {
			md := metadata.MD{}
			md.Append("log", f.logs...)
			md.Append("stack", f.stack...)
			if f.class != "" {
				md.Append("error-name", f.class)
			}
			*t.TrailerAddr = md
		}
	}

	if f.err != nil {
		return nil, f.err
	}

	return &ExecResponse{Result: f.result}, nil
}

type fakeUsers struct{}

func (fakeUsers) FindByAny(_ context.Context, i interface{}) (*types.User, error) {
	if u, ok := i.(auth.Identifiable); ok {
		return &types.User{ID: u.Identity()}, nil
	}
	return &types.User{ID: 7}, nil
}

func runService(ss ServerScriptsClient) (*service, *[]*RunReport) {
	var recorded []*RunReport

	id.Init(context.Background())

	svc := &service{
		opt:       options.CorredorOpt{Enabled: true},
		log:       zap.NewNop(),
		ssClient:  ss,
		users:     fakeUsers{},
		sScripts:  ScriptSet{{Name: "/server-scripts/probe.js:default", Label: "Probe"}},
		explicit:  map[string]map[string]bool{"/server-scripts/probe.js:default": {"system": true}},
		denyExec:  map[string]map[uint64]bool{},
		allowExec: map[string]map[uint64]bool{},
		authTokenMaker: func(auth.Identifiable, string) ([]byte, error) {
			return []byte("token"), nil
		},
	}

	svc.SetRunRecorder(func(_ context.Context, r *RunReport) {
		recorded = append(recorded, r)
	})

	return svc, &recorded
}

func TestExecRecordsACompletedRunWithItsLogs(t *testing.T) {
	var (
		req      = require.New(t)
		svc, rec = runService(fakeScripts{
			result: map[string]string{"pong": `"hi"`},
			logs:   []string{"INFO started", "INFO done"},
		})
		ctx = actionlog.WithTrace(auth.SetIdentityToContext(context.Background(), auth.Authenticated(5)), "trace-1")
	)

	ctx, captured := CaptureRun(ctx)
	req.NoError(svc.Exec(ctx, "/server-scripts/probe.js:default", &testScriptArgs{resourceType: "system", eventType: "onManual"}))

	req.Len(*rec, 1)
	r := (*rec)[0]
	req.Equal(RunCompleted, r.Status)
	req.Equal(RunKindManual, r.Kind)
	req.Equal("Probe", r.Label)
	req.Equal("trace-1", r.TraceID, "a run joins the trace it was fired in")
	req.Equal(uint64(5), r.InvokedBy)
	req.Equal([]string{"INFO started", "INFO done"}, r.Logs)
	req.Equal(`{"pong":"hi"}`, r.Result)
	req.Equal(r.RunID, captured.RunID, "the caller gets the run it started")
}

func TestExecRecordsWhatAFailedRunLogged(t *testing.T) {
	var (
		req      = require.New(t)
		svc, rec = runService(fakeScripts{
			err:   status.Error(codes.Unknown, "probe exploded"),
			logs:  []string{"INFO started"},
			stack: []string{"exec (probe.js:7:26)"},
		})
		ctx = auth.SetIdentityToContext(context.Background(), auth.Authenticated(5))
	)

	err := svc.Exec(ctx, "/server-scripts/probe.js:default", &testScriptArgs{resourceType: "system", eventType: "onManual"})
	req.Error(err)

	r := (*rec)[0]
	req.Equal(RunFailed, r.Status)
	req.Equal([]string{"INFO started"}, r.Logs)
	req.Contains(r.Error, "probe exploded")
	req.Equal("exec (probe.js:7:26)", r.Stack)
	req.NotEmpty(r.TraceID, "a run fired outside any trace starts its own")
}

func TestExecRecordsAnAbortedRun(t *testing.T) {
	var (
		req      = require.New(t)
		svc, rec = runService(fakeScripts{err: status.Error(codes.Aborted, "Aborted")})
	)

	err := svc.Exec(context.Background(), "/server-scripts/probe.js:default", &testScriptArgs{resourceType: "system", eventType: "onManual"})
	req.True(errors.Is(err, ScriptExecAborted))
	req.Equal(RunAborted, (*rec)[0].Status)
	req.Empty((*rec)[0].Error)
}

func TestTestIsRefusedWithoutTheGuard(t *testing.T) {
	var (
		req    = require.New(t)
		svc, _ = runService(fakeScripts{})
		args   = &testScriptArgs{resourceType: "system", eventType: "onInterval"}
	)

	req.True(errors.IsUnauthorized(svc.Test(context.Background(), "/server-scripts/probe.js:default", args)), "no guard set")

	svc.SetTestGuard(func(context.Context) error { return errors.Unauthorized("nope") })
	req.True(errors.IsUnauthorized(svc.Test(context.Background(), "/server-scripts/probe.js:default", args)))
}

func TestTestRunsAnyScriptAsATestRun(t *testing.T) {
	var (
		req      = require.New(t)
		svc, rec = runService(fakeScripts{})
	)

	svc.SetTestGuard(func(context.Context) error { return nil })

	// an interval event is not explicit, so Exec would refuse it
	req.NoError(svc.Test(context.Background(), "/server-scripts/probe.js:default", &testScriptArgs{resourceType: "system", eventType: "onInterval"}))
	req.Equal(RunKindTest, (*rec)[0].Kind)
}

func TestRunKindFollowsTheEvent(t *testing.T) {
	req := require.New(t)
	ctx := context.Background()

	req.Equal(RunKindManual, runKind(ctx, "onManual"))
	req.Equal(RunKindScheduled, runKind(ctx, "onInterval"))
	req.Equal(RunKindScheduled, runKind(ctx, "onTimestamp"))
	req.Equal(RunKindEvent, runKind(ctx, "beforeUpdate"))
	req.Equal(RunKindIterator, runKind(withRunKind(ctx, RunKindIterator), "onManual"))
}

func TestCapLogsBoundsLinesAndSize(t *testing.T) {
	req := require.New(t)

	many := make([]string, runMaxLogLines+10)
	for i := range many {
		many[i] = "x"
	}
	capped := capLogs(many)
	req.Len(capped, runMaxLogLines+1)
	req.Contains(capped[runMaxLogLines], "not kept")

	long := capLogs([]string{strings.Repeat("y", runMaxLogLine+50)})
	req.Len(long[0], runMaxLogLine+len("…"))
}

func TestArgsNamespaceID(t *testing.T) {
	req := require.New(t)

	req.Equal(uint64(42), argsNamespaceID(map[string][]byte{"record": []byte(`{"namespaceID":"42"}`)}))
	req.Equal(uint64(9), argsNamespaceID(map[string][]byte{"namespace": []byte(`{"namespaceID":"9"}`), "record": []byte(`{"namespaceID":"42"}`)}))
	req.Zero(argsNamespaceID(map[string][]byte{"user": []byte(`{"userID":"1"}`)}))
}

func TestScriptStackDropsRuntimeFrames(t *testing.T) {
	require.Equal(t,
		"Object.exec (/ext/server-scripts/probe.js:8:18)\nObject.Exec (/lib/js/src/corredor/exec.ts:26:35)",
		scriptStack([]string{
			"Object.exec (/ext/server-scripts/probe.js:8:18)\nObject.Exec (/lib/js/src/corredor/exec.ts:26:35)\n" +
				"Object.onReceiveHalfClose (/r/node_modules/.pnpm/@grpc+grpc-js@1.14.5/node_modules/@grpc/grpc-js/src/server.ts:2054:17)\n" +
				"ServerHttp2Stream.emit (node:events:530:35)\nendReadableNT (node:internal/streams/readable:1698:12)",
		}),
	)
}
