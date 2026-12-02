package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/crusttech/human/server/system/agentic/projectlink"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/service/appstore"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	sheetsConnectorID   uint64 = 500
	helpdeskConnectorID uint64 = 600
	calendarConnectorID uint64 = 650
	pushedConnectorID   uint64 = 660
	catalogConnectorID         = catalogBit | 7
)

// sheetsConnector is a connector shaped as the app store's Google Sheets: a
// service account key or a Google sign-in, one operation, one polled event.
func sheetsConnector() *sysTypes.Connection {
	serviceAccount := sysTypes.ConnectionAuth{
		Method: "oauth2_client_credentials",
		Params: map[string]sysTypes.ConnectionTemplate{
			"oauth2ClientCredentials": {
				Value: "{{serviceAccountJSON}}",
				Placeholders: []sysTypes.ConnectionPlaceholder{{
					Name: "serviceAccountJSON", Label: "Service account key", Type: "password", Required: true,
				}},
			},
		},
	}

	return &sysTypes.Connection{
		ID: sheetsConnectorID, Handle: "google-sheets-v4", Source: "catalog", Status: "active",
		Meta: sysTypes.ConnectionMeta{
			Short: "Google Sheets",
			Setup: &sysTypes.ConnectionSetup{
				Credentials: "**3. Create a Service Account**",
				Webhooks:    "**4. Register the Webhook (Watch)**",
			},
		},
		Service: sysTypes.ConnectionService{
			BaseURL: sysTypes.ConnectionTemplate{Value: "https://sheets.googleapis.com/v4/spreadsheets"},
			Auth:    serviceAccount,
			AuthOptions: []sysTypes.ConnectionAuth{
				serviceAccount,
				{Method: authMethodOAuthCode, OAuthApp: "google", Scopes: []string{"openid", "email"}},
			},
		},
		Operations: sysTypes.ConnectionOperations{{
			Handle: "create-spreadsheet-rows",
			Meta:   sysTypes.ConnectionResourceMeta{Short: "Add rows", Description: "Add rows to a sheet."},
			Input: []sysTypes.ConnectionOperationInputField{
				{Name: "spreadsheetId", Type: "String", Required: true},
				{Name: "values", Type: "Array", Required: true, Aggregate: true},
				{Name: "position", Type: "String", Meta: map[string]any{
					"default": "bottom", "options": []any{"bottom", "top"},
				}},
			},
			Output: []sysTypes.ConnectionOperationOutputField{{Name: "updatedRows", Type: "Number"}},
		}},
		Resources: sysTypes.ConnectionResources{{
			Handle: "spreadsheets-values",
			Webhooks: []sysTypes.ConnectionWebhook{{
				Event: "values.updated",
				Meta:  &sysTypes.ConnectionResourceMeta{Short: "Values updated"},
				Payload: []sysTypes.ConnectionWebhookField{
					{Name: "spreadsheetId", Type: "String"},
					{Name: "range", Type: "String", Meta: map[string]any{"filterable": false}},
				},
				Poll: &sysTypes.ConnectionWebhookPoll{List: &sysTypes.ConnectionHTTPAction{
					Method: "GET",
					Path:   sysTypes.ConnectionTemplate{Value: "/{{spreadsheetId}}/values/{{sheetName}}?after={{cursor}}"},
				}},
			}},
		}},
	}
}

// helpdeskConnector signs in by an API key and takes one setting, its
// subdomain.
func helpdeskConnector() *sysTypes.Connection {
	return &sysTypes.Connection{
		ID: helpdeskConnectorID, Handle: "helpdesk", Source: "local", Status: "active",
		Meta: sysTypes.ConnectionMeta{Short: "Helpdesk"},
		Service: sysTypes.ConnectionService{
			BaseURL: sysTypes.ConnectionTemplate{
				Value:        "https://{{subdomain}}.helpdesk.example",
				Placeholders: []sysTypes.ConnectionPlaceholder{{Name: "subdomain", Type: "string", Required: true}},
			},
			Auth: sysTypes.ConnectionAuth{
				Method: "apiKey",
				Params: map[string]sysTypes.ConnectionTemplate{"token": {Value: "{{apiKey}}"}},
			},
		},
	}
}

// fakeConnectors stands in for the connector service.
type fakeConnectors struct {
	set      map[uint64]*sysTypes.Connection
	imported []string
	resynced []uint64
	apps     []appstore.OAuthApp
}

func (f *fakeConnectors) FindByID(_ context.Context, id uint64) (*sysTypes.Connection, error) {
	if c, ok := f.set[id]; ok {
		return c, nil
	}
	return nil, fmt.Errorf("connection not found")
}

func (f *fakeConnectors) Search(_ context.Context, flt sysTypes.ConnectionFilter) (sysTypes.ConnectionSet, sysTypes.ConnectionFilter, error) {
	var out sysTypes.ConnectionSet
	for _, id := range []uint64{sheetsConnectorID, helpdeskConnectorID, catalogConnectorID} {
		if c, ok := f.set[id]; ok && strings.Contains(c.Handle, flt.Query) {
			out = append(out, c)
		}
	}
	return out, flt, nil
}

func (f *fakeConnectors) Import(_ context.Context, catalogID string) (*sysTypes.Connection, error) {
	f.imported = append(f.imported, catalogID)
	c := *f.set[catalogConnectorID]
	c.ID = 700
	return &c, nil
}

func (f *fakeConnectors) Resync(_ context.Context, id uint64) (*sysTypes.Connection, error) {
	f.resynced = append(f.resynced, id)
	return f.set[id], nil
}

func (f *fakeConnectors) ListOAuthApps(context.Context) ([]appstore.OAuthApp, error) {
	return f.apps, nil
}

