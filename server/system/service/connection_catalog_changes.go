package service

import (
	"sort"

	"github.com/crusttech/human/server/system/types"
)

// What an update to a connector's catalog definition changes, as the Update
// dialog and the assistant list it: one entry per kind of change and part,
// with the names of the operations, triggers or resources it touches.
const (
	connectionChangeAdded   = "added"
	connectionChangeChanged = "changed"
	connectionChangeRemoved = "removed"

	connectionPartOperations = "operations"
	connectionPartTriggers   = "triggers"
	connectionPartResources  = "resources"
	connectionPartAddress    = "address"
	connectionPartHeaders    = "headers"
	connectionPartParams     = "params"
	connectionPartSignIn     = "signIn"
	connectionPartCheck      = "check"
	connectionPartSetup      = "setup"
	connectionPartDetails    = "details"
)

// catalogChanges lists what replacing conn's definition with fresh would
// change; none when they are the same.
func catalogChanges(conn, fresh *types.Connection) []types.ConnectionUpdateChange {
	var out []types.ConnectionUpdateChange
	add := func(change, part string, names ...string) {
		out = append(out, types.ConnectionUpdateChange{Change: change, Part: part, Names: names})
	}
	named := func(part string, a, b []namedItem) {
		added, changed, removed := diffNamed(a, b)
		if len(added) > 0 {
			add(connectionChangeAdded, part, added...)
		}
		if len(changed) > 0 {
			add(connectionChangeChanged, part, changed...)
		}
		if len(removed) > 0 {
			add(connectionChangeRemoved, part, removed...)
		}
	}
	single := func(part string, a, b any) {
		switch {
		case !jsonDiffers(a, b):
		case isEmptyJSON(a):
			add(connectionChangeAdded, part)
		case isEmptyJSON(b):
			add(connectionChangeRemoved, part)
		default:
			add(connectionChangeChanged, part)
		}
	}

	named(connectionPartOperations, operationItems(conn.Operations), operationItems(fresh.Operations))
	named(connectionPartTriggers, triggerItems(conn.Resources), triggerItems(fresh.Resources))
	named(connectionPartResources, resourceItems(conn.Resources), resourceItems(fresh.Resources))

	if jsonDiffers(conn.Service.BaseURL, fresh.Service.BaseURL) ||
		conn.Service.Protocol != fresh.Service.Protocol ||
		conn.Service.ContentType != fresh.Service.ContentType {
		add(connectionChangeChanged, connectionPartAddress)
	}
	single(connectionPartHeaders, conn.Service.Headers, fresh.Service.Headers)
	single(connectionPartParams, conn.Service.Params, fresh.Service.Params)
	single(connectionPartSignIn, signIn(conn.Service), signIn(fresh.Service))
	single(connectionPartCheck, conn.Service.Probe, fresh.Service.Probe)
	single(connectionPartSetup, conn.Meta.Setup, fresh.Meta.Setup)

	if conn.Meta.Short != fresh.Meta.Short ||
		conn.Meta.Description != fresh.Meta.Description ||
		conn.Meta.Icon != fresh.Meta.Icon ||
		jsonDiffers(conn.Meta.Tags, fresh.Meta.Tags) {
		add(connectionChangeChanged, connectionPartDetails)
	}

	return out
}

// signIn is a service's sign-in to compare: its single auth and its auth
// options, each in its own place; nil when it has neither.
func signIn(s types.ConnectionService) any {
	if s.Auth.Method == "" && len(s.Auth.Params) == 0 && len(s.AuthOptions) == 0 {
		return nil
	}
	return struct {
		Auth    types.ConnectionAuth   `json:"auth"`
		Options []types.ConnectionAuth `json:"options,omitempty"`
	}{s.Auth, s.AuthOptions}
}

// namedItem is one operation, trigger or resource of a definition: its key,
// the name a person reads, and its whole definition to compare.
type namedItem struct {
	key, name string
	def       any
}

func operationItems(ops types.ConnectionOperations) []namedItem {
	out := make([]namedItem, 0, len(ops))
	for _, op := range ops {
		out = append(out, namedItem{key: op.Handle, name: firstNonEmpty(op.Meta.Short, op.Handle), def: op})
	}
	return out
}

func triggerItems(rr types.ConnectionResources) []namedItem {
	var out []namedItem
	for _, r := range rr {
		for _, wh := range r.Webhooks {
			name := wh.Event
			if wh.Meta != nil && wh.Meta.Short != "" {
				name = wh.Meta.Short
			}
			out = append(out, namedItem{key: r.Handle + "/" + wh.Event, name: name, def: wh})
		}
	}
	return out
}

// resourceItems are the resources without their triggers, which
// triggerItems lists on their own.
func resourceItems(rr types.ConnectionResources) []namedItem {
	out := make([]namedItem, 0, len(rr))
	for _, r := range rr {
		r.Webhooks = nil
		out = append(out, namedItem{key: r.Handle, name: firstNonEmpty(r.Meta.Short, r.Handle), def: r})
	}
	return out
}

// diffNamed names the items b adds to a, those it changes and those it
// drops, each list sorted by name.
func diffNamed(a, b []namedItem) (added, changed, removed []string) {
	old := make(map[string]namedItem, len(a))
	for _, it := range a {
		old[it.key] = it
	}
	kept := make(map[string]bool, len(b))
	for _, it := range b {
		kept[it.key] = true
		prev, ok := old[it.key]
		switch {
		case !ok:
			added = append(added, it.name)
		case jsonDiffers(prev.def, it.def):
			changed = append(changed, it.name)
		}
	}
	for _, it := range a {
		if !kept[it.key] {
			removed = append(removed, it.name)
		}
	}
	sort.Strings(added)
	sort.Strings(changed)
	sort.Strings(removed)
	return
}
