package agentic

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/service/appstore"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in connection_tools.go, in the same
// order.
type connectionHandler struct {
	reg toolRegistrar
}

func ConnectionHandler(reg toolRegistrar) *connectionHandler {
	h := &connectionHandler{reg: reg}
	h.register()
	return h
}

// connectorSvc is the connector service the tools call.
type connectorSvc interface {
	FindByID(ctx context.Context, ID uint64) (*sysTypes.Connection, error)
	Search(ctx context.Context, f sysTypes.ConnectionFilter) (sysTypes.ConnectionSet, sysTypes.ConnectionFilter, error)
	Import(ctx context.Context, catalogID string) (*sysTypes.Connection, error)
	Resync(ctx context.Context, connectionID uint64) (*sysTypes.Connection, error)
	ListOAuthApps(ctx context.Context) ([]appstore.OAuthApp, error)
}

// connectorService is the service the connector tools call; a variable so
// tests can stand in for it.
var connectorService = func() connectorSvc {
	return sysService.DefaultConnection
}

// oauthAppRegistered reports whether the instance has the provider sign-in
// registered; a variable so tests can stand in for the settings.
var oauthAppRegistered = func(oauthApp string) bool {
	if oauthApp == "" || sysService.CurrentSettings == nil {
		return false
	}
	_, _, ok := sysService.CurrentSettings.ConnectionOAuthApp(oauthApp)
	return ok
}

// oauthRedirectURI is where a provider sends a person back after a
// connection's sign-in: the instance's setting, else where it defaults to; a
// variable so tests can stand in for the settings.
var oauthRedirectURI = func() string {
	if s := sysService.CurrentSettings; s != nil && s.Connection.OAuth.RedirectURL != "" {
		return s.Connection.OAuth.RedirectURL
	}
	return strings.TrimSuffix(options.EnvString("AUTH_BASE_URL", options.FullURL("/auth")), "/") + "/oauth2/connection/callback"
}

// catalogBit marks the ID of an app-store connector that is not installed.
const catalogBit = uint64(1) << 63

func connectorInstalled(c *sysTypes.Connection) bool {
	return c.ID != 0 && c.ID&catalogBit == 0
}

