package runtime

import (
	"fmt"

	"github.com/crusttech/human/server/pkg/id"
)

// StepFailedError is the failure of a step that no catch handled
type StepFailedError struct {
	StepID id.ID
	Handle string
	Err    error
}

func (e *StepFailedError) Error() string {
	return fmt.Sprintf("%v: %s: %v", ErrStepFailed, e.StepID, e.Err)
}

func (e *StepFailedError) Unwrap() error { return e.Err }

func (e *StepFailedError) Is(target error) bool { return target == ErrStepFailed }