// fakeConfigured stands in for the configured connection service. Like the
// service, it hands a connection back with its connector's live definition and
// its stored params, secrets included.
type fakeConfigured struct {
	connectors *fakeConnectors
	set        map[uint64]*sysTypes.ConfiguredConnection
	created    []*sysTypes.ConfiguredConnection
	updated    []*sysTypes.ConfiguredConnection
	deleted    []uint64
	enabled    []uint64
	check      sysTypes.ConfiguredConnectionCheckResult
	webhooks   map[string]string
}

func (f *fakeConfigured) FindByID(_ context.Context, id uint64) (*sysTypes.ConfiguredConnection, error) {
	cc, ok := f.set[id]
	if !ok {
		return nil, fmt.Errorf("configured connection not found")
	}
	out := cc.Clone()
	out.Connection = *f.connectors.set[cc.ConnectionID]
	return out, nil
}

func (f *fakeConfigured) Search(ctx context.Context, flt sysTypes.ConfiguredConnectionFilter) (sysTypes.ConfiguredConnectionSet, sysTypes.ConfiguredConnectionFilter, error) {
	var out sysTypes.ConfiguredConnectionSet
	for _, id := range []uint64{40, 41, 42, 43, 44, 45, 46, 900} {
		cc, ok := f.set[id]
		if !ok || (flt.ProjectID != 0 && cc.ProjectID != flt.ProjectID) || (flt.ConnectionID != 0 && cc.ConnectionID != flt.ConnectionID) {
			continue
		}
		if flt.Check != nil {
			if keep, _ := flt.Check(cc); !keep {
				continue
			}
		}
		full, _ := f.FindByID(ctx, id)
		out = append(out, full)
	}
	return out, flt, nil
}

func (f *fakeConfigured) Create(ctx context.Context, cc *sysTypes.ConfiguredConnection) (*sysTypes.ConfiguredConnection, error) {
	cc.ID = 900
	f.created = append(f.created, cc)
	f.set[cc.ID] = cc
	return f.FindByID(ctx, cc.ID)
}

func (f *fakeConfigured) Update(ctx context.Context, upd *sysTypes.ConfiguredConnection) (*sysTypes.ConfiguredConnection, error) {
	f.updated = append(f.updated, upd)
	f.set[upd.ID] = upd
	return f.FindByID(ctx, upd.ID)
}

func (f *fakeConfigured) DeleteByID(_ context.Context, id uint64) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func (f *fakeConfigured) Enable(ctx context.Context, id uint64) (*sysTypes.ConfiguredConnection, error) {
	f.enabled = append(f.enabled, id)
	f.set[id].Status = "active"
	return f.FindByID(ctx, id)
}

func (f *fakeConfigured) WebhookURLs(context.Context, *sysTypes.ConfiguredConnection) (map[string]string, error) {
	return f.webhooks, nil
}

func (f *fakeConfigured) Check(context.Context, uint64) (*sysTypes.ConfiguredConnectionCheckResult, error) {
	res := f.check
	return &res, nil
}

// calendarConnector signs in like Sheets and takes a required setting, the
// user it acts as, whichever sign-in is chosen.
func calendarConnector() *sysTypes.Connection {
	c := sheetsConnector()
	c.ID, c.Handle, c.Meta.Short = calendarConnectorID, "google-calendar", "Google Calendar"
	c.Service.BaseURL = sysTypes.ConnectionTemplate{
		Value:        "https://www.googleapis.com/calendar/v3?as={{dwdSubject}}",
		Placeholders: []sysTypes.ConnectionPlaceholder{{Name: "dwdSubject", Type: "string", Required: true}},
	}
	return c
}

// pushedConnector is Sheets with its event pushed by the provider.
func pushedConnector() *sysTypes.Connection {
	c := sheetsConnector()
	c.ID, c.Handle = pushedConnectorID, "pushed-sheets"
	c.Resources[0].Webhooks[0].Poll = nil
	return c
}

// connectionFixture puts the fakes behind the tools. Connection 40 is a
// complete helpdesk draft holding a secret, 41 an active helpdesk connection,
// 42 a Sheets draft of the draft project nobody signed in to, 43 another
// project's, 44 a Calendar draft signed in by OAuth without its required
// setting, 45 a helpdesk draft whose secret is a stored credential, 46 an
// active connection of a connector whose event is pushed.
func connectionFixture(t *testing.T) (*fakeConnectors, *fakeConfigured) {
	t.Helper()

	connectors := &fakeConnectors{set: map[uint64]*sysTypes.Connection{
		sheetsConnectorID:   sheetsConnector(),
		helpdeskConnectorID: helpdeskConnector(),
		calendarConnectorID: calendarConnector(),
		pushedConnectorID:   pushedConnector(),
		catalogConnectorID: {
			ID: catalogConnectorID, Handle: "gmail", Source: "catalog", CatalogID: "planetcrust:gmail",
			Meta:    sysTypes.ConnectionMeta{Short: "Gmail"},
			Service: sysTypes.ConnectionService{Auth: sysTypes.ConnectionAuth{Method: authMethodOAuthCode, OAuthApp: "google"}},
		},
	}}

	helpdeskParams := []sysTypes.ConfiguredConnectionParam{
		{Scope: []string{"service", "baseURL"}, Name: "subdomain", Value: "acme"},
		{Scope: []string{"service", "auth"}, Name: "apiKey", Value: "s3cret-key"},
	}
	configured := &fakeConfigured{
		connectors: connectors,
		set: map[uint64]*sysTypes.ConfiguredConnection{
			40: {ID: 40, ConnectionID: helpdeskConnectorID, Name: "Support desk", Status: "draft",
				Config: sysTypes.ConfiguredConnectionConfig{AuthMethod: "apiKey", Params: helpdeskParams}},
			41: {ID: 41, ConnectionID: helpdeskConnectorID, Name: "Live desk", Status: "active",
				Config: sysTypes.ConfiguredConnectionConfig{AuthMethod: "apiKey", Params: helpdeskParams}},
			42: {ID: 42, ConnectionID: sheetsConnectorID, ProjectID: draftProjectID, Name: "Claims sheet", Status: "draft",
				Config: sysTypes.ConfiguredConnectionConfig{AuthMethod: authMethodOAuthCode}},
			43: {ID: 43, ConnectionID: sheetsConnectorID, ProjectID: otherProjectID, Name: "Elsewhere", Status: "draft"},
			44: {ID: 44, ConnectionID: calendarConnectorID, Name: "Team calendar", Status: "draft",
				Config: sysTypes.ConfiguredConnectionConfig{AuthMethod: authMethodOAuthCode, CredentialID: 7}},
			45: {ID: 45, ConnectionID: helpdeskConnectorID, Name: "Stored desk", Status: "draft",
				Config: sysTypes.ConfiguredConnectionConfig{AuthMethod: "apiKey", CredentialID: 8, Params: helpdeskParams[:1]}},
			46: {ID: 46, ConnectionID: pushedConnectorID, Name: "Pushed sheet", Status: "active",
				Config: sysTypes.ConfiguredConnectionConfig{AuthMethod: "oauth2_client_credentials",
					Params: []sysTypes.ConfiguredConnectionParam{{Scope: []string{"service", "auth"}, Name: "serviceAccountJSON", Value: "{}"}}}},
		},
		webhooks: map[string]string{"values.updated": "http://localhost/api/gateway/pushed-sheets/1/46/values.updated"},
		check: sysTypes.ConfiguredConnectionCheckResult{
			Connectivity: sysTypes.ConfiguredConnectionCheckStatus{OK: true},
			Auth:         sysTypes.ConfiguredConnectionCheckStatus{OK: true},
		},
	}

	origConnectors, origConfigured, origRegistered := connectorService, configuredConnectionService, oauthAppRegistered
	t.Cleanup(func() {
		connectorService, configuredConnectionService, oauthAppRegistered = origConnectors, origConfigured, origRegistered
	})
	connectorService = func() connectorSvc { return connectors }
	configuredConnectionService = func() configuredConnectionSvc { return configured }
	oauthAppRegistered = func(string) bool { return false }

	return connectors, configured
}

