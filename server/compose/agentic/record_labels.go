package agentic

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// refLabelCeiling caps how many distinct references one result resolves.
//
// The dictionary is meant to be small beside the records it explains; a page of
// records that each point somewhere different is the case where it stops being
// worth its size.
const refLabelCeiling = 500

// refTarget is one referenced module and everything this result points at in it.
type refTarget struct {
	ids map[uint64]struct{}

	// labelField names the value that stands in for a referenced record, and
	// recordLabelField the one that stands in for it when labelField is itself
	// a reference.
	labelField       string
	recordLabelField string
}

// refLabels maps every record and user ID a result mentions to the label a
// person would see in its place.
//
// A Record value is stored as the target's bare ID, so a caller reading
// deck_card gets `card: "510764704641581057"` and has no way to know that is
// Lightning Bolt short of looking each one up. Resolving them here is the
// difference between one call and one call per distinct reference.
//
// The dictionary is keyed by ID rather than by field so that an ID appearing
// anywhere in the payload — including in a filter the caller wrote itself —
// resolves against it. Nothing here fails the call: an unresolvable reference
// is simply absent, which reads the same as it did before.
func refLabels(ctx context.Context, mod *cmpTypes.Module, rr cmpTypes.RecordSet) map[string]string {
	return resolveRefs(ctx, mod, rr, false).labels
}

type (
	// refView is where a referenced record or person opens for the caller
	// and, for a record, its status and the colours its option sets. Every ID
	// a lookup holds a view for is one the caller may read.
	refView struct {
		URL         string         `json:"url,omitempty"`
		Status      string         `json:"status,omitempty"`
		StatusStyle *weblink.Style `json:"statusStyle,omitempty"`
	}

	// resolvedRefs is what the record and user IDs of a result resolve to:
	// the name a person would see, and, when asked, each one's refView.
	resolvedRefs struct {
		labels map[string]string
		views  map[string]refView
	}
)

// resolveRefs is refLabels, and with withViews also a refView for every ID
// the caller may read, the way a lookup's view draws it.
func resolveRefs(ctx context.Context, mod *cmpTypes.Module, rr cmpTypes.RecordSet, withViews bool) (res resolvedRefs) {
	if mod == nil || len(rr) == 0 {
		return
	}

	var (
		byModule = map[uint64]*refTarget{}
		users    = map[uint64]struct{}{}
	)

	note := func(dst map[uint64]struct{}, raw string) {
		if id, err := strconv.ParseUint(raw, 10, 64); err == nil && id > 0 {
			dst[id] = struct{}{}
		}
	}

	for _, f := range mod.Fields {
		switch f.Kind {
		case "Record":
			refMod, err := strconv.ParseUint(f.Options.String("moduleID"), 10, 64)
			if err != nil || refMod == 0 {
				continue
			}
			t := byModule[refMod]
			if t == nil {
				t = &refTarget{ids: map[uint64]struct{}{}}
				byModule[refMod] = t
			}
			// Two fields may point at one module and name different label
			// fields; the dictionary holds one label per ID, so the first
			// choice wins and the rest read the same as the viewer fallback.
			if t.labelField == "" {
				t.labelField = f.Options.String("labelField")
				t.recordLabelField = f.Options.String("recordLabelField")
			}
			for _, r := range rr {
				for _, v := range r.Values.FilterByName(f.Name) {
					note(t.ids, v.Value)
				}
			}
		case "User":
			for _, r := range rr {
				for _, v := range r.Values.FilterByName(f.Name) {
					note(users, v.Value)
				}
			}
		}
	}

	// Every record carries these three, and they are IDs in exactly the same way
	// a Record value is.
	for _, r := range rr {
		for _, id := range []uint64{r.OwnedBy, r.CreatedBy, r.UpdatedBy} {
			if id > 0 {
				users[id] = struct{}{}
			}
		}
	}

	out := map[string]string{}
	var (
		views map[string]refView
		ns    *cmpTypes.Namespace
	)
	if withViews {
		views = map[string]refView{}
		ns, _ = cmpService.DefaultNamespace.FindByID(ctx, mod.NamespaceID)
	}
	for refMod, t := range byModule {
		addRecordLabels(ctx, out, views, ns, mod.NamespaceID, refMod, t)
	}
	addUserLabels(ctx, out, views, users)

	if len(out) > 0 {
		res.labels = out
	}
	if len(views) > 0 {
		res.views = views
	}
	return
}

// recordRefView is where a referenced record opens for the caller, by the
// link rule of its module, and its status.
func recordRefView(links recordLinker, mod *cmpTypes.Module, rec *cmpTypes.Record) refView {
	v := refView{URL: links.url(rec.ID)}
	v.Status, v.StatusStyle = cmpService.RecordStatus(mod, rec)
	return v
}

