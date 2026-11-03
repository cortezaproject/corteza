// Package labelargs reads the `labels` argument the MCP tools of labelled
// resources take: catalogue keys a create or update sets on the resource, and
// keys a lookup narrows its listing by.
//
// A resource's labels are catalogue keys plus platform bookkeeping keys
// (human/connection-id, …). A tool sets and shows the catalogue keys only; the
// bookkeeping keys a resource carries are kept as they are.
package labelargs

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// Arg is the argument name every labelled tool uses.
const Arg = "labels"

// Doc describes the `labels` argument of a create or update tool.
const Doc = `JSON array of label keys from the label catalogue, e.g. ["gdpr","high-priority"]: ` +
	`the labels the resource carries afterwards, replacing the ones it had. Omit to leave them as they are; ` +
	`[] removes them all. Only catalogue keys are accepted: system_label_lookup lists them (the global ` +
	`labels, and inside a project its own as well), system_label_create adds one. Bookkeeping keys the ` +
	`platform keeps on a resource are never changed.`

// FilterDoc describes the `labels` argument of a lookup.
const FilterDoc = `JSON array of label keys, e.g. ["gdpr"]: list only what carries every one of them. ` +
	`system_label_lookup lists the keys.`

// Catalogue is the label catalogue keys are checked against.
type Catalogue interface {
	Search(ctx context.Context, f sysTypes.LabelDefinitionFilter) (sysTypes.LabelDefinitionSet, sysTypes.LabelDefinitionFilter, error)
}

// catalogue is the service keys are checked against, and stored reads the
// labels a resource has in the store; tests replace both.
var (
	catalogue = func() Catalogue { return sysService.DefaultLabelDefinition }

	stored = func(ctx context.Context, r label.LabeledResource) (map[string]labelTypes.LabelValue, error) {
		set, _, err := store.SearchLabels(ctx, sysService.DefaultStore, labelTypes.LabelFilter{
			Kind: r.LabelResourceKind(), ResourceID: []uint64{r.LabelResourceID()},
		})
		if err != nil {
			return nil, err
		}
		return set.FilterByResource(r.LabelResourceKind(), r.LabelResourceID()), nil
	}
)

// Apply returns the labels r carries after a create or update: the catalogue
// keys the call names, with the bookkeeping keys r has kept. When the call
// names no labels r's own are returned as they are. A stored resource's
// bookkeeping keys are read from the store, not from r, since not every lookup
// loads labels and a label write drops whatever it is not given.
//
// projectID is the resource's project, whose own labels are accepted next to
// the global ones; 0 accepts global labels only.
func Apply(ctx context.Context, args map[string]any, projectID uint64, r label.LabeledResource) (map[string]labelTypes.LabelValue, error) {
	keys, present, err := parse(args)
	if err != nil || !present {
		return r.GetLabels(), err
	}

	if err = check(ctx, projectID, keys); err != nil {
		return nil, err
	}

	current := r.GetLabels()
	if r.LabelResourceID() > 0 {
		if current, err = stored(ctx, r); err != nil {
			return nil, toolkit.Errf("label load", err)
		}
	}

	out := make(map[string]labelTypes.LabelValue, len(keys)+len(current))
	for k, v := range current {
		if label.IsSystemKey(k) {
			out[k] = v
		}
	}
	for _, k := range keys {
		out[k] = current[k]
	}

	return out, nil
}

// Named reports whether the call names labels at all.
func Named(args map[string]any) bool {
	v, ok := args[Arg]
	if !ok || v == nil {
		return false
	}
	if s, isStr := v.(string); isStr && strings.TrimSpace(s) == "" {
		return false
	}
	return true
}

// Filter returns the label filter of a lookup that names labels, or nil.
func Filter(args map[string]any) (map[string]labelTypes.LabelValue, error) {
	keys, present, err := parse(args)
	if err != nil || !present || len(keys) == 0 {
		return nil, err
	}

	out := make(map[string]labelTypes.LabelValue, len(keys))
	for _, k := range keys {
		out[k] = labelTypes.LabelValue{}
	}

	return out, nil
}

// Keys returns the catalogue keys of labels, sorted, for a listing; nil when
// it carries none.
func Keys(labels map[string]labelTypes.LabelValue) []string {
	var out []string
	for k := range labels {
		if !label.IsSystemKey(k) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// parse reads the argument as a list of keys: a JSON array, or the array
// itself when the client sent one.
func parse(args map[string]any) (keys []string, present bool, err error) {
	raw, ok := args[Arg]
	if !ok || raw == nil {
		return nil, false, nil
	}

	var buf []byte
	switch v := raw.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return nil, false, nil
		}
		buf = []byte(v)
	default:
		if buf, err = json.Marshal(v); err != nil {
			return nil, false, err
		}
	}

	var list []string
	if err = json.Unmarshal(buf, &list); err != nil {
		return nil, false, toolkit.WithCode(
			fmt.Errorf(`labels must be a JSON array of label keys, e.g. ["gdpr"]: %w`, err),
			toolkit.CodeInvalidArgument, "",
		)
	}

	seen := make(map[string]bool, len(list))
	for _, k := range list {
		k = strings.TrimSpace(k)
		if k == "" || seen[k] {
			continue
		}
		if label.IsSystemKey(k) {
			return nil, false, toolkit.WithCode(
				fmt.Errorf("label %q is a platform bookkeeping key, which a tool cannot set", k),
				toolkit.CodeInvalidArgument, "name catalogue keys only; system_label_lookup lists them",
			)
		}
		seen[k] = true
		keys = append(keys, k)
	}

	return keys, true, nil
}

// check refuses a key that is not in the catalogue the resource sees: the
// global labels, and its project's own.
func check(ctx context.Context, projectID uint64, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	f := sysTypes.LabelDefinitionFilter{GlobalOnly: true}
	if projectID > 0 {
		f = sysTypes.LabelDefinitionFilter{ProjectID: projectID, IncludeGlobal: true}
	}
	f.Limit = 1000

	set, _, err := catalogue().Search(ctx, f)
	if err != nil {
		return toolkit.Errf("label catalogue search", err)
	}

	known := make(map[string]bool, len(set))
	avail := make([]string, 0, len(set))
	for _, d := range set {
		known[d.Key] = true
		avail = append(avail, d.Key)
	}
	sort.Strings(avail)

	for _, k := range keys {
		if known[k] {
			continue
		}
		list := "there are no labels yet"
		if len(avail) > 0 {
			list = "the labels here are: " + strings.Join(avail, ", ")
		}
		return toolkit.WithCode(
			fmt.Errorf("label %q is not in the label catalogue; %s", k, list),
			toolkit.CodeInvalidArgument,
			"pick one of those keys, or add the label with system_label_create first",
		)
	}

	return nil
}
