package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	atypes "github.com/crusttech/human/server/automation/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
	restDriver "github.com/crusttech/human/server/store/adapters/api/drivers/rest"
	sysEvent "github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
)

const (
	pollCursorPrefix    = "pollCursor:"
	pollWatermarkPrefix = "pollWatermark:"
)

// errPollCursorStale marks a list call the provider rejected because the cursor
// is too old (Gmail history.list 404, Calendar events.list 410); the engine
// reseeds and carries on.
var errPollCursorStale = errors.New("poll cursor stale")

// StartConnectorPollLoop runs the declarative poll engine on an interval. It
// delivers webhook events for connectors that declare a poll spec instead of
// pushing — no per-connector Go.
func (svc *configuredConnection) StartConnectorPollLoop(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				svc.pollAllConnections(ctx)
			}
		}
	}()
}

func (svc *configuredConnection) pollAllConnections(ctx context.Context) {
	// Service identity so eventbus handlers and store writes are authorized.
	ctx = a.SetIdentityToContext(ctx, a.ServiceUser())

	set, _, err := store.SearchConfiguredConnections(ctx, svc.store, types.ConfiguredConnectionFilter{
		Status: []string{"active"},
	})
	if err != nil {
		svc.services.logger.Warn("connector poll: failed to load connections", zap.Error(err))
		return
	}

	for _, cc := range set {
		// The poll spec lives on the parent connection; the configured
		// connection's embedded copy can be stale after a catalog update, so
		// load the parent fresh.
		conn, err := loadConnection(ctx, svc.store, cc.ConnectionID)
		if err != nil || !hasPollSpec(conn) {
			continue
		}
		now := time.Now()
		if !pollHealth.due(cc.ID, now) {
			continue
		}
		runner, err := svc.runnerFor(ctx, cc)
		if err != nil {
			if pollHealth.fail(cc.ID, err, now) {
				svc.services.logger.Warn("connector poll: connection skipped",
					zap.Uint64("ccID", cc.ID), zap.String("name", cc.Name), zap.Error(err))
			}
			continue
		}
		if pollHealth.ok(cc.ID) {
			svc.services.logger.Info("connector poll: connection recovered",
				zap.Uint64("ccID", cc.ID), zap.String("name", cc.Name))
		}
		for _, res := range conn.Resources {
			for _, wh := range res.Webhooks {
				if wh.Poll == nil || wh.Poll.List == nil {
					continue
				}
				// A poll whose List references placeholders beyond {{cursor}}
				// (e.g. {{spreadsheetId}}) can't run connection-wide — those
				// values come from each trigger's scope, so poll once per scope.
				scopeParams := actionPlaceholders(wh.Poll.List)
				delete(scopeParams, "cursor")
				if len(scopeParams) == 0 {
					if err := svc.pollWebhook(ctx, cc, runner, wh, nil, wh.Event); err != nil {
						svc.services.logger.Warn("connector poll: webhook failed",
							zap.Uint64("ccID", cc.ID), zap.String("event", wh.Event), zap.Error(err))
					}
					continue
				}
				for _, scope := range svc.triggerScopes(ctx, cc.ConnectionID, cc.ID, wh.Event, scopeParams) {
					key := wh.Event + "|" + scopeSig(scope, scopeParams)
					if err := svc.pollWebhook(ctx, cc, runner, wh, scope, key); err != nil {
						svc.services.logger.Warn("connector poll: scoped webhook failed",
							zap.Uint64("ccID", cc.ID), zap.String("event", wh.Event),
							zap.String("scope", key), zap.Error(err))
					}
				}
			}
		}
	}
}

type (
	// connectionPollHealth tracks configured connections whose runner could not
	// be built, so each failure is logged once and retried with backoff.
	connectionPollHealth struct {
		mux     sync.Mutex
		failing map[uint64]*pollFailure
	}

	pollFailure struct {
		msg     string
		count   int
		retryAt time.Time
	}
)

const (
	pollBackoffBase = time.Minute
	pollBackoffMax  = 15 * time.Minute
)

var pollHealth = &connectionPollHealth{failing: map[uint64]*pollFailure{}}

// due reports whether the connection may be polled now.
func (h *connectionPollHealth) due(ccID uint64, now time.Time) bool {
	h.mux.Lock()
	defer h.mux.Unlock()
	f, ok := h.failing[ccID]
	return !ok || !now.Before(f.retryAt)
}