// projectConnectorFixture lists Sheets as permitted in every project and the
// helpdesk as installed and not permitted, and records what a permit sets.
func projectConnectorFixture(t *testing.T, sheetsConfigured int) *[][]string {
	t.Helper()

	var sets [][]string
	origList, origSet := projectConnectors, setProjectConnectors
	t.Cleanup(func() { projectConnectors, setProjectConnectors = origList, origSet })

	permitted := map[uint64]bool{sheetsConnectorID: true}
	list := func(context.Context, uint64) (sysTypes.ProjectConnectorSet, error) {
		return sysTypes.ProjectConnectorSet{
			{Connection: connectorDefinition(sheetsConnector()), Permitted: permitted[sheetsConnectorID], Configured: sheetsConfigured, OAuthApp: "google"},
			{Connection: connectorDefinition(helpdeskConnector()), Permitted: permitted[helpdeskConnectorID]},
		}, nil
	}
	projectConnectors = list
	setProjectConnectors = func(ctx context.Context, projectID uint64, ids []string) (sysTypes.ProjectConnectorSet, error) {
		sets = append(sets, ids)
		permitted = map[uint64]bool{}
		for _, id := range ids {
			switch id {
			case pid(sheetsConnectorID):
				permitted[sheetsConnectorID] = true
			case pid(helpdeskConnectorID):
				permitted[helpdeskConnectorID] = true
			}
		}
		return list(ctx, projectID)
	}
	return &sets
}

func connectionTools(t *testing.T) *callRegistrar {
	t.Helper()
	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	ConnectionHandler(reg)
	ConfiguredConnectionHandler(reg)
	return reg
}

func projectConnectionTools(t *testing.T) *callRegistrar {
	t.Helper()
	withProjects(t,
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Revision: 1, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: draftProjectID, ProjectID: activeProjectID, Status: sysTypes.ProjectStatusDraft, Revision: 2, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: otherProjectID, Status: sysTypes.ProjectStatusDraft},
	)
	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	ProjectHandler(reg)
	ProjectBuildHandler(reg, nil)
	return reg
}

// asJSON is out as the caller received it, to search for what must not be
// there.
func asJSON(t *testing.T, out map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(out)
	require.NoError(t, err)
	return string(raw)
}

func guideOf(t *testing.T, out map[string]any) map[string]any {
	t.Helper()
	g, ok := out["guide"].(map[string]any)
	require.True(t, ok, "the result carries a guide")
	return g
}

