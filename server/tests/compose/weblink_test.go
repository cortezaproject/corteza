package compose

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/stretchr/testify/require"
)

type weblinkFixture struct {
	ns     *types.Namespace
	cases  *types.Module
	page   *types.Page
	record *types.Record
}

func (h helper) weblinkFixture() weblinkFixture {
	ctx := context.Background()
	ns := h.makeNamespace(fmt.Sprintf("links-%d", id.Next()))
	cases := h.makeModule(ns, "Case",
		&types.ModuleField{ID: id.Next(), Name: "openedAt", Kind: "DateTime"},
		&types.ModuleField{ID: id.Next(), Name: "title", Kind: "String"},
		&types.ModuleField{ID: id.Next(), Name: "caseNumber", Kind: "String"},
	)
	page := &types.Page{ID: id.Next(), NamespaceID: ns.ID, ModuleID: cases.ID, Title: "Case", CreatedAt: time.Now()}
	h.noError(store.CreateComposePage(ctx, defStore, page))

	return weblinkFixture{
		ns: ns, cases: cases, page: page,
		record: h.makeRecord(cases,
			&types.RecordValue{Name: "openedAt", Value: "2026-11-18T10:00:00Z"},
			&types.RecordValue{Name: "title", Value: "Broken invoice export"},
			&types.RecordValue{Name: "caseNumber", Value: "CASE-12"},
		),
	}
}

// weblinkReader is a user in a role of their own, granted what grant gives it.
func (h helper) weblinkReader(grant func(*sysTypes.Role)) context.Context {
	role := &sysTypes.Role{ID: id.Next(), Handle: fmt.Sprintf("links_%d", id.Next()), Name: "Links", CreatedAt: time.Now()}
	h.noError(store.CreateRole(context.Background(), defStore, role))
	helpers.UpdateRBAC(h.roleID, role.ID)
	grant(role)

	u := &sysTypes.User{ID: id.Next(), Handle: fmt.Sprintf("links_%d", id.Next()), CreatedAt: time.Now()}
	u.SetRoles(role.ID)
	return auth.SetIdentityToContext(context.Background(), u)
}

func (f weblinkFixture) links(recordID uint64) []string {
	return []string{
		weburl.ComposeRecordOnPage(f.ns.Slug, f.page.ID, recordID),
		weburl.ComposeRecord(f.ns.Slug, f.cases.ID, recordID),
	}
}

// TL;DR: a link to a record names it, by its first readable text field and
// its module, to someone who may read it, and shows nothing of it to someone
// who may not: no name, no module, the same as for a record that does not
// exist.
func TestWeblinkRecordShowsNothingToWhoMayNotReadIt(t *testing.T) {
	h := newHelper(t)
	f := h.weblinkFixture()

	readsAll := func(r *sysTypes.Role) {
		helpers.Allow(r, types.NamespaceRbacResource(0), "read")
		helpers.Allow(r, types.PageRbacResource(0, 0), "read")
		helpers.Allow(r, types.ModuleRbacResource(0, 0), "read")
		helpers.Allow(r, types.RecordRbacResource(0, 0, 0), "read")
		helpers.Allow(r, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read")
	}

	t.Run("a reader sees its name and module", func(t *testing.T) {
		a := require.New(t)
		ctx := h.weblinkReader(readsAll)
		for _, link := range f.links(f.record.ID) {
			got := weblink.Resolve(ctx, link)
			a.Equal(weblink.Preview{URL: link, Kind: "compose:record", Readable: true, Label: "Broken invoice export", Context: "Case"}, got, link)
		}
	})

	t.Run("a field the reader may not read is not its name", func(t *testing.T) {
		a := require.New(t)
		ctx := h.weblinkReader(func(r *sysTypes.Role) {
			readsAll(r)
			helpers.Deny(r, f.cases.Fields.FindByName("title").RbacResource(), "record.value.read")
		})
		got := weblink.Resolve(ctx, f.links(f.record.ID)[0])
		a.True(got.Readable)
		a.Equal("CASE-12", got.Label)
	})

	t.Run("someone who may not read it sees only that it is a record", func(t *testing.T) {
		a := require.New(t)
		ctx := h.weblinkReader(func(r *sysTypes.Role) {
			readsAll(r)
			helpers.Deny(r, types.RecordRbacResource(0, 0, 0), "read")
		})
		for _, link := range f.links(f.record.ID) {
			a.Equal(weblink.Preview{URL: link, Kind: "compose:record"}, weblink.Resolve(ctx, link), link)
		}
	})

	t.Run("a record that does not exist looks the same", func(t *testing.T) {
		a := require.New(t)
		ctx := h.weblinkReader(readsAll)
		for _, link := range f.links(id.Next()) {
			a.Equal(weblink.Preview{URL: link, Kind: "compose:record"}, weblink.Resolve(ctx, link), link)
		}
	})

	t.Run("nobody signed in learns nothing", func(t *testing.T) {
		a := require.New(t)
		link := f.links(f.record.ID)[0]
		a.Equal(weblink.Preview{URL: link, Kind: "compose:record"}, weblink.Resolve(context.Background(), link))
	})
}

// TL;DR: links to a namespace, a page and a module name them, the page and
// module with their namespace; anything else is not an @Human link.
func TestWeblinkComposeKinds(t *testing.T) {
	h := newHelper(t)
	f := h.weblinkFixture()
	ctx := h.weblinkReader(func(r *sysTypes.Role) {
		helpers.Allow(r, types.NamespaceRbacResource(0), "read")
		helpers.Allow(r, types.PageRbacResource(0, 0), "read")
		helpers.Allow(r, types.ModuleRbacResource(0, 0), "read")
	})

	for link, want := range map[string]weblink.Preview{
		weburl.ComposeNamespace(f.ns.Slug):              {Kind: "compose:namespace", Readable: true, Label: f.ns.Name},
		weburl.ComposePage(f.ns.Slug, f.page.ID):        {Kind: "compose:page", Readable: true, Label: "Case", Context: f.ns.Name},
		weburl.ComposeModuleEdit(f.ns.Slug, f.cases.ID): {Kind: "compose:module", Readable: true, Label: "Case", Context: f.ns.Name},
		"https://example.com/compose/elsewhere":         {},
	} {
		want.URL = link
		h.a.Equal(want, weblink.Resolve(ctx, link), link)
	}
}