// fail records a failure and reports whether it should be logged: the first
// failure, or one whose cause changed.
func (h *connectionPollHealth) fail(ccID uint64, err error, now time.Time) bool {
	h.mux.Lock()
	defer h.mux.Unlock()
	f, ok := h.failing[ccID]
	if !ok {
		f = &pollFailure{}
		h.failing[ccID] = f
	}
	changed := f.msg != err.Error()
	f.msg = err.Error()
	f.count++

	wait := pollBackoffBase << (f.count - 1)
	if f.count > 5 || wait > pollBackoffMax {
		wait = pollBackoffMax
	}
	f.retryAt = now.Add(wait)
	return changed
}

// ok clears a failure and reports whether the connection was failing.
func (h *connectionPollHealth) ok(ccID uint64) bool {
	h.mux.Lock()
	defer h.mux.Unlock()
	_, was := h.failing[ccID]
	delete(h.failing, ccID)
	return was
}

func hasPollSpec(conn *types.Connection) bool {
	for _, res := range conn.Resources {
		for _, wh := range res.Webhooks {
			if wh.Poll != nil && wh.Poll.List != nil {
				return true
			}
		}
	}
	return false
}

// runnerFor builds the authenticated HTTP runner for a connection — Google
// wrapper for OAuth/google connectors, generic REST driver otherwise.
func (svc *configuredConnection) runnerFor(ctx context.Context, cc *types.ConfiguredConnection) (connectionRunner, error) {
	resolved := svc.resolveTemplates(&cc.Connection, cc.Config.Params)
	if activeAuth(&cc.Connection, cc).Method == "oauth2_authorization_code" ||
		strings.Contains(resolved.Service.BaseURL.Value, "googleapis.com") {
		if err := ensureCredential(ctx, svc.store, cc, &cc.Connection); err != nil {
			return nil, err
		}
		return google.NewWrapper(resolved.Service.BaseURL.Value, cc.ID), nil
	}
	return restDriver.RunnerFromConnection(resolved, cc.ID)
}

// pollWebhook runs one poll pass. scopeVars holds a trigger scope's constraint
// values (nil for connection-level polls); they are injected into the poll
// action's templates and merged into every dispatched event so the trigger's
// constraints match. cursorKey isolates this scope's cursor from others.
func (svc *configuredConnection) pollWebhook(ctx context.Context, cc *types.ConfiguredConnection, runner connectionRunner, wh types.ConnectionWebhook, scopeVars map[string]string, cursorKey string) error {
	poll := wh.Poll
	cursor := readPollCursor(cc, cursorKey)

	switch poll.CursorMode {
	case "count":
		return svc.pollWebhookCount(ctx, cc, runner, wh, scopeVars, cursorKey, cursor)
	case "snapshot":
		return svc.pollWebhookSnapshot(ctx, cc, runner, wh, scopeVars, cursorKey)
	case "notfound":
		return svc.pollWebhookNotFound(ctx, cc, runner, wh, scopeVars, cursorKey, cursor)
	}

	watermark := readPollValue(cc, pollWatermarkPrefix+cursorKey)
	fire, next, err := pollCursorPass(ctx, runner, poll, scopeVars, pollState{cursor: cursor, watermark: watermark})
	if err != nil {
		return err
	}
	for _, item := range fire {
		svc.dispatchPollItem(ctx, cc, wh, item, scopeVars)
	}
	if next.cursor == "" || (next.cursor == cursor && next.watermark == watermark) {
		return nil
	}
	return svc.savePollValues(ctx, cc.ID, map[string]string{
		pollCursorPrefix + cursorKey:    next.cursor,
		pollWatermarkPrefix + cursorKey: next.watermark,
	})
}

// pollState is what a cursor-mode poll keeps between passes: the provider's
// cursor and, for a poll with since, the newest tracked time seen so far.
type pollState struct {
	cursor    string
	watermark string
}

// pollCursorPass runs one cursor-mode pass: a baseline when there is no cursor
// yet (or the provider rejected it as stale), otherwise the items changed
// since the cursor. It returns the items to fire, enriched, and the state to
// keep.
func pollCursorPass(ctx context.Context, runner connectionRunner, poll *types.ConnectionWebhookPoll, scopeVars map[string]string, prev pollState) ([]any, pollState, error) {
	if prev.cursor == "" {
		next, err := runPollBaseline(ctx, runner, poll, scopeVars)
		return nil, next, err
	}

	items, newCursor, err := collectPollItems(ctx, runner, poll, scopeVars, prev.cursor)
	if errors.Is(err, errPollCursorStale) {
		next, berr := runPollBaseline(ctx, runner, poll, scopeVars)
		return nil, next, berr
	}
	if err != nil {
		return nil, prev, err
	}

	next := pollState{cursor: newCursor, watermark: newestTime(items, poll.Since, prev.watermark)}
	if next.cursor == "" {
		next.cursor = prev.cursor
	}
	var fire []any
	for _, item := range items {
		if !pollItemPasses(item, poll.Filter) || !pollItemSince(item, poll.Since, prev.watermark) {
			continue
		}
		fire = append(fire, enrichPollItem(ctx, runner, poll, item))
	}
	return fire, next, nil
}

