package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	"github.com/crusttech/human/server/system/customapp"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in application_tools.go, in the same order.
type applicationHandler struct {
	reg toolRegistrar
}

func ApplicationHandler(reg toolRegistrar) *applicationHandler {
	h := &applicationHandler{reg: reg}
	h.register()
	return h
}

// applicationItem is the compact projection returned by list mode. Single-item
// lookups return the service type unchanged; lists must not, because the Unify
// block — URL, config string, icon and logo — is bulky and tells the caller
// nothing useful about which application to pick.
type applicationItem struct {
	src           toolkit.Resource
	ApplicationID string     `json:"applicationID"`
	Name          string     `json:"name"`
	Enabled       bool       `json:"enabled"`
	Weight        int        `json:"weight"`
	Flags         []string   `json:"flags,omitempty"`
	Labels        []string   `json:"labels,omitempty"`
	DeletedAt     *time.Time `json:"deletedAt"`
}

func (h *applicationHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	deleted := filter.StateExcluded
	if toolkit.Bool(args, "includeDeleted") {
		deleted = filter.StateInclusive
	}

	// Reference param is never Required, so an empty ref means "list".
	ref, err := toolkit.Ref(args, "application")
	if err != nil {
		return nil, err
	}
	if ref != "" {
		app, err := resolveApplication(ctx, ref, deleted)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(app, applicationLinks(app))
	}

	f := sysTypes.ApplicationFilter{
		Query:     toolkit.Str(args, "query"),
		ProjectID: projectlink.From(ctx),
		Deleted:   deleted,
	}

	if raw, ok := args["flags"]; ok && raw != nil {
		if f.Flags, err = applicationStringList(raw); err != nil {
			return nil, fmt.Errorf("invalid flags: must be a JSON array of strings: %w", err)
		}
	}
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, err
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := sysService.DefaultApplication.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("application list", err)
	}

	items := make([]applicationItem, 0, len(set))
	for _, app := range set {
		items = append(items, applicationItem{
			src:           app,
			ApplicationID: strconv.FormatUint(app.ID, 10),
			Name:          app.Name,
			Enabled:       app.Enabled,
			Weight:        app.Weight,
			Flags:         app.Flags,
			Labels:        labelargs.Keys(app.Labels),
			DeletedAt:     app.DeletedAt,
		})
	}

	// Pass the cursor itself, not its String(): String is a human-readable debug
	// rendering ("<id: 123, [FWD]>") while parseCursor expects base64 of the
	// cursor JSON, which is what MarshalJSON emits. json.Marshal renders a nil
	// pointer as null, so the last page is safe.
	return toolkit.JSONResult(map[string]any{
		"applications":   items,
		"nextPageCursor": out.NextPage,
	})
}

func (h *applicationHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}

	app := &sysTypes.Application{
		Name:      name,
		Enabled:   toolkit.Bool(args, "enabled"),
		ProjectID: projectlink.From(ctx),
	}

	// The service fills in an empty Unify block when none is given, so merging
	// onto a fresh struct is the same shape create and update both use.
	if raw, ok := args["unify"]; ok && raw != nil {
		app.Unify = &sysTypes.ApplicationUnify{}
		if err = mergeApplicationUnify(app.Unify, raw); err != nil {
			return nil, err
		}
	}

	// A project holds custom applications only.
	if app.ProjectID != 0 {
		if app.Unify == nil {
			app.Unify = &sysTypes.ApplicationUnify{}
		}
		if app.Unify.Kind == "" {
			app.Unify.Kind = sysService.ApplicationKindCustom
		}
	}
	if err = applyApplicationMeta(app, args); err != nil {
		return nil, err
	}
	if app.Labels, err = labelargs.Apply(ctx, args, app.ProjectID, app); err != nil {
		return nil, err
	}

	app, err = sysService.DefaultApplication.Create(ctx, app)
	if err != nil {
		return nil, toolkit.Errf("application creation", err)
	}

	// A custom application is served by the app view at its own ID, so the URL
	// cannot be known until the record exists. Nothing below this layer fills it
	// in — the service and REST both take the unify block as given.
	if customApplicationNeedsURL(app) {
		app.Unify.Url = sysService.CustomApplicationPath(app.ID)
		if app, err = sysService.DefaultApplication.Update(ctx, app); err != nil {
			return nil, toolkit.Errf("custom application url", err)
		}
	}

	return toolkit.JSONResultWith(app, applicationLinks(app))
}