// userRefView links a person to their admin page only for a caller who may
// edit them.
func userRefView(u *sysTypes.User, canEdit bool) refView {
	if !canEdit {
		return refView{}
	}
	return refView{URL: weburl.User(u.ID)}
}

// labelFieldOf picks the field whose value stands in for a record, mirroring
// what the webapp's viewers do (CFieldRecordViewer.vue labelFieldDef): the
// named labelField when it resolves, and the module's first field otherwise.
func labelFieldOf(mod *cmpTypes.Module, named string) *cmpTypes.ModuleField {
	if mod == nil || len(mod.Fields) == 0 {
		return nil
	}
	if named != "" {
		if f := mod.Fields.FindByName(named); f != nil {
			return f
		}
	}
	return mod.Fields[0]
}

// addRecordLabels names the records of modID that t points at, and, given
// views, gives each one the caller may read its refView, ns being where they
// live.
func addRecordLabels(ctx context.Context, out map[string]string, views map[string]refView, ns *cmpTypes.Namespace, nsID, modID uint64, t *refTarget) {
	if t == nil || len(t.ids) == 0 || len(out) >= refLabelCeiling {
		return
	}

	refMod, err := cmpService.DefaultModule.FindByID(ctx, nsID, modID)
	if err != nil || refMod == nil {
		return
	}

	lf := labelFieldOf(refMod, t.labelField)
	if lf == nil {
		return
	}

	recs := findRecordsByID(ctx, nsID, modID, t.ids)
	nested := nestedLabels(ctx, nsID, lf, t.recordLabelField, recs)

	if views != nil {
		links := recordLinkerFor(ctx, ns, modID)
		for _, rec := range recs {
			views[strconv.FormatUint(rec.ID, 10)] = recordRefView(links, refMod, rec)
		}
	}

	for _, rec := range recs {
		v := rec.Values.Get(lf.Name, 0)
		if v == nil || v.Value == "" {
			continue
		}

		label := v.Value
		if l, ok := nested[v.Value]; ok {
			label = l
		}
		out[strconv.FormatUint(rec.ID, 10)] = label
	}
}

// nestedLabels resolves the second level, for when the label field is itself a
// reference and its value is another ID.
//
// Naming a record through what it points at is ordinary — an offer is known by
// its application, an application by its candidate — and both the webapp
// (CFieldRecordEditor's recordLabelField) and envoy follow the chain. Stopping
// at one level put a record ID into the dictionary whose whole purpose is to
// keep IDs out of the answer.
//
// Two levels and no further: that is as deep as the field options describe, and
// each level costs a query.
func nestedLabels(ctx context.Context, nsID uint64, lf *cmpTypes.ModuleField, named string, recs cmpTypes.RecordSet) map[string]string {
	if lf.Kind != "Record" || len(recs) == 0 {
		return nil
	}

	nestedModID, err := strconv.ParseUint(lf.Options.String("moduleID"), 10, 64)
	if err != nil || nestedModID == 0 {
		return nil
	}

	ids := map[uint64]struct{}{}
	for _, rec := range recs {
		v := rec.Values.Get(lf.Name, 0)
		if v == nil {
			continue
		}
		if id, err := strconv.ParseUint(v.Value, 10, 64); err == nil && id > 0 {
			ids[id] = struct{}{}
		}
	}
	if len(ids) == 0 {
		return nil
	}

	nestedMod, err := cmpService.DefaultModule.FindByID(ctx, nsID, nestedModID)
	if err != nil || nestedMod == nil {
		return nil
	}

	nlf := labelFieldOf(nestedMod, named)
	if nlf == nil || nlf.Kind == "Record" {
		return nil
	}

	out := map[string]string{}
	for _, rec := range findRecordsByID(ctx, nsID, nestedModID, ids) {
		if v := rec.Values.Get(nlf.Name, 0); v != nil && v.Value != "" {
			out[strconv.FormatUint(rec.ID, 10)] = v.Value
		}
	}
	return out
}

// findRecordsByID loads a specific set of records in one search.
func findRecordsByID(ctx context.Context, nsID, modID uint64, ids map[uint64]struct{}) cmpTypes.RecordSet {
	if len(ids) == 0 {
		return nil
	}

	list := make([]uint64, 0, len(ids))
	for id := range ids {
		list = append(list, id)
	}

	set, _, err := cmpService.DefaultRecord.Search(ctx, cmpTypes.RecordFilter{
		NamespaceID: nsID,
		ModuleID:    modID,
		RecordID:    list,
		Paging:      filter.Paging{Limit: uint(len(ids))},
	})
	if err != nil {
		return nil
	}
	return set
}