// pollItemSince keeps an item whose since.field time is newer than the
// watermark (keep "newer") or not newer (keep "older"), and whose
// since.changed time, when the poll names one, is newer. With no watermark yet
// every time is newer; an item without a readable time is not.
func pollItemSince(item any, since *types.ConnectionPollSince, watermark string) bool {
	if since == nil {
		return true
	}
	if len(since.Changed) > 0 && !pollTimeNewer(item, since.Changed, watermark) {
		return false
	}
	newer := pollTimeNewer(item, since.Field, watermark)
	if since.Keep == "older" {
		return !newer
	}
	return newer
}

func pollTimeNewer(item any, path []string, watermark string) bool {
	t, ok := pollTime(item, path)
	if !ok {
		return false
	}
	w, wok := parsePollTime(watermark)
	return !wok || t.After(w)
}

// newestTime returns the latest since.track time among the items, or the
// watermark when none is later.
func newestTime(items []any, since *types.ConnectionPollSince, watermark string) string {
	if since == nil {
		return ""
	}
	best, bestOK := parsePollTime(watermark)
	out := watermark
	for _, item := range items {
		if t, ok := pollTime(item, since.Track); ok && (!bestOK || t.After(best)) {
			best, bestOK, out = t, true, t.Format(time.RFC3339Nano)
		}
	}
	return out
}

func pollTime(item any, path []string) (time.Time, bool) {
	return parsePollTime(extractString(item, path))
}

func parsePollTime(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	return t, err == nil
}

// pollWebhookCount handles append-only lists whose cursor is the item count
// (no provider-side cursor field) — e.g. spreadsheet rows. New items are those
// past the stored count.
func (svc *configuredConnection) pollWebhookCount(ctx context.Context, cc *types.ConfiguredConnection, runner connectionRunner, wh types.ConnectionWebhook, scopeVars map[string]string, cursorKey, cursor string) error {
	fire, next, err := pollCountPass(ctx, runner, wh.Poll, scopeVars, cursor)
	if err != nil {
		return err
	}
	for _, item := range fire {
		svc.dispatchPollItem(ctx, cc, wh, item, scopeVars)
	}
	if next == cursor {
		return nil
	}
	return svc.savePollCursor(ctx, cc.ID, cursorKey, next)
}

// pollCountPass lists the items once and returns those past the previous
// count, as listed items, with the count to keep. With no previous count it
// fires nothing: the first pass is the baseline. A list that shrank fires
// nothing either, and an empty item (a blank row) never fires.
func pollCountPass(ctx context.Context, runner connectionRunner, poll *types.ConnectionWebhookPoll, scopeVars map[string]string, cursor string) ([]any, string, error) {
	resp, _, err := runPollAction(ctx, runner, *poll.List, pollVars(scopeVars, ""))
	if err != nil {
		return nil, "", err
	}
	items := collectByPath(resp, poll.Items)
	next := strconv.Itoa(len(items))
	prev, err := strconv.Atoi(cursor)
	if cursor == "" || err != nil || len(items) <= prev {
		return nil, next, nil
	}

	var fire []any
	for i := prev; i < len(items); i++ {
		if emptyItem(items[i]) || !pollItemPasses(items[i], poll.Filter) {
			continue
		}
		fire = append(fire, listedItem{body: items[i], position: i + 1, first: items[0]})
	}
	return fire, next, nil
}

// pollWebhookSnapshot diffs the listed items against the previous poll's
// snapshot (keyed per scope) and fires for the diff kind the webhook declares:
// "added" for new keys, "removed" for vanished ones, "changed" for keys whose
// body differs. Covers create/update/delete style events with no provider feed.
func (svc *configuredConnection) pollWebhookSnapshot(ctx context.Context, cc *types.ConfiguredConnection, runner connectionRunner, wh types.ConnectionWebhook, scopeVars map[string]string, cursorKey string) error {
	old := readSnapshot(cc, cursorKey)
	fire, next, err := pollSnapshotPass(ctx, runner, wh.Poll, scopeVars, old)
	if err != nil {
		return err
	}
	for _, item := range fire {
		svc.dispatchPollItem(ctx, cc, wh, item, scopeVars)
	}
	if old != nil && maps.Equal(old, next) {
		return nil
	}
	return svc.saveSnapshot(ctx, cc.ID, cursorKey, next)
}

