package wfexec

import "fmt"

// StepError is the failure of one step of a workflow session
type StepError struct {
	WorkflowID uint64
	StepID     uint64
	Err        error
}

func (e *StepError) Error() string {
	return fmt.Sprintf("workflow %d step %d execution failed: %v", e.WorkflowID, e.StepID, e.Err)
}

func (e *StepError) Unwrap() error { return e.Err }
