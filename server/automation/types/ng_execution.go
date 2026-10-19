package types

import (
	"time"

	"github.com/crusttech/human/server/pkg/filter"
)

type (
	NgExecutionFilter struct {
		ExecutionID  []string `json:"executionID"`
		TenantID     uint64   `json:"tenantID,string,omitempty"`
		ProjectID    uint64   `json:"projectID,string,omitempty"`
		AutomationID []string `json:"automationID"`
		Status       []string `json:"status"`
		EventType    string   `json:"eventType"`
		ResourceType string   `json:"resourceType"`
		CreatedBy    []string `json:"createdBy"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*NgExecution) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}

	// NgExecutionFrame is one stored step frame of a TAQ run; the error is kept
	// as its message
	NgExecutionFrame struct {
		ID        uint64     `json:"id,string"`
		StepID    uint64     `json:"stepID,string"`
		ParentID  uint64     `json:"parentID,string,omitempty"`
		Handle    string     `json:"handle,omitempty"`
		Kind      string     `json:"kind,omitempty"`
		Input     any        `json:"input,omitempty"`
		Output    any        `json:"output,omitempty"`
		Args      any        `json:"args,omitempty"`
		StartedAt time.Time  `json:"startedAt"`
		EndedAt   *time.Time `json:"endedAt,omitempty"`
		Error     string     `json:"error,omitempty"`
	}

	NgExecutionStacktrace []NgExecutionFrame
)