// TL;DR: a connector's guide names its sign-in methods and what each takes,
// each operation as a step with its ref and arguments, its events, the app
// store's provider steps, and the order to work in.
func TestConnectorGuide(t *testing.T) {
	connectors, _ := connectionFixture(t)
	connectors.apps = []appstore.OAuthApp{{Handle: "google", ConsoleURL: "https://console.cloud.google.com", SetupSteps: []string{"Create an OAuth client"}}}
	origRedirect := oauthRedirectURI
	oauthRedirectURI = func() string { return "https://human.example.com/auth/oauth2/connection/callback" }
	t.Cleanup(func() { oauthRedirectURI = origRedirect })
	reg := connectionTools(t)

	out, err := reg.call(t, "system_connection_lookup", map[string]any{"connection": "google-sheets-v4"})
	require.NoError(t, err)
	assert.Equal(t, pid(sheetsConnectorID), out["connectionID"])
	assert.Equal(t, true, out["installed"])
	assert.Contains(t, out["url"], "/admin/system/connections/500/configure")

	g := guideOf(t, out)

	signIn := g["signIn"].([]any)
	require.Len(t, signIn, 2)
	secret := signIn[0].(map[string]any)
	assert.Equal(t, "oauth2_client_credentials", secret["method"])
	assert.Equal(t, signInSecret, secret["kind"])
	assert.Equal(t, "serviceAccountJSON", secret["secrets"].([]any)[0].(map[string]any)["name"])
	assert.Contains(t, secret["how"], "no tool takes")

	oauth := signIn[1].(map[string]any)
	assert.Equal(t, signInOAuth, oauth["kind"])
	assert.Equal(t, "google", oauth["oauthApp"])
	assert.Equal(t, false, oauth["registered"])
	assert.Contains(t, oauth["registerAt"], "/admin/system/connections/oauth-apps")
	assert.Nil(t, g["settings"], "a credential is not a setting")

	step := g["steps"].([]any)[0].(map[string]any)
	assert.Equal(t, "conn_500_create-spreadsheet-rows", step["ref"])
	var args []string
	for _, a := range step["arguments"].([]any) {
		args = append(args, a.(map[string]any)["name"].(string))
	}
	assert.Equal(t, []string{"configurationID", "spreadsheetId", "values", "position"}, args)
	position := step["arguments"].([]any)[3].(map[string]any)
	assert.Equal(t, []any{"bottom", "top"}, position["options"])
	assert.Equal(t, "bottom", position["default"])

	trigger := g["triggers"].([]any)[0].(map[string]any)
	assert.Equal(t, "corteza::system:connection-webhook/500", trigger["resourceType"])
	assert.Equal(t, "values.updated", trigger["eventType"])
	assert.Equal(t, "polled", trigger["delivery"])
	assert.Equal(t, []any{
		map[string]any{"name": "configurationID", "type": "ID", "required": true},
		map[string]any{"name": "spreadsheetId", "type": "String", "required": true},
		map[string]any{"name": "sheetName", "type": "String", "required": true},
	}, trigger["constraints"], "what the poll request needs is required; an output-only field is no constraint")
	assert.Equal(t, []any{"spreadsheetId", "range"}, trigger["fields"])

	provider := g["providerSetup"].(map[string]any)
	assert.Contains(t, provider["credentials"], "Create a Service Account")
	assert.Nil(t, provider["webhooks"], "a connector whose events are all polled has nothing to register")
	assert.Equal(t, "https://console.cloud.google.com", provider["oauthApp"].(map[string]any)["consoleURL"])
	assert.Equal(t, "https://human.example.com/auth/oauth2/connection/callback", provider["oauthApp"].(map[string]any)["redirectURI"])
	assert.Contains(t, oauth["how"], "providerSetup.oauthApp")

	howTo := asJSON(t, map[string]any{"h": g["howTo"]})
	for _, want := range []string{"system_configured_connection_create", "system_configured_connection_check", "system_configured_connection_enable", "configurationID", "providerSetup.credentials"} {
		assert.Contains(t, howTo, want)
	}
	assert.NotContains(t, howTo, "system_connection_install", "an installed connector is not installed again")
	assert.Contains(t, howTo, "'triggers' of automation_taq_create")
	assert.NotContains(t, howTo, "trigger_create", "a connector's events start TAQs, not workflows")
	assert.Contains(t, howTo, "never polled")

	// An event the provider pushes keeps the provider's webhook steps.
	pushed := sheetsConnector()
	pushed.Resources[0].Webhooks[0].Poll = nil
	connectors.set[sheetsConnectorID] = pushed
	out, err = reg.call(t, "system_connection_lookup", map[string]any{"connection": pid(sheetsConnectorID)})
	require.NoError(t, err)
	g = guideOf(t, out)
	assert.Contains(t, g["providerSetup"].(map[string]any)["webhooks"], "Register the Webhook")
	assert.Equal(t, "webhook", g["triggers"].([]any)[0].(map[string]any)["delivery"])
	assert.Equal(t, []any{
		map[string]any{"name": "configurationID", "type": "ID", "required": true},
		map[string]any{"name": "spreadsheetId", "type": "String"},
	}, g["triggers"].([]any)[0].(map[string]any)["constraints"])
	connectors.set[sheetsConnectorID] = sheetsConnector()

	// Without the app store's text the guide still stands on the definition.
	connectors.set[sheetsConnectorID].Meta.Setup = nil
	connectors.apps = nil
	out, err = reg.call(t, "system_connection_lookup", map[string]any{"connection": pid(sheetsConnectorID)})
	require.NoError(t, err)
	g = guideOf(t, out)
	assert.Equal(t, map[string]any{"oauthApp": map[string]any{
		"handle":      "google",
		"redirectURI": "https://human.example.com/auth/oauth2/connection/callback",
	}}, g["providerSetup"], "the redirect URI stands without the app store's text")
	assert.Len(t, g["signIn"], 2)
	assert.NotContains(t, asJSON(t, g), "providerSetup.credentials")
}

// TL;DR: the redirect URI a guide gives is the instance's setting, and where
// the setting defaults to while nobody has saved it.
func TestOAuthRedirectURI(t *testing.T) {
	orig := sysService.CurrentSettings
	t.Cleanup(func() { sysService.CurrentSettings = orig })

	sysService.CurrentSettings = &sysTypes.AppSettings{}
	assert.True(t, strings.HasSuffix(oauthRedirectURI(), "/auth/oauth2/connection/callback"), oauthRedirectURI())

	sysService.CurrentSettings.Connection.OAuth.RedirectURL = "https://human.example.com/auth/oauth2/connection/callback"
	assert.Equal(t, "https://human.example.com/auth/oauth2/connection/callback", oauthRedirectURI())
}

