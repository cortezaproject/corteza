package compose

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// Resources must only be reachable through the namespace they belong to

func TestModuleReadForeignNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	m := h.makeModule(foreign, "some-module")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.notFound")).
		End()
}

func TestPageReadForeignNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearPages()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	p := h.repoMakePage(foreign, "some-page")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/page/%d", ns.ID, p.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("page.errors.notFound")).
		End()
}

func TestPageLayoutReadForeignNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearPageLayouts()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	pg := h.repoMakePage(foreign, "some-page")
	ly := h.repoMakePageLayout(foreign, pg, "some-layout")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.PageLayoutRbacResource(0, 0, 0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/page/%d/layout/%d", ns.ID, pg.ID, ly.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("page-layout.errors.notFound")).
		End()
}

func TestChartReadForeignNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearCharts()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	c := h.makeChart(foreign, "some-chart")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ChartRbacResource(0, 0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/chart/%d", ns.ID, c.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("chart.errors.notFound")).
		End()
}

// Saving a resource through another namespace's path must not move it there

func TestModuleUpdateForeignNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	m := h.makeModule(ns, "some-module")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", foreign.ID, m.ID)).
		Header("Accept", "application/json").
		JSON(`{"name":"moved"}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.notFound")).
		End()

	h.a.Equal(ns.ID, h.lookupModuleByID(m.ID).NamespaceID)
}

func TestPageUpdateForeignNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearPages()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	p := h.repoMakePage(ns, "some-page")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "update")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/page/%d", foreign.ID, p.ID)).
		Header("Accept", "application/json").
		JSON(`{"title":"moved"}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("page.errors.notFound")).
		End()

	h.a.Equal(ns.ID, h.lookupPageByID(p.ID).NamespaceID)
}

func TestPageLayoutUpdateForeignPage(t *testing.T) {
	h := newHelper(t)
	h.clearPageLayouts()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	pg := h.repoMakePage(ns, "some-page")
	other := h.repoMakePage(ns, "other-page")
	foreignPg := h.repoMakePage(foreign, "foreign-page")
	ly := h.repoMakePageLayout(ns, pg, "some-layout")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.PageLayoutRbacResource(0, 0, 0), "read")
	helpers.AllowMe(h, types.PageLayoutRbacResource(0, 0, 0), "update")

	for _, path := range []string{
		fmt.Sprintf("/namespace/%d/page/%d/layout/%d", foreign.ID, foreignPg.ID, ly.ID),
		fmt.Sprintf("/namespace/%d/page/%d/layout/%d", foreign.ID, pg.ID, ly.ID),
		fmt.Sprintf("/namespace/%d/page/%d/layout/%d", ns.ID, other.ID, ly.ID),
	} {
		h.apiInit().
			Post(path).
			Header("Accept", "application/json").
			JSON(`{"handle":"moved"}`).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("page-layout.errors.notFound")).
			End()
	}

	stored := h.lookupPageLayoutByID(ly.ID)
	h.a.Equal(ns.ID, stored.NamespaceID)
	h.a.Equal(pg.ID, stored.PageID)
}

func TestChartUpdateForeignNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearCharts()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	c := h.makeChart(ns, "some-chart")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ChartRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.ChartRbacResource(0, 0), "update")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/chart/%d", foreign.ID, c.ID)).
		Header("Accept", "application/json").
		JSON(`{"name":"moved"}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("chart.errors.notFound")).
		End()

	h.a.Equal(ns.ID, h.lookupChartByID(c.ID).NamespaceID)
}
