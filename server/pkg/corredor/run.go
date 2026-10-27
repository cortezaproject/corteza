package corredor

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/spf13/cast"
)

type (
	// RunReport is what one script execution did: who ran it, why, what it
	// logged and how it ended. Every execution produces one, whatever fired it.
	RunReport struct {
		RunID        uint64
		Script       string
		Label        string
		Kind         string
		Status       string
		EventType    string
		ResourceType string
		TraceID      string
		InvokedBy    uint64
		RunAs        uint64
		NamespaceID  uint64
		Logs         []string
		Result       string
		Error        string
		Stack        string
		StartedAt    time.Time
		EndedAt      time.Time
	}

	// RunSummary is what a caller that ran a script is told about the run
	RunSummary struct {
		RunID      uint64   `json:"runID,string"`
		Status     string   `json:"status"`
		Logs       []string `json:"logs"`
		Error      string   `json:"error,omitempty"`
		Stack      string   `json:"stack,omitempty"`
		TraceID    string   `json:"traceID"`
		DurationMs int64    `json:"durationMs"`
	}

	// runRecorder stores a finished run
	runRecorder func(ctx context.Context, r *RunReport)

	runKindKey    struct{}
	runCaptureKey struct{}
)

const (
	RunKindManual    = "manual"
	RunKindEvent     = "event"
	RunKindScheduled = "scheduled"
	RunKindIterator  = "iterator"
	RunKindTest      = "test"

	RunCompleted = "completed"
	RunFailed    = "failed"
	RunAborted   = "aborted"

	// what a run keeps of its logs and result
	runMaxLogLines   = 500
	runMaxLogLine    = 2 << 10
	runMaxLogBytes   = 64 << 10
	runMaxResultSize = 16 << 10
)

// SetRunRecorder sets where finished runs are stored; nil stores none
func (svc *service) SetRunRecorder(rr runRecorder) {
	svc.recordRun = rr
}

// SetTestGuard sets who may test scripts: Test refuses everyone until it is set
func (svc *service) SetTestGuard(fn func(context.Context) error) {
	svc.testGuard = fn
}

// CaptureRun returns a context whose script execution fills r, so a caller
// that ran a script can hand back what the run did
func CaptureRun(ctx context.Context) (context.Context, *RunReport) {
	r := &RunReport{}
	return context.WithValue(ctx, runCaptureKey{}, r), r
}

func withRunKind(ctx context.Context, kind string) context.Context {
	return context.WithValue(ctx, runKindKey{}, kind)
}

// runKind is the kind the caller marked ctx with, else the one the event type
// implies
func runKind(ctx context.Context, eventType string) string {
	if k, ok := ctx.Value(runKindKey{}).(string); ok {
		return k
	}

	switch eventType {
	case onManualEventType:
		return RunKindManual
	case onIntervalEventType, onTimestampEventType:
		return RunKindScheduled
	case onIterationEventType:
		return RunKindIterator
	}

	return RunKindEvent
}

// Summary is the run as its caller is told about it; nil when no script ran
func (r *RunReport) Summary() *RunSummary {
	if r == nil || r.RunID == 0 {
		return nil
	}

	logs := r.Logs
	if logs == nil {
		logs = []string{}
	}

	return &RunSummary{
		RunID:      r.RunID,
		Status:     r.Status,
		Logs:       logs,
		Error:      r.Error,
		Stack:      r.Stack,
		TraceID:    r.TraceID,
		DurationMs: r.EndedAt.Sub(r.StartedAt).Milliseconds(),
	}
}

// finish settles the run's outcome from err and hands it to the recorder and
// to whoever captured it
func (r *RunReport) finish(ctx context.Context, err error, rec runRecorder) {
	r.EndedAt = time.Now()

	switch {
	case err == nil:
		r.Status = RunCompleted
	case errors.Is(err, ScriptExecAborted):
		r.Status = RunAborted
	default:
		r.Status = RunFailed
		r.Error = err.Error()
	}

	if c, ok := ctx.Value(runCaptureKey{}).(*RunReport); ok {
		*c = *r
	}

	if rec != nil {
		rec(ctx, r)
	}
}

// capLogs keeps the first lines a run logged, each line and the whole bounded
func capLogs(lines []string) []string {
	var (
		out   = make([]string, 0, min(len(lines), runMaxLogLines))
		total int
	)

	for _, l := range lines {
		if len(out) == runMaxLogLines || total >= runMaxLogBytes {
			out = append(out, "… further log lines were not kept")
			break
		}

		if len(l) > runMaxLogLine {
			l = l[:runMaxLogLine] + "…"
		}

		total += len(l)
		out = append(out, l)
	}

	return out
}

// scriptStack is the stack a failed script threw, without the frames of gRPC,
// its dependencies and Node itself
func scriptStack(frames []string) string {
	var out []string
	for _, f := range frames {
		for _, l := range strings.Split(f, "\n") {
			if l == "" || strings.Contains(l, "/node_modules/") || strings.Contains(l, "(node:") || strings.HasPrefix(strings.TrimSpace(l), "node:") {
				continue
			}

			out = append(out, l)
		}
	}

	return strings.Join(out, "\n")
}

// encodeResult is the script's result as JSON, cut when it is too large to keep
func encodeResult(result map[string]string) string {
	if len(result) == 0 {
		return ""
	}

	raw := make(map[string]json.RawMessage, len(result))
	for k, v := range result {
		raw[k] = json.RawMessage(v)
	}

	b, err := json.Marshal(raw)
	if err != nil {
		return ""
	}

	if len(b) > runMaxResultSize {
		return string(b[:runMaxResultSize]) + "…"
	}

	return string(b)
}

// argsNamespaceID is the namespace the encoded event arguments name, through
// the namespace itself or the module or record the event carries; 0 for an
// event outside compose
func argsNamespaceID(args map[string][]byte) uint64 {
	for _, key := range []string{"namespace", "record", "module"} {
		raw, ok := args[key]
		if !ok {
			continue
		}

		var aux struct {
			NamespaceID any `json:"namespaceID"`
		}

		if json.Unmarshal(raw, &aux) == nil {
			if id := cast.ToUint64(aux.NamespaceID); id > 0 {
				return id
			}
		}
	}

	return 0
}
