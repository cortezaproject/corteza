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

// nsOf is the namespace nsID names, nil when the caller cannot read it.
func nsOf(ctx context.Context, nsID uint64) *cmpTypes.Namespace {
	ns, err := cmpService.DefaultNamespace.FindByID(ctx, nsID)
	if err != nil {
		return nil
	}
	return ns
}

// urlPartOf is what goes in the :slug segment of every compose route; "" for
// no namespace.
//
// The webapp resolves that segment by slug OR by namespaceID
// (lib/vue/src/stores/useNamespaceStore.js getByUrlPart), and a slug is
// optional on a namespace — plenty of real ones have none. Falling back to the
// ID is what keeps those linkable at all.
func urlPartOf(ns *cmpTypes.Namespace) string {
	if ns == nil {
		return ""
	}
	if ns.Slug != "" {
		return ns.Slug
	}
	return strconv.FormatUint(ns.ID, 10)
}

// canManage is whether the caller may open ns's admin panel, which turns
// anyone without the namespace's manage op away.
func canManage(ctx context.Context, ns *cmpTypes.Namespace) bool {
	return ns != nil && cmpService.DefaultAccessControl != nil && cmpService.DefaultAccessControl.CanManageNamespace(ctx, ns)
}

func namespaceLinks(ctx context.Context, ns *cmpTypes.Namespace) map[string]string {
	canUpdate := ns != nil && cmpService.DefaultAccessControl != nil && cmpService.DefaultAccessControl.CanUpdateNamespace(ctx, ns)
	return namespaceLinksFor(ns, canUpdate)
}

// namespaceLinksFor is the namespace's pages, and its editor for a caller who
// can update it, the right the webapp shows its Edit button for.
func namespaceLinksFor(ns *cmpTypes.Namespace, canUpdate bool) map[string]string {
	if ns == nil {
		return nil
	}
	part := urlPartOf(ns)
	links := map[string]string{"url": weburl.ComposeNamespace(part)}
	if canUpdate {
		links["editUrl"] = weburl.ComposeNamespaceEdit(part)
	}
	return links
}

func pageLinks(ctx context.Context, pg *cmpTypes.Page) map[string]string {
	if pg == nil {
		return nil
	}
	ns := nsOf(ctx, pg.NamespaceID)
	return pageLinksFor(urlPartOf(ns), pg, canManage(ctx, ns))
}

// pageLinksFor points at the page as a user sees it, and, for a caller who can
// manage the namespace, at the builder, where its blocks are arranged.
func pageLinksFor(part string, pg *cmpTypes.Page, manage bool) map[string]string {
	if pg == nil {
		return nil
	}
	links := map[string]string{"url": weburl.ComposePage(part, pg.ID)}
	if manage {
		links["editUrl"] = weburl.ComposePageBuilder(part, pg.ID)
	}
	return links
}

func layoutLinks(ctx context.Context, layout *cmpTypes.PageLayout) map[string]string {
	if layout == nil {
		return nil
	}
	ns := nsOf(ctx, layout.NamespaceID)
	return layoutLinksFor(urlPartOf(ns), layout, canManage(ctx, ns))
}

// layoutLinksFor is the builder, for a caller who can manage the namespace: a
// layout has no screen of its own, it is what the builder edits.
func layoutLinksFor(part string, layout *cmpTypes.PageLayout, manage bool) map[string]string {
	if layout == nil || !manage {
		return nil
	}
	return map[string]string{"url": weburl.ComposePageBuilder(part, layout.PageID)}
}

func moduleLinks(ctx context.Context, mod *cmpTypes.Module) map[string]string {
	if mod == nil {
		return nil
	}
	ns := nsOf(ctx, mod.NamespaceID)
	return moduleLinksFor(urlPartOf(ns), mod, canManage(ctx, ns))
}

// moduleLinksFor is the module's field editor, for a caller who can manage the
// namespace.
func moduleLinksFor(part string, mod *cmpTypes.Module, manage bool) map[string]string {
	if mod == nil || !manage {
		return nil
	}
	return map[string]string{"url": weburl.ComposeModuleEdit(part, mod.ID)}
}

// chartLinks is the chart's editor, for a caller who can manage the
// namespace: the admin panel turns anyone else away.
func chartLinks(ctx context.Context, chart *cmpTypes.Chart) map[string]string {
	if chart == nil {
		return nil
	}
	ns := nsOf(ctx, chart.NamespaceID)
	if !canManage(ctx, ns) {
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
	l.manage = canManage(ctx, ns)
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
