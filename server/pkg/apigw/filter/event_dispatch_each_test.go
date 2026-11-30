package filter

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/logger"
	sysEvent "github.com/crusttech/human/server/system/service/event"
)

// TL;DR: a pushed connector event reaches every TAQ listening to it, even when
// one of them fails; the sender gets 2xx and the log names the TAQ that
// failed. Example: a TAQ failed on a webhook, the sender got 500 and retried,
// and every healthy TAQ ran again, creating duplicate records.
func TestEventDispatch_EveryTAQRuns(t *testing.T) {
	prev := eventbus.Service()
	bus := eventbus.New()
	eventbus.Set(bus)
	t.Cleanup(func() { eventbus.Set(prev) })

	prevLog := logger.Default()
	core, logs := observer.New(zapcore.WarnLevel)
	logger.SetDefault(zap.New(core))
	t.Cleanup(func() { logger.SetDefault(prevLog) })

	h := &eventDispatch{}
	h.params.ConnectionID = 11
	h.params.ConfiguredConnectionID = 12
	h.params.EventType = "messageReceived"

	ev := sysEvent.ConnectionWebhookEvent(h.params.ConnectionID, 0, h.params.EventType, nil)
	on := []eventbus.HandlerRegOp{eventbus.On(ev.EventType()), eventbus.For(ev.ResourceType())}

	broken := automationTypes.WithFailedTAQ(
		errors.New(errors.KindAutomation, "Unable to parse range: Sheet1"),
		&automationTypes.NgAutomation{ID: 42, Meta: &automationTypes.NgAutomationMeta{Short: "copy rows"}})
	bus.Register(func(context.Context, eventbus.Event) error { return broken }, on...)

	// Handlers run in no fixed order, so several healthy ones and many events
	// make sure the failing one comes first many times over.
	const events = 20
	ran := make([]int, 5)
	for i := range ran {
		bus.Register(func(context.Context, eventbus.Event) error { ran[i]++; return nil }, on...)
	}

	for range events {
		req := httptest.NewRequest("POST", "/", strings.NewReader(`{}`))
		require.NoError(t, h.Handler()(httptest.NewRecorder(), req), "the sender gets 2xx")
	}

	for i, n := range ran {
		require.Equal(t, events, n, "healthy TAQ %d got every event", i)
	}

	failed := logs.FilterMessage("connector webhook: dispatch failed").All()
	require.Len(t, failed, events, "one line per failed run")
	fields := failed[0].ContextMap()
	require.Equal(t, uint64(42), fields["taqID"])
	require.Equal(t, "copy rows", fields["taq"])
	require.Equal(t, uint64(12), fields["ccID"])
}