func (h *applicationHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "application")
	if err != nil {
		return nil, err
	}

	app, err := resolveApplication(ctx, ref, filter.StateExcluded)
	if err != nil {
		return nil, err
	}

	// Absent leaves the field alone. Name is the one field that cannot be
	// cleared: the service does not validate it and a nameless application is
	// unfindable in every listing that shows one.
	if v, ok := args["name"]; ok {
		s, _ := v.(string)
		if s == "" {
			return nil, fmt.Errorf("name cannot be set to an empty string; omit it to leave it unchanged")
		}
		app.Name = s
	}
	if _, ok := args["enabled"]; ok {
		app.Enabled = toolkit.Bool(args, "enabled")
	}

	// Merged key by key rather than replaced wholesale: every field of the block
	// is a scalar, so an absent key means "unchanged" and a present empty one
	// means "clear", with no collection that would need a remove companion.
	if raw, ok := args["unify"]; ok && raw != nil {
		if app.Unify == nil {
			app.Unify = &sysTypes.ApplicationUnify{}
		}
		if err = mergeApplicationUnify(app.Unify, raw); err != nil {
			return nil, err
		}
	}

	if customApplicationNeedsURL(app) {
		app.Unify.Url = sysService.CustomApplicationPath(app.ID)
	}
	if err = applyApplicationMeta(app, args); err != nil {
		return nil, err
	}
	if app.Labels, err = labelargs.Apply(ctx, args, app.ProjectID, app); err != nil {
		return nil, err
	}

	if app.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	app, err = sysService.DefaultApplication.Update(ctx, app)
	if err != nil {
		return nil, toolkit.Errf("application update", err)
	}
	return toolkit.JSONResultWith(app, applicationLinks(app))
}

// applicationSourceResult reports a stored document back: enough to verify what
// arrived, plus the link that opens it.
type applicationSourceResult struct {
	ApplicationID string `json:"applicationID"`
	Size          int    `json:"size"`
	Hash          string `json:"hash"`
	URL           string `json:"url"`
}

// applicationSourcePayload is the document and the meta the app view reads
// instead of it. The same shape REST serves on /application/{id}/source.
type applicationSourcePayload struct {
	ApplicationID string                          `json:"applicationID"`
	Source        string                          `json:"source"`
	SourceMeta    *sysTypes.ApplicationSourceMeta `json:"sourceMeta,omitempty"`
	Offset        int                             `json:"offset"`
	NextOffset    *int                            `json:"nextOffset,omitempty"`
}

// sourcePartBudget is the encoded size one source part may reach, leaving the
// rest of the result cap for the payload around it.
const sourcePartBudget = toolkit.MaxResultBytes - 16*1024

// sourcePart cuts the part of source that starts at offset: the longest run,
// of at most length bytes when length is positive, whose JSON encoding fits in
// budget. next is where the following part starts, or -1 after the last one.
// Cuts fall on character boundaries; an offset inside a character starts at
// that character.
func sourcePart(source string, offset, length, budget int) (part string, start, next int, err error) {
	if offset < 0 || offset > len(source) || (offset == len(source) && offset > 0) {
		return "", 0, 0, fmt.Errorf("offset %d is outside the page, which is %d bytes", offset, len(source))
	}
	for offset > 0 && !utf8.RuneStart(source[offset]) {
		offset--
	}

	end, cost := offset, 0
	for end < len(source) {
		r, size := utf8.DecodeRuneInString(source[end:])
		c := encodedRuneLen(r, size)
		if end > offset && (cost+c > budget || (length > 0 && end+size-offset > length)) {
			break
		}
		cost += c
		end += size
	}

	next = -1
	if end < len(source) {
		next = end
	}
	return source[offset:end], offset, next, nil
}