// TL;DR: an app-store connector nobody installed has no step refs yet, and
// installing it goes through the app store by its catalog ID.
func TestConnectorInstall(t *testing.T) {
	connectors, _ := connectionFixture(t)
	reg := connectionTools(t)

	out, err := reg.call(t, "system_connection_lookup", map[string]any{})
	require.NoError(t, err)
	require.Len(t, out["connections"], 3)

	out, err = reg.call(t, "system_connection_lookup", map[string]any{"connection": "gmail"})
	require.NoError(t, err)
	assert.Equal(t, false, out["installed"])
	assert.Nil(t, out["url"])
	assert.Contains(t, asJSON(t, guideOf(t, out)), "system_connection_install")

	out, err = reg.call(t, "system_connection_install", map[string]any{"connection": "gmail"})
	require.NoError(t, err)
	assert.Equal(t, []string{"planetcrust:gmail"}, connectors.imported)
	assert.Equal(t, "700", out["connectionID"])
	assert.Contains(t, out["next"], "system_configured_connection_create")

	out, err = reg.call(t, "system_connection_install", map[string]any{"connection": "helpdesk"})
	require.NoError(t, err)
	assert.Contains(t, out["note"], "already installed")
	assert.Len(t, connectors.imported, 1)

	_, err = reg.call(t, "system_connection_resync", map[string]any{"connection": "helpdesk"})
	require.ErrorContains(t, err, "written on this instance")
	_, err = reg.call(t, "system_connection_resync", map[string]any{"connection": "google-sheets-v4"})
	require.NoError(t, err)
	assert.Equal(t, []uint64{sheetsConnectorID}, connectors.resynced)

	_, err = reg.call(t, "system_connection_lookup", map[string]any{"connection": "nope"})
	require.ErrorContains(t, err, "no connector with handle")
}

// TL;DR: a create takes settings and refuses a credential by name; what it
// returns says what a person still has to enter, and where.
func TestConfiguredConnectionCreate(t *testing.T) {
	_, configured := connectionFixture(t)
	reg := connectionTools(t)

	_, err := reg.call(t, "system_configured_connection_create", map[string]any{
		"connection": "helpdesk", "name": "Desk", "params": `{"subdomain":"acme","apiKey":"s3cret-key"}`,
	})
	require.ErrorContains(t, err, `"apiKey" is a credential`)
	assert.Empty(t, configured.created, "nothing is stored when a credential is named")

	_, err = reg.call(t, "system_configured_connection_create", map[string]any{
		"connection": "helpdesk", "name": "Desk", "params": `{"region":"eu"}`,
	})
	require.ErrorContains(t, err, `takes no setting "region"; its settings are: subdomain`)

	_, err = reg.call(t, "system_configured_connection_create", map[string]any{"connection": "google-sheets-v4", "name": "Sheet"})
	require.ErrorContains(t, err, "authMethod must be one of oauth2_client_credentials, oauth2_authorization_code")

	_, err = reg.call(t, "system_configured_connection_create", map[string]any{"connection": "gmail", "name": "Mail"})
	require.ErrorContains(t, err, "is not installed")

	out, err := reg.call(t, "system_configured_connection_create", map[string]any{
		"connection": "helpdesk", "name": "Desk", "params": map[string]any{"subdomain": "acme"},
	})
	require.NoError(t, err)
	require.Len(t, configured.created, 1)
	cc := configured.created[0]
	assert.Equal(t, helpdeskConnectorID, cc.ConnectionID)
	assert.Zero(t, cc.ProjectID)
	assert.Equal(t, "draft", cc.Status)
	assert.Equal(t, "apiKey", cc.Config.AuthMethod)
	assert.Equal(t, []sysTypes.ConfiguredConnectionParam{{Scope: []string{"service", "baseURL"}, Name: "subdomain", Value: "acme"}}, cc.Config.Params)

	assert.Equal(t, connectionStateIncomplete, out["state"])
	assert.Equal(t, []any{"apiKey"}, out["missing"])
	assert.Equal(t, map[string]any{"subdomain": "acme"}, out["settings"])
	assert.Contains(t, out["url"], "/admin/system/connections/600/configure")
	assert.Contains(t, out["next"], "enter apiKey")
}

// TL;DR: a secret a connection holds is named and never returned.
func TestConfiguredConnectionLookupNeverReturnsASecret(t *testing.T) {
	connectionFixture(t)
	reg := connectionTools(t)

	out, err := reg.call(t, "system_configured_connection_lookup", map[string]any{"configuredConnection": "40"})
	require.NoError(t, err)
	assert.NotContains(t, asJSON(t, out), "s3cret-key")
	assert.Equal(t, []any{"apiKey"}, out["secretsSet"])
	assert.Equal(t, map[string]any{"subdomain": "acme"}, out["settings"])
	assert.Equal(t, connectionStateReady, out["state"])
	assert.Contains(t, out["next"], "system_configured_connection_check")

	out, err = reg.call(t, "system_configured_connection_lookup", map[string]any{})
	require.NoError(t, err)
	assert.NotContains(t, asJSON(t, out), "s3cret-key")
	items := out["configuredConnections"].([]any)
	var listed []string
	for _, it := range items {
		listed = append(listed, it.(map[string]any)["configuredConnectionID"].(string))
	}
	assert.Equal(t, []string{"40", "41", "44", "45", "46"}, listed, "outside a project only the instance's own are listed")
	assert.Equal(t, connectionStateActive, items[1].(map[string]any)["state"])

	out, err = reg.call(t, "system_configured_connection_lookup", map[string]any{"connection": "helpdesk"})
	require.NoError(t, err)
	assert.Len(t, out["configuredConnections"], 3)
}

// TL;DR: only a draft changes; an update merges settings by name, keeps the
// secret it never saw and refuses one it is handed.
func TestConfiguredConnectionUpdate(t *testing.T) {
	_, configured := connectionFixture(t)
	reg := connectionTools(t)

	_, err := reg.call(t, "system_configured_connection_update", map[string]any{"configuredConnection": "41", "name": "Renamed"})
	require.ErrorContains(t, err, "only a draft can be changed")
	assert.Empty(t, configured.updated)

	_, err = reg.call(t, "system_configured_connection_update", map[string]any{"configuredConnection": "40", "params": `{"apiKey":"other"}`})
	require.ErrorContains(t, err, "is a credential")
	assert.Empty(t, configured.updated)

	out, err := reg.call(t, "system_configured_connection_update", map[string]any{
		"configuredConnection": "40", "name": "Support", "params": `{"subdomain":"globex"}`,
	})
	require.NoError(t, err)
	require.Len(t, configured.updated, 1)
	upd := configured.updated[0]
	assert.Equal(t, "Support", upd.Name)
	assert.Equal(t, "globex", upd.Config.Params[0].Value)
	assert.Equal(t, "s3cret-key", upd.Config.Params[1].Value, "the stored secret goes back untouched")
	assert.NotContains(t, asJSON(t, out), "s3cret-key")
}

