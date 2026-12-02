package agentic

import (
	"strings"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
)

// A slug is optional on a namespace and plenty of real ones have none. The
// webapp resolves the :slug segment by slug OR by namespaceID
// (lib/vue/src/stores/useNamespaceStore.js getByUrlPart), so the ID is a valid
// url part — and keying on the slug alone returned no link at all for those
// namespaces, which is how this went unnoticed.
func TestNamespaceLinksFallBackToTheIDWhenThereIsNoSlug(t *testing.T) {
	links := namespaceLinks(&cmpTypes.Namespace{ID: 509895166871863297, Slug: ""})

	for key, want := range map[string]string{
		"url":     "/compose/namespace/509895166871863297",
		"editUrl": "/compose/namespaces/edit/509895166871863297",
	} {
		if got := links[key]; !strings.HasSuffix(got, want) {
			t.Errorf("%s is %q, want it to end in %q", key, got, want)
		}
	}
}

func TestNamespaceLinksPreferTheSlug(t *testing.T) {
	links := namespaceLinks(&cmpTypes.Namespace{ID: 509895166871863297, Slug: "crm"})

	if got := links["url"]; !strings.HasSuffix(got, "/compose/namespace/crm") {
		t.Errorf("url is %q, want it to end in /compose/namespace/crm", got)
	}
}

// A link is a convenience: a nil resource produces no links rather than a panic
// or a link to a list, which would read as "here is the thing" and show
// something else.
func TestLinksOfNothingAreNothing(t *testing.T) {
	if links := namespaceLinks(nil); links != nil {
		t.Errorf("got %v, want no links", links)
	}
}

// A record opens where the application's own users see it: on the module's
// record page. The module admin view is only for a caller who can manage the
// namespace, since the admin panel turns anyone else away; with neither there
// is no link, and no list link either.
func TestRecordLinkerPrefersTheRecordPageAndKeepsAdminToManagers(t *testing.T) {
	page := recordLinker{slug: "crm", moduleID: 12, pageID: 56, manage: true}
	if got := page.url(34); !strings.HasSuffix(got, "/compose/namespace/crm/pages/56/records/34") {
		t.Errorf("url is %q, want the record page", got)
	}

	admin := recordLinker{slug: "crm", moduleID: 12, manage: true}
	if got := admin.url(34); !strings.HasSuffix(got, "/compose/namespace/crm/admin/modules/12/records/34") {
		t.Errorf("url is %q, want the module admin view", got)
	}
	if got := admin.list(); !strings.HasSuffix(got, "/compose/namespace/crm/admin/modules/12/records") {
		t.Errorf("list is %q, want the module's admin records", got)
	}

	none := recordLinker{slug: "crm", moduleID: 12}
	if got := none.url(34); got != "" {
		t.Errorf("url is %q, want none for a caller with no record page and no manage", got)
	}
	if got := none.list(); got != "" {
		t.Errorf("list is %q, want none for a caller who cannot manage the namespace", got)
	}
	if got := none.urls(cmpTypes.RecordSet{{ID: 34}}); got != nil {
		t.Errorf("urls are %v, want nil", got)
	}

	onPage := recordLinker{slug: "crm", moduleID: 12, pageID: 56}
	if got := onPage.list(); got != "" {
		t.Errorf("list is %q, want none: a record page is no reason to open the admin list", got)
	}
}
