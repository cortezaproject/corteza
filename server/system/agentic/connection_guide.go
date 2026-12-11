package agentic

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"

	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// A connector's guide: how one third-party connector is set up, configured
// and used in automations, read off its definition. What the definition cannot
// say — what a person does at the provider — is the app store's text, carried
// on the connector's meta and passed through as written.

const (
	// signInOAuth is a sign-in a person completes in a browser.
	signInOAuth = "sign-in"
	// signInSecret is a sign-in by values a person enters on the connection's
	// screen.
	signInSecret = "secret"

	authMethodOAuthCode = "oauth2_authorization_code"
)

type (
	connectionGuide struct {
		SignIn        []guideSignIn  `json:"signIn"`
		Settings      []guideValue   `json:"settings,omitempty"`
		Steps         []guideStep    `json:"steps,omitempty"`
		Triggers      []guideTrigger `json:"triggers,omitempty"`
		ProviderSetup *guideProvider `json:"providerSetup,omitempty"`
		HowTo         []string       `json:"howTo"`
	}

	// guideSignIn is one way the connector signs in; a connection uses one.
	guideSignIn struct {
		Method string `json:"method"`
		Kind   string `json:"kind"`

		// OAuthApp names the provider sign-in an OAuth method goes through, and
		// Registered whether the instance has it.
		OAuthApp   string   `json:"oauthApp,omitempty"`
		Registered *bool    `json:"registered,omitempty"`
		RegisterAt string   `json:"registerAt,omitempty"`
		Scopes     []string `json:"scopes,omitempty"`

		// Secrets are the values a person enters; a tool never takes them.
		Secrets []guideValue `json:"secrets,omitempty"`

		How string `json:"how"`
	}

	// guideValue is one value a connection holds.
	guideValue struct {
		Name        string   `json:"name"`
		Label       string   `json:"label,omitempty"`
		Type        string   `json:"type,omitempty"`
		Description string   `json:"description,omitempty"`
		Required    bool     `json:"required,omitempty"`
		Default     string   `json:"default,omitempty"`
		Options     []string `json:"options,omitempty"`
	}

	// guideStep is one operation as an automation step.
	guideStep struct {
		Ref         string       `json:"ref,omitempty"`
		Operation   string       `json:"operation"`
		Name        string       `json:"name,omitempty"`
		Description string       `json:"description,omitempty"`
		Arguments   []guideValue `json:"arguments"`
		Results     []string     `json:"results,omitempty"`
	}

	// guideTrigger is one event of the connector an automation can start on.
	guideTrigger struct {
		ResourceType string `json:"resourceType,omitempty"`
		EventType    string `json:"eventType"`
		Name         string `json:"name,omitempty"`
		Description  string `json:"description,omitempty"`
		Delivery     string `json:"delivery"`

		// Constraints are what a trigger may be narrowed by; a required one
		// must be given, or the event never arrives.
		Constraints []guideConstraint `json:"constraints"`
		Fields      []string          `json:"fields,omitempty"`
	}

	// guideConstraint is one constraint of a trigger, as a TAQ trigger writes
	// it: {"name": Name, "values": [{"@type": Type, "@value": …}]}.
	guideConstraint struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Required bool   `json:"required,omitempty"`
	}

	// guideProvider is what a person does at the provider, in the app store's
	// own words.
	guideProvider struct {
		Credentials string         `json:"credentials,omitempty"`
		Webhooks    string         `json:"webhooks,omitempty"`
		OAuthApp    *guideOAuthApp `json:"oauthApp,omitempty"`
	}

	// guideOAuthApp is how the provider sign-in is registered, for the
	// administrator who does it. RedirectURI is the one the instance sends:
	// the provider's client must list it exactly.
	guideOAuthApp struct {
		Handle      string   `json:"handle"`
		RedirectURI string   `json:"redirectURI,omitempty"`
		ConsoleURL  string   `json:"consoleURL,omitempty"`
		Steps       []string `json:"steps,omitempty"`
		DocsURL     string   `json:"docsURL,omitempty"`
	}

	// guideContext is what a guide needs beyond the definition.
	guideContext struct {
		// installed is false for an app-store connector nobody installed: its
		// steps have no ref yet.
		installed bool

		// unpermitted is true in a project that does not permit the connector.
		unpermitted bool

		// registered reports whether the instance has the provider sign-in.
		registered func(oauthApp string) bool

		// oauthApp is the app store's blueprint of a provider sign-in, nil when
		// it has none.
		oauthApp func(handle string) *guideOAuthApp

		// registerAt is where an administrator registers a provider sign-in.
		registerAt string

		// redirectURI is where a provider sends a person back after sign-in.
		redirectURI string

		// tools names the tools the guide tells the reader to call.
		tools guideTools
	}

	// guideTools are the tool names a guide refers to: the instance's own, or
	// a project's.
	guideTools struct {
		install, permit, create, update, check, enable, constructs, constructArg, taqCreate string
	}
)