// TL;DR: a check reports what the provider said and what comes next; enabling
// takes a draft only; a delete says it is one-way.
func TestConfiguredConnectionCheckEnableDelete(t *testing.T) {
	_, configured := connectionFixture(t)
	reg := connectionTools(t)

	out, err := reg.call(t, "system_configured_connection_check", map[string]any{"configuredConnection": "40"})
	require.NoError(t, err)
	assert.Equal(t, true, out["ok"])
	assert.Contains(t, out["next"], "system_configured_connection_enable")

	configured.check.Auth = sysTypes.ConfiguredConnectionCheckStatus{Message: "no credential: nobody signed in"}
	inProject := projectlink.With(context.Background(), draftProjectID)
	out, err = reg.callIn(inProject, t, "system_configured_connection_check", map[string]any{"configuredConnection": "42"})
	require.NoError(t, err)
	assert.Equal(t, false, out["ok"])
	assert.Equal(t, "no credential: nobody signed in", out["auth"].(map[string]any)["message"])
	assert.Equal(t, []any{missingSignIn}, out["missing"])
	assert.Contains(t, out["next"], "sign in to the provider")

	_, err = reg.call(t, "system_configured_connection_enable", map[string]any{"configuredConnection": "41"})
	require.ErrorContains(t, err, "already active")

	out, err = reg.call(t, "system_configured_connection_enable", map[string]any{"configuredConnection": "40"})
	require.NoError(t, err)
	assert.Equal(t, []uint64{40}, configured.enabled)
	assert.Equal(t, connectionStateActive, out["state"])
	assert.Contains(t, out["next"], "automation_taq_construct_lookup")

	out, err = reg.call(t, "system_configured_connection_delete", map[string]any{"configuredConnection": "40"})
	require.NoError(t, err)
	assert.Equal(t, []uint64{40}, configured.deleted)
	assert.Contains(t, out["message"], "cannot be undone")
}

// TL;DR: in a project a connection is made in a draft, of a permitted
// connector, as the project's own; its link is the project's screen for that
// connector, and another project's connection is out of reach.
func TestProjectConfiguredConnection(t *testing.T) {
	_, configured := connectionFixture(t)
	projectConnectorFixture(t, 1)
	reg := projectConnectionTools(t)

	_, err := reg.call(t, "system_project_configured_connection_create", map[string]any{
		"projectID": pid(activeProjectID), "connection": "google-sheets-v4", "name": "Sheet", "authMethod": authMethodOAuthCode,
	})
	require.ErrorContains(t, err, "not a draft")
	assert.Empty(t, configured.created)

	_, err = reg.call(t, "system_project_configured_connection_create", map[string]any{
		"projectID": pid(draftProjectID), "connection": "helpdesk", "name": "Desk",
	})
	require.ErrorContains(t, err, "does not permit")
	assert.Empty(t, configured.created)

	out, err := reg.call(t, "system_project_configured_connection_create", map[string]any{
		"projectID": pid(draftProjectID), "connection": "google-sheets-v4", "name": "Sheet", "authMethod": authMethodOAuthCode,
	})
	require.NoError(t, err)
	require.Len(t, configured.created, 1)
	assert.Equal(t, draftProjectID, configured.created[0].ProjectID)
	assert.Contains(t, out["url"], "/projects/1/build/connections?panel=500")
	assert.Contains(t, out["next"], "system_project_configured_connection_check")
	assert.NotNil(t, out["impactReview"], "a connection sends the project's data to a third party")

	out, err = reg.call(t, "system_project_configured_connection_lookup", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)
	for _, it := range out["configuredConnections"].([]any) {
		assert.Equal(t, pid(draftProjectID), it.(map[string]any)["projectID"], "only the project's own are listed")
	}

	_, err = reg.call(t, "system_project_configured_connection_lookup", map[string]any{"projectID": pid(draftProjectID), "configuredConnection": "43"})
	require.Error(t, err, "another project's connection")
	_, err = reg.call(t, "system_project_configured_connection_delete", map[string]any{"projectID": pid(draftProjectID), "configuredConnection": "40"})
	require.Error(t, err, "an instance connection is not the project's")
	assert.Empty(t, configured.deleted)

	// A check reads, so the live version takes it; enabling builds.
	_, err = reg.call(t, "system_project_configured_connection_enable", map[string]any{"projectID": pid(activeProjectID), "configuredConnection": "42"})
	require.ErrorContains(t, err, "not a draft")
}