// encodedRuneLen is how many bytes encoding/json writes for one rune, HTML
// escaping included.
func encodedRuneLen(r rune, size int) int {
	switch {
	case r == utf8.RuneError && size == 1:
		return 6
	case r == '<', r == '>', r == '&', r == '\u2028', r == '\u2029':
		return 6
	case r == '"', r == '\\', r == '\n', r == '\r', r == '\t':
		return 2
	case r < 0x20:
		return 6
	}
	return size
}

// intArg reads an optional whole, non-negative number.
func intArg(args map[string]any, key string) (int, error) {
	switch v := args[key].(type) {
	case nil:
		return 0, nil
	case float64:
		if v >= 0 && v == float64(int(v)) {
			return int(v), nil
		}
	case string:
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return n, nil
		}
	}
	return 0, fmt.Errorf("%s must be a whole number of bytes, 0 or more", key)
}

func (h *applicationHandler) sourceGet(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "application")
	if err != nil {
		return nil, err
	}

	app, err := resolveApplication(ctx, ref, filter.StateExcluded)
	if err != nil {
		return nil, err
	}

	// 'access' rather than the read that resolving already required: the source
	// is the application as a user experiences it. Same check REST makes.
	if !sysService.CanReadApplicationSource(ctx, sysService.DefaultAccessControl, app) {
		return nil, toolkit.Errf("application source read", sysService.ApplicationErrNotAllowedToRead())
	}

	offset, err := intArg(args, "offset")
	if err != nil {
		return nil, err
	}
	length, err := intArg(args, "length")
	if err != nil {
		return nil, err
	}

	part, start, next, err := sourcePart(app.Source, offset, length, sourcePartBudget)
	if err != nil {
		return nil, err
	}

	payload := applicationSourcePayload{
		ApplicationID: strconv.FormatUint(app.ID, 10),
		Source:        part,
		SourceMeta:    app.SourceMeta,
		Offset:        start,
	}
	if next >= 0 {
		payload.NextOffset = &next
	}
	return toolkit.JSONResult(payload)
}