var instanceGuideTools = guideTools{
	install:    "system_connection_install",
	create:     "system_configured_connection_create",
	update:     "system_configured_connection_update",
	check:      "system_configured_connection_check",
	enable:     "system_configured_connection_enable",
	constructs: "automation_taq_construct_lookup",
	taqCreate:  "automation_taq_create",
}

var projectGuideTools = guideTools{
	install:      "system_project_connection_permit",
	create:       "system_project_configured_connection_create",
	update:       "system_project_configured_connection_update",
	check:        "system_project_configured_connection_check",
	enable:       "system_project_configured_connection_enable",
	constructs:   "automation_taq_construct_lookup",
	constructArg: " and projectID",
	taqCreate:    "system_project_taq_create",
	permit:       "system_project_connection_permit",
}

var guidePlaceholder = regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)

// buildConnectionGuide reads c's guide off its definition.
func buildConnectionGuide(c *sysTypes.Connection, gc guideContext) *connectionGuide {
	g := &connectionGuide{}

	derived := make(map[string]sysTypes.ConnectionDerivedParam, len(c.DerivedParams))
	for _, p := range c.DerivedParams {
		if _, ok := derived[p.Name]; !ok {
			derived[p.Name] = p
		}
	}
	credentials := sysTypes.ConfiguredConnection{Connection: *c}.CredentialParams()

	var oauthApp string
	for _, a := range connectorAuthMethods(c) {
		s := guideSignIn{Method: a.Method}
		if a.Method == authMethodOAuthCode {
			s.Kind = signInOAuth
			s.OAuthApp = a.OAuthApp
			s.Scopes = a.Scopes
			reg := gc.registered != nil && gc.registered(a.OAuthApp)
			s.Registered = &reg
			s.How = "A person signs in to the provider in the browser, on the connection's screen (the 'url' a create returns). No value is entered and no tool can do it."
			if !reg {
				s.RegisterAt = gc.registerAt
				s.How += fmt.Sprintf(" Not available yet: an administrator first registers the %q sign-in with its client ID and secret (registerAt), as providerSetup.oauthApp says.", a.OAuthApp)
			}
			oauthApp = a.OAuthApp
		} else {
			s.Kind = signInSecret
			for _, name := range authPlaceholders(a) {
				s.Secrets = append(s.Secrets, guideValueOf(name, derived))
			}
			s.How = "A person enters these values on the connection's screen (the 'url' a create returns). They are credentials: no tool takes or returns them."
		}
		g.SignIn = append(g.SignIn, s)
	}

	for _, p := range c.DerivedParams {
		if credentials[p.Name] || len(p.Scope) == 0 || p.Scope[0] != "service" {
			continue
		}
		g.Settings = append(g.Settings, guideValueOf(p.Name, derived))
	}

	serviceParams := make(map[string]bool)
	for _, p := range c.DerivedParams {
		if len(p.Scope) > 0 && p.Scope[0] == "service" {
			serviceParams[p.Name] = true
		}
	}

	for _, op := range c.Operations {
		st := guideStep{
			Operation:   op.Handle,
			Name:        op.Meta.Short,
			Description: op.Meta.Description,
			Arguments: []guideValue{{
				Name: "configurationID", Type: "ID", Required: true,
				Description: "The configured connection the step calls: its configuredConnectionID.",
			}},
		}
		if gc.installed {
			st.Ref = fmt.Sprintf("conn_%d_%s", c.ID, op.Handle)
		}
		for _, in := range op.Input {
			if serviceParams[in.Name] {
				continue
			}
			st.Arguments = append(st.Arguments, guideArgument(in))
		}
		for _, out := range op.Output {
			st.Results = append(st.Results, out.Name)
		}
		g.Steps = append(g.Steps, st)
	}

	polled := false
	pushed := false
	seen := map[string]bool{}
	for _, res := range c.Resources {
		for _, wh := range res.Webhooks {
			if seen[wh.Event] {
				continue
			}
			seen[wh.Event] = true

			t := guideTrigger{EventType: wh.Event, Delivery: "webhook"}
			if gc.installed {
				t.ResourceType = fmt.Sprintf("corteza::system:connection-webhook/%d", c.ID)
			}
			if wh.Meta != nil {
				t.Name = wh.Meta.Short
				t.Description = wh.Meta.Description
			}
			if wh.Poll != nil && wh.Poll.List != nil {
				t.Delivery = "polled"
				polled = true
			} else {
				pushed = true
			}
			required := map[string]bool{"configurationID": true}
			for _, p := range sysService.PollScopeParams(wh) {
				required[p] = true
			}
			t.Constraints = append(t.Constraints, guideConstraint{Name: "configurationID", Type: "ID", Required: true})
			for _, f := range wh.Payload {
				t.Fields = append(t.Fields, f.Name)
				if filterable, ok := f.Meta["filterable"].(bool); ok && !filterable {
					continue
				}
				typ := f.Type
				if typ == "" {
					typ = "String"
				}
				t.Constraints = append(t.Constraints, guideConstraint{Name: f.Name, Type: typ, Required: required[f.Name]})
				delete(required, f.Name)
			}
			delete(required, "configurationID")
			for _, name := range slices.Sorted(maps.Keys(required)) {
				t.Constraints = append(t.Constraints, guideConstraint{Name: name, Type: "String", Required: true})
			}
			g.Triggers = append(g.Triggers, t)
		}
	}

	g.ProviderSetup = guideProviderSetup(c, oauthApp, gc, pushed)
	g.HowTo = guideHowTo(g, gc, polled, pushed)

	return g
}

