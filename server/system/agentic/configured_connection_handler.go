package agentic

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in configured_connection_tools.go, in
// the same order.
type configuredConnectionHandler struct {
	reg toolRegistrar
}

func ConfiguredConnectionHandler(reg toolRegistrar) *configuredConnectionHandler {
	h := &configuredConnectionHandler{reg: reg}
	h.register()
	return h
}

// configuredConnectionSvc is the configured connection service the tools call.
type configuredConnectionSvc interface {
	FindByID(ctx context.Context, ID uint64) (*sysTypes.ConfiguredConnection, error)
	Search(ctx context.Context, f sysTypes.ConfiguredConnectionFilter) (sysTypes.ConfiguredConnectionSet, sysTypes.ConfiguredConnectionFilter, error)
	Create(ctx context.Context, new *sysTypes.ConfiguredConnection) (*sysTypes.ConfiguredConnection, error)
	Update(ctx context.Context, upd *sysTypes.ConfiguredConnection) (*sysTypes.ConfiguredConnection, error)
	DeleteByID(ctx context.Context, ID uint64) error
	Enable(ctx context.Context, ID uint64) (*sysTypes.ConfiguredConnection, error)
	Check(ctx context.Context, ID uint64) (*sysTypes.ConfiguredConnectionCheckResult, error)
	WebhookURLs(ctx context.Context, cc *sysTypes.ConfiguredConnection) (map[string]string, error)
}

// configuredConnectionService is the service the connection tools call; a
// variable so tests can stand in for it.
var configuredConnectionService = func() configuredConnectionSvc {
	return sysService.DefaultConfiguredConnection
}

// projectConnectors lists the connectors as a project sees them; a variable so
// tests can stand in for the project service.
var projectConnectors = func(ctx context.Context, projectID uint64) (sysTypes.ProjectConnectorSet, error) {
	return sysService.DefaultProject.ListConnections(ctx, projectID)
}

const (
	connectionStateIncomplete = "incomplete"
	connectionStateReady      = "ready"
	connectionStateActive     = "active"

	// missingSignIn is what a connection lacks while nobody has signed in.
	missingSignIn = "sign-in"
)

// configuredConnectionItem is a connection in list mode.
type configuredConnectionItem struct {
	src                    toolkit.Resource
	ConfiguredConnectionID string   `json:"configuredConnectionID"`
	Name                   string   `json:"name"`
	ConnectionID           string   `json:"connectionID"`
	Connector              string   `json:"connector"`
	ProjectID              string   `json:"projectID,omitempty"`
	Status                 string   `json:"status"`
	State                  string   `json:"state"`
	Missing                []string `json:"missing,omitempty"`
}

// configuredConnectionDetail is one connection in full. Secrets are named,
// never held.
type configuredConnectionDetail struct {
	configuredConnectionItem
	AuthMethod string            `json:"authMethod,omitempty"`
	SignedIn   bool              `json:"signedIn"`
	Settings   map[string]string `json:"settings"`
	SecretsSet []string          `json:"secretsSet,omitempty"`

	// Webhooks are the addresses the provider delivers pushed events to, once
	// the connection is active.
	Webhooks []connectionWebhook `json:"webhooks,omitempty"`
}

// connectionWebhook is where the provider delivers one pushed event.
type connectionWebhook struct {
	EventType string `json:"eventType"`
	URL       string `json:"url"`
}

// connectionProgress is what a connection still lacks before it can work.
type connectionProgress struct {
	method   string
	signedIn bool

	// secrets is what a person completes on the connection's screen: the
	// sign-in, or the secret values of the chosen sign-in.
	secrets []string

	// settings are required settings without a value; a tool sets them.
	settings []string
}

// missing is everything the connection lacks.
func (p connectionProgress) missing() []string {
	return append(append([]string{}, p.secrets...), p.settings...)
}

