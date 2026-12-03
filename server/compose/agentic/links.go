package agentic

import (
	"context"
	"strconv"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/weburl"
)

// Links a single-item result carries, so a caller that has just changed
// something can say where to go and look at it.
//
// A link is a convenience and never a reason to fail: every builder here
// returns "" rather than an error when it cannot resolve what it needs, and
// toolkit.JSONResultWith drops an empty value instead of emitting a blank key.
// The alternative is a write that succeeded reported as a failure because a
// slug lookup did not.

// nsURLPart is what goes in the :slug segment of every compose route.
//
// The webapp resolves that segment by slug OR by namespaceID
// (lib/vue/src/stores/useNamespaceStore.js getByUrlPart), and a slug is
// optional on a namespace — plenty of real ones have none. Falling back to the
// ID is what keeps those linkable at all; keying on the slug alone silently
// produced no link for them.
func nsURLPart(ctx context.Context, nsID uint64) string {
	ns, err := cmpService.DefaultNamespace.FindByID(ctx, nsID)
	if err != nil {
		return ""
	}
	return urlPartOf(ns)
}

// urlPartOf is the part of a link that names ns; "" for none.
func urlPartOf(ns *cmpTypes.Namespace) string {
	if ns == nil {
		return ""
	}
	if ns.Slug != "" {
		return ns.Slug
	}
	return strconv.FormatUint(ns.ID, 10)
}

func namespaceLinks(ns *cmpTypes.Namespace) map[string]string {
	if ns == nil {
		return nil
	}
	part := ns.Slug
	if part == "" {
		part = strconv.FormatUint(ns.ID, 10)
	}
	return map[string]string{
		"url":     weburl.ComposeNamespace(part),
		"editUrl": weburl.ComposeNamespaceEdit(part),
	}
}

// pageLinks points at the page as a user sees it, and at the builder, which is
// where its blocks are arranged.
func pageLinks(ctx context.Context, pg *cmpTypes.Page) map[string]string {
	if pg == nil {
		return nil
	}
	slug := nsURLPart(ctx, pg.NamespaceID)
	return map[string]string{
		"url":     weburl.ComposePage(slug, pg.ID),
		"editUrl": weburl.ComposePageBuilder(slug, pg.ID),
	}
}

// layoutLinks point at the builder too: a layout has no screen of its own, it
// is what the builder edits.
func layoutLinks(ctx context.Context, layout *cmpTypes.PageLayout) map[string]string {
	if layout == nil {
		return nil
	}
	return map[string]string{"url": weburl.ComposePageBuilder(nsURLPart(ctx, layout.NamespaceID), layout.PageID)}
}

func moduleLinks(ctx context.Context, mod *cmpTypes.Module) map[string]string {
	if mod == nil {
		return nil
	}
	return map[string]string{"url": weburl.ComposeModuleEdit(nsURLPart(ctx, mod.NamespaceID), mod.ID)}
}

// chartLinks is the chart's editor, for a caller who can manage the
// namespace: the admin panel turns anyone else away.
func chartLinks(ctx context.Context, chart *cmpTypes.Chart) map[string]string {
	if chart == nil {
		return nil
	}
	ns, err := cmpService.DefaultNamespace.FindByID(ctx, chart.NamespaceID)
	if err != nil || ns == nil {
		return nil
	}
	if cmpService.DefaultAccessControl == nil || !cmpService.DefaultAccessControl.CanManageNamespace(ctx, ns) {
		return nil
	}
	return map[string]string{"url": weburl.ComposeChartEdit(urlPartOf(ns), chart.ID)}
}

// recordLinks is where rec opens for the caller, under "url"; nil when the
// caller can open it nowhere.
func recordLinks(ctx context.Context, rec *cmpTypes.Record) map[string]string {
	if rec == nil {
		return nil
	}
	ns, _ := cmpService.DefaultNamespace.FindByID(ctx, rec.NamespaceID)
	if url := recordLinkerFor(ctx, ns, rec.ModuleID).url(rec.ID); url != "" {
		return map[string]string{"url": url}
	}
	return nil
}

// recordLinker is where a module's records open for the caller: on the
// module's record page, the screen the people who use the application see,
// when the caller can read one; in the module admin view when the caller can
// manage the namespace, since the admin panel turns anyone else away; nowhere
// otherwise.
type recordLinker struct {
	slug     string
	moduleID uint64
	pageID   uint64
	manage   bool
}

// recordLinkerFor resolves the record page and the manage right once, for
// every record of moduleID in ns.
func recordLinkerFor(ctx context.Context, ns *cmpTypes.Namespace, moduleID uint64) recordLinker {
	l := recordLinker{slug: urlPartOf(ns), moduleID: moduleID}
	if ns == nil || l.slug == "" || moduleID == 0 {
		return l
	}
	l.pageID = recordPageID(ctx, ns.ID, moduleID)
	l.manage = cmpService.DefaultAccessControl != nil && cmpService.DefaultAccessControl.CanManageNamespace(ctx, ns)
	return l
}

// url is where the record opens; "" when the caller can open it nowhere.
func (l recordLinker) url(recordID uint64) string {
	switch {
	case l.pageID != 0:
		return weburl.ComposeRecordOnPage(l.slug, l.pageID, recordID)
	case l.manage:
		return weburl.ComposeRecord(l.slug, l.moduleID, recordID)
	}
	return ""
}

// urls links each record of set it can, by record ID; nil when none.
func (l recordLinker) urls(set cmpTypes.RecordSet) map[string]string {
	var out map[string]string
	for _, rec := range set {
		if url := l.url(rec.ID); url != "" {
			if out == nil {
				out = make(map[string]string, len(set))
			}
			out[strconv.FormatUint(rec.ID, 10)] = url
		}
	}
	return out
}

// list is the module's records in the admin view, for a caller who can
// manage the namespace; "" otherwise.
func (l recordLinker) list() string {
	if !l.manage {
		return ""
	}
	return weburl.ComposeModuleRecords(l.slug, l.moduleID)
}

// recordPageID is the module's record page as the caller may read it, 0 when
// there is none.
func recordPageID(ctx context.Context, nsID, moduleID uint64) uint64 {
	if cmpService.DefaultPage == nil || moduleID == 0 {
		return 0
	}
	pp, _, err := cmpService.DefaultPage.Find(ctx, cmpTypes.PageFilter{NamespaceID: nsID, ModuleID: moduleID})
	if err != nil {
		return 0
	}
	for _, p := range pp {
		if p.ModuleID == moduleID {
			return p.ID
		}
	}
	return 0
}

// withNote adds a note beside a result's links. Empty means there is nothing to
// say, and a blank key would read as "there is a note and it says nothing".
func withNote(extra map[string]string, note string) map[string]string {
	if note == "" {
		return extra
	}
	if extra == nil {
		extra = make(map[string]string, 1)
	}
	extra["note"] = note
	return extra
}
