package compose

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
)

const importProduction = `
namespace:
  crm:
    name: CRM
    enabled: true
    modules:
      deal:
        name: Deal
        fields:
          title: { label: Title }
          old_stage: { label: Old stage }
      legacy_notes:
        name: Legacy notes
        fields:
          body: { label: Body }
    pages:
      deals: { title: Deals }
      old_page: { title: Old page }
`

const importRelease = `
namespace:
  crm:
    name: CRM
    enabled: true
    modules:
      deal:
        name: Deal from staging
        fields:
          title: { label: Title }
      invoice:
        name: Invoice
        fields:
          total: { label: Total }
    pages:
      deals: { title: Deals }
`

const importWithAgentBlock = `
namespace:
  crm:
    name: CRM
    enabled: true
    pages:
      desk:
        title: Desk
        blocks:
          - title: Ask
            kind: AgentChat
            options:
              defaultAgentID: no_such_agent
`

type importReview struct {
	Exists      bool
	NamespaceID uint64 `json:"namespaceID,string"`
	Creates     []string
	Updates     []string
	Leftovers   []string
	Unresolved  []string
}

func importArchive(t *testing.T, h helper, doc string) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, err := w.Create("namespace.yaml")
	h.noError(err)
	_, err = f.Write([]byte(doc))
	h.noError(err)
	h.noError(w.Close())
	return buf.Bytes()
}

// importPost posts a form to an import session and returns the response and
// the error message it carries
func importPost(t *testing.T, h helper, path string, form map[string]string, out any) string {
	req := h.apiInit().Post(path).Header("Accept", "application/json")
	for k, v := range form {
		req = req.FormData(k, v)
	}
	rsp := req.Expect(t).End()
	defer rsp.Response.Body.Close()
	bb, err := io.ReadAll(rsp.Response.Body)
	h.noError(err)

	var aux struct {
		Error    struct{ Message string }
		Response json.RawMessage
	}
	h.noError(json.Unmarshal(bb, &aux))
	if aux.Error.Message == "" && out != nil {
		h.noError(json.Unmarshal(aux.Response, out))
	}
	return aux.Error.Message
}

func importCheck(t *testing.T, h helper, sessionID uint64, slug string) (r importReview, msg string) {
	msg = importPost(t, h, fmt.Sprintf("/namespace/import/%d/check", sessionID), map[string]string{"name": "CRM", "slug": slug}, &r)
	return
}

func importRun(t *testing.T, h helper, sessionID uint64, slug string, flags ...string) string {
	form := map[string]string{"name": "CRM", "slug": slug}
	for _, f := range flags {
		form[f] = "true"
	}
	return importPost(t, h, fmt.Sprintf("/namespace/import/%d", sessionID), form, nil)
}

func importHeld(ctx context.Context, h helper, s store.Storer, slug string) (ns *types.Namespace, held []string) {
	ns, mm, pp, _, _, err := fetchEntireNamespace(ctx, s, slug)
	h.noError(err)
	for _, m := range mm {
		held = append(held, "module "+m.Handle)
		ff, _, err := store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{m.ID}})
		h.noError(err)
		for _, f := range ff {
			held = append(held, "field "+m.Handle+"."+f.Name)
		}
	}
	for _, p := range pp {
		held = append(held, "page "+p.Handle)
	}
	return
}

func importSetup(t *testing.T) (context.Context, helper, store.Storer) {
	ctx, h, s := setup(t)
	grantImportExport(h)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "update")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "delete")

	h.a.Empty(importRun(t, h, namespaceImportInitSafe(t, h, importArchive(t, h, importProduction)), "crm"))
	return ctx, h, s
}

var (
	importAllOfProduction = []string{
		"module deal", "field deal.title", "field deal.old_stage",
		"module legacy_notes", "field legacy_notes.body",
		"page deals", "page old_page",
	}
)

func Test_namespace_import_review_writes_nothing(t *testing.T) {
	ctx, h, s := importSetup(t)
	defer cleanup(t)

	before, _ := importHeld(ctx, h, s, "crm")
	sessionID := namespaceImportInitSafe(t, h, importArchive(t, h, importRelease))

	r, msg := importCheck(t, h, sessionID, "crm")
	h.a.Empty(msg)
	h.a.True(r.Exists)
	h.a.Equal(before.ID, r.NamespaceID)
	h.a.Equal([]string{"module crm/invoice"}, r.Creates)
	h.a.Equal([]string{"module crm/deal", "page crm/deals"}, r.Updates)
	h.a.ElementsMatch([]string{"field crm/deal.old_stage", "module crm/legacy_notes", "page crm/old_page"}, r.Leftovers)
	h.a.Empty(r.Unresolved)

	ns, held := importHeld(ctx, h, s, "crm")
	h.a.Equal(before.ID, ns.ID)
	h.a.ElementsMatch(importAllOfProduction, held)

	// Under a slug nothing here has, the same session makes a namespace
	r, msg = importCheck(t, h, sessionID, "crm_copy")
	h.a.Empty(msg)
	h.a.False(r.Exists)
	h.a.Equal([]string{"module crm_copy/deal", "module crm_copy/invoice", "page crm_copy/deals"}, r.Creates)
	h.a.Empty(r.Updates)
	h.a.Empty(r.Leftovers)
	_, err := store.LookupComposeNamespaceBySlug(ctx, s, "crm_copy")
	h.a.ErrorIs(err, store.ErrNotFound)

	// And back: a review leaves the session as it found it
	again, msg := importCheck(t, h, sessionID, "crm")
	h.a.Empty(msg)
	h.a.Equal([]string{"module crm/deal", "page crm/deals"}, again.Updates)
	h.a.Empty(importRun(t, h, sessionID, "crm", "update"))
	mod, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, s, before.ID, "deal")
	h.noError(err)
	h.a.Equal("Deal from staging", mod.Name)
}