func (h *applicationHandler) sourceSet(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "application")
	if err != nil {
		return nil, err
	}

	app, err := resolveApplication(ctx, ref, filter.StateExcluded)
	if err != nil {
		return nil, err
	}

	source, whole := toolkit.OptStr(args, "source")
	oldString, patching := toolkit.OptStr(args, "old_string")
	newString, replacement := toolkit.OptStr(args, "new_string")

	switch {
	case whole && (patching || replacement):
		return nil, fmt.Errorf("send either 'source' or an 'old_string'/'new_string' pair, not both")
	case patching != replacement:
		return nil, fmt.Errorf("a patch needs both 'old_string' and 'new_string'; pass an empty 'new_string' to delete the matched text")
	case patching:
		if source, err = applyApplicationSourcePatch(app.Source, oldString, newString); err != nil {
			return nil, err
		}
	case !whole:
		return nil, fmt.Errorf("nothing to store: pass 'source' with the whole document, or 'old_string' and 'new_string' to patch the stored one")
	}

	// The declaration is what the bridge enforces at runtime, so a patch that
	// says nothing about it carries the stored one forward rather than emptying
	// the allowlist under an app that still works.
	meta := &sysTypes.ApplicationSourceMeta{}
	if app.SourceMeta != nil {
		meta.Namespace = app.SourceMeta.Namespace
		meta.Modules = app.SourceMeta.Modules
		meta.Writes = app.SourceMeta.Writes
		meta.Deletes = app.SourceMeta.Deletes
		meta.Origins = app.SourceMeta.Origins
		meta.Automations = app.SourceMeta.Automations
		meta.Chatbots = app.SourceMeta.Chatbots
		meta.AskWrites = app.SourceMeta.AskWrites
		meta.AskDeletes = app.SourceMeta.AskDeletes
		meta.AskAutomations = app.SourceMeta.AskAutomations
		meta.AskLinks = app.SourceMeta.AskLinks
		meta.Links = app.SourceMeta.Links
		meta.Fullscreen = app.SourceMeta.Fullscreen
	}
	if v, ok := toolkit.OptStr(args, "namespace"); ok {
		meta.Namespace = v
	}
	if raw, ok := args["modules"]; ok && raw != nil {
		if meta.Modules, err = applicationStringList(raw); err != nil {
			return nil, fmt.Errorf(`invalid modules: must be a JSON array of module handles, e.g. ["Lead","Deal"]: %w`, err)
		}
	}
	if raw, ok := args["writes"]; ok && raw != nil {
		if meta.Writes, err = applicationStringList(raw); err != nil {
			return nil, fmt.Errorf(`invalid writes: must be a JSON array of module handles, e.g. ["Lead"]: %w`, err)
		}
	}

	if raw, ok := args["deletes"]; ok && raw != nil {
		if meta.Deletes, err = applicationStringList(raw); err != nil {
			return nil, fmt.Errorf(`invalid deletes: must be a JSON array of module handles, e.g. ["Lead"]: %w`, err)
		}
	}
	if raw, ok := args["origins"]; ok && raw != nil {
		if meta.Origins, err = applicationStringList(raw); err != nil {
			return nil, fmt.Errorf(`invalid origins: must be a JSON array of https origins, e.g. ["https://cdn.jsdelivr.net"]: %w`, err)
		}
	}

	if raw, ok := args["automations"]; ok && raw != nil {
		if meta.Automations, err = applicationStringList(raw); err != nil {
			return nil, fmt.Errorf(`invalid automations: must be a JSON array of workflow or TAQ handles, e.g. ["close_deal"]: %w`, err)
		}
	}

	if raw, ok := args["chatbots"]; ok && raw != nil {
		if meta.Chatbots, err = applicationStringList(raw); err != nil {
			return nil, fmt.Errorf(`invalid chatbots: must be a JSON array of chatbot handles, e.g. ["support"]: %w`, err)
		}
	}

	for key, ask := range map[string]*string{"ask_writes": &meta.AskWrites, "ask_deletes": &meta.AskDeletes, "ask_automations": &meta.AskAutomations, "ask_links": &meta.AskLinks} {
		if v, ok := toolkit.OptStr(args, key); ok {
			*ask = v
		}
	}

	if v, ok := toolkit.OptBool(args, "links"); ok {
		meta.Links = v
	}

	if v, ok := toolkit.OptBool(args, "fullscreen"); ok {
		meta.Fullscreen = v
	}

	if err = customapp.Resolve(ctx, meta); err != nil {
		if meta.NamespaceID != 0 {
			if unknown := customapp.UnknownModules(ctx, meta.NamespaceID, meta.Modules); len(unknown) > 0 {
				return nil, fmt.Errorf(
					"application source set failed: the namespace has no module %s, or you may not read it; modules are module handles as module lookup returns them",
					strings.Join(quoteAll(unknown), ", "),
				)
			}
		}
		return nil, toolkit.Errf("application source set", err)
	}

	// SetSource reloads the application itself and writes the hash and size onto
	// the meta it was handed, which is where the result below reads them from.
	if err = sysService.DefaultApplication.SetSource(ctx, app, source, meta); err != nil {
		return nil, toolkit.Errf("application source set", err)
	}

	return toolkit.JSONResult(applicationSourceResult{
		ApplicationID: strconv.FormatUint(app.ID, 10),
		Size:          meta.Size,
		Hash:          meta.Hash,
		URL:           weburl.CustomApplication(app.ID),
	})
}

// applicationPublicResult is what a public app's settings come back as: the
// settings, and the link they open.
type applicationPublicResult struct {
	ApplicationID   string `json:"applicationID"`
	Enabled         bool   `json:"enabled"`
	RunAs           string `json:"runAs,omitempty"`
	CallsPerMinute  int    `json:"callsPerMinute"`
	WritesPerMinute int    `json:"writesPerMinute"`
	Link            string `json:"link,omitempty"`
}

