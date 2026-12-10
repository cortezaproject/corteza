package service

import (
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func catalogChangesFixture() *types.Connection {
	return &types.Connection{
		Meta: types.ConnectionMeta{Short: "Calendar", Description: "Events", Icon: "calendar", Tags: []string{"Scheduling"}},
		Service: types.ConnectionService{
			BaseURL:     types.ConnectionTemplate{Value: "https://www.googleapis.com/calendar/v3/calendars"},
			Protocol:    "https",
			ContentType: "application/json",
		},
		Operations: types.ConnectionOperations{
			{Handle: "update-event", Meta: types.ConnectionResourceMeta{Short: "Update Event"}, Steps: []types.ConnectionOperationStep{{Type: "http"}}},
			{Handle: "delete-event", Meta: types.ConnectionResourceMeta{Short: "Delete Event"}},
			{Handle: "move-event", Meta: types.ConnectionResourceMeta{Short: "Move Event"}},
		},
		Resources: types.ConnectionResources{
			{Handle: "events", Meta: types.ConnectionResourceMeta{Short: "Events"}, Webhooks: []types.ConnectionWebhook{
				{Event: "event.created", Meta: &types.ConnectionResourceMeta{Short: "Event Created"}},
			}},
		},
	}
}

// TL;DR: an update names the operations and triggers it adds, changes and
// removes, and every other part of the definition it touches.
func TestCatalogChanges(t *testing.T) {
	t.Run("the same definition changes nothing", func(t *testing.T) {
		a, b := catalogChangesFixture(), catalogChangesFixture()
		b.Service.Headers = map[string]types.ConnectionTemplate{}
		b.Service.Params = []types.ConnectionPlaceholder{}
		require.Empty(t, catalogChanges(a, b), "empty and missing are the same")
		require.False(t, catalogDiffers(a, b))
	})

	t.Run("operations and triggers by name", func(t *testing.T) {
		a, b := catalogChangesFixture(), catalogChangesFixture()
		b.Operations[0].Steps[0].HTTP = &types.ConnectionHTTPAction{Method: "PATCH"}
		b.Operations = append(b.Operations[:2], types.ConnectionOperation{Handle: "find-events", Meta: types.ConnectionResourceMeta{Short: "Find Events"}})
		b.Resources[0].Webhooks[0].Poll = &types.ConnectionWebhookPoll{}
		b.Resources[0].Webhooks = append(b.Resources[0].Webhooks, types.ConnectionWebhook{Event: "event.deleted"})

		require.Equal(t, []types.ConnectionUpdateChange{
			{Change: "added", Part: "operations", Names: []string{"Find Events"}},
			{Change: "changed", Part: "operations", Names: []string{"Update Event"}},
			{Change: "removed", Part: "operations", Names: []string{"Move Event"}},
			{Change: "added", Part: "triggers", Names: []string{"event.deleted"}},
			{Change: "changed", Part: "triggers", Names: []string{"Event Created"}},
		}, catalogChanges(a, b), "a trigger without a name goes by its event; its resource is not changed by it")
	})

	t.Run("the service and the connector's details", func(t *testing.T) {
		a, b := catalogChangesFixture(), catalogChangesFixture()
		b.Service.BaseURL.Value = "https://www.googleapis.com/calendar/v3"
		b.Service.Headers = map[string]types.ConnectionTemplate{"X-Goog-User-Project": {Value: "{{project}}"}}
		b.Service.Params = []types.ConnectionPlaceholder{{Name: "project"}}
		b.Service.Probe = &types.ConnectionProbe{Path: types.ConnectionTemplate{Value: "/primary"}}
		b.Meta.Short = "Google Calendar"
		b.Meta.Setup = &types.ConnectionSetup{Credentials: "Switch on the Calendar API."}
		a.Service.AuthOptions = []types.ConnectionAuth{{Method: "service_account"}}

		require.Equal(t, []types.ConnectionUpdateChange{
			{Change: "changed", Part: "address"},
			{Change: "added", Part: "headers"},
			{Change: "added", Part: "params"},
			{Change: "removed", Part: "signIn"},
			{Change: "added", Part: "check"},
			{Change: "added", Part: "setup"},
			{Change: "changed", Part: "details"},
		}, catalogChanges(a, b))
	})

	t.Run("the single sign-in and the options are one part", func(t *testing.T) {
		a, b := catalogChangesFixture(), catalogChangesFixture()
		a.Service.Auth = types.ConnectionAuth{Method: "service_account"}
		a.Service.AuthOptions = []types.ConnectionAuth{{Method: "service_account"}, {Method: "oauth2_authorization_code"}}
		b.Service.Auth, b.Service.AuthOptions = a.Service.Auth, a.Service.AuthOptions
		require.Empty(t, catalogChanges(a, b))

		b.Service.Auth = types.ConnectionAuth{Method: "service_account", Params: map[string]types.ConnectionTemplate{
			"subject": {Value: "{{subject}}", Placeholders: []types.ConnectionPlaceholder{{Name: "subject", Label: "Impersonated User", Required: true}}},
		}}
		require.Equal(t, []types.ConnectionUpdateChange{{Change: "changed", Part: "signIn"}}, catalogChanges(a, b), "the single sign-in alone")

		b.Service.AuthOptions = []types.ConnectionAuth{b.Service.Auth, {Method: "oauth2_authorization_code"}}
		require.Equal(t, []types.ConnectionUpdateChange{{Change: "changed", Part: "signIn"}}, catalogChanges(a, b), "both, named once")

		a, b = catalogChangesFixture(), catalogChangesFixture()
		a.Service.Auth = types.ConnectionAuth{Method: "service_account"}
		b.Service.AuthOptions = []types.ConnectionAuth{{Method: "service_account"}}
		require.Equal(t, []types.ConnectionUpdateChange{{Change: "changed", Part: "signIn"}}, catalogChanges(a, b), "a single sign-in is not an option")
		require.True(t, applyCatalogRefresh(a, b))
		require.Empty(t, catalogChanges(a, b))

		a.Service.AuthOptions = []types.ConnectionAuth{}
		b.Service.AuthOptions = nil
		a.Service.Auth, b.Service.Auth = types.ConnectionAuth{Method: "service_account"}, types.ConnectionAuth{Method: "service_account"}
		require.Empty(t, catalogChanges(a, b), "no options and none stored are the same")
	})

	t.Run("an update takes every part it lists", func(t *testing.T) {
		a, b := catalogChangesFixture(), catalogChangesFixture()
		b.Service.Auth = types.ConnectionAuth{Method: "service_account"}
		b.Service.AuthOptions = []types.ConnectionAuth{{Method: "service_account"}, {Method: "oauth2_authorization_code"}}
		b.Service.Probe = &types.ConnectionProbe{Path: types.ConnectionTemplate{Value: "/primary"}}
		b.Meta.Setup = &types.ConnectionSetup{Credentials: "Switch on the Calendar API."}
		b.Service.BaseURL.Value = "https://www.googleapis.com/calendar/v3"
		b.Service.ContentType = "application/json; charset=utf-8"
		b.Service.Headers = map[string]types.ConnectionTemplate{"X-Goog-User-Project": {Value: "{{project}}"}}
		b.Service.Params = []types.ConnectionPlaceholder{{Name: "project"}}
		b.Meta.Short, b.Meta.Description, b.Meta.Icon, b.Meta.Tags = "Google Calendar", "Your events", "gcal", []string{"Calendar"}

		require.True(t, applyCatalogRefresh(a, b))
		require.Empty(t, catalogChanges(a, b), "nothing is left to update")
		require.Equal(t, "https://www.googleapis.com/calendar/v3", a.Service.BaseURL.Value)
		require.Equal(t, "Google Calendar", a.Meta.Short)
		require.False(t, applyCatalogRefresh(a, b), "a second update changes nothing")
	})
}