// addUserLabels names the people ids holds, and, given views, gives each
// one the caller may see its refView.
func addUserLabels(ctx context.Context, out map[string]string, views map[string]refView, ids map[uint64]struct{}) {
	if len(ids) == 0 || len(out) >= refLabelCeiling {
		return
	}

	ss := make([]string, 0, len(ids))
	for id := range ids {
		ss = append(ss, strconv.FormatUint(id, 10))
	}

	uu, _, err := sysService.DefaultUser.Find(ctx, sysTypes.UserFilter{
		UserID:   ss,
		AllKinds: true,
		Paging:   filter.Paging{Limit: uint(len(ss))},
	})
	if err != nil {
		return
	}

	for _, u := range uu {
		if l := userLabel(u); l != "" {
			out[strconv.FormatUint(u.ID, 10)] = l
		}
		if views != nil {
			canEdit := sysService.DefaultAccessControl != nil && sysService.DefaultAccessControl.CanUpdateUser(ctx, u)
			views[strconv.FormatUint(u.ID, 10)] = userRefView(u, canEdit)
		}
	}
}

func userLabel(u *sysTypes.User) string {
	for _, s := range []string{u.Name, u.Username, u.Handle, u.Email} {
		if s != "" {
			return s
		}
	}
	return ""
}

// dimensionRefs resolves the group keys of a report grouped by references.
//
// A breakdown by a Record field comes back keyed by the target's bare ID —
// "dimension_0": "510764704641581057" — and reading five of those as names cost
// five more calls, one per row. The dictionary is the same one a record lookup
// returns, so a caller reads both the same way. dims are the report's
// dimensions in order; dimension_<i> holds the groups of dims[i], and every
// Record or User dimension lands in the one dictionary, since IDs do not
// collide. Each group the caller may read also gets its refView, the way a
// lookup's view draws it.
func dimensionRefs(ctx context.Context, mod *cmpTypes.Module, dims []string, rows any) (res resolvedRefs) {
	if mod == nil || len(dims) == 0 {
		return
	}

	decoded := reportRows(rows)
	var (
		out   = map[string]string{}
		views = map[string]refView{}
		ns    *cmpTypes.Namespace
	)

	for i, dim := range dims {
		f := mod.Fields.FindByName(dim)
		if f == nil {
			f = systemRefField(mod, dim)
		}
		if f == nil {
			continue
		}

		ids := map[uint64]struct{}{}
		for _, raw := range dimensionValues(decoded, "dimension_"+strconv.Itoa(i)) {
			if id, err := strconv.ParseUint(raw, 10, 64); err == nil && id > 0 {
				ids[id] = struct{}{}
			}
		}
		if len(ids) == 0 {
			continue
		}

		switch f.Kind {
		case "Record":
			refMod, err := strconv.ParseUint(f.Options.String("moduleID"), 10, 64)
			if err != nil || refMod == 0 {
				continue
			}
			if ns == nil {
				ns, _ = cmpService.DefaultNamespace.FindByID(ctx, mod.NamespaceID)
			}
			addRecordLabels(ctx, out, views, ns, mod.NamespaceID, refMod, &refTarget{
				ids:              ids,
				labelField:       f.Options.String("labelField"),
				recordLabelField: f.Options.String("recordLabelField"),
			})
		case "User":
			addUserLabels(ctx, out, views, ids)
		}
	}

	if len(out) > 0 {
		res.labels = out
	}
	if len(views) > 0 {
		res.views = views
	}
	return
}

// systemRefField is a system column holding IDs, as the field that would
// hold them: the record's own ID a Record field of mod, its owner and its
// creator and updater User fields. Anything else is nil.
func systemRefField(mod *cmpTypes.Module, dim string) *cmpTypes.ModuleField {
	sf, ok := systemDimensions[strings.ToLower(strings.TrimSpace(dim))]
	if !ok {
		return nil
	}
	switch sf.Kind {
	case "Record":
		return &cmpTypes.ModuleField{Kind: "Record", Options: cmpTypes.ModuleFieldOptions{
			"moduleID": strconv.FormatUint(mod.ID, 10),
		}}
	case "User":
		return &cmpTypes.ModuleField{Kind: "User"}
	}
	return nil
}

// reportRows reads report rows back through their JSON form.
//
// The report is typed as `any` by the service and its row type is unexported,
// so the rows are read through the same form they are about to be returned in.
func reportRows(rows any) []map[string]any {
	enc, err := json.Marshal(rows)
	if err != nil {
		return nil
	}

	var decoded []map[string]any
	if err = json.Unmarshal(enc, &decoded); err != nil {
		return nil
	}
	return decoded
}

// dimensionValues pulls the non-empty string values of key out of report rows.
func dimensionValues(rows []map[string]any, key string) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if v, ok := row[key]; ok {
			if s, ok := v.(string); ok && s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}
