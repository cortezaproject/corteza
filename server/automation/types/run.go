package types

import (
	"time"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// Run is one run of either engine: a TAQ execution or a workflow session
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

	// RunFilter lists the runs of both engines newest first; Status takes the
	// statuses both share (RunStatuses)
	RunFilter struct {
		RunID        uint64   `json:"runID,string,omitempty"`
		Kind         string   `json:"kind,omitempty"`
		Status       []string `json:"status,omitempty"`
		AutomationID uint64   `json:"automationID,string,omitempty"`

		filter.Paging
	}
)

const (
	RunKindTAQ      = "taq"
	RunKindWorkflow = "workflow"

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
