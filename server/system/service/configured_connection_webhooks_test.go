package service

import (
	"testing"

	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: a search keeps the caller's own narrowing on top of read access.
func TestConfiguredConnectionSearchKeepsTheCallersCheck(t *testing.T) {
	ctx, s := newScenarioTestStore(t)

	conn := &types.Connection{ID: nextID(), Handle: "narrowed", Status: "active", Source: "local", CreatedAt: *now()}
	require.NoError(t, store.CreateConnection(ctx, s, conn))

	projectID := nextID()
	hidden := nextID()
	for _, cc := range []*types.ConfiguredConnection{
		{ID: nextID(), ConnectionID: conn.ID, Name: "instance", CreatedAt: *now()},
		{ID: nextID(), ConnectionID: conn.ID, ProjectID: projectID, Name: "project", CreatedAt: *now()},
		{ID: nextID(), ConnectionID: conn.ID, ProjectID: hidden, Name: "unreadable", CreatedAt: *now()},
	} {
		require.NoError(t, store.CreateConfiguredConnection(ctx, s, cc))
	}

	svc := &configuredConnection{store: s, ac: builderConnectionAccess{builds: map[uint64]bool{0: true, projectID: true}}}

	all, _, err := svc.Search(ctx, types.ConfiguredConnectionFilter{ConnectionID: conn.ID})
	require.NoError(t, err)
	require.Len(t, all, 2, "the unreadable one is left out")

	own, _, err := svc.Search(ctx, types.ConfiguredConnectionFilter{
		ConnectionID: conn.ID,
		Check:        func(cc *types.ConfiguredConnection) (bool, error) { return cc.ProjectID == 0, nil },
	})
	require.NoError(t, err)
	require.Len(t, own, 1)
	require.Equal(t, "instance", own[0].Name)
}

// TL;DR: a connection's webhook addresses are its own gateway routes, one per
// event, under the API's gateway path.
func TestConfiguredConnectionWebhookURLs(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	t.Setenv("HTTP_BASE_URL", "")

	cc := &types.ConfiguredConnection{ID: nextID()}
	other := nextID()
	route := func(ccID uint64, event, endpoint string) *types.ApigwRoute {
		return &types.ApigwRoute{ID: nextID(), Endpoint: endpoint, Method: "POST", Enabled: true, CreatedAt: *now(),
			Meta: types.ApigwRouteMeta{Labels: map[string]labelTypes.LabelValue{
				"human.connectionID": {Val: idStr(ccID)},
				"human.webhookEvent": {Val: event},
			}}}
	}
	require.NoError(t, store.CreateApigwRoute(ctx, s,
		route(cc.ID, "event.created", "/calendar/3/1/event.created"),
		route(other, "event.created", "/calendar/3/2/event.created"),
	))

	urls, err := (&configuredConnection{store: s}).WebhookURLs(ctx, cc)
	require.NoError(t, err)
	require.Len(t, urls, 1)
	require.Regexp(t, `^https?://[^/]+/.*gateway/calendar/3/1/event\.created$`, urls["event.created"])
}

// TL;DR: only an event the provider pushes gets a gateway route; a polled one
// is dispatched by the poll loop.
func TestWebhookRoutesSkipPolledEvents(t *testing.T) {
	resolved := &types.Connection{ID: nextID(), Handle: "mixed", Revision: 1, Resources: types.ConnectionResources{{
		Handle: "things",
		Webhooks: []types.ConnectionWebhook{
			{Event: "thingPolled", Poll: &types.ConnectionWebhookPoll{List: &types.ConnectionHTTPAction{}}},
			{Event: "thingPushed"},
		},
	}}}
	cc := &types.ConfiguredConnection{ID: nextID(), ConnectionID: resolved.ID}

	routes, filters, err := webhookRoutes(resolved, cc, 0)
	require.NoError(t, err)
	require.Len(t, routes, 1)
	require.Equal(t, "thingPushed", routes[0].Meta.Labels["human.webhookEvent"].Val)
	require.Len(t, filters, 1)
	require.Equal(t, routes[0].ID, filters[0].Route)
}
