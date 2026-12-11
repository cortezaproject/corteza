package compose

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	systemService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

func (h helper) searchNames(query string, kinds ...string) (names []string) {
	out, err := systemService.DefaultSearch.Find(h.secCtx(), query, kinds, 50)
	h.noError(err)
	h.a.Empty(out.Failed)
	for _, hit := range out.Set {
		names = append(names, hit.Kind+":"+hit.Name+"@"+hit.Link)
	}
	return
}

func (h helper) allowSearchEverywhere() {
	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search", "pages.search", "charts.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.ChartRbacResource(0, 0), "read")
}

func TestSearchFindsModulesPagesAndChartsInAnyNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearModules()
	h.clearPages()
	h.clearCharts()
	h.allowSearchEverywhere()

	// more namespaces than a search once looked inside, the match in the last
	var last *types.Namespace
	for i := 0; i < 30; i++ {
		last = h.makeNamespace(fmt.Sprintf("crowd-%02d-%s", i, rs()))
		h.makeModule(last, "Bystander "+rs())
	}

	mod := h.makeModule(last, "Kestrel module")
	page := h.repoMakePage(last, "Kestrel page")
	chart := h.makeChart(last, "kestrel_chart")

	h.a.ElementsMatch([]string{
		fmt.Sprintf("module:Kestrel module@/compose/namespace/%s/admin/modules/%d/edit", last.Slug, mod.ID),
		fmt.Sprintf("page:Kestrel page@/compose/namespace/%s/pages/%d", last.Slug, page.ID),
		fmt.Sprintf("chart:kestrel_chart@/compose/namespace/%s/admin/charts/%d/edit", last.Slug, chart.ID),
	}, h.searchNames("kestrel", "module", "page", "chart"))
}

func TestSearchLeavesOutWhatItsNamespaceKeepsBack(t *testing.T) {
	h := newHelper(t)
	h.clearModules()
	h.clearPages()
	h.clearCharts()
	h.allowSearchEverywhere()

	open := h.makeNamespace("open-" + rs())
	unread := h.makeNamespace("unread-" + rs())
	unsearched := h.makeNamespace("unsearched-" + rs())
	gone := h.makeNamespace("gone-" + rs())

	for _, ns := range []*types.Namespace{open, unread, unsearched, gone} {
		h.makeModule(ns, "Kestrel in "+ns.Slug)
		h.repoMakePage(ns, "Kestrel in "+ns.Slug)
		h.makeChart(ns, "kestrel_in_"+ns.Slug)
	}

	// a record page has no address of its own
	recordPage := h.repoMakePage(open, "Kestrel record page")
	recordPage.ModuleID = id.Next()
	h.noError(store.UpdateComposePage(context.Background(), service.DefaultStore, recordPage))

	hidden := h.makeModule(open, "Kestrel hidden")
	helpers.DenyMe(h, hidden.RbacResource(), "read")

	helpers.DenyMe(h, unread.RbacResource(), "read")
	helpers.DenyMe(h, unsearched.RbacResource(), "modules.search", "pages.search", "charts.search")
	now := time.Now()
	gone.DeletedAt = &now
	h.noError(store.UpdateComposeNamespace(context.Background(), service.DefaultStore, gone))

	found := h.searchNames("kestrel", "module", "page", "chart")
	h.a.Len(found, 3)
	for _, name := range found {
		h.a.Contains(name, open.Slug)
		h.a.NotContains(name, "hidden")
		h.a.NotContains(name, "record page")
	}
}

// A project's own namespace opens in the project; a page found by its
// description shows the words that matched.
func TestSearchLinksAProjectNamespaceIntoItsProjectAndShowsWhyAPageMatched(t *testing.T) {
	h := newHelper(t)
	h.clearPages()
	h.allowSearchEverywhere()

	word := "Whinchat" + rs()
	loose := h.makeNamespace(word + "-loose")
	project := &sysTypes.Project{ID: id.Next(), Handle: "whinchat_" + rs(), Status: sysTypes.ProjectStatusDraft, CreatedAt: time.Now()}
	h.noError(store.CreateProject(context.Background(), service.DefaultStore, project))
	owned := h.makeNamespace(word + "-owned")
	owned.ProjectID = project.ID
	h.noError(store.UpdateComposeNamespace(context.Background(), service.DefaultStore, owned))

	h.a.ElementsMatch([]string{
		fmt.Sprintf("namespace:%s@/compose/namespace/%s", loose.Name, loose.Slug),
		fmt.Sprintf("namespace:%s@/projects/%d/build", owned.Name, owned.ProjectID),
	}, h.searchNames(word, "namespace"))

	named := h.repoMakePage(loose, word+" page")
	named.Description = "The " + word + " page itself"
	h.noError(store.UpdateComposePage(context.Background(), service.DefaultStore, named))
	described := h.repoMakePage(loose, "Plain "+rs())
	described.Description = "Where the " + word + " counts are entered each morning"
	h.noError(store.UpdateComposePage(context.Background(), service.DefaultStore, described))

	out, err := systemService.DefaultSearch.Find(h.secCtx(), word, []string{"page"}, 50)
	h.noError(err)
	subs := map[string]string{}
	for _, hit := range out.Set {
		subs[hit.Name] = hit.Sub
	}
	h.a.Equal(map[string]string{
		named.Title:     "",
		described.Title: described.Description,
	}, subs)
}