// pollSnapshotPass lists every page of items and diffs them against the
// previous snapshot, returning the items to fire for the poll's emit kind and
// the snapshot to keep. With no previous snapshot it fires nothing: the first
// pass is the baseline. A removed item fires with its body from the previous
// snapshot.
func pollSnapshotPass(ctx context.Context, runner connectionRunner, poll *types.ConnectionWebhookPoll, scopeVars map[string]string, old map[string]string) ([]any, map[string]string, error) {
	pages, _, _, err := runPollPages(ctx, runner, poll, *poll.List, pollVars(scopeVars, ""))
	if err != nil {
		return nil, nil, err
	}
	var items []any
	for _, p := range pages {
		items = append(items, collectByPath(p, poll.Items)...)
	}
	next, bodies := buildSnapshot(items, poll.Key)
	if old == nil {
		return nil, next, nil
	}

	added, removed, changed := diffSnapshots(old, next, poll.Compare)
	var fire []any
	switch poll.Emit {
	case "added":
		for _, k := range added {
			fire = append(fire, bodies[k])
		}
	case "changed":
		for _, k := range changed {
			fire = append(fire, bodies[k])
		}
	case "removed":
		for _, k := range removed {
			var item any
			_ = json.Unmarshal([]byte(old[k]), &item)
			fire = append(fire, item)
		}
	}
	if len(poll.Key) == 0 {
		fire = listedByPosition(fire, keysFor(poll.Emit, added, removed, changed), items, old)
	}
	return fire, next, nil
}

// keysFor is the diff keys of the emit kind, in the order its items fire.
func keysFor(emit string, added, removed, changed []string) []string {
	switch emit {
	case "added":
		return added
	case "changed":
		return changed
	case "removed":
		return removed
	}
	return nil
}

// listedByPosition turns the items a positional snapshot fires into listed
// items: the key is the 0-based position, and the first item is the current
// list's, or the previous snapshot's when the list is now empty.
func listedByPosition(fire []any, keys []string, items []any, old map[string]string) []any {
	var first any
	if len(items) > 0 {
		first = items[0]
	} else if raw, ok := old["0"]; ok {
		_ = json.Unmarshal([]byte(raw), &first)
	}
	out := make([]any, len(fire))
	for i, item := range fire {
		pos, _ := strconv.Atoi(keys[i])
		out[i] = listedItem{body: item, position: pos + 1, first: first}
	}
	return out
}

// pollWebhookNotFound fires once when a resource that previously existed starts
// returning 404 — e.g. a deleted spreadsheet. The cursor is a presence sentinel.
func (svc *configuredConnection) pollWebhookNotFound(ctx context.Context, cc *types.ConfiguredConnection, runner connectionRunner, wh types.ConnectionWebhook, scopeVars map[string]string, cursorKey, cursor string) error {
	_, status, err := runPollAction(ctx, runner, *wh.Poll.List, pollVars(scopeVars, ""))
	if status == 0 {
		return err // transport error — retry next cycle, do not change state
	}
	exists := status < 400

	if cursor == "" {
		return svc.savePollCursor(ctx, cc.ID, cursorKey, presence(exists))
	}
	if cursor == "exists" && !exists {
		svc.dispatchPollItem(ctx, cc, wh, map[string]any{}, scopeVars)
		return svc.savePollCursor(ctx, cc.ID, cursorKey, "gone")
	}
	if cursor == "gone" && exists {
		return svc.savePollCursor(ctx, cc.ID, cursorKey, "exists")
	}
	return nil
}

func presence(exists bool) string {
	if exists {
		return "exists"
	}
	return "gone"
}

// buildSnapshot indexes items by their key path (falling back to position when
// the key is absent), returning both the canonical-JSON snapshot for diffing and
// the parsed item bodies for dispatch.
func buildSnapshot(items []any, keyPath []string) (map[string]string, map[string]any) {
	snap := make(map[string]string, len(items))
	bodies := make(map[string]any, len(items))
	for i, item := range items {
		k := strconv.Itoa(i)
		if len(keyPath) > 0 {
			if ks := extractString(item, keyPath); ks != "" {
				k = ks
			}
		}
		b, _ := json.Marshal(item)
		snap[k] = string(b)
		bodies[k] = item
	}
	return snap, bodies
}

