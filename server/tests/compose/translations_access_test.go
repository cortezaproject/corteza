package compose

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/cortezaproject/corteza/server/compose/service"
	"github.com/cortezaproject/corteza/server/compose/types"
	"github.com/cortezaproject/corteza/server/store"
	systemTypes "github.com/cortezaproject/corteza/server/system/types"
	"github.com/cortezaproject/corteza/server/tests/helpers"
)

func (h helper) translationsOf(resource string) systemTypes.ResourceTranslationSet {
	set, _, err := store.SearchResourceTranslations(context.Background(), service.DefaultStore, systemTypes.ResourceTranslationFilter{Resource: resource})
	h.noError(err)
	return set
}

// Translations can be changed by users that can update the translated resource

func TestModuleTranslationsUpdateForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	helpers.DenyMe(h, types.ModuleRbacResource(0, 0), "update")

	h.apiInit().
		Patch(fmt.Sprintf("/namespace/%d/module/%d/translation", ns.ID, m.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"translations":[{"resource":"%s","lang":"en","key":"name","message":"defaced"}]}`, m.ResourceTranslation())).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.notAllowedToUpdate")).
		End()

	h.a.Empty(h.translationsOf(m.ResourceTranslation()))
}

// Translations sent to one resource must not change another one
func TestModuleTranslationsUpdateForeignResource(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	ns := h.makeNamespace("some-namespace")
	mine := h.makeModule(ns, "my-module")
	foreign := h.makeModule(h.makeNamespace("foreign-namespace"), "foreign-module")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	h.apiInit().
		Patch(fmt.Sprintf("/namespace/%d/module/%d/translation", ns.ID, mine.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"translations":[{"resource":"%s","lang":"en","key":"name","message":"defaced"}]}`, foreign.ResourceTranslation())).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("translated resource")).
		End()

	h.a.Empty(h.translationsOf(foreign.ResourceTranslation()))
}

func TestPageTranslationsUpdateForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearPages()

	ns := h.makeNamespace("some-namespace")
	p := h.repoMakePage(ns, "some-page")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read")
	helpers.DenyMe(h, types.PageRbacResource(0, 0), "update")

	h.apiInit().
		Patch(fmt.Sprintf("/namespace/%d/page/%d/translation", ns.ID, p.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"translations":[{"resource":"%s","lang":"en","key":"title","message":"defaced"}]}`, p.ResourceTranslation())).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("page.errors.notAllowedToUpdate")).
		End()

	h.a.Empty(h.translationsOf(p.ResourceTranslation()))
}

// The namespace endpoint is guarded the same way
func TestNamespaceTranslationsUpdateForbidden(t *testing.T) {
	h := newHelper(t)

	ns := h.makeNamespace("translations-ns-" + rs())

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.DenyMe(h, types.NamespaceRbacResource(0), "update")

	h.apiInit().
		Patch(fmt.Sprintf("/namespace/%d/translation", ns.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"translations":[{"resource":"%s","lang":"en","key":"name","message":"defaced"}]}`, ns.ResourceTranslation())).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("namespace.errors.notAllowedToUpdate")).
		End()

	h.a.Empty(h.translationsOf(ns.ResourceTranslation()))
}

// Users that can update the module can change its translations
func TestModuleTranslationsUpdate(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	ns := h.makeNamespace("translations-ns-" + rs())
	m := h.makeModule(ns, "some-module")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")

	h.apiInit().
		Patch(fmt.Sprintf("/namespace/%d/module/%d/translation", ns.ID, m.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"translations":[{"resource":"%s","lang":"und","key":"name","message":"translated"}]}`, m.ResourceTranslation())).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.a.NotEmpty(h.translationsOf(m.ResourceTranslation()))
}

// The translation manager permission works without update rights on the module
func TestModuleTranslationsUpdateWithManage(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	ns := h.makeNamespace("translations-ns-" + rs())
	m := h.makeModule(ns, "some-module")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	helpers.DenyMe(h, types.ModuleRbacResource(0, 0), "update")
	helpers.AllowMe(h, types.ComponentRbacResource(), "resource-translations.manage")

	h.apiInit().
		Patch(fmt.Sprintf("/namespace/%d/module/%d/translation", ns.ID, m.ID)).
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"translations":[{"resource":"%s","lang":"en","key":"name","message":"translated"}]}`, m.ResourceTranslation())).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.a.NotEmpty(h.translationsOf(m.ResourceTranslation()))
}

// Translations can be listed by users that can read the translated resource

func TestTranslationsListNeedsRead(t *testing.T) {
	h := newHelper(t)
	h.clearPageLayouts()
	h.clearPages()
	h.clearCharts()
	h.clearModules()

	ns := h.makeNamespace("translations-ns-" + rs())
	m := h.makeModule(ns, "some-module")
	pg := h.repoMakePage(ns, "some-page")
	ly := h.repoMakePageLayout(ns, pg, "some-layout")
	c := h.makeChart(ns, "some-chart")

	cases := []struct {
		name     string
		path     string
		resource string
		denied   string
	}{
		{"namespace", fmt.Sprintf("/namespace/%d/translation", ns.ID), types.NamespaceRbacResource(0), "namespace.errors.notAllowedToRead"},
		{"module", fmt.Sprintf("/namespace/%d/module/%d/translation", ns.ID, m.ID), types.ModuleRbacResource(0, 0), "module.errors.notAllowedToRead"},
		{"page", fmt.Sprintf("/namespace/%d/page/%d/translation", ns.ID, pg.ID), types.PageRbacResource(0, 0), "page.errors.notAllowedToRead"},
		{"page layout", fmt.Sprintf("/namespace/%d/page/%d/layout/%d/translation", ns.ID, pg.ID, ly.ID), types.PageLayoutRbacResource(0, 0, 0), "page-layout.errors.notAllowedToRead"},
		{"chart", fmt.Sprintf("/namespace/%d/chart/%d/translation", ns.ID, c.ID), types.ChartRbacResource(0, 0), "chart.errors.notAllowedToRead"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHelper(t)
			if tc.resource != types.NamespaceRbacResource(0) {
				helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
			}

			h.apiInit().
				Get(tc.path).
				Header("Accept", "application/json").
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertError(tc.denied)).
				End()

			helpers.AllowMe(h, tc.resource, "read")

			h.apiInit().
				Get(tc.path).
				Header("Accept", "application/json").
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertNoErrors).
				End()
		})
	}
}