func (h *applicationHandler) publicSet(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "application")
	if err != nil {
		return nil, err
	}

	app, err := resolveApplication(ctx, ref, filter.StateExcluded)
	if err != nil {
		return nil, err
	}

	// What is left out keeps what is stored.
	settings := sysTypes.ApplicationPublic{}
	if app.Public != nil {
		settings = *app.Public
	}

	if v, ok := toolkit.OptBool(args, "enabled"); ok {
		settings.Enabled = v
	}

	if runAs, ok := toolkit.OptStr(args, "run_as"); ok && runAs != "" {
		u, err := sysService.DefaultUser.FindByAny(ctx, runAs)
		if err != nil {
			return nil, toolkit.Errf("run_as user lookup", err)
		}
		settings.RunAs = u.ID
	}

	for key, dst := range map[string]*int{"calls_per_minute": &settings.CallsPerMinute, "writes_per_minute": &settings.WritesPerMinute} {
		if _, ok := args[key]; !ok {
			continue
		}
		if *dst, err = limitArg(args, key); err != nil {
			return nil, err
		}
	}

	regenerate, _ := toolkit.OptBool(args, "regenerate")

	if app, err = sysService.DefaultApplication.SetPublic(ctx, app, &settings, regenerate); err != nil {
		return nil, toolkit.Errf("application public set", err)
	}

	return toolkit.JSONResult(publicResult(app))
}

func (h *applicationHandler) publicCheck(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "application")
	if err != nil {
		return nil, err
	}

	app, err := resolveApplication(ctx, ref, filter.StateExcluded)
	if err != nil {
		return nil, err
	}

	var runAs uint64
	if v, ok := toolkit.OptStr(args, "run_as"); ok && v != "" {
		u, err := sysService.DefaultUser.FindByAny(ctx, v)
		if err != nil {
			return nil, toolkit.Errf("run_as user lookup", err)
		}
		runAs = u.ID
	}

	modules, err := customapp.CheckFor(ctx, app, runAs)
	if err != nil {
		return nil, toolkit.Errf("application public check", err)
	}

	return toolkit.JSONResult(map[string]any{
		"public":  publicResult(app),
		"modules": modules,
	})
}

func publicResult(app *sysTypes.Application) applicationPublicResult {
	out := applicationPublicResult{ApplicationID: strconv.FormatUint(app.ID, 10)}
	if p := app.Public; p != nil {
		out.Enabled, out.CallsPerMinute, out.WritesPerMinute = p.Enabled, p.CallsPerMinute, p.WritesPerMinute
		if p.RunAs != 0 {
			out.RunAs = strconv.FormatUint(p.RunAs, 10)
		}
	}
	out.Link = weburl.PublicApplication(app.PublicKey)
	return out
}

// limitArg reads a per-minute limit: a whole number, 1 or more.
func limitArg(args map[string]any, key string) (int, error) {
	switch v := args[key].(type) {
	case float64:
		if v >= 1 && v == float64(int(v)) {
			return int(v), nil
		}
	case string:
		if n, err := strconv.Atoi(v); err == nil && n >= 1 {
			return n, nil
		}
	}
	return 0, fmt.Errorf("%s must be a whole number, 1 or more", key)
}

func (h *applicationHandler) delete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "application")
	if err != nil {
		return nil, err
	}

	app, err := resolveApplication(ctx, ref, filter.StateExcluded)
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultApplication.DeleteByID(ctx, app.ID); err != nil {
		return nil, toolkit.Errf("application deletion", err)
	}
	return toolkit.Done("application %d deleted", app.ID), nil
}

func (h *applicationHandler) undelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// ID only, deliberately: ApplicationFilter.Deleted defaults to excluding
	// deleted records, so resolving a name would never find the application this
	// tool exists to restore.
	id, err := toolkit.ReqID(args, "application")
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultApplication.UndeleteByID(ctx, id); err != nil {
		return nil, toolkit.Errf("application undeletion", err)
	}
	return toolkit.Done("application %d restored", id), nil
}

