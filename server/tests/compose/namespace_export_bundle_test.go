package compose

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/tests/helpers"
)

func (h helper) exportBundle(query string) (int, []byte) {
	q, err := url.ParseQuery(query)
	h.noError(err)
	out := h.apiInit().
		Get("/namespace/export/bundle.zip").
		QueryCollection(q).
		Expect(h.t).
		End()
	defer out.Response.Body.Close()
	body, err := io.ReadAll(out.Response.Body)
	h.noError(err)
	return out.Response.StatusCode, body
}

func TestNamespaceExportBundle(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()
	h.clearModules()

	ns := h.makeNamespace("bundled")
	account := h.createModule(ns, &types.Module{Name: "Account", Handle: "account", NamespaceID: ns.ID})
	h.createModule(ns, &types.Module{Name: "Deal", Handle: "deal", NamespaceID: ns.ID, Fields: types.ModuleFieldSet{
		{Name: "account", Kind: "Record", Options: types.ModuleFieldOptions{"moduleID": fmt.Sprintf("%d", account.ID)}},
	}})

	t.Run("refused without the right to export the namespace", func(t *testing.T) {
		_, body := h.exportBundle("select=module:bundled/deal")
		h.a.Contains(string(body), "not allowed to export")
	})

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "export")

	open := func(body []byte) bundle.Manifest {
		r, err := bundle.OpenZip(bytes.NewReader(body), int64(len(body)))
		h.a.NoError(err, string(body))
		h.a.NoError(r.Verify())
		return r.Manifest()
	}
	names := func(items []bundle.Item) (out []string) {
		for _, it := range items {
			out = append(out, it.Kind+" "+it.Handle)
		}
		return
	}

	t.Run("with what it refers to", func(t *testing.T) {
		status, body := h.exportBundle("select=module:bundled/deal")
		h.a.Equal(http.StatusOK, status)
		parts := open(body).PartsOf(bundle.PartResources)
		h.a.Len(parts, 1)
		h.a.True(parts[0].Partial)
		h.a.Equal([]string{"module bundled/account", "module bundled/deal", "namespace bundled"}, names(parts[0].Holds))
		h.a.Empty(parts[0].Requires)
	})

	t.Run("alone", func(t *testing.T) {
		_, body := h.exportBundle("select=module:bundled/deal&depth=alone")
		parts := open(body).PartsOf(bundle.PartResources)
		h.a.Equal([]string{"module bundled/deal"}, names(parts[0].Holds))
		h.a.Equal([]string{"module bundled/account", "namespace bundled"}, names(parts[0].Requires))
	})

	t.Run("what is not there is named", func(t *testing.T) {
		_, body := h.exportBundle("select=module:bundled/nope")
		h.a.Contains(string(body), "no module bundled/nope")
		_, body = h.exportBundle("select=deal")
		h.a.Contains(string(body), "is not a kind, a colon and a handle")
	})

	t.Run("the file is named after what was chosen", func(t *testing.T) {
		name := func(query string) string {
			q, err := url.ParseQuery(query)
			h.noError(err)
			res := h.apiInit().Get("/namespace/export/bundle.zip").QueryCollection(q).Expect(h.t).Status(200).End()
			defer res.Response.Body.Close()
			return res.Response.Header.Get("Content-Disposition")
		}
		h.a.Equal("attachment; filename=module-bundled-deal.zip", name("select=module:bundled/deal"))
		h.a.Equal("attachment; filename=namespace-bundled.zip", name("select=namespace:bundled"))
		h.a.Equal("attachment; filename=module-bundled-deal-and-1-more.zip", name("select=module:bundled/deal&select=module:bundled/account"))
	})

	t.Run("the plan lists the same choice without writing a file", func(t *testing.T) {
		plan := func(query string) (out struct {
			Response struct {
				Holds, Requires, UsedBy []bundle.Item
			}
		}) {
			q, err := url.ParseQuery(query)
			h.noError(err)
			res := h.apiInit().Get("/namespace/export/bundle").QueryCollection(q).Expect(h.t).Status(200).End()
			defer res.Response.Body.Close()
			h.noError(json.NewDecoder(res.Response.Body).Decode(&out))
			return
		}

		related := plan("select=module:bundled/deal").Response
		h.a.Contains(names(related.Holds), "module bundled/deal")
		h.a.Contains(names(related.Holds), "module bundled/account")

		dropped := plan("select=module:bundled/deal&without=module:bundled/account").Response
		h.a.NotContains(names(dropped.Holds), "module bundled/account")
		h.a.Contains(names(dropped.Requires), "module bundled/account")

		bare := plan("select=namespace:bundled&depth=bare").Response
		h.a.Equal([]string{"namespace bundled"}, names(bare.Holds))

		whole := plan("select=namespace:bundled&depth=alone").Response
		h.a.Contains(names(whole.Holds), "module bundled/deal")

		used := plan("select=module:bundled/account&depth=alone").Response
		h.a.Contains(names(used.UsedBy), "module bundled/deal")
	})
}