// chosenAuth is the sign-in method cc uses: the one it names, or its
// connector's own.
func chosenAuth(cc *sysTypes.ConfiguredConnection) sysTypes.ConnectionAuth {
	if cc.Config.AuthMethod != "" {
		for _, opt := range cc.Connection.Service.AuthOptions {
			if opt.Method == cc.Config.AuthMethod {
				return opt
			}
		}
	}
	return cc.Connection.Service.Auth
}

// progressOf reads what cc lacks off its connector's definition: the sign-in
// nobody made, the secrets nobody entered and the required settings without a
// value.
func progressOf(cc *sysTypes.ConfiguredConnection) connectionProgress {
	auth := chosenAuth(cc)
	// A stored credential is the token a browser sign-in left; it signs in
	// only the method that made it.
	p := connectionProgress{method: auth.Method, signedIn: auth.Method == authMethodOAuthCode && cc.Config.CredentialID != 0}

	def := connectorDefinition(&cc.Connection)
	derived := make(map[string]sysTypes.ConnectionDerivedParam, len(def.DerivedParams))
	for _, dp := range def.DerivedParams {
		if _, ok := derived[dp.Name]; !ok {
			derived[dp.Name] = dp
		}
	}

	held := make(map[string]string, len(cc.Config.Params))
	for _, param := range cc.Config.Params {
		held[param.Name] = param.Value
	}

	switch {
	case auth.Method == authMethodOAuthCode:
		if !p.signedIn {
			p.secrets = append(p.secrets, missingSignIn)
		}
	default:
		for _, name := range authPlaceholders(auth) {
			if held[name] == "" && valueRequired(name, derived) {
				p.secrets = append(p.secrets, name)
			}
		}
	}

	credentials := sysTypes.ConfiguredConnection{Connection: *def}.CredentialParams()
	for _, dp := range def.DerivedParams {
		if credentials[dp.Name] || len(dp.Scope) == 0 || dp.Scope[0] != "service" {
			continue
		}
		if held[dp.Name] == "" && valueRequired(dp.Name, derived) {
			p.settings = append(p.settings, dp.Name)
		}
	}

	return p
}

// valueRequired reports whether a connection must hold the value name: one
// the connector declares is required when it says so and gives no default,
// one it does not declare always is.
func valueRequired(name string, derived map[string]sysTypes.ConnectionDerivedParam) bool {
	dp, ok := derived[name]
	return !ok || (dp.Required && dp.Default == "")
}

func connectionState(cc *sysTypes.ConfiguredConnection, p connectionProgress) string {
	switch {
	case cc.Status == "active":
		return connectionStateActive
	case len(p.missing()) > 0:
		return connectionStateIncomplete
	default:
		return connectionStateReady
	}
}

func configuredConnectionItemOf(cc *sysTypes.ConfiguredConnection) (configuredConnectionItem, connectionProgress) {
	p := progressOf(cc)
	it := configuredConnectionItem{
		src:                    cc,
		ConfiguredConnectionID: strconv.FormatUint(cc.ID, 10),
		Name:                   cc.Name,
		ConnectionID:           strconv.FormatUint(cc.ConnectionID, 10),
		Connector:              cc.Connection.Handle,
		Status:                 cc.Status,
		State:                  connectionState(cc, p),
		Missing:                p.missing(),
	}
	if cc.ProjectID != 0 {
		it.ProjectID = strconv.FormatUint(cc.ProjectID, 10)
	}
	return it, p
}

