package service

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/expr"
)

// opsCapturingBus keeps the registration options of the last handler.
type opsCapturingBus struct{ ops []eventbus.HandlerRegOp }

func (b *opsCapturingBus) Register(_ eventbus.HandlerFn, ops ...eventbus.HandlerRegOp) uintptr {
	b.ops = ops
	return 1
}

func (b *opsCapturingBus) Unregister(...uintptr) {}

type quietTestEvent struct{}

func (quietTestEvent) ResourceType() string                  { return "compose:record" }
func (quietTestEvent) EventType() string                     { return "afterCreate" }
func (quietTestEvent) Match(eventbus.ConstraintMatcher) bool { return true }

// A TAQ trigger registers as automation, so an event raised on a context made
// by eventbus.WithoutAutomation (a publish migration's record writes) does not
// run it.
func TestTAQTriggerSkipsEventsWithoutAutomation(t *testing.T) {
	bus := &opsCapturingBus{}
	svc := &ngAutomation{services: &ngAutomationServices{
		log:      zap.NewNop(),
		mux:      &sync.RWMutex{},
		reg:      map[uint64]map[uint64]uintptr{1: {}},
		eventbus: bus,
		parser:   expr.NewParser(),
	}}

	svc.registerTrigger(zap.NewNop(), projectScope{}, &types.NgAutomation{ID: 1}, &types.NgAutomationTrigger{
		ID: 2, ResourceType: "compose:record", EventType: "afterCreate",
	})
	require.NotEmpty(t, bus.ops)

	ran := 0
	h := eventbus.NewHandler(func(context.Context, eventbus.Event) error { ran++; return nil }, bus.ops...)
	require.True(t, h.Match(quietTestEvent{}))

	require.NoError(t, h.Handle(eventbus.WithoutAutomation(context.Background()), quietTestEvent{}))
	require.Equal(t, 0, ran)

	require.NoError(t, h.Handle(context.Background(), quietTestEvent{}))
	require.Equal(t, 1, ran)
}

// A constraint the eventbus cannot build stops the registration: dropping it
// would fire the trigger on events it was written to exclude.
func TestTAQTriggerWithUnbuildableConstraintIsNotRegistered(t *testing.T) {
	bus := &opsCapturingBus{}
	svc := &ngAutomation{services: &ngAutomationServices{
		log:      zap.NewNop(),
		mux:      &sync.RWMutex{},
		reg:      map[uint64]map[uint64]uintptr{1: {}},
		eventbus: bus,
		parser:   expr.NewParser(),
	}}

	svc.registerTrigger(zap.NewNop(), projectScope{}, &types.NgAutomation{ID: 1}, &types.NgAutomationTrigger{
		ID: 2, ResourceType: "compose:record", EventType: "afterCreate",
		Constraints: []types.NgTriggerConstraint{{Name: "module", Op: "no such op"}},
	})

	require.Nil(t, bus.ops, "the trigger was registered without its constraint")
	require.Zero(t, svc.services.reg[1][2])
}