func Test_namespace_import_updates_only_when_asked(t *testing.T) {
	ctx, h, s := importSetup(t)
	defer cleanup(t)

	before, _ := importHeld(ctx, h, s, "crm")
	sessionID := namespaceImportInitSafe(t, h, importArchive(t, h, importRelease))

	h.a.Contains(importRun(t, h, sessionID, "crm"), "handleNotUnique")
	_, held := importHeld(ctx, h, s, "crm")
	h.a.ElementsMatch(importAllOfProduction, held)

	// The refusal used up the session; a reviewed one updates in place
	sessionID = namespaceImportInitSafe(t, h, importArchive(t, h, importRelease))
	_, msg := importCheck(t, h, sessionID, "crm")
	h.a.Empty(msg)
	h.a.Empty(importRun(t, h, sessionID, "crm", "update"))

	ns, held := importHeld(ctx, h, s, "crm")
	h.a.Equal(before.ID, ns.ID)
	h.a.ElementsMatch(append([]string{"module invoice", "field invoice.total"}, importAllOfProduction...), held)

	mod, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, s, ns.ID, "deal")
	h.noError(err)
	h.a.Equal("Deal from staging", mod.Name)
}

func Test_namespace_import_prunes_what_the_file_left_out(t *testing.T) {
	ctx, h, s := importSetup(t)
	defer cleanup(t)

	sessionID := namespaceImportInitSafe(t, h, importArchive(t, h, importRelease))
	h.a.Empty(importRun(t, h, sessionID, "crm", "update", "prune"))

	_, held := importHeld(ctx, h, s, "crm")
	h.a.ElementsMatch([]string{
		"module deal", "field deal.title",
		"module invoice", "field invoice.total",
		"page deals",
	}, held)
}

func Test_namespace_import_update_needs_its_permissions(t *testing.T) {
	ctx, h, s := importSetup(t)
	defer cleanup(t)

	helpers.DenyMe(h, types.NamespaceRbacResource(0), "delete")
	sessionID := namespaceImportInitSafe(t, h, importArchive(t, h, importRelease))
	h.a.Contains(importRun(t, h, sessionID, "crm", "update", "prune"), "notAllowedToDelete")

	helpers.DenyMe(h, types.NamespaceRbacResource(0), "update")
	sessionID = namespaceImportInitSafe(t, h, importArchive(t, h, importRelease))
	_, msg := importCheck(t, h, sessionID, "crm")
	h.a.Contains(msg, "notAllowedToUpdate")
	h.a.Contains(importRun(t, h, sessionID, "crm", "update"), "notAllowedToUpdate")

	_, held := importHeld(ctx, h, s, "crm")
	h.a.ElementsMatch(importAllOfProduction, held)
}

func Test_namespace_import_leaves_a_projects_namespace_alone(t *testing.T) {
	ctx, h, s := importSetup(t)
	defer cleanup(t)

	ns, _ := importHeld(ctx, h, s, "crm")
	ns.ProjectID = 77
	h.noError(store.UpdateComposeNamespace(ctx, s, ns))

	sessionID := namespaceImportInitSafe(t, h, importArchive(t, h, importRelease))
	_, msg := importCheck(t, h, sessionID, "crm")
	h.a.Contains(msg, "importIntoProject")
	h.a.Contains(importRun(t, h, sessionID, "crm", "update", "prune"), "importIntoProject")

	_, held := importHeld(ctx, h, s, "crm")
	h.a.ElementsMatch(importAllOfProduction, held)
}

func Test_namespace_import_refuses_what_it_cannot_resolve(t *testing.T) {
	ctx, h, s := setup(t)
	defer cleanup(t)
	grantImportExport(h)

	sessionID := namespaceImportInitSafe(t, h, importArchive(t, h, importWithAgentBlock))
	r, msg := importCheck(t, h, sessionID, "crm")
	h.a.Empty(msg)
	h.a.Len(r.Unresolved, 1)
	h.a.Contains(r.Unresolved[0], `agent "no_such_agent"`)

	h.a.Contains(importRun(t, h, sessionID, "crm"), "importUnresolved")
	_, err := store.LookupComposeNamespaceBySlug(ctx, s, "crm")
	h.a.ErrorIs(err, store.ErrNotFound)

	sessionID = namespaceImportInitSafe(t, h, importArchive(t, h, importWithAgentBlock))
	h.a.Empty(importRun(t, h, sessionID, "crm", "allowUnresolved"))
	_, err = store.LookupComposeNamespaceBySlug(ctx, s, "crm")
	h.noError(err)
}