// configuredConnectionResult is cc as a tool returns it: its settings, the
// names of the secrets it holds, what it lacks, and the screen a person
// completes it on.
func configuredConnectionResult(ctx context.Context, cc *sysTypes.ConfiguredConnection, extra map[string]string) (*mcp.CallToolResult, error) {
	it, p := configuredConnectionItemOf(cc)

	def := connectorDefinition(&cc.Connection)
	credentials := sysTypes.ConfiguredConnection{Connection: *def}.CredentialParams()

	d := configuredConnectionDetail{
		configuredConnectionItem: it,
		AuthMethod:               p.method,
		SignedIn:                 p.signedIn,
		Settings:                 map[string]string{},
	}
	for _, param := range cc.Config.Params {
		switch {
		case !credentials[param.Name]:
			d.Settings[param.Name] = param.Value
		case param.Value != "":
			d.SecretsSet = append(d.SecretsSet, param.Name)
		}
	}
	sort.Strings(d.SecretsSet)

	if cc.Status == "active" {
		var err error
		if d.Webhooks, err = connectionWebhooks(ctx, cc, def); err != nil {
			return nil, err
		}
	}

	if extra == nil {
		extra = map[string]string{}
	}
	extra["url"] = weburl.AdminConnector(cc.ConnectionID)
	if _, ok := extra["next"]; !ok {
		extra["next"] = connectionNext(it.State, p)
		if len(d.Webhooks) > 0 {
			extra["next"] += " Its pushed events arrive only once each address in 'webhooks' is registered at the provider, as the connector's guide (providerSetup.webhooks) says; a person does that at the provider."
		}
	}

	return toolkit.JSONResultWith(d, extra)
}

// connectionWebhooks lists where the provider delivers cc's pushed events: the
// events its connector does not poll.
func connectionWebhooks(ctx context.Context, cc *sysTypes.ConfiguredConnection, def *sysTypes.Connection) ([]connectionWebhook, error) {
	var pushed []string
	for _, res := range def.Resources {
		for _, wh := range res.Webhooks {
			if wh.Poll == nil || wh.Poll.List == nil {
				pushed = append(pushed, wh.Event)
			}
		}
	}
	if len(pushed) == 0 {
		return nil, nil
	}

	urls, err := configuredConnectionService().WebhookURLs(ctx, cc)
	if err != nil {
		return nil, toolkit.Errf("connection webhooks", err)
	}

	var out []connectionWebhook
	seen := map[string]bool{}
	for _, event := range pushed {
		if url, ok := urls[event]; ok && !seen[event] {
			seen[event] = true
			out = append(out, connectionWebhook{EventType: event, URL: url})
		}
	}
	return out, nil
}

// connectionNext says what happens next to a connection in state.
func connectionNext(state string, p connectionProgress) string {
	switch state {
	case connectionStateActive:
		return "It is active: use its steps and triggers in automations (automation_taq_construct_lookup lists them, refs starting conn_), naming it as configurationID."
	case connectionStateReady:
		return "Nothing is missing: call system_configured_connection_check, and when it passes system_configured_connection_enable."
	}

	var out []string
	if len(p.secrets) > 0 {
		var todo []string
		var values []string
		for _, m := range p.secrets {
			if m == missingSignIn {
				todo = append(todo, "sign in to the provider")
			} else {
				values = append(values, m)
			}
		}
		if len(values) > 0 {
			todo = append(todo, "enter "+strings.Join(values, ", "))
		}
		out = append(out, "Give the person the url: there they "+strings.Join(todo, " and ")+".")
	}
	if len(p.settings) > 0 {
		out = append(out, "Set "+strings.Join(p.settings, ", ")+" with system_configured_connection_update: ask the person for the value if you do not know it.")
	}
	out = append(out, "Then call system_configured_connection_check.")
	return strings.Join(out, " ")
}

// findConfiguredConnection loads the connection a call names.
func findConfiguredConnection(ctx context.Context, args map[string]any) (*sysTypes.ConfiguredConnection, error) {
	id, err := toolkit.ReqID(args, "configuredConnection")
	if err != nil {
		return nil, err
	}
	cc, err := configuredConnectionService().FindByID(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("connection lookup", err)
	}
	// A project's connection is reached through the project's tools, which
	// hold it to the project's draft and review its impact.
	if cc.ProjectID != 0 && projectlink.From(ctx) == 0 {
		return nil, toolkit.WithCode(
			fmt.Errorf("connection %d belongs to project %d", cc.ID, cc.ProjectID),
			toolkit.CodeInvalid, fmt.Sprintf("use the system_project_configured_connection_* tools with projectID %d", cc.ProjectID),
		)
	}
	return cc, nil
}

