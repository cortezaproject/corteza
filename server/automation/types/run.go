package types

import (
	"time"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// Run is one run of any engine: a TAQ execution, a workflow session or a
	// Corredor script run
	Run struct {
		RunID            uint64 `json:"runID,string"`
		Kind             string `json:"kind"`
		AutomationID     uint64 `json:"automationID,string"`
		AutomationHandle string `json:"automationHandle"`
		AutomationName   string `json:"automationName"`
		Status           string `json:"status"`
		EventType        string `json:"eventType"`
		ResourceType     string `json:"resourceType"`
		// EntryPoint is the handle of the trigger a TAQ run started from
		EntryPoint  string     `json:"entryPoint,omitempty"`
		Error       string     `json:"error,omitempty"`
		StartedBy   uint64     `json:"startedBy,string"`
		StartedAt   time.Time  `json:"startedAt"`
		CompletedAt *time.Time `json:"completedAt,omitempty"`
	}

	RunSet []*Run

	// RunFilter lists the runs of every engine newest first; Status takes the
	// statuses they share (RunStatuses)
	RunFilter struct {
		RunID        uint64   `json:"runID,string,omitempty"`
		Kind         string   `json:"kind,omitempty"`
		Status       []string `json:"status,omitempty"`
		AutomationID uint64   `json:"automationID,string,omitempty"`
		// Script narrows to the runs of one Corredor script, by name
		Script string `json:"script,omitempty"`

		// Scope bounds the runs to the ones it lets through; nil lets every
		// run through
		Scope *RunScope `json:"-"`

		filter.Paging
	}

	// RunScope is the runs a caller may read: those of the listed workflows
	// and TAQs, those of a workflow or TAQ that no longer exists when the
	// matching Orphan flag is set, and script runs when Scripts is set
	RunScope struct {
		Workflows       []uint64
		NgAutomations   []uint64
		OrphanWorkflows bool
		OrphanTAQs      bool
		Scripts         bool
	}
)

const (
	RunKindTAQ      = "taq"
	RunKindWorkflow = "workflow"
	RunKindScript   = "script"

	RunRunning   = "running"
	RunWaiting   = "waiting"
	RunCompleted = "completed"
	RunFailed    = "failed"
	RunCancelled = "cancelled"
)

// RunStatuses are the statuses a run of either engine is reported with
var RunStatuses = []string{RunRunning, RunWaiting, RunCompleted, RunFailed, RunCancelled}

// TaqRunStatuses maps a run status to the TAQ execution statuses it stands for
func TaqRunStatuses(status string) []string {
	switch status {
	case RunRunning:
		return []string{"created", "running"}
	case RunWaiting:
		return []string{"paused"}
	case RunCompleted, RunFailed, RunCancelled:
		return []string{status}
	}
	return nil
}

// ScriptRunStatuses maps a run status to the script run statuses it stands for;
// a script run is stored once it has ended, so it is never running or waiting
func ScriptRunStatuses(status string) []string {
	switch status {
	case RunCompleted, RunFailed:
		return []string{status}
	case RunCancelled:
		return []string{ScriptRunAborted}
	}
	return nil
}

// WorkflowRunStatuses maps a run status to the workflow session statuses it
// stands for
func WorkflowRunStatuses(status string) []SessionStatus {
	switch status {
	case RunRunning:
		return []SessionStatus{SessionStarted}
	case RunWaiting:
		return []SessionStatus{SessionPrompted, SessionSuspended}
	case RunCompleted:
		return []SessionStatus{SessionCompleted}
	case RunFailed:
		return []SessionStatus{SessionFailed}
	case RunCancelled:
		return []SessionStatus{SessionCanceled}
	}
	return nil
}