// TL;DR: a project permits a connector in a draft, keeps the permits it had,
// and cannot withdraw one it still has connections of.
func TestProjectConnectionPermit(t *testing.T) {
	connectionFixture(t)
	sets := projectConnectorFixture(t, 1)
	reg := projectConnectionTools(t)

	out, err := reg.call(t, "system_project_connection_lookup", map[string]any{"projectID": pid(draftProjectID)})
	require.NoError(t, err)
	items := out["connections"].([]any)
	require.Len(t, items, 2)
	assert.Equal(t, true, items[0].(map[string]any)["permitted"])
	assert.Equal(t, float64(1), items[0].(map[string]any)["configured"])
	assert.Equal(t, false, items[1].(map[string]any)["permitted"])
	assert.Contains(t, out["url"], "/projects/1/setup/connections")

	out, err = reg.call(t, "system_project_connection_lookup", map[string]any{"projectID": pid(draftProjectID), "connection": "google-sheets-v4"})
	require.NoError(t, err)
	assert.Contains(t, out["url"], "/projects/1/build/connections?panel=500")
	howTo := asJSON(t, map[string]any{"h": guideOf(t, out)["howTo"]})
	assert.Contains(t, howTo, "system_project_configured_connection_create")
	assert.NotContains(t, howTo, "system_configured_connection_create", "a project session is told the project's tools")
	assert.Contains(t, howTo, "automation_taq_construct_lookup with the ref and projectID")
	assert.Contains(t, howTo, "'triggers' of system_project_taq_create")
	assert.NotContains(t, howTo, "system_project_connection_permit", "a permitted connector is not permitted again")

	out, err = reg.call(t, "system_project_connection_lookup", map[string]any{"projectID": pid(draftProjectID), "connection": "helpdesk"})
	require.NoError(t, err)
	assert.Contains(t, guideOf(t, out)["howTo"].([]any)[0], "1. Permit the project to use the connector with system_project_connection_permit")

	_, err = reg.call(t, "system_project_connection_permit", map[string]any{"projectID": pid(activeProjectID), "connection": "helpdesk"})
	require.ErrorContains(t, err, "not a draft")
	assert.Empty(t, *sets)

	out, err = reg.call(t, "system_project_connection_permit", map[string]any{"projectID": pid(draftProjectID), "connection": "helpdesk"})
	require.NoError(t, err)
	require.Len(t, *sets, 1)
	assert.Equal(t, []string{pid(sheetsConnectorID), pid(helpdeskConnectorID)}, (*sets)[0], "the permits it had are kept")
	assert.Equal(t, true, out["permitted"])
	assert.Contains(t, out["next"], "system_project_configured_connection_create")

	_, err = reg.call(t, "system_project_connection_unpermit", map[string]any{"projectID": pid(draftProjectID), "connection": "google-sheets-v4"})
	require.ErrorContains(t, err, "still has 1 connection(s)")
	require.Len(t, *sets, 1)

	_, err = reg.call(t, "system_project_connection_unpermit", map[string]any{"projectID": pid(draftProjectID), "connection": "helpdesk"})
	require.NoError(t, err)
	require.Len(t, *sets, 2)
	assert.Equal(t, []string{pid(sheetsConnectorID)}, (*sets)[1])
}

// TL;DR: a source handler called for a project stamps the project on what it
// creates and lists only the project's own.
func TestConfiguredConnectionFollowsTheProjectOnTheContext(t *testing.T) {
	_, configured := connectionFixture(t)
	projectConnectorFixture(t, 0)
	reg := connectionTools(t)
	ctx := projectlink.With(context.Background(), draftProjectID)

	_, err := reg.callIn(ctx, t, "system_configured_connection_create", map[string]any{
		"connection": pid(sheetsConnectorID), "name": "Sheet", "authMethod": "oauth2_client_credentials",
	})
	require.NoError(t, err)
	assert.Equal(t, draftProjectID, configured.created[0].ProjectID)

	out, err := reg.callIn(ctx, t, "system_configured_connection_lookup", map[string]any{})
	require.NoError(t, err)
	assert.Len(t, out["configuredConnections"], 2)
}

// TL;DR: what a person completes at the url and what a tool sets are told
// apart, so a setting the screen hides under a browser sign-in is set by the
// tool; a stored credential, the token of a browser sign-in, stands in for no
// other method's secret values.
func TestConfiguredConnectionTellsSecretsFromSettings(t *testing.T) {
	connectionFixture(t)
	reg := connectionTools(t)

	out, err := reg.call(t, "system_configured_connection_lookup", map[string]any{"configuredConnection": "44"})
	require.NoError(t, err)
	assert.Equal(t, connectionStateIncomplete, out["state"])
	assert.Equal(t, []any{"dwdSubject"}, out["missing"])
	assert.Contains(t, out["next"], "Set dwdSubject with system_configured_connection_update")
	assert.NotContains(t, out["next"], "Give the person the url", "nothing is left for the person at the url")

	_, err = reg.call(t, "system_configured_connection_lookup", map[string]any{"configuredConnection": "42"})
	require.Error(t, err, "a project's connection is not reached from outside the project")

	out, err = reg.call(t, "system_configured_connection_lookup", map[string]any{"configuredConnection": "45"})
	require.NoError(t, err)
	assert.Equal(t, connectionStateIncomplete, out["state"], "a sign-in left from another method enters no secret")
	assert.Equal(t, []any{"apiKey"}, out["missing"])
	assert.Equal(t, false, out["signedIn"])
}

// TL;DR: a connection lacking a secret, the sign-in or a required setting is
// not enabled; enabling would leave it active and unable to work.
func TestConfiguredConnectionEnableRefusesAnIncompleteOne(t *testing.T) {
	_, configured := connectionFixture(t)
	reg := connectionTools(t)

	_, err := reg.call(t, "system_configured_connection_enable", map[string]any{"configuredConnection": "44"})
	require.ErrorContains(t, err, `connection "Team calendar" lacks dwdSubject`)

	_, err = reg.callIn(projectlink.With(context.Background(), draftProjectID), t,
		"system_configured_connection_enable", map[string]any{"configuredConnection": "42"})
	require.ErrorContains(t, err, "lacks sign-in")
	assert.Empty(t, configured.enabled)

	_, err = reg.call(t, "system_configured_connection_enable", map[string]any{"configuredConnection": "45"})
	require.ErrorContains(t, err, `connection "Stored desk" lacks apiKey`)
	assert.Empty(t, configured.enabled)

	_, err = reg.call(t, "system_configured_connection_enable", map[string]any{"configuredConnection": "40"})
	require.NoError(t, err)
	assert.Equal(t, []uint64{40}, configured.enabled)
}

// TL;DR: instance tools act on the instance's connections only; a project's is
// refused by ID, whichever tool names it, and nothing is called.
func TestInstanceToolsRefuseAProjectsConnection(t *testing.T) {
	_, configured := connectionFixture(t)
	reg := connectionTools(t)

	for _, tool := range []string{"lookup", "update", "delete", "check", "enable"} {
		_, err := reg.call(t, "system_configured_connection_"+tool, map[string]any{"configuredConnection": "42", "name": "Renamed"})
		require.ErrorContains(t, err, "belongs to project 1", tool)
	}
	assert.Empty(t, configured.updated)
	assert.Empty(t, configured.deleted)
	assert.Empty(t, configured.enabled)
}