// connectorForConnection resolves the connector a new connection is made of.
// In a project it is one the project permits, read through the project;
// elsewhere any installed connector the caller may read.
func connectorForConnection(ctx context.Context, ref string) (*sysTypes.Connection, error) {
	projectID := projectlink.From(ctx)
	if projectID == 0 {
		c, err := findConnector(ctx, ref)
		if err != nil {
			return nil, err
		}
		if !connectorInstalled(c) {
			return nil, toolkit.WithCode(
				fmt.Errorf("connector %q is not installed", c.Handle),
				toolkit.CodeInvalid, "install it with system_connection_install first",
			)
		}
		return c, nil
	}

	pc, err := findProjectConnector(ctx, projectID, ref)
	if err != nil {
		return nil, err
	}
	if !pc.Permitted || pc.Missing || pc.Installable {
		return nil, toolkit.WithCode(
			fmt.Errorf("the project does not permit connector %q", pc.Connection.Handle),
			toolkit.CodeInvalid, "permit it with system_project_connection_permit first",
		)
	}
	return pc.Connection, nil
}

// findProjectConnector resolves a connector by ID or handle among those the
// project lists.
func findProjectConnector(ctx context.Context, projectID uint64, ref string) (*sysTypes.ProjectConnector, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, toolkit.Requiredf("connection is required")
	}

	set, err := projectConnectors(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("connector lookup", err)
	}
	for _, pc := range set {
		if pc.Connection == nil {
			continue
		}
		if strconv.FormatUint(pc.Connection.ID, 10) == ref || strings.EqualFold(pc.Connection.Handle, ref) {
			return pc, nil
		}
	}
	return nil, toolkit.WithCode(
		fmt.Errorf("no connector %q", ref),
		toolkit.CodeNotFound, "call system_project_connection_lookup to list the connectors",
	)
}

// settingParams turns the 'params' argument into connection params, scoped as
// the connector declares them. A name the connector does not take is refused,
// and so is a credential: a person enters those.
func settingParams(def *sysTypes.Connection, given map[string]string) ([]sysTypes.ConfiguredConnectionParam, error) {
	credentials := sysTypes.ConfiguredConnection{Connection: *def}.CredentialParams()

	scopes := make(map[string][]string, len(def.DerivedParams))
	var settings []string
	for _, dp := range def.DerivedParams {
		if _, ok := scopes[dp.Name]; ok {
			continue
		}
		scopes[dp.Name] = dp.Scope
		if !credentials[dp.Name] {
			settings = append(settings, dp.Name)
		}
	}

	names := make([]string, 0, len(given))
	for name := range given {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]sysTypes.ConfiguredConnectionParam, 0, len(names))
	for _, name := range names {
		if credentials[name] {
			return nil, toolkit.WithCode(
				fmt.Errorf("%q is a credential, and a credential never passes through a tool", name),
				toolkit.CodeInvalidArgument,
				"leave it out: a person enters it on the connection's screen, the 'url' this tool returns",
			)
		}
		scope, ok := scopes[name]
		if !ok {
			return nil, toolkit.WithCode(
				fmt.Errorf("connector %q takes no setting %q; its settings are: %s", def.Handle, name, orNone(settings)),
				toolkit.CodeInvalidArgument, "",
			)
		}
		out = append(out, sysTypes.ConfiguredConnectionParam{Scope: scope, Name: name, Value: given[name]})
	}
	return out, nil
}