// connectorItem is a connector in list mode.
type connectorItem struct {
	src             toolkit.Resource
	ConnectionID    string   `json:"connectionID"`
	Handle          string   `json:"handle"`
	Name            string   `json:"name"`
	Description     string   `json:"description,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	Installed       bool     `json:"installed"`
	Source          string   `json:"source,omitempty"`
	Configured      int      `json:"configured"`
	SignIn          []string `json:"signIn,omitempty"`
	UpdateAvailable bool     `json:"updateAvailable,omitempty"`

	// UpdateChanges is what the newer catalog definition changes.
	UpdateChanges []sysTypes.ConnectionUpdateChange `json:"updateChanges,omitempty"`
}

// connectorDetail is one connector with its guide.
type connectorDetail struct {
	connectorItem
	Guide *connectionGuide `json:"guide"`
}

func connectorItemOf(c *sysTypes.Connection) connectorItem {
	it := connectorItem{
		src:             c,
		ConnectionID:    strconv.FormatUint(c.ID, 10),
		Handle:          c.Handle,
		Name:            c.Meta.Short,
		Description:     c.Meta.Description,
		Tags:            c.Meta.Tags,
		Installed:       connectorInstalled(c),
		Source:          c.Source,
		Configured:      c.InstalledCount,
		UpdateAvailable: c.UpdateAvailable,
		UpdateChanges:   c.UpdateChanges,
	}
	for _, a := range connectorAuthMethods(c) {
		it.SignIn = append(it.SignIn, a.Method)
	}
	return it
}

// connectorDefinition is c with its derived params filled, as a guide reads
// it. c is not changed.
func connectorDefinition(c *sysTypes.Connection) *sysTypes.Connection {
	out := c.Clone()
	sysService.DeriveConnectionParams(out)
	return out
}

// oauthAppBlueprints reads the app store's provider sign-in blueprints once
// for a call; without the app store there are none.
func oauthAppBlueprints(ctx context.Context) func(string) *guideOAuthApp {
	var (
		loaded bool
		apps   []appstore.OAuthApp
	)
	return func(handle string) *guideOAuthApp {
		if !loaded {
			loaded = true
			apps, _ = connectorService().ListOAuthApps(ctx)
		}
		for _, a := range apps {
			if a.Handle != handle {
				continue
			}
			if a.ConsoleURL == "" && len(a.SetupSteps) == 0 && a.DocsURL == "" {
				return nil
			}
			return &guideOAuthApp{Handle: a.Handle, ConsoleURL: a.ConsoleURL, Steps: a.SetupSteps, DocsURL: a.DocsURL}
		}
		return nil
	}
}

// connectorGuide is c's guide as a session with tools reads it.
func connectorGuide(ctx context.Context, c *sysTypes.Connection, tools guideTools, unpermitted bool) *connectionGuide {
	return buildConnectionGuide(connectorDefinition(c), guideContext{
		installed:   connectorInstalled(c),
		unpermitted: unpermitted,
		registered:  oauthAppRegistered,
		oauthApp:    oauthAppBlueprints(ctx),
		registerAt:  weburl.AdminConnectionOAuthApps(),
		redirectURI: oauthRedirectURI(),
		tools:       tools,
	})
}

// findConnector resolves a connector by its ID, or by its handle or app-store
// ID among those the caller may see.
func findConnector(ctx context.Context, ref string) (*sysTypes.Connection, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, toolkit.Requiredf("connection is required")
	}

	if id, err := strconv.ParseUint(ref, 10, 64); err == nil && id > 0 {
		c, err := connectorService().FindByID(ctx, id)
		if err != nil {
			return nil, toolkit.Errf("connector lookup", err)
		}
		return c, nil
	}

	set, _, err := connectorService().Search(ctx, sysTypes.ConnectionFilter{Deleted: filter.StateExcluded})
	if err != nil {
		return nil, toolkit.Errf("connector lookup", err)
	}
	for _, c := range set {
		if strings.EqualFold(c.Handle, ref) || (c.CatalogID != "" && c.CatalogID == ref) {
			// A listed app-store entry is a summary; the full definition is
			// read by its ID.
			if !connectorInstalled(c) {
				full, err := connectorService().FindByID(ctx, c.ID)
				if err != nil {
					return nil, toolkit.Errf("connector lookup", err)
				}
				return full, nil
			}
			return c, nil
		}
	}

	return nil, toolkit.WithCode(
		fmt.Errorf("no connector with handle %q", ref),
		toolkit.CodeNotFound, "call system_connection_lookup with no arguments to list the connectors",
	)
}

func connectorResult(ctx context.Context, c *sysTypes.Connection, extra map[string]string) (*mcp.CallToolResult, error) {
	d := connectorDetail{connectorItem: connectorItemOf(c), Guide: connectorGuide(ctx, c, instanceGuideTools, false)}
	if extra == nil {
		extra = map[string]string{}
	}
	if connectorInstalled(c) {
		extra["url"] = weburl.AdminConnector(c.ID)
	}
	return toolkit.JSONResultWith(d, extra)
}

func (h *connectionHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	if ref := toolkit.Str(args, "connection"); ref != "" {
		c, err := findConnector(ctx, ref)
		if err != nil {
			return nil, err
		}
		return connectorResult(ctx, c, nil)
	}

	// The service merges the app store's connectors into the installed ones
	// outside its own paging, so the whole list is read and paged here.
	set, _, err := connectorService().Search(ctx, sysTypes.ConnectionFilter{Query: toolkit.Str(args, "query"), Deleted: filter.StateExcluded})
	if err != nil {
		return nil, toolkit.Errf("connector search", err)
	}

	items := make([]connectorItem, 0, len(set))
	for _, c := range set {
		items = append(items, connectorItemOf(c))
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := strings.ToLower(items[i].Name), strings.ToLower(items[j].Name)
		if a != b {
			return a < b
		}
		return items[i].Handle < items[j].Handle
	})

	items, next, err := offsetPage(items, toolkit.Page(args))
	if err != nil {
		return nil, err
	}

	return toolkit.JSONResult(map[string]any{
		"connections":    items,
		"nextPageCursor": next,
	})
}

// offsetPage is the page of items a list tool returns: the cursor is the
// offset of the first item, and the next cursor is empty on the last page.
func offsetPage[T any](items []T, page toolkit.Paging) ([]T, string, error) {
	from := 0
	if page.Cursor != "" {
		var err error
		if from, err = strconv.Atoi(page.Cursor); err != nil || from < 0 {
			return nil, "", fmt.Errorf("invalid pageCursor: %q", page.Cursor)
		}
	}
	from = min(from, len(items))
	to := from + int(page.Limit)
	if to >= len(items) {
		return items[from:], "", nil
	}
	return items[from:to], strconv.Itoa(to), nil
}

func (h *connectionHandler) install(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	ref, err := toolkit.ReqStr(args, "connection")
	if err != nil {
		return nil, err
	}

	c, err := findConnector(ctx, ref)
	if err != nil {
		return nil, err
	}
	if connectorInstalled(c) {
		return connectorResult(ctx, c, map[string]string{
			"note": "This connector was already installed; nothing changed.",
			"next": "Make a connection of it with system_configured_connection_create, following guide.howTo.",
		})
	}
	if c.CatalogID == "" {
		return nil, fmt.Errorf("connector %q is not an app-store connector and cannot be installed", c.Handle)
	}

	installed, err := connectorService().Import(ctx, c.CatalogID)
	if err != nil {
		return nil, toolkit.Errf("connector install", err)
	}

	return connectorResult(ctx, installed, map[string]string{
		"next": "Make a connection of it with system_configured_connection_create, following guide.howTo.",
	})
}

func (h *connectionHandler) resync(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	ref, err := toolkit.ReqStr(args, "connection")
	if err != nil {
		return nil, err
	}

	c, err := findConnector(ctx, ref)
	if err != nil {
		return nil, err
	}
	if !connectorInstalled(c) {
		return nil, toolkit.WithCode(
			fmt.Errorf("connector %q is not installed", c.Handle),
			toolkit.CodeInvalid, "install it with system_connection_install; an install takes the app store's current definition",
		)
	}
	if c.Source != "catalog" {
		return nil, toolkit.WithCode(
			fmt.Errorf("connector %q was written on this instance: there is no app-store definition to resync it from", c.Handle),
			toolkit.CodeInvalid, "",
		)
	}

	synced, err := connectorService().Resync(ctx, c.ID)
	if err != nil {
		return nil, toolkit.Errf("connector resync", err)
	}
	// Read back as a lookup returns it, with its count of connections.
	if synced, err = connectorService().FindByID(ctx, synced.ID); err != nil {
		return nil, toolkit.Errf("connector lookup", err)
	}

	return connectorResult(ctx, synced, nil)
}

func (i connectorItem) ItemSource() toolkit.Resource { return i.src }