func (h *applicationHandler) reorder(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	raw, ok := args["order"]
	if !ok || raw == nil {
		return nil, toolkit.Requiredf("order is required")
	}

	// applicationStringList refuses a JSON array of numbers, which is the point:
	// an ID that arrived as a number has already lost precision.
	idStrs, err := applicationStringList(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid order: must be a JSON array of ID strings: %w", err)
	}
	if len(idStrs) == 0 {
		return nil, fmt.Errorf("order must list at least one application")
	}

	order := make([]uint64, len(idStrs))
	for i, s := range idStrs {
		if order[i], err = strconv.ParseUint(s, 10, 64); err != nil {
			return nil, fmt.Errorf("invalid application ID %q: %w", s, err)
		}
	}

	if err = sysService.DefaultApplication.Reorder(ctx, order); err != nil {
		return nil, toolkit.Errf("application reorder", err)
	}
	return toolkit.Done("%d applications reordered", len(order)), nil
}

func (h *applicationHandler) flag(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	app, ownedBy, name, err := applicationFlagArgs(ctx, req)
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultApplication.Flag(ctx, app, ownedBy, name); err != nil {
		return nil, toolkit.Errf("application flagging", err)
	}
	return toolkit.Done("application %d flagged %q", app.ID, name), nil
}

func (h *applicationHandler) unflag(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	app, ownedBy, name, err := applicationFlagArgs(ctx, req)
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultApplication.Unflag(ctx, app, ownedBy, name); err != nil {
		return nil, toolkit.Errf("application unflagging", err)
	}
	return toolkit.Done("flag %q removed from application %d", name, app.ID), nil
}

// resolveApplication turns a name-or-ID reference into an application.
//
// The application service has neither FindByAny nor FindByHandle, so this is
// written out here. A name is matched exactly through ApplicationFilter.Name;
// ApplicationFilter.Query is deliberately not used as a fallback, because it is
// an ILIKE substring match and would resolve "Reports" to "Sales Reports"
// without the caller ever learning that a different application was touched.
func resolveApplication(ctx context.Context, ref string, deleted filter.State) (*sysTypes.Application, error) {
	if ref == "" {
		return nil, toolkit.Requiredf("application is required")
	}

	if id, err := strconv.ParseUint(ref, 10, 64); err == nil {
		app, err := sysService.DefaultApplication.FindByID(ctx, id)
		if err != nil {
			return nil, toolkit.Errf("application lookup", err)
		}
		return app, nil
	}

	f := sysTypes.ApplicationFilter{Name: ref, Deleted: deleted}
	// Small enough to stay cheap, large enough that "several" is reported as
	// several rather than as one arbitrary match.
	f.Limit = 10

	set, _, err := sysService.DefaultApplication.Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("application lookup", err)
	}

	switch len(set) {
	case 0:
		return nil, fmt.Errorf("no application named %q; names are matched exactly, use system_application_lookup with 'query' to search by fragment", ref)
	case 1:
		return set[0], nil
	default:
		ids := make([]string, 0, len(set))
		for _, app := range set {
			ids = append(ids, strconv.FormatUint(app.ID, 10))
		}
		return nil, fmt.Errorf("%d applications are named %q (IDs %v); pass one of those IDs instead of the name", len(set), ref, ids)
	}
}

// applicationFlagArgs unwraps the three arguments the flag operations share.
//
// The owner is derived from an explicit 'mode' and never inferred from an ID.
// The service branches on ownedBy — zero is a global flag gated by the
// global-flag permission, non-zero must equal the caller's own identity and is
// gated by the self-flag permission — so a tool that let an ID decide would let
// a caller write shared state while believing it was setting a private one.
func applicationFlagArgs(ctx context.Context, req mcp.CallToolRequest) (*sysTypes.Application, uint64, string, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, 0, "", err
	}

	ref, err := toolkit.ReqRef(args, "application")
	if err != nil {
		return nil, 0, "", err
	}

	name, err := toolkit.ReqStr(args, "flag")
	if err != nil {
		return nil, 0, "", err
	}

	mode, err := toolkit.ReqStr(args, "mode")
	if err != nil {
		return nil, 0, "", err
	}

	var ownedBy uint64
	switch mode {
	case "global":
		// Zero owner is what the service reads as "global".
		ownedBy = 0
	case "own":
		ownedBy = a.GetIdentityFromContext(ctx).Identity()
		if ownedBy == 0 {
			// Falling through with zero would silently become a global flag.
			return nil, 0, "", fmt.Errorf(`mode "own" needs an authenticated identity, and this request has none`)
		}
	default:
		return nil, 0, "", fmt.Errorf(`invalid mode %q: expected "own" or "global"`, mode)
	}

	app, err := resolveApplication(ctx, ref, filter.StateExcluded)
	if err != nil {
		return nil, 0, "", err
	}
	return app, ownedBy, name, nil
}