func orNone(names []string) string {
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

// authMethodFor validates the sign-in method a call names against def's, and
// picks def's only method when none is named.
func authMethodFor(def *sysTypes.Connection, given string) (string, error) {
	methods := connectorAuthMethods(def)
	names := make([]string, 0, len(methods))
	for _, a := range methods {
		names = append(names, a.Method)
	}

	if given == "" {
		if len(names) > 1 {
			return "", toolkit.WithCode(
				fmt.Errorf("connector %q offers more than one sign-in: authMethod must be one of %s", def.Handle, strings.Join(names, ", ")),
				toolkit.CodeInvalidArgument, "ask the person which sign-in to use; the connector's guide.signIn says what each takes",
			)
		}
		if len(names) == 1 {
			return names[0], nil
		}
		return "", nil
	}

	for _, n := range names {
		if n == given {
			return n, nil
		}
	}
	return "", toolkit.WithCode(
		fmt.Errorf("connector %q has no sign-in %q; it offers: %s", def.Handle, given, orNone(names)),
		toolkit.CodeInvalidArgument, "",
	)
}

func (h *configuredConnectionHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	if toolkit.Str(args, "configuredConnection") != "" {
		cc, err := findConfiguredConnection(ctx, args)
		if err != nil {
			return nil, err
		}
		return configuredConnectionResult(ctx, cc, nil)
	}

	f := sysTypes.ConfiguredConnectionFilter{
		ProjectID: projectlink.From(ctx),
		Deleted:   filter.StateExcluded,
	}
	if f.ProjectID == 0 {
		// Outside a project only the instance's own are listed.
		f.Check = func(cc *sysTypes.ConfiguredConnection) (bool, error) { return cc.ProjectID == 0, nil }
	}
	if status := toolkit.Str(args, "status"); status != "" {
		f.Status = []string{status}
	}
	if ref := toolkit.Str(args, "connection"); ref != "" {
		var c *sysTypes.Connection
		if f.ProjectID != 0 {
			pc, err := findProjectConnector(ctx, f.ProjectID, ref)
			if err != nil {
				return nil, err
			}
			c = pc.Connection
		} else if c, err = findConnector(ctx, ref); err != nil {
			return nil, err
		}
		f.ConnectionID = c.ID
	}
	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := configuredConnectionService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("connection search", err)
	}

	items := make([]configuredConnectionItem, 0, len(set))
	for _, cc := range set {
		it, _ := configuredConnectionItemOf(cc)
		items = append(items, it)
	}

	return toolkit.JSONResult(map[string]any{
		"configuredConnections": items,
		"nextPageCursor":        out.NextPage,
	})
}

func (h *configuredConnectionHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	ref, err := toolkit.ReqStr(args, "connection")
	if err != nil {
		return nil, err
	}
	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}

	c, err := connectorForConnection(ctx, ref)
	if err != nil {
		return nil, err
	}
	def := connectorDefinition(c)

	method, err := authMethodFor(def, toolkit.Str(args, "authMethod"))
	if err != nil {
		return nil, err
	}

	given := map[string]string{}
	if _, err = toolkit.JSONArg(args, "params", "params", &given); err != nil {
		return nil, err
	}
	params, err := settingParams(def, given)
	if err != nil {
		return nil, err
	}

	cc, err := configuredConnectionService().Create(ctx, &sysTypes.ConfiguredConnection{
		ConnectionID: c.ID,
		ProjectID:    projectlink.From(ctx),
		Name:         name,
		Status:       "draft",
		Config:       sysTypes.ConfiguredConnectionConfig{AuthMethod: method, Params: params},
	})
	if err != nil {
		return nil, toolkit.Errf("connection create", err)
	}

	return configuredConnectionResult(ctx, cc, nil)
}