// diffSnapshots classifies keys between the previous and current snapshot:
// present only now (added), only before (removed), or present in both with a
// differing body (changed), or with a differing value at compare when given.
// An empty item counts as no item: one that became empty is removed (a cleared
// row the provider still lists), and an empty one never fires as added or
// removed. Each list is sorted.
func diffSnapshots(old, cur map[string]string, compare []string) (added, removed, changed []string) {
	for k, v := range cur {
		prev, ok := old[k]
		switch {
		case !ok || emptyEntry(prev):
			if emptyEntry(v) {
				continue
			}
			if ok {
				changed = append(changed, k)
			} else {
				added = append(added, k)
			}
		case emptyEntry(v):
			removed = append(removed, k)
		case prev != v && snapshotValue(prev, compare) != snapshotValue(v, compare):
			changed = append(changed, k)
		}
	}
	for k, prev := range old {
		if _, ok := cur[k]; !ok && !emptyEntry(prev) {
			removed = append(removed, k)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	sort.Strings(changed)
	return
}

// emptyEntry is true for a snapshot entry holding an empty item.
func emptyEntry(entry string) bool {
	switch entry {
	case "[]", "{}", "null", `""`:
		return true
	}
	return false
}

// emptyItem is true for an empty list, map or string, or nothing.
func emptyItem(item any) bool {
	switch v := item.(type) {
	case nil:
		return true
	case []any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	case string:
		return v == ""
	}
	return false
}

// snapshotValue is what a snapshot entry is compared by: the value at compare,
// or the whole entry without one.
func snapshotValue(entry string, compare []string) string {
	if len(compare) == 0 {
		return entry
	}
	var item any
	if json.Unmarshal([]byte(entry), &item) != nil {
		return entry
	}
	return extractString(item, compare)
}

const pollSnapshotPrefix = "pollSnapshot:"

// readSnapshot returns the stored snapshot for a scope, or nil if none (baseline).
func readSnapshot(cc *types.ConfiguredConnection, key string) map[string]string {
	raw, ok := cc.Config.Discovery[pollSnapshotPrefix+key]
	if !ok {
		return nil
	}
	var m map[string]string
	if json.Unmarshal(raw, &m) != nil {
		return nil
	}
	return m
}

// saveSnapshot persists a scope's snapshot, reloading first so a concurrent
// config write is not clobbered.
func (svc *configuredConnection) saveSnapshot(ctx context.Context, ccID uint64, key string, snap map[string]string) error {
	cc, err := loadConfiguredConnection(ctx, svc.store, ccID)
	if err != nil {
		return err
	}
	if cc.Config.Discovery == nil {
		cc.Config.Discovery = map[string]json.RawMessage{}
	}
	raw, _ := json.Marshal(snap)
	cc.Config.Discovery[pollSnapshotPrefix+key] = raw
	return store.UpdateConfiguredConnection(ctx, svc.store, cc)
}

// dispatchPollItem builds the event vars (payload selectors + scope values) and
// fires the webhook event.
func (svc *configuredConnection) dispatchPollItem(ctx context.Context, cc *types.ConfiguredConnection, wh types.ConnectionWebhook, item any, scopeVars map[string]string) {
	vars := pollEventVars(item, cc.ID, wh, scopeVars)
	ev := sysEvent.ConnectionWebhookEvent(cc.ConnectionID, cc.ID, wh.Event, vars)

	sysEvent.DispatchConnectionWebhook(ctx, svc.services.logger, "connector poll: dispatch failed", ev)
}

// pollEventVars is what a polled item's event carries: its payload fields and
// the trigger scope's values.
func pollEventVars(item any, ccID uint64, wh types.ConnectionWebhook, scopeVars map[string]string) map[string]any {
	vars := pollItemVars(item, ccID, wh.Payload)
	for _, f := range wh.Payload {
		if v, ok := vars[f.Name]; ok {
			vars[f.Name] = declaredField("trigger "+wh.Event, f.Name, f.Type, v)
		}
	}
	// Scope values (e.g. spreadsheetId/sheetName) are not in the item itself;
	// merge them so the trigger's constraints match and downstream steps see them.
	for k, v := range scopeVars {
		if _, ok := vars[k]; !ok {
			vars[k] = v
		}
	}
	// A field the item lacks is empty, so a trigger constrained on it does not
	// match (a file deleted for good has no folder).
	for _, f := range wh.Payload {
		if _, ok := vars[f.Name]; !ok && len(f.Selector) > 0 {
			vars[f.Name] = ""
		}
	}
	return vars
}

// pollVars merges a trigger scope with the current cursor into one var map.
func pollVars(scopeVars map[string]string, cursor string) map[string]any {
	vars := map[string]any{"cursor": cursor}
	for k, v := range scopeVars {
		vars[k] = v
	}
	return vars
}

// runPollBaseline establishes the initial state without emitting events: the
// cursor of the seed call (or of the list call without one) and, for a poll
// with since, the newest tracked time among the items it lists, or the time
// the provider answered when it lists none (a seed that returns only a token).
func runPollBaseline(ctx context.Context, runner connectionRunner, poll *types.ConnectionWebhookPoll, scopeVars map[string]string) (pollState, error) {
	action, cursorPath := poll.List, poll.Cursor
	if poll.Seed != nil {
		action, cursorPath = poll.Seed, poll.SeedCursor
	}
	pages, served, _, err := runPollPages(ctx, runner, poll, *action, pollVars(scopeVars, ""))
	if err != nil {
		return pollState{}, err
	}
	var items []any
	for _, p := range pages {
		items = append(items, collectByPath(p, poll.Items)...)
	}
	watermark := newestTime(items, poll.Since, "")
	if watermark == "" && poll.Since != nil {
		watermark = served.UTC().Format(time.RFC3339Nano)
	}
	return pollState{cursor: lastPageString(pages, cursorPath), watermark: watermark}, nil
}

// collectPollItems runs the list call (following pagination) and returns the new
// items plus the next cursor.
func collectPollItems(ctx context.Context, runner connectionRunner, poll *types.ConnectionWebhookPoll, scopeVars map[string]string, cursor string) ([]any, string, error) {
	pages, _, status, err := runPollPages(ctx, runner, poll, *poll.List, pollVars(scopeVars, cursor))
	if err != nil {
		if status == 404 || status == 410 {
			return nil, "", errPollCursorStale
		}
		return nil, "", err
	}
	var items []any
	for _, p := range pages {
		items = append(items, collectByPath(p, poll.Items)...)
	}
	return items, lastPageString(pages, poll.Cursor), nil
}

// runPollPages runs an action and follows the poll's page token, returning
// every page's response and when the provider answered the first (its Date
// header, else now). A failed page fails the whole call, so no item is fired
// from a pass whose cursor cannot be kept.
func runPollPages(ctx context.Context, runner connectionRunner, poll *types.ConnectionWebhookPoll, action types.ConnectionHTTPAction, vars map[string]any) ([]any, time.Time, int, error) {
	resp, status, headers, err := runPollRequest(ctx, runner, action, vars)
	if err != nil {
		return nil, time.Time{}, status, err
	}
	served := time.Now()
	if d := http.Header(headers).Get("Date"); d != "" {
		if t, perr := http.ParseTime(d); perr == nil {
			served = t
		}
	}
	pages := []any{resp}
	if len(poll.PageToken) == 0 || poll.PageParam == "" {
		return pages, served, status, nil
	}
	token := extractString(resp, poll.PageToken)
	for guard := 0; token != "" && guard < 50; guard++ {
		page := action
		qp := map[string]types.ConnectionTemplate{}
		for k, v := range action.QueryParams {
			qp[k] = v
		}
		qp[poll.PageParam] = types.ConnectionTemplate{Value: token}
		page.QueryParams = qp

		pr, pstatus, perr := runPollAction(ctx, runner, page, vars)
		if perr != nil {
			return nil, time.Time{}, pstatus, perr
		}
		pages = append(pages, pr)
		token = extractString(pr, poll.PageToken)
	}
	return pages, served, status, nil
}

// lastPageString reads path off the last page that has it: a sync token comes
// with the last page only.
func lastPageString(pages []any, path []string) string {
	for i := len(pages) - 1; i >= 0; i-- {
		if s := extractString(pages[i], path); s != "" {
			return s
		}
	}
	return ""
}

// actionPlaceholders returns the set of {{name}} placeholders referenced in an
// HTTP action's path, query, headers and body.
func actionPlaceholders(action *types.ConnectionHTTPAction) map[string]bool {
	set := map[string]bool{}
	add := func(s string) {
		for _, m := range placeholderRe.FindAllStringSubmatch(s, -1) {
			set[m[1]] = true
		}
	}
	add(action.Path.Value)
	for _, t := range action.QueryParams {
		add(t.Value)
	}
	for _, t := range action.Headers {
		add(t.Value)
	}
	add(action.BodyTemplate.Value)
	return set
}

// PollScopeParams names what a trigger on wh must constrain for the event to be
// polled: the placeholders of its poll request, less the cursor. Empty for an
// event polled connection-wide, or pushed by the provider.
func PollScopeParams(wh types.ConnectionWebhook) []string {
	if wh.Poll == nil || wh.Poll.List == nil {
		return nil
	}
	set := actionPlaceholders(wh.Poll.List)
	delete(set, "cursor")
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// scopeSig builds a stable cursor-key suffix from a scope's values for the
// given parameters, so each distinct spreadsheet/tab keeps its own cursor.
func scopeSig(scope map[string]string, params map[string]bool) string {
	keys := make([]string, 0, len(params))
	for p := range params {
		keys = append(keys, p)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+scope[k])
	}
	return strings.Join(parts, "|")
}

// triggerScopes returns the distinct constraint-value sets of the enabled
// triggers bound to this configured connection for the given event, limited to
// scopes that supply every poll parameter. Each set drives one scoped poll.
func (svc *configuredConnection) triggerScopes(ctx context.Context, connID, ccID uint64, event string, params map[string]bool) []map[string]string {
	aa, _, err := store.SearchAutomationNgAutomations(ctx, svc.store, atypes.NgAutomationFilter{})
	if err != nil {
		return nil
	}
	rt := connectionWebhookResourceType(connID)
	ccIDStr := strconv.FormatUint(ccID, 10)
	seen := map[string]bool{}
	var out []map[string]string
	for _, au := range aa {
		if !au.Enabled {
			continue
		}
		for _, tr := range au.Triggers {
			if !tr.Enabled || tr.ResourceType != rt || tr.EventType != event {
				continue
			}
			scope := map[string]string{}
			for _, c := range tr.Constraints {
				if len(c.Values) > 0 {
					scope[c.Name] = c.Values[0].Value
				}
			}
			if scope["configurationID"] != ccIDStr {
				continue
			}
			complete := true
			for p := range params {
				if scope[p] == "" {
					complete = false
					break
				}
			}
			if !complete {
				continue
			}
			sig := scopeSig(scope, params)
			if seen[sig] {
				continue
			}
			seen[sig] = true
			out = append(out, scope)
		}
	}
	return out
}

func enrichPollItem(ctx context.Context, runner connectionRunner, poll *types.ConnectionWebhookPoll, item any) any {
	if poll.Enrich == nil {
		return item
	}
	key := poll.EnrichKey
	if key == "" {
		key = "id"
	}
	id := extractString(item, []string{key})
	if id == "" {
		return item
	}
	if enriched, _, err := runPollAction(ctx, runner, *poll.Enrich, map[string]any{"id": id}); err == nil && enriched != nil {
		return enriched
	}
	return item
}

// runPollAction resolves and executes one HTTP action, returning its parsed JSON
// body and status. Numbers are decoded as json.Number to avoid precision loss on
// large cursors (e.g. Gmail historyId).
func runPollAction(ctx context.Context, runner connectionRunner, action types.ConnectionHTTPAction, vars map[string]any) (any, int, error) {
	data, status, _, err := runPollRequest(ctx, runner, action, vars)
	return data, status, err
}

// runPollRequest is runPollAction that also returns the response headers.
func runPollRequest(ctx context.Context, runner connectionRunner, action types.ConnectionHTTPAction, vars map[string]any) (any, int, map[string][]string, error) {
	path, headers, payload, err := buildHTTPRequest(action, nil, vars)
	if err != nil {
		return nil, 0, nil, err
	}
	method := action.Method
	if method == "" {
		method = "GET"
	}

	status, outHeaders, body, err := runner.Run(ctx, method, path, payload, headers)
	if err != nil {
		return nil, status, outHeaders, err
	}
	if status >= 400 {
		return nil, status, outHeaders, fmt.Errorf("poll action %s %s failed: HTTP %d", method, path, status)
	}
	if len(body) == 0 {
		return nil, status, outHeaders, nil
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var data any
	if err := dec.Decode(&data); err != nil {
		return nil, status, outHeaders, err
	}
	return data, status, outHeaders, nil
}

func pollItemVars(item any, ccID uint64, payload []types.ConnectionWebhookField) map[string]any {
	vars := map[string]any{"configuredConnectionID": ccID}
	for _, f := range payload {
		if v := payloadValue(item, f.Selector); v != nil {
			vars[f.Name] = v
		}
	}
	return vars
}

// listedItem is an item of a positional list (a sheet's rows) as it fires:
// its body, its 1-based position in the list and the list's first item (a
// sheet's heading row).
type listedItem struct {
	body     any
	position int
	first    any
}

// cells is a listed item that is a list of values (a sheet's row), padded
// with "" to the first item's length, and the same values keyed by the first
// item's values at the same index, a blank or repeated heading by its column
// letter. ok is false when the item is not a list.
func (l listedItem) cells() (padded []any, byHeading map[string]any, ok bool) {
	cells, ok := l.body.([]any)
	if !ok {
		return nil, nil, false
	}
	headings, _ := l.first.([]any)
	padded, byHeading = sheetRow(cells, headings, 0)
	return padded, byHeading, true
}

// payloadValue reads a payload field off a polled item. Besides a path into
// the item, a selector is one of: $item, the whole item, a listed item's
// values padded to the first item's length; $position, a listed item's
// 1-based position; $byHeading, a listed item's padded values keyed by the
// first item's; $bodyText and $bodyHtml, a Gmail message's decoded body.
func payloadValue(item any, selector []string) any {
	listed, isListed := item.(listedItem)
	body := item
	if isListed {
		body = listed.body
	}
	if len(selector) == 1 {
		switch selector[0] {
		case "$item":
			if padded, _, ok := listed.cells(); isListed && ok {
				return padded
			}
			return body
		case "$position":
			if isListed && listed.position > 0 {
				return int64(listed.position)
			}
			return nil
		case "$byHeading":
			if _, byHeading, ok := listed.cells(); isListed && ok {
				return byHeading
			}
			return nil
		case mailBodyTextSelector, mailBodyHTMLSelector:
			return mailBodyValue(body, selector)
		case mailAttachmentsSelector:
			return mailAttachmentsValue(body)
		}
	}
	if len(selector) == 0 {
		return nil
	}
	return extractByPath(body, selector)
}

// columnLetter is a 0-based column index as a sheet names it: A … Z, AA ….
func columnLetter(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

// pollItemPasses is true when the item passes the filter's own field test,
// every All filter and at least one Any filter.
func pollItemPasses(item any, filter *types.ConnectionPollFilter) bool {
	if filter == nil {
		return true
	}
	if len(filter.Field) > 0 && pollFieldContains(item, filter) == filter.Not {
		return false
	}
	for i := range filter.All {
		if !pollItemPasses(item, &filter.All[i]) {
			return false
		}
	}
	for i := range filter.Any {
		if pollItemPasses(item, &filter.Any[i]) {
			return true
		}
	}
	return len(filter.Any) == 0
}

func pollFieldContains(item any, filter *types.ConnectionPollFilter) bool {
	switch v := extractByPath(item, filter.Field).(type) {
	case string:
		return v == filter.Contains
	case bool:
		return strconv.FormatBool(v) == filter.Contains
	case []any:
		for _, e := range v {
			if s, ok := e.(string); ok && s == filter.Contains {
				return true
			}
		}
	}
	return false
}

// collectByPath walks path, flattening on "*" segments (iterate every array
// element). Non-* segments index maps or a single array element via
// extractByPath. Returns a flat slice of matched values.
func collectByPath(data any, path []string) []any {
	cur := []any{data}
	for _, seg := range path {
		var next []any
		for _, node := range cur {
			if seg == "*" {
				if arr, ok := node.([]any); ok {
					next = append(next, arr...)
				}
				continue
			}
			if v := extractByPath(node, []string{seg}); v != nil {
				next = append(next, v)
			}
		}
		cur = next
	}
	return cur
}

func extractString(data any, path []string) string {
	if len(path) == 0 {
		return ""
	}
	switch v := extractByPath(data, path).(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	case float64:
		return strconv.FormatInt(int64(v), 10)
	}
	return ""
}

func readPollCursor(cc *types.ConfiguredConnection, event string) string {
	return readPollValue(cc, pollCursorPrefix+event)
}

func readPollValue(cc *types.ConfiguredConnection, key string) string {
	raw, ok := cc.Config.Discovery[key]
	if !ok {
		return ""
	}
	var s string
	_ = json.Unmarshal(raw, &s)
	return s
}

// savePollCursor persists the cursor, reloading first so a concurrent config
// write (e.g. discovery refresh) is not clobbered.
func (svc *configuredConnection) savePollCursor(ctx context.Context, ccID uint64, event, cursor string) error {
	return svc.savePollValues(ctx, ccID, map[string]string{pollCursorPrefix + event: cursor})
}

// savePollValues writes poll state keys in one update; an empty value removes
// its key.
func (svc *configuredConnection) savePollValues(ctx context.Context, ccID uint64, values map[string]string) error {
	cc, err := loadConfiguredConnection(ctx, svc.store, ccID)
	if err != nil {
		return err
	}
	if cc.Config.Discovery == nil {
		cc.Config.Discovery = map[string]json.RawMessage{}
	}
	for k, v := range values {
		if v == "" {
			delete(cc.Config.Discovery, k)
			continue
		}
		raw, _ := json.Marshal(v)
		cc.Config.Discovery[k] = raw
	}
	return store.UpdateConfiguredConnection(ctx, svc.store, cc)
}
