package service

import (
	"context"
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

// pollTicks drives the poll loop the way the server does: a stored, signed-in
// configured connection of a catalog connector, a TAQ listening to some of its
// triggers, and pollAllConnections once per tick. ran counts the runs each
// trigger's TAQ handler started.
type pollTicks struct {
	svc *configuredConnection
	cc  *types.ConfiguredConnection

	mux sync.Mutex
	ran map[string]int
}

func newPollTicks(t *testing.T, handle string, scope map[string]string, events ...string) *pollTicks {
	t.Helper()
	ctx := context.Background()

	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	conn := loadCatalogConnector(t, handle)
	conn.ID = id.Next()
	require.NoError(t, store.CreateConnection(ctx, s, conn))

	cc := &types.ConfiguredConnection{
		ID:           id.Next(),
		ConnectionID: conn.ID,
		Name:         "Test calendar",
		Status:       "active",
		Connection:   *conn,
		Config:       types.ConfiguredConnectionConfig{AuthMethod: "oauth2_authorization_code"},
	}
	require.NoError(t, store.CreateConfiguredConnection(ctx, s, cc))
	fakeSignIn(t, cc.ID)

	prev := eventbus.Service()
	bus := eventbus.New()
	eventbus.Set(bus)
	t.Cleanup(func() { eventbus.Set(prev) })

	pt := &pollTicks{
		svc: &configuredConnection{store: s, services: &configuredConnectionServices{logger: zap.NewNop()}},
		cc:  cc,
		ran: map[string]int{},
	}

	rt := connectionWebhookResourceType(conn.ID)
	constraints := []atypes.NgTriggerConstraint{{Name: "configurationID", Op: "=", Values: []atypes.NgTriggerConstraintValue{{Type: "ID", Value: strconv.FormatUint(cc.ID, 10)}}}}
	for k, v := range scope {
		constraints = append(constraints, atypes.NgTriggerConstraint{Name: k, Op: "=", Values: []atypes.NgTriggerConstraintValue{{Type: "String", Value: v}}})
	}

	taq := &atypes.NgAutomation{ID: id.Next(), Enabled: true}
	for _, ev := range events {
		taq.Triggers = append(taq.Triggers, &atypes.NgAutomationTrigger{ID: id.Next(), Handle: ev, Enabled: true, ResourceType: rt, EventType: ev, Constraints: constraints})

		// The handler registers as a TAQ trigger does: on the event, for the
		// connection, behind each constraint under its match name.
		ops := []eventbus.HandlerRegOp{eventbus.On(ev), eventbus.For(rt)}
		for _, c := range constraints {
			name, ok := atypes.TriggerConstraintMatchName(c.Name, c.Values[0].Type)
			require.True(t, ok)
			m, err := eventbus.ConstraintMaker(name, c.Op, c.Values[0].Value)
			require.NoError(t, err)
			ops = append(ops, eventbus.Constraint(m))
		}
		bus.Register(func(context.Context, eventbus.Event) error {
			pt.mux.Lock()
			defer pt.mux.Unlock()
			pt.ran[ev]++
			return nil
		}, ops...)
	}
	require.NoError(t, store.CreateAutomationNgAutomation(ctx, s, taq))

	return pt
}

func (pt *pollTicks) tick() {
	pt.svc.pollAllConnections(context.Background())
}

func (pt *pollTicks) runs() map[string]int {
	pt.mux.Lock()
	defer pt.mux.Unlock()
	out := map[string]int{}
	for k, v := range pt.ran {
		out[k] = v
	}
	return out
}

// TL;DR: on an empty calendar, the first event made after the triggers'
// first poll fires Event Created, and only that. Example: a TAQ on Event
// Created, Updated and Deleted finds the calendar empty on its first poll; an
// event made five seconds before the next poll runs it once, as created.
func TestCalendarPoll_FirstCreateOnAnEmptyCalendarFires(t *testing.T) {
	pt := newPollTicks(t, "google-calendar-individual-v3", map[string]string{"calendarId": "me@example.com"},
		"eventCreated", "eventUpdated", "eventDeleted")

	// The first tick takes a baseline per trigger off an empty calendar.
	g := newFakeGoogle(t)
	for range 3 {
		g.reply(200, `{"kind": "calendar#events", "items": [], "nextSyncToken": "sync-1"}`).dated("Thu, 03 Dec 2026 08:29:55 GMT")
	}
	pt.tick()
	require.Len(t, g.sent(), 3)
	require.Empty(t, pt.runs())

	// An event made at 08:30:50 is listed by every trigger at the next tick.
	created := `{"kind": "calendar#events", "items": [
		{"id": "ev1", "status": "confirmed", "summary": "Planning",
		 "created": "2026-12-03T08:30:50.000Z", "updated": "2026-12-03T08:30:50.471Z",
		 "start": {"dateTime": "2026-12-04T10:00:00+01:00"}, "end": {"dateTime": "2026-12-04T11:00:00+01:00"}}
	], "nextSyncToken": "sync-2"}`
	for range 3 {
		g.reply(200, created).dated("Thu, 03 Dec 2026 08:30:55 GMT")
	}
	pt.tick()
	require.Len(t, g.sent(), 6)
	for _, req := range g.sent()[3:] {
		_, q := sentQuery(t, req)
		require.Equal(t, "sync-1", q.Get("syncToken"))
	}

	require.Equal(t, map[string]int{"eventCreated": 1}, pt.runs())
}