func (h *configuredConnectionHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	cc, err := findConfiguredConnection(ctx, args)
	if err != nil {
		return nil, err
	}
	if cc.Status != "draft" {
		return nil, toolkit.WithCode(
			fmt.Errorf("connection %q is %s, and only a draft can be changed", cc.Name, cc.Status),
			toolkit.CodeConflict, "to change it, delete it with system_configured_connection_delete and create a new one",
		)
	}
	def := connectorDefinition(&cc.Connection)

	upd := cc.Clone()
	if name, ok := toolkit.OptStr(args, "name"); ok {
		if strings.TrimSpace(name) == "" {
			return nil, toolkit.Requiredf("name cannot be empty")
		}
		upd.Name = name
	}
	if method, ok := toolkit.OptStr(args, "authMethod"); ok && method != "" {
		if upd.Config.AuthMethod, err = authMethodFor(def, method); err != nil {
			return nil, err
		}
	}

	given := map[string]string{}
	if _, err = toolkit.JSONArg(args, "params", "params", &given); err != nil {
		return nil, err
	}
	changed, err := settingParams(def, given)
	if err != nil {
		return nil, err
	}
	for _, c := range changed {
		at := -1
		for i, p := range upd.Config.Params {
			if p.Name == c.Name {
				at = i
				break
			}
		}
		if at < 0 {
			upd.Config.Params = append(upd.Config.Params, c)
		} else {
			upd.Config.Params[at].Value = c.Value
		}
	}

	res, err := configuredConnectionService().Update(ctx, upd)
	if err != nil {
		return nil, toolkit.Errf("connection update", err)
	}
	res.Connection = cc.Connection

	return configuredConnectionResult(ctx, res, nil)
}

func (h *configuredConnectionHandler) delete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	cc, err := findConfiguredConnection(ctx, args)
	if err != nil {
		return nil, err
	}
	if err = configuredConnectionService().DeleteByID(ctx, cc.ID); err != nil {
		return nil, toolkit.Errf("connection delete", err)
	}

	return toolkit.Done("Connection %q (%d) deleted. This cannot be undone; automations naming it as configurationID no longer run.", cc.Name, cc.ID), nil
}

func (h *configuredConnectionHandler) check(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	cc, err := findConfiguredConnection(ctx, args)
	if err != nil {
		return nil, err
	}
	res, err := configuredConnectionService().Check(ctx, cc.ID)
	if err != nil {
		return nil, toolkit.Errf("connection check", err)
	}

	ok := res.Connectivity.OK && res.Auth.OK && (res.Probe == nil || res.Probe.OK)
	it, p := configuredConnectionItemOf(cc)

	out := map[string]any{
		"configuredConnectionID": it.ConfiguredConnectionID,
		"connectionID":           it.ConnectionID,
		"name":                   it.Name,
		"status":                 it.Status,
		"ok":                     ok,
		"connectivity":           res.Connectivity,
		"auth":                   res.Auth,
		"url":                    weburl.AdminConnector(cc.ConnectionID),
	}
	if res.Probe != nil {
		out["probe"] = res.Probe
	}
	if missing := p.missing(); len(missing) > 0 {
		out["missing"] = missing
	}

	switch {
	case ok && cc.Status == "draft":
		out["next"] = "It reaches the provider and signs in: enable it with system_configured_connection_enable."
	case ok:
		out["next"] = "It reaches the provider and signs in."
	case len(p.missing()) > 0:
		out["next"] = connectionNext(connectionStateIncomplete, p)
	default:
		out["next"] = "Read the failing check's message. A rejected sign-in is put right by a person at the url; a wrong setting with system_configured_connection_update while it is a draft."
	}

	return toolkit.JSONResult(out)
}

func (h *configuredConnectionHandler) enable(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	cc, err := findConfiguredConnection(ctx, args)
	if err != nil {
		return nil, err
	}
	if cc.Status != "draft" {
		return nil, toolkit.WithCode(
			fmt.Errorf("connection %q is already %s", cc.Name, cc.Status),
			toolkit.CodeConflict, "it is in use as it is; nothing to enable",
		)
	}
	if p := progressOf(cc); len(p.missing()) > 0 {
		return nil, toolkit.WithCode(
			fmt.Errorf("connection %q lacks %s, and enabling it would leave it active and unable to work", cc.Name, strings.Join(p.missing(), ", ")),
			toolkit.CodeInvalid, connectionNext(connectionStateIncomplete, p),
		)
	}

	res, err := configuredConnectionService().Enable(ctx, cc.ID)
	if err != nil {
		return nil, toolkit.Errf("connection enable", err)
	}
	res.Connection = cc.Connection

	return configuredConnectionResult(ctx, res, nil)
}

func (i configuredConnectionItem) ItemSource() toolkit.Resource { return i.src }
