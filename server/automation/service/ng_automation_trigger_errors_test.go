package service

import (
	"errors"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/automation_exec/runtime"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/require"
)

// TL;DR: A TAQ that fails a save says which TAQ, step and event it failed on;
// an error step's message is shown as written.
// Example: an error step "Order is not ready" refuses the save with exactly
// that; a failing lookup reads `TAQ "Check order" failed at step "Lookup
// account" before a record was created: no such module`.
func TestTAQTriggerFailure(t *testing.T) {
	var (
		a = &types.NgAutomation{
			ID:     7,
			Handle: "check_order",
			Meta:   &types.NgAutomationMeta{Short: "Check order"},
			Steps: types.NgAutomationStepSet{
				{ID: 21, Handle: "lookup", Meta: types.NgAutomationStepMeta{Short: "Lookup account"}},
				{ID: 22, Handle: "refuse"},
			},
		}
		trg = &types.NgAutomationTrigger{EventType: "beforeCreate", ResourceType: "compose:record"}

		failed = func(err error) error {
			return taqTriggerFailure(a, trg, NgRunError(&execTypes.ExecutionResult{
				Status: execTypes.StatusFailed,
				Error:  err.Error(),
				Err:    err,
			}))
		}
	)

	t.Run("an error step", func(t *testing.T) {
		err := failed(&runtime.StepFailedError{StepID: id.MustNumID(22), Handle: "refuse", Err: &execTypes.RaisedError{Message: "Order is not ready"}})
		require.EqualError(t, err, "Order is not ready")
	})

	t.Run("a recoverable error step", func(t *testing.T) {
		err := failed(&runtime.StepFailedError{StepID: id.MustNumID(22), Handle: "refuse", Err: execTypes.WrapRecoverable(&execTypes.RaisedError{Message: "Try again later"})})
		require.EqualError(t, err, "Try again later")
	})

	t.Run("a named step", func(t *testing.T) {
		err := failed(&runtime.StepFailedError{StepID: id.MustNumID(21), Handle: "lookup", Err: errors.New("no such module")})
		require.EqualError(t, err, `TAQ "Check order" failed at step "Lookup account" before a record was created: no such module`)
	})

	t.Run("a step without a name", func(t *testing.T) {
		err := failed(&runtime.StepFailedError{StepID: id.MustNumID(22), Handle: "refuse", Err: errors.New("boom")})
		require.EqualError(t, err, `TAQ "Check order" failed at step "refuse" before a record was created: boom`)
	})

	t.Run("a failure outside any step", func(t *testing.T) {
		err := failed(errors.New("run-as user 5 is suspended"))
		require.EqualError(t, err, `TAQ "Check order" failed before a record was created: run-as user 5 is suspended`)
	})

	t.Run("a run that did not fail", func(t *testing.T) {
		require.NoError(t, taqTriggerFailure(a, trg, NgRunError(&execTypes.ExecutionResult{Status: execTypes.StatusCompleted})))
	})
}
