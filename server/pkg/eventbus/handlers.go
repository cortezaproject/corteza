package eventbus

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/sentry"
	"go.uber.org/zap"
)

type (
	HandlerFn func(ctx context.Context, ev Event) error

	handler struct {
		handler       HandlerFn
		resourceTypes map[string]bool
		eventTypes    map[string]bool
		constraints   constraintSet
		filters       []func(Event) bool
		weight        int

		// automation marks a handler that runs user-defined automation (TAQs,
		// workflows, scripts); see WithoutAutomation
		automation bool
	}

	// @todo add sorting interface
	HandlerSet []*handler

	HandlerRegOp func(t *handler)

	eventInvokerSettable interface {
		SetInvoker(auth.Identifiable)
	}
)

// Match matches handler with resource event
func (t handler) Match(re Event) bool {
	if re == nil {
		return false
	}

	if len(re.ResourceType()) == 0 || !t.resourceTypes[re.ResourceType()] {
		// Expecting to have valid resource type and match at least one
		// defined resource on the handler
		return false
	}

	if len(re.EventType()) == 0 || !t.eventTypes[re.EventType()] {
		// Expecting to have valid event type and match at least one
		// defined event on the handler
		return false
	}

	for _, c := range t.constraints {
		// Should match all constraints
		if !re.Match(c) {
			return false
		}
	}

	for _, f := range t.filters {
		if !f(re) {
			return false
		}
	}

	return true
}

// Handle runs the handler; a panic is returned as the handler's error
func (t handler) Handle(ctx context.Context, ev Event) (err error) {
	defer func() {
		reason := recover()
		if reason == nil {
			return
		}

		sentry.Report(reason)
		logger.Default().Error("event handler panicked",
			zap.String("resourceType", ev.ResourceType()),
			zap.String("eventType", ev.EventType()),
			zap.Any("panic", reason),
			zap.Stack("stack"),
		)

		err = fmt.Errorf("%s handler on %s panicked: %v", ev.EventType(), ev.ResourceType(), reason)
	}()

	if t.automation && automationSuppressed(ctx) {
		return nil
	}

	if eis, ok := ev.(eventInvokerSettable); ok {
		eis.SetInvoker(auth.GetIdentityFromContext(ctx))
	}

	return t.handler(ctx, ev)
}

func NewHandler(h HandlerFn, ops ...HandlerRegOp) *handler {
	var t = &handler{
		resourceTypes: make(map[string]bool),
		eventTypes:    make(map[string]bool),
		handler:       h,
	}

	for _, op := range ops {
		op(t)
	}

	return t
}

func For(rr ...string) HandlerRegOp {
	return func(t *handler) {
		for _, r := range rr {
			t.resourceTypes[r] = true
		}
	}
}

func On(ee ...string) HandlerRegOp {
	return func(t *handler) {
		for _, e := range ee {
			t.eventTypes[e] = true
		}
	}
}

func Constraint(c ConstraintMatcher) HandlerRegOp {
	return func(t *handler) {
		t.constraints = append(t.constraints, c)
	}
}

// Filter adds a check on the whole event that must pass for the handler to
// match, alongside its constraints.
func Filter(f func(Event) bool) HandlerRegOp {
	return func(t *handler) {
		t.filters = append(t.filters, f)
	}
}

// Automation marks the handler as user-defined automation, which a context
// made by WithoutAutomation does not run.
func Automation() HandlerRegOp {
	return func(t *handler) {
		t.automation = true
	}
}

func Weight(weight int) HandlerRegOp {
	return func(t *handler) {
		t.weight = weight
	}
}

type automationSuppressedKey struct{}

// WithoutAutomation returns a context whose events skip every handler
// registered with Automation; other handlers still run.
func WithoutAutomation(ctx context.Context) context.Context {
	return context.WithValue(ctx, automationSuppressedKey{}, true)
}

func automationSuppressed(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(automationSuppressedKey{}).(bool)
	return v
}

// handler sorting:

func (set HandlerSet) Len() int           { return len(set) }
func (set HandlerSet) Swap(i, j int)      { set[i], set[j] = set[j], set[i] }
func (set HandlerSet) Less(i, j int) bool { return set[i].weight < set[j].weight }