// mergeApplicationUnify applies a JSON object onto an existing unify block.
//
// Unmarshalling onto the loaded struct is what gives the tool its documented
// semantics for free: a key that is absent leaves the field alone, a key that is
// present overwrites it, and a present empty value clears it.
func mergeApplicationUnify(into *sysTypes.ApplicationUnify, raw any) error {
	var data []byte

	switch v := raw.(type) {
	case string:
		if v == "" {
			return nil
		}
		data = []byte(v)
	default:
		var err error
		if data, err = json.Marshal(v); err != nil {
			return fmt.Errorf("cannot encode unify: %w", err)
		}
	}

	if err := json.Unmarshal(data, into); err != nil {
		return fmt.Errorf("invalid unify: must be a JSON object, e.g. {\"listed\":true,\"url\":\"/compose\"}: %w", err)
	}
	return nil
}

// applicationStringList reads a JSON array of strings, accepting it either as a
// string holding JSON or as an already-decoded array. A JSON array of numbers is
// refused rather than coerced, because an ID that arrived as a number has
// already lost precision.
func applicationStringList(raw any) ([]string, error) {
	var data []byte

	switch v := raw.(type) {
	case string:
		if v == "" {
			return nil, nil
		}
		data = []byte(v)
	default:
		var err error
		if data, err = json.Marshal(v); err != nil {
			return nil, err
		}
	}

	var out []string
	return out, json.Unmarshal(data, &out)
}

// customApplicationNeedsURL reports a custom application whose unify block has
// no URL of its own. An explicit URL is left alone — the kind decides how the
// application is rendered, not where the selector points.
func customApplicationNeedsURL(app *sysTypes.Application) bool {
	return app != nil &&
		app.ID != 0 &&
		app.Unify != nil &&
		app.Unify.Kind == sysService.ApplicationKindCustom &&
		app.Unify.Url == ""
}

// applyApplicationSourcePatch replaces the one occurrence of oldString in the
// stored document.
//
// Anything other than exactly one match is refused with the count. A patch that
// silently hit the second of three copies edits a place the caller never read,
// and the document is one file with no history to recover from.
func applyApplicationSourcePatch(stored, oldString, newString string) (string, error) {
	if oldString == "" {
		return "", fmt.Errorf("old_string is empty; pass the exact text to replace, or send the whole document as 'source'")
	}

	if stored == "" {
		return "", fmt.Errorf("this application has no source stored yet; send the whole document as 'source'")
	}

	switch n := strings.Count(stored, oldString); n {
	case 1:
		return strings.Replace(stored, oldString, newString, 1), nil
	case 0:
		return "", fmt.Errorf("old_string does not appear in the stored source; read it with system_application_source_get and copy the text exactly, whitespace included")
	default:
		return "", fmt.Errorf("old_string matches %d times in the stored source; extend it with the surrounding lines until exactly one place matches", n)
	}
}

func quoteAll(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = strconv.Quote(s)
	}
	return out
}

// applyApplicationMeta sets the application's description and tile from a
// tool's `description`, `icon` and `color` arguments; one not given is left as
// it is.
func applyApplicationMeta(app *sysTypes.Application, args map[string]any) error {
	if app.Meta == nil {
		app.Meta = &sysTypes.ApplicationMeta{}
	}
	if v, ok := toolkit.OptStr(args, "description"); ok {
		app.Meta.Description = v
	}
	return iconargs.Apply(args, &app.Meta.Icon, &app.Meta.Color)
}

func (i applicationItem) ItemSource() toolkit.Resource { return i.src }
