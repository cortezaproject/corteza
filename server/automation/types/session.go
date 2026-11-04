package types

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/sql"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/wfexec"
)

type (
	runtimeOptions struct {
		disableStacktrace bool
		fullStacktrace    bool
		traced            bool
	}

	// Instance of single workflow execution
	Session struct {
		ID         uint64 `json:"sessionID,string"`
		TenantID   uint64 `json:"tenantID,string,omitempty"`
		ProjectID  uint64 `json:"projectID,string,omitempty"`
		WorkflowID uint64 `json:"workflowID,string"`

		Status SessionStatus `json:"status,string"`

		EventType    string `json:"eventType"`
		ResourceType string `json:"resourceType"`

		// TraceID is the action-log trace the session ran under
		TraceID string `json:"traceID,omitempty"`
		// ParentActionID is the action whose consequence the run is; kept
		// in memory only
		ParentActionID uint64 `json:"-"`

		Input  *expr.Vars `json:"input"`
		Output *expr.Vars `json:"output"`

		// Stacktrace that gets stored; only a failed run that was not traced has one
		Stacktrace Stacktrace `json:"stacktrace"`

		CreatedAt time.Time  `json:"createdAt,omitempty"`
		CreatedBy uint64     `json:"createdBy,string"`
		PurgeAt   *time.Time `json:"purgeAt,omitempty"`

		// here we join suspended & prompted state;
		// we treat both states as suspended
		SuspendedAt *time.Time `json:"suspendedAt,omitempty"`
		CompletedAt *time.Time `json:"completedAt,omitempty"`
		Error       string     `json:"error,omitempty"`

		session *wfexec.Session

		runtimeOpts runtimeOptions `json:"-"`

		// For keeping runtime stacktrace,
		// even if we do not want to store it on every update
		//
		// This will aid us when session fails and we can access
		// the whole stacktrace
		RuntimeStacktrace Stacktrace `json:"-"`

		// FlushCounter helps us keep track of when we should forcefully flush
		// the session to the database.
		//
		// This is required due to the change in exec stack traces.
		FlushCounter int `json:"-"`

		// When the first frame was recorded; used to calculate how long it took
		// to get to any later step, even after the oldest frames are dropped
		stacktraceStartedAt time.Time

		l sync.RWMutex

		// RuntimeStacktrace is guarded separately from the rest of the session;
		// WaitResults holds the read lock on l for the entire execution, so
		// frames can not be appended under l's write lock
		stl sync.Mutex
	}

	SessionStartParams struct {
		// Always set, users that invoked/started the workflow session
		Invoker auth.Identifiable

		// Optional, (alternative) user that is running the workflow
		Runner auth.Identifiable

		WorkflowID   uint64
		ProjectID    uint64
		KeepFor      int
		Trace        bool
		Input        *expr.Vars
		StepID       uint64
		EventType    string
		ResourceType string

		CallStack []uint64
	}

	SessionFilter struct {
		SessionID    []string `json:"sessionID"`
		WorkflowID   []string `json:"workflowID"`
		CreatedBy    []string `json:"createdBy"`
		EventType    string   `json:"eventType"`
		ResourceType string   `json:"resourceType"`

		Completed filter.State `json:"deleted"`
		Status    []uint       `json:"status"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*Session) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}

	Stacktrace []*wfexec.Frame

	SessionStatus uint
)

// maxRuntimeStacktraceFrames caps the number of frames kept in memory for
// sessions that did not explicitly ask to be traced
//
// Every frame carries a deep copy of the session scope, so an unbounded
// stacktrace makes memory grow with the number of executed steps; a workflow
// holding a few thousand records in scope exhausts the server well before it
// completes.
const maxRuntimeStacktraceFrames = 64

const (
	SessionStarted SessionStatus = iota
	SessionPrompted
	SessionSuspended
	SessionFailed
	SessionCompleted
	SessionCanceled
)

func NewSession(s *wfexec.Session) *Session {
	return &Session{
		ID:      s.ID(),
		session: s,
	}
}

func (s *Session) DisableStacktrace() {
	s.runtimeOpts.disableStacktrace = true
}

func (s *Session) FullStacktrace() {
	s.runtimeOpts.fullStacktrace = true
}

// Traced marks a session that was started with tracing explicitly requested
func (s *Session) Traced() {
	s.runtimeOpts.traced = true
}

// IsTraced reports whether the session was started with tracing requested
func (s *Session) IsTraced() bool {
	return s.runtimeOpts.traced
}

// Trace returns the session's stacktrace
//
// A traced session's stacktrace is never stored, so it is read from the
// runtime one; any other session returns what gets stored with it.
func (s *Session) Trace() Stacktrace {
	s.stl.Lock()
	defer s.stl.Unlock()

	if !s.runtimeOpts.traced {
		return s.Stacktrace
	}

	out := make(Stacktrace, len(s.RuntimeStacktrace))
	copy(out, s.RuntimeStacktrace)
	return out
}

// KeepsFrameScope reports whether frames have to carry a snapshot of the scope
//
// The whole stacktrace is only ever read back for sessions that asked to be
// traced or that record every step; for the rest it is read when the session
// fails, where the scope that matters is the one of the step that failed.
func (s *Session) KeepsFrameScope() bool {
	return s.runtimeOpts.traced || s.runtimeOpts.fullStacktrace
}

func (s *Session) Exec(ctx context.Context, step wfexec.Step, input *expr.Vars) error {
	return s.session.Exec(ctx, step, input)
}

func (s *Session) Resume(ctx context.Context, stateID uint64, input *expr.Vars) (*wfexec.ResumedPrompt, error) {
	return s.session.Resume(ctx, stateID, input)
}

func (s *Session) Cancel() {
	s.session.Cancel()
	s.Status = SessionCanceled
}

func (s *Session) PendingPrompts(ownerId uint64) []*wfexec.PendingPrompt {
	return s.session.UserPendingPrompts(ownerId)
}

func (s *Session) GC() bool {
	s.l.RLock()
	defer s.l.RUnlock()

	return s.CompletedAt != nil ||
		s.Status == SessionCanceled ||
		s.session.Error() != nil
}

// WaitResults wait blocks until workflow session is completed or fails (or context is canceled) and returns resuts
func (s *Session) WaitResults(ctx context.Context) (*expr.Vars, wfexec.SessionStatus, Stacktrace, error) {
	s.l.RLock()
	defer s.l.RUnlock()

	if err := s.session.WaitUntil(ctx, wfexec.SessionFailed, wfexec.SessionCompleted); err != nil {
		return nil, -1, s.Trace(), err
	}

	return s.session.Result(), s.session.Status(), s.Trace(), nil
}

func (s *Session) Apply(ssp SessionStartParams) {
	s.l.Lock()
	defer s.l.Unlock()

	s.WorkflowID = ssp.WorkflowID
	s.EventType = ssp.EventType
	s.ResourceType = ssp.ResourceType
	s.Input = ssp.Input

	if ssp.KeepFor > 0 {
		at := time.Now().Add(time.Duration(ssp.KeepFor) * time.Second)
		s.PurgeAt = &at
	}
}

func (s *Session) AppendRuntimeStacktrace(frame *wfexec.Frame) {
	if s.runtimeOpts.disableStacktrace {
		return
	}

	s.stl.Lock()
	defer s.stl.Unlock()

	if s.stacktraceStartedAt.IsZero() {
		s.stacktraceStartedAt = frame.CreatedAt
	} else {
		// calculate how long it took to get to this step
		frame.ElapsedTime = uint(frame.CreatedAt.Sub(s.stacktraceStartedAt) / time.Millisecond)
	}

	if s.runtimeOpts.fullStacktrace {
		s.appendFullRuntimeStacktrace(frame)
		return
	}

	s.appendTruncatedRuntimeStacktrace(frame)

	// Sessions that explicitly asked to be traced keep every frame they collect;
	// the rest only ever read the stacktrace back when the session fails, and
	// the most recent frames are the ones that explain the failure.
	if !s.runtimeOpts.traced {
		s.capRuntimeStacktrace(maxRuntimeStacktraceFrames)
	}
}

// capRuntimeStacktrace drops the oldest frames, keeping at most max of them
func (s *Session) capRuntimeStacktrace(max int) {
	drop := len(s.RuntimeStacktrace) - max
	if drop <= 0 {
		return
	}

	kept := copy(s.RuntimeStacktrace, s.RuntimeStacktrace[drop:])
	s.clearRuntimeStacktrace(kept)
	s.RuntimeStacktrace = s.RuntimeStacktrace[:kept]
}

// clearRuntimeStacktrace nils out every frame from i onwards
//
// Re-slicing alone keeps the dropped frames reachable through the underlying
// array, and every frame holds a deep copy of the entire scope.
func (s *Session) clearRuntimeStacktrace(i int) {
	for ; i < len(s.RuntimeStacktrace); i++ {
		s.RuntimeStacktrace[i] = nil
	}
}

// appendTruncatedRuntimeStacktrace adds a new frame to the runtime stacktrace
//
// This does have some smartness
// If the workflow uses longer iterators, the memory pressure got too high.
// To counter this, only the frames of the last iteration are preserved to
// better match what programming languages do.
func (s *Session) appendTruncatedRuntimeStacktrace(frame *wfexec.Frame) {
	// The only way to get to the same stepID is when we're in a loop
	// Find where the first frame of the iterator is and slice the stack.
	if frame.Action != "iterator initialized" && s.hasDuplicate(frame.StepID) {
		var (
			i = 0
			f *wfexec.Frame
		)
		for i, f = range s.RuntimeStacktrace {
			if f.StepID == frame.StepID {
				break
			}
		}

		s.clearRuntimeStacktrace(i)
		s.RuntimeStacktrace = s.RuntimeStacktrace[0:i]
	}

	// Push to the newly done trace
	s.RuntimeStacktrace = append(s.RuntimeStacktrace, frame)
}

// appendFullRuntimeStacktrace is primarily meant for testing so we can inspect
// the entire execution and and state values
func (s *Session) appendFullRuntimeStacktrace(frame *wfexec.Frame) {
	s.RuntimeStacktrace = append(s.RuntimeStacktrace, frame)
}

// hasDuplicate reports whether a frame for the given step was already recorded
//
// Caller is expected to hold the stacktrace lock.
func (s *Session) hasDuplicate(stepID uint64) bool {
	for _, f := range s.RuntimeStacktrace {
		if f.StepID == stepID {
			return true
		}
	}

	return false
}

// CopyRuntimeStacktrace sets the stacktrace that gets stored with the session
//
// Only a failed session that was not traced stores one.
func (s *Session) CopyRuntimeStacktrace() {
	s.stl.Lock()
	defer s.stl.Unlock()

	if !s.runtimeOpts.traced && s.Error != "" {
		s.Stacktrace = s.RuntimeStacktrace
	}
}

func (set *Stacktrace) Scan(src any) error          { return sql.ParseJSON(src, set) }
func (set Stacktrace) Value() (driver.Value, error) { return json.Marshal(set) }

func (set Stacktrace) String() (str string) {
	for i, f := range set {
		str += fmt.Sprintf(
			"[%3d] %-14s %d (",
			i,
			f.CreatedAt.Format("15:04:05.00000"),
			f.StepID,
		)

		if f.Input.Len() == 0 {
			str += "no input, "
		}

		if f.Scope.Len() == 0 {
			str += "no scope, "
		}

		if f.Results.Len() == 0 {
			str += "no results, "
		}
		str += ")"

		if f.Scope.Len() > 0 {
			str += fmt.Sprintf("   Scope:\n")
			f.Scope.Each(func(k string, v expr.TypedValue) error {
				str += fmt.Sprintf("     [%s]: %v\n", k, v)
				return nil
			})
		}

		str += "\n"
	}

	return
}

func (s SessionStatus) String() string {
	switch s {
	case SessionStarted:
		return "started"
	case SessionSuspended:
		return "suspended"
	case SessionPrompted:
		return "prompted"
	case SessionFailed:
		return "failed"
	case SessionCompleted:
		return "completed"
	case SessionCanceled:
		return "canceled"
	}

	return "unknown"
}

func (s SessionStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}
