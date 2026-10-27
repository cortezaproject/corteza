package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	ScriptRunFilter struct {
		RunID     []string `json:"runID"`
		ProjectID uint64   `json:"projectID,string,omitempty"`
		Script    string   `json:"script"`
		Kind      []string `json:"kind"`
		Status    []string `json:"status"`
		TraceID   string   `json:"traceID"`
		CreatedBy []string `json:"createdBy"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*ScriptRun) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}

	// ScriptRunLogs are the lines a script logged through ctx.log, oldest first
	ScriptRunLogs []string
)

const (
	// ScriptRunManual is a run someone asked for: a button, the API, a TAQ step
	ScriptRunManual = "manual"
	// ScriptRunEvent is a run a resource event fired (before/after a change)
	ScriptRunEvent = "event"
	// ScriptRunScheduled is a run an interval or timestamp trigger fired
	ScriptRunScheduled = "scheduled"
	// ScriptRunIterator is one record of an iterator's walk
	ScriptRunIterator = "iterator"
	// ScriptRunTest is a run outside the script's trigger whose result is not applied
	ScriptRunTest = "test"

	ScriptRunCompleted = "completed"
	ScriptRunFailed    = "failed"
	// ScriptRunAborted is a run that refused the operation it was fired for
	ScriptRunAborted = "aborted"
)