// connectorAuthMethods are the sign-in methods c offers: its options, or its
// single method when it lists none.
func connectorAuthMethods(c *sysTypes.Connection) []sysTypes.ConnectionAuth {
	if len(c.Service.AuthOptions) > 0 {
		return c.Service.AuthOptions
	}
	if c.Service.Auth.Method == "" {
		return nil
	}
	return []sysTypes.ConnectionAuth{c.Service.Auth}
}

// authPlaceholders names the values a's templates take, sorted.
func authPlaceholders(a sysTypes.ConnectionAuth) []string {
	set := map[string]bool{}
	for _, tpl := range a.Params {
		for _, m := range guidePlaceholder.FindAllStringSubmatch(tpl.Value, -1) {
			set[m[1]] = true
		}
	}
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func guideValueOf(name string, derived map[string]sysTypes.ConnectionDerivedParam) guideValue {
	p, ok := derived[name]
	if !ok {
		return guideValue{Name: name, Required: true}
	}
	return guideValue{
		Name: p.Name, Label: p.Label, Type: p.Type, Description: p.Description,
		Required: p.Required, Default: p.Default, Options: p.Options,
	}
}

func guideArgument(in sysTypes.ConnectionOperationInputField) guideValue {
	v := guideValue{Name: in.Name, Type: in.Type, Required: in.Required}
	if in.Meta == nil {
		return v
	}
	v.Label, _ = in.Meta["label"].(string)
	v.Description, _ = in.Meta["description"].(string)
	if d, ok := in.Meta["default"]; ok && d != nil {
		v.Default = fmt.Sprint(d)
	}
	if oo, ok := in.Meta["options"].([]any); ok {
		for _, o := range oo {
			switch opt := o.(type) {
			case string:
				v.Options = append(v.Options, opt)
			case map[string]any:
				if val, ok := opt["value"]; ok {
					v.Options = append(v.Options, fmt.Sprint(val))
				}
			}
		}
	}
	return v
}

// guideProviderSetup is what a person does at the provider. The webhook steps
// are given only when the provider pushes an event: a polled event needs none.
func guideProviderSetup(c *sysTypes.Connection, oauthApp string, gc guideContext, pushed bool) *guideProvider {
	p := &guideProvider{}
	if s := c.Meta.Setup; s != nil {
		p.Credentials = s.Credentials
		if pushed {
			p.Webhooks = s.Webhooks
		}
	}
	if oauthApp != "" {
		if gc.oauthApp != nil {
			p.OAuthApp = gc.oauthApp(oauthApp)
		}
		if p.OAuthApp == nil {
			p.OAuthApp = &guideOAuthApp{Handle: oauthApp}
		}
		p.OAuthApp.RedirectURI = gc.redirectURI
	}
	if p.Credentials == "" && p.Webhooks == "" && p.OAuthApp == nil {
		return nil
	}
	return p
}

// guideHowTo is the order a connection is brought to work in.
func guideHowTo(g *connectionGuide, gc guideContext, polled, pushed bool) []string {
	t := gc.tools
	var out []string
	add := func(format string, a ...any) {
		out = append(out, fmt.Sprintf("%d. ", len(out)+1)+fmt.Sprintf(format, a...))
	}

	switch {
	case !gc.installed:
		add("Install the connector with %s; its steps and triggers get their refs then.", t.install)
	case gc.unpermitted:
		add("Permit the project to use the connector with %s; a connection of it is refused until then.", t.permit)
	}

	var methods []string
	for _, s := range g.SignIn {
		methods = append(methods, s.Method)
	}
	switch len(methods) {
	case 0:
		add("Create the connection with %s: a name and its settings.", t.create)
	case 1:
		add("Create the connection with %s: a name and its settings. It signs in by %s.", t.create, methods[0])
	default:
		add("Ask the person which sign-in to use (%s), then create the connection with %s: a name, authMethod and its settings.",
			strings.Join(methods, " or "), t.create)
	}

	if len(g.SignIn) > 0 {
		step := "Hand the person the 'url' the create returns: there they sign in, or enter the secret values of the chosen sign-in."
		if g.ProviderSetup != nil && g.ProviderSetup.Credentials != "" {
			step += " providerSetup.credentials says how they obtain those at the provider; walk them through it."
		}
		add("%s", step)
	}

	add("Once they say it is done, call %s: it names what is still missing.", t.check)
	add("When the check passes, call %s. The connection is then active, and only then are its steps and triggers in the construct library (%s).", t.enable, t.constructs)

	if len(g.Steps) > 0 {
		add("Use a step in an automation (%s): its ref from 'steps', the argument configurationID set to the connection's configuredConnectionID, and the step's own arguments. %s with the ref%s returns the exact arguments and the connections a step may use.", t.taqCreate, t.constructs, t.constructArg)
	}
	if len(g.Triggers) > 0 {
		step := fmt.Sprintf("Start an automation on one of its events with a trigger in the 'triggers' of %s (a connector's events start TAQs, not workflows): the trigger's resourceType and eventType, and its 'constraints' as typed values, such as {\"name\":\"configurationID\",\"values\":[{\"@type\":\"ID\",\"@value\":\"<configuredConnectionID>\"}]}. Give every constraint marked required: configurationID keeps the trigger to this connection, and a polled event whose trigger leaves a required one out is never polled. Set the TAQ's runAs to the person whose rights it runs with: nobody is signed in when a connector's event arrives, so a TAQ on one without runAs is not run.", t.taqCreate)
		switch {
		case polled && !pushed:
			step += " Its events are polled by @Human every minute: nothing is set up at the provider for them."
		case pushed && g.ProviderSetup != nil && g.ProviderSetup.Webhooks != "":
			step += " Events marked delivery \"webhook\" arrive only after the provider is set up as providerSetup.webhooks says."
		case pushed:
			step += " Events marked delivery \"webhook\" arrive only once the provider is told to call @Human."
		}
		add("%s", step)
	}

	return out
}
