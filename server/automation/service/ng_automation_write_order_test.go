package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
)

// failingTAQWrites is a store that refuses every TAQ write, in a transaction too.
type failingTAQWrites struct{ store.Storer }

func (f failingTAQWrites) Tx(ctx context.Context, fn func(context.Context, store.Storer) error) error {
	return f.Storer.Tx(ctx, func(ctx context.Context, s store.Storer) error {
		return fn(ctx, failingTAQWrites{s})
	})
}

func (failingTAQWrites) CreateAutomationNgAutomation(context.Context, ...*types.NgAutomation) error {
	return fmt.Errorf("write refused")
}

func (failingTAQWrites) UpdateAutomationNgAutomation(context.Context, ...*types.NgAutomation) error {
	return fmt.Errorf("write refused")
}

// unscopedValidTAQ is validTAQ outside a project, which also names a namespace.
func unscopedValidTAQ(handle string, enabled bool) *types.NgAutomation {
	a := validTAQ(0, handle, enabled)
	a.Triggers[0].Constraints = append(a.Triggers[0].Constraints, types.NgTriggerConstraint{
		Name: "namespace", Op: "=", Values: []types.NgTriggerConstraintValue{{Type: "ID", Value: "1000"}},
	})
	return a
}

// A TAQ whose write is refused is not left registered: a create registers
// nothing, and an update leaves the running definition as it was.
func TestNgAutomation_RefusedWriteRegistersNothing(t *testing.T) {
	h := newTAQProjectHarness(t)

	off, err := h.svc.Create(h.ctx, unscopedValidTAQ("write_order_update", false))
	require.NoError(t, err)
	require.False(t, h.registered(off))

	h.svc.store = failingTAQWrites{h.s}

	_, err = h.svc.Create(h.ctx, unscopedValidTAQ("write_order_create", true))
	require.ErrorContains(t, err, "write refused")
	require.Len(t, h.eng.registered, 1, "only the TAQ stored before")
	require.Empty(t, h.bus.live)

	on := off.Clone()
	on.Enabled = true
	_, err = h.svc.Update(h.ctx, on)
	require.ErrorContains(t, err, "write refused")
	require.False(t, h.registered(off), "the stored TAQ is still disabled")
}
