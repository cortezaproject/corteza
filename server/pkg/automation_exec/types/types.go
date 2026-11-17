package types

import (
	"context"
	"encoding/json"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/id"
)

type (
	Executable struct {
		ID       id.ID
		Revision int
		Handle   string

		RunAs auth.Identifiable

		// ProjectID is the project the automation belongs to, 0 for none.
		ProjectID uint64

		Steps []Step

		// Entries are the steps each trigger starts, by trigger handle. A run
		// whose entry point names no trigger here starts all of them.
		Entries map[string][]id.ID

		// @todo
		// Limits        ExecutableLimits
	}

	// Expr represents an expression mapping for arguments/results
	// Cloned from automation/types.Expr to avoid circular dependencies
	Expr struct {
		ArgumentName string `json:"argumentName"`

		// Scope defines where evaluation context of this expression
		//
		// Leave empty for global context
		Scope string `json:"scope,omitempty"`

		// Variable name to set results of the expression to
		Target string `json:"target"`

		// Source of the value / name of the variable from scope
		// Takes precedence over Value
		Source string `json:"source,omitempty"`

		// Expression to evaluate over the input variables
		Expression string `json:"expr,omitempty"`

		// Raw value to be set to target
		// If expression is set and fails, evaluation defaults to value
		Value interface{} `json:"value,omitempty"`

		// Expected type of the input value
		Type string `json:"type,omitempty"`
	}

	StepArg struct {
		*Expr
	}

	StepRst struct {
		ArgumentName string
	}

	// Step represents a single step in an executable workflow
	Step struct {
		ID     id.ID
		Handle string
		Kind   string

		Children []Step
		Parents  []Step

		Arguments []StepArg
		Results   []StepRst

		Handler StepHandler

		// Recoverable retries a phase that returns a RecoverableError, after
		// 1s, 2s, 4s… (at most a minute); both the flag and the error type
		// must be set
		Recoverable bool

		// MaxRetries is the per-phase retry limit, 3 when 0; out of retries,
		// the error goes to the catch handler
		MaxRetries int

		// ErrHandlerStepID is the ID of the catch step registered for this step.
		// Copied into frame.errHandlerStepID when the frame is first pushed.
		// Zero means no catch handler.
		ErrHandlerStepID id.ID

		// Synthetic marks a step the engine adds that the automation does not
		// have; it runs but records no frame
		Synthetic bool
	}

	ExecRequest struct {
		// Current scope
		Scope map[string]*expr.Vars

		// Evaluated arguments passed into this step, populated by the step's handler
		Arguments map[string]expr.TypedValue
	}

	ExecResponse any

	ExecutableLimits struct{}

	// Executable represents a complete workflow definition

	Execution struct {
		ID           id.ID
		ExecutableID id.ID
		Revision     int
		Status       Status
		CreatedAt    time.Time
		UpdatedAt    time.Time
		EndedAt      *time.Time

		EventType    string
		ResourceType string
		// EntryPoint is the handle of the trigger the run started from
		EntryPoint string

		// ProjectID is the project the automation belongs to, 0 for none
		ProjectID uint64
		// InvokedBy is the user who started the run
		InvokedBy uint64
		// TraceID is the action-log trace the run continues
		TraceID string
		// Traced runs keep every frame and hold them in memory after they end
		Traced bool
		// KeepFor is how many seconds a stored run is kept; 0 keeps it for good
		KeepFor int

		Error error

		// Output is what the run's End steps returned; it is held in memory
		// for whoever waits on the run and never stored
		Output map[string]expr.TypedValue

		Trace []StackFrame

		Events []StepEvent
	}

	StepEvent struct {
		Type      EventType
		StepID    id.ID
		Timestamp time.Time
		Payload   any
		Error     error
	}

	StepHandler interface {
		ExecN(context.Context, *ExecRequest) (ExecResponse, error)
	}

	Budget struct {
		MaxOps int
		Window time.Duration // 0 = hard cap
	}

	RateLimit struct {
		MaxOps int
		Window time.Duration
	}

	EventType        string
	Status           string
	ExecutableStatus int

	StackFrame struct {
		ID        id.ID      `json:"id"`
		StepID    id.ID      `json:"stepID"`
		ParentID  id.ID      `json:"parentID,omitempty"`
		Handle    string     `json:"handle,omitempty"`
		Kind      string     `json:"kind,omitempty"`
		Input     any        `json:"input,omitempty"`
		Output    any        `json:"output,omitempty"`
		Args      any        `json:"args,omitempty"`
		StartedAt time.Time  `json:"startedAt"`
		EndedAt   *time.Time `json:"endedAt,omitempty"`
		Error     error      `json:"error,omitempty"`
	}

	ExecutionParams struct {
		EntryPoint   string
		Input        *expr.Vars
		EventType    string
		ResourceType string

		// Trace keeps every frame of the run, readable for a while after it ends
		Trace bool
		// Wait says the caller blocks until the run ends
		Wait bool
		// Runner is who the run runs as, when not the executable's RunAs
		Runner auth.Identifiable
		// KeepFor is how many seconds the stored run is kept; 0 keeps it for good
		KeepFor int

		// Set by the runtime manager when it registers the run
		ProjectID uint64
		InvokedBy uint64
		TraceID   string
	}

	ExecutionFilter struct {
		AutomationID []string
		EventType    string
		ResourceType string
		Status       []string
	}

	ExecutionResult struct {
		ExecutionID  id.ID  `json:"executionID"`
		ExecutableID id.ID  `json:"executableID"`
		Revision     int    `json:"revision"`
		Status       Status `json:"status"`
		Error        string `json:"error,omitempty"`
		// Err is the error the run failed with, for callers in this process
		Err          error      `json:"-"`
		StartedAt    time.Time  `json:"startedAt"`
		EndedAt      *time.Time `json:"endedAt,omitempty"`
		Duration     string     `json:"duration"`
		EventType    string     `json:"eventType,omitempty"`
		ResourceType string     `json:"resourceType,omitempty"`
		// EntryPoint is the handle of the trigger the run started from
		EntryPoint string `json:"entryPoint,omitempty"`
		// Output is what the run returned, given only to the caller that
		// waited on it
		Output map[string]any `json:"output,omitempty"`
	}
)

const (
	StatusActive ExecutableStatus = iota
	StatusDeprecated
)

const (
	MaxIteratorFrames = 1000

	// MaxTraceFrames bounds a run's frames and its step events, newest kept;
	// up to half as many again accumulate between trims.
	MaxTraceFrames = 10000
)

const (
	StatusCreated   Status = "created"
	StatusRunning   Status = "running"
	StatusPaused    Status = "paused"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

const (
	EventStepStarted   EventType = "step_started"
	EventStepCompleted EventType = "step_completed"
	EventStepFailed    EventType = "step_failed"
)

// MarshalJSON sends a frame's error the way the API sends errors, without
// the stack and the errors it wraps
func (f StackFrame) MarshalJSON() ([]byte, error) {
	type frame StackFrame
	out := struct {
		frame
		Error any `json:"error,omitempty"`
	}{frame: frame(f)}

	if f.Error != nil {
		masked := errors.Mask(f.Error)
		if _, is := masked.(json.Marshaler); is {
			out.Error = masked
		} else {
			out.Error = map[string]string{"message": masked.Error()}
		}
	}

	return json.Marshal(out)
}

func (s ExecutableStatus) String() string {
	switch s {
	case StatusActive:
		return "active"
	case StatusDeprecated:
		return "deprecated"
	default:
		return "unknown"
	}
}
