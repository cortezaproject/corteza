package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	automationService "github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: a polled connector event reaches every TAQ listening to it, even when
// one of them fails, and the log names the TAQ that failed. Example: two TAQs
// listened to new rows on one sheet; the first one failed on a missing tab and
// the second never ran, so its rows looked like missed triggers.
func TestDispatchPollItem_EveryTAQRuns(t *testing.T) {
	prev := eventbus.Service()
	bus := eventbus.New()
	eventbus.Set(bus)
	t.Cleanup(func() { eventbus.Set(prev) })

	core, logs := observer.New(zapcore.WarnLevel)
	svc := &configuredConnection{services: &configuredConnectionServices{logger: zap.New(core)}}

	cc := &types.ConfiguredConnection{ID: nextID(), ConnectionID: nextID()}
	wh := types.ConnectionWebhook{Event: "values.appended"}
	on := []eventbus.HandlerRegOp{
		eventbus.On(wh.Event),
		eventbus.For(connectionWebhookResourceType(cc.ConnectionID)),
	}

	broken := errors.New(errors.KindAutomation, "Unable to parse range: Sheet1",
		errors.Meta(automationService.NgRunTAQMetaKey{}, automationService.NgRunTAQ{ID: 42, Name: "copy rows"}))
	bus.Register(func(context.Context, eventbus.Event) error { return broken }, on...)

	// Handlers run in no fixed order, so several healthy ones and many events
	// make sure the failing one comes first many times over.
	const events = 20
	ran := make([]int, 5)
	for i := range ran {
		bus.Register(func(context.Context, eventbus.Event) error { ran[i]++; return nil }, on...)
	}

	for range events {
		svc.dispatchPollItem(context.Background(), cc, wh, map[string]any{"row": 1}, nil)
	}

	for i, n := range ran {
		require.Equal(t, events, n, "healthy TAQ %d got every event", i)
	}

	failed := logs.FilterMessage("connector poll: dispatch failed").All()
	require.Len(t, failed, events, "one line per failed run")
	fields := failed[0].ContextMap()
	require.Equal(t, uint64(42), fields["taqID"])
	require.Equal(t, "copy rows", fields["taq"])
}

// TL;DR: the TAQ named on a failed run's error stays out of API responses.
func TestNgRunTAQMeta_NotInJSON(t *testing.T) {
	err := errors.New(errors.KindAutomation, "boom",
		errors.Meta(automationService.NgRunTAQMetaKey{}, automationService.NgRunTAQ{ID: 42, Name: "secret name"}))

	raw, jerr := err.MarshalJSON()
	require.NoError(t, jerr)
	require.NotContains(t, string(raw), "secret name")

	taq, ok := automationService.NgRunFailedTAQ(err)
	require.True(t, ok)
	require.Equal(t, uint64(42), taq.ID)
}