// TL;DR: an active connection whose connector's events are pushed returns
// where the provider delivers each, and says a person registers them there.
func TestActiveConnectionReturnsItsWebhookAddresses(t *testing.T) {
	connectionFixture(t)
	reg := connectionTools(t)

	out, err := reg.call(t, "system_configured_connection_lookup", map[string]any{"configuredConnection": "46"})
	require.NoError(t, err)
	assert.Equal(t, []any{map[string]any{
		"eventType": "values.updated",
		"url":       "http://localhost/api/gateway/pushed-sheets/1/46/values.updated",
	}}, out["webhooks"])
	assert.Contains(t, out["next"], "registered at the provider")

	// A polled connector's active connection has nothing to register.
	out, err = reg.call(t, "system_configured_connection_lookup", map[string]any{"configuredConnection": "41"})
	require.NoError(t, err)
	assert.Nil(t, out["webhooks"])
	assert.NotContains(t, out["next"], "registered at the provider")
}

// TL;DR: permitting a connector the instance lost, again, swaps its stale
// permit for the one installed now rather than keeping both.
func TestProjectConnectionPermitReplacesAMissingConnectorsPermit(t *testing.T) {
	connectionFixture(t)
	sets := projectConnectorFixture(t, 0)
	reg := projectConnectionTools(t)

	retired := helpdeskConnector()
	retired.ID, retired.Handle = 777, "retired-desk"
	list := projectConnectors
	projectConnectors = func(ctx context.Context, projectID uint64) (sysTypes.ProjectConnectorSet, error) {
		set, err := list(ctx, projectID)
		if len(*sets) == 0 {
			set = append(set, &sysTypes.ProjectConnector{Connection: retired, Permitted: true, Missing: true, InstallID: "888"})
		}
		return set, err
	}

	_, _ = reg.call(t, "system_project_connection_permit", map[string]any{"projectID": pid(draftProjectID), "connection": "retired-desk"})
	require.Len(t, *sets, 1)
	assert.Equal(t, []string{pid(sheetsConnectorID), "888"}, (*sets)[0], "the stale permit 777 is gone")
}

// pagelessConnectors returns every connector whatever page is asked for, as
// the service's first page does once the app store's are merged in.
type pagelessConnectors struct {
	fakeConnectors
	all sysTypes.ConnectionSet
}

func (f *pagelessConnectors) Search(context.Context, sysTypes.ConnectionFilter) (sysTypes.ConnectionSet, sysTypes.ConnectionFilter, error) {
	return f.all, sysTypes.ConnectionFilter{}, nil
}

// TL;DR: listing connectors holds to 'limit', and walking the pages shows
// each connector once, by name.
func TestConnectorLookupPagesHoldToTheLimit(t *testing.T) {
	connectionFixture(t)
	reg := connectionTools(t)

	fake := &pagelessConnectors{}
	for i, name := range []string{"zulu", "Alpha", "mail", "Mail", "bravo"} {
		fake.all = append(fake.all, &sysTypes.Connection{
			ID: uint64(900 + i), Handle: fmt.Sprintf("h%d", i), Meta: sysTypes.ConnectionMeta{Short: name},
		})
	}
	connectorService = func() connectorSvc { return fake }

	var (
		names  []string
		sizes  []int
		cursor string
	)
	for range 5 {
		args := map[string]any{"limit": "2"}
		if cursor != "" {
			args["pageCursor"] = cursor
		}
		out, err := reg.call(t, "system_connection_lookup", args)
		require.NoError(t, err)
		page := out["connections"].([]any)
		sizes = append(sizes, len(page))
		for _, c := range page {
			names = append(names, c.(map[string]any)["name"].(string))
		}
		cursor, _ = out["nextPageCursor"].(string)
		if cursor == "" {
			break
		}
	}

	assert.Equal(t, []int{2, 2, 1}, sizes)
	assert.Equal(t, []string{"Alpha", "bravo", "mail", "Mail", "zulu"}, names)

	_, err := reg.call(t, "system_connection_lookup", map[string]any{"pageCursor": "x"})
	require.ErrorContains(t, err, "invalid pageCursor")
}

// TL;DR: a sign-in value the connector marks optional, such as a service
// account's impersonated user, is not missing when left empty; a required one
// is.
func TestConnectionProgressSkipsOptionalSignInValues(t *testing.T) {
	c := sysTypes.Connection{
		ID: 990, Handle: "mail",
		Service: sysTypes.ConnectionService{
			Auth: sysTypes.ConnectionAuth{
				Method: "google_service_account",
				Params: map[string]sysTypes.ConnectionTemplate{
					"key": {Value: "{{serviceAccountJSON}}", Placeholders: []sysTypes.ConnectionPlaceholder{{Name: "serviceAccountJSON", Type: "string", Required: true}}},
					"sub": {Value: "{{subject}}", Placeholders: []sysTypes.ConnectionPlaceholder{{Name: "subject", Type: "string"}}},
				},
			},
		},
	}

	empty := &sysTypes.ConfiguredConnection{Connection: c, Status: "draft"}
	assert.Equal(t, []string{"serviceAccountJSON"}, progressOf(empty).missing())

	keyed := &sysTypes.ConfiguredConnection{Connection: c, Status: "draft", Config: sysTypes.ConfiguredConnectionConfig{
		Params: []sysTypes.ConfiguredConnectionParam{{Scope: []string{"service", "auth"}, Name: "serviceAccountJSON", Value: "{}"}},
	}}
	assert.Empty(t, progressOf(keyed).missing())
	assert.Equal(t, connectionStateReady, connectionState(keyed, progressOf(keyed)))
}
