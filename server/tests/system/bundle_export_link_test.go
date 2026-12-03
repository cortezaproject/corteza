package system

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// exportLinkFetch asks the instance to fetch an export link
func (h helper) exportLinkFetch(link string) []byte {
	return h.bundleImportCall("POST", "/import/fetch", map[string]string{"url": link}, "", "")
}

func TestBundleExportLink(t *testing.T) {
	h := newHelper(t)
	h.grantImports()
	ctx := context.Background()
	h.noError(store.TruncateComposeNamespaces(ctx, service.DefaultStore))
	h.noError(store.TruncateComposeModules(ctx, service.DefaultStore))

	ns := &composeTypes.Namespace{ID: id.Next(), Slug: "link_ns", Name: "Linked", Enabled: true, CreatedAt: time.Now()}
	h.noError(store.CreateComposeNamespace(ctx, service.DefaultStore, ns))
	h.noError(store.CreateComposeModule(ctx, service.DefaultStore, &composeTypes.Module{ID: id.Next(), NamespaceID: ns.ID, Handle: "thing", Name: "Thing", CreatedAt: time.Now()}))

	// the instance as another one reaches it, under the system API's path
	srv := httptest.NewServer(http.StripPrefix("/system", r))
	defer srv.Close()
	srvURL, _ := url.Parse(srv.URL)

	defer func() { service.CurrentSettings.Promotion.FetchHosts = nil }()

	link := func(sel ...string) (string, string) {
		var aux struct {
			Response struct{ URL, Name string }
		}
		body, err := json.Marshal(map[string]any{"select": sel})
		h.noError(err)
		out := h.apiInit().Post("/export/link").Header("Accept", "application/json").JSON(string(body)).Expect(h.t).End()
		defer out.Response.Body.Close()
		bb, err := io.ReadAll(out.Response.Body)
		h.noError(err)
		_ = json.Unmarshal(bb, &aux)
		if aux.Response.URL == "" {
			return "", string(bb)
		}
		u, err := url.Parse(aux.Response.URL)
		h.noError(err)
		i := strings.Index(u.Path, "/system/export/link/")
		h.a.True(i >= 0, u.Path)
		h.a.True(strings.HasSuffix(u.Path, ".zip"), u.Path)
		return srv.URL + u.Path[i:], string(bb)
	}

	t.Run("nobody signed in links, fetches or uploads nothing", func(t *testing.T) {
		for _, path := range []string{"/system/export/link", "/system/import/fetch"} {
			rsp, err := http.Post(srv.URL+path, "application/json", strings.NewReader(`{"url":"https://x.tld/a.zip"}`))
			h.noError(err)
			body, _ := io.ReadAll(rsp.Body)
			rsp.Body.Close()
			h.a.Contains(string(body), "sign in first", path)
		}

		upload := &bytes.Buffer{}
		form := multipart.NewWriter(upload)
		part, err := form.CreateFormFile("upload", "ns.yaml")
		h.noError(err)
		_, _ = part.Write([]byte(bundleImportNamespace))
		h.noError(form.Close())
		rsp, err := http.Post(srv.URL+"/system/import/", form.FormDataContentType(), upload)
		h.noError(err)
		body, _ := io.ReadAll(rsp.Body)
		rsp.Body.Close()
		h.a.Contains(string(body), "sign in first", "upload")
	})

	t.Run("an instance export names what the caller may not read", func(t *testing.T) {
		_, bb := link()
		h.a.Contains(bb, "you may not export everything this instance holds")
		h.a.Contains(bb, "namespace link_ns")
	})

	helpers.AllowMe(h, composeTypes.NamespaceRbacResource(ns.ID), "read", "export")
	helpers.AllowMe(h, composeTypes.ModuleRbacResource(ns.ID, 0), "read")

	t.Run("a namespace's module takes the module's own export and the namespace's modules.export", func(t *testing.T) {
		_, bb := link("namespace:link_ns")
		h.a.Contains(bb, "not allowed to export module link_ns/thing")

		helpers.AllowMe(h, composeTypes.ModuleRbacResource(ns.ID, 0), "export")
		_, bb = link("namespace:link_ns")
		h.a.Contains(bb, "not allowed to export module link_ns/thing", "the module's own export is not enough")

		_, bb = link()
		h.a.Contains(bb, "module link_ns/thing", "the instance export names the module too")
	})

	helpers.AllowMe(h, composeTypes.NamespaceRbacResource(ns.ID), "modules.export")

	t.Run("a link is fetched once", func(t *testing.T) {
		l, bb := link("namespace:link_ns")
		h.a.NotEmpty(l, bb)

		rsp, err := http.Get(l)
		h.noError(err)
		body, _ := io.ReadAll(rsp.Body)
		rsp.Body.Close()
		h.a.Equal(http.StatusOK, rsp.StatusCode, string(body))
		h.a.Equal("application/zip", rsp.Header.Get("Content-Type"))
		h.a.Equal("PK", string(body[:2]), "a zip")

		rsp, err = http.Get(l)
		h.noError(err)
		rsp.Body.Close()
		h.a.Equal(http.StatusNotFound, rsp.StatusCode, "a link used once is gone")
	})

	t.Run("a fetch reaches only hosts the setting names", func(t *testing.T) {
		l, _ := link("namespace:link_ns")

		refused := string(h.exportLinkFetch(l))
		h.a.Contains(refused, "fetches from no host")
		h.a.Contains(refused, "Admin › Projects")

		service.CurrentSettings.Promotion.FetchHosts = []string{"staging.example.tld"}
		h.a.Contains(string(h.exportLinkFetch(l)), srvURL.Host+" is not a host this instance fetches from")

		service.CurrentSettings.Promotion.FetchHosts = []string{srvURL.Host}
		h.a.Contains(string(h.exportLinkFetch(l)), "over http", "a host named bare is fetched over https only")
	})

	t.Run("a fetched link opens an import session", func(t *testing.T) {
		service.CurrentSettings.Promotion.FetchHosts = []string{"http://" + srvURL.Host}
		l, _ := link("namespace:link_ns")

		var aux struct {
			Response struct {
				SessionID string `json:"sessionID"`
				Name      string `json:"name"`
			}
		}
		bb := h.exportLinkFetch(l)
		h.noError(json.Unmarshal(bb, &aux))
		h.a.NotEmpty(aux.Response.SessionID, string(bb))
		h.a.True(strings.HasSuffix(aux.Response.Name, ".zip"), aux.Response.Name)

		helpers.AllowMe(h, composeTypes.NamespaceRbacResource(ns.ID), "update")
		plan := h.bundleImportPlan(aux.Response.SessionID, nil)
		h.a.Empty(plan.Refusals)
		h.a.Contains(plan.lines(), "update namespace link_ns")
		h.a.False(plan.LeftoversCompared, "a selection is not compared for everything")
		h.a.Equal([]string{"link_ns"}, plan.LeftoversComparedIn, "a namespace chosen whole is compared")

		h.a.Contains(string(h.exportLinkFetch(l)), "used already", "the link was fetched")
	})

	t.Run("a project travels as its live version's package", func(t *testing.T) {
		p := &types.Project{ID: id.Next(), Handle: "link_prj_" + rs(), Status: types.ProjectStatusActive, CreatedAt: time.Now()}
		pns := &composeTypes.Namespace{ID: id.Next(), Slug: p.Handle, Name: "Linked project", Enabled: true, ProjectID: p.ID, CreatedAt: time.Now()}
		h.noError(store.CreateComposeNamespace(ctx, service.DefaultStore, pns))
		p.Config.NamespaceID = pns.ID
		h.noError(store.CreateProject(ctx, service.DefaultStore, p))

		_, bb := link("project:" + p.Handle)
		h.a.Contains(bb, "project "+p.Handle, "a project the caller may not export is refused by name")

		helpers.AllowMe(h, types.ProjectRbacResource(p.ID), "read", "update")
		_, bb = link("project:" + p.Handle)
		h.a.Contains(bb, "not allowed to export this project", "changing a project does not export it")

		helpers.AllowMe(h, types.ProjectRbacResource(p.ID), "export")
		var aux struct {
			Response struct {
				Name     string
				Manifest struct {
					Parts []struct{ Kind, Handle string }
				}
			}
		}
		l, bb := link("project:"+p.Handle, "namespace:link_ns")
		h.a.NotEmpty(l, bb)
		h.noError(json.Unmarshal([]byte(bb), &aux))
		h.a.Equal("project-"+p.Handle+"-and-1-more.zip", aux.Response.Name)
		var kinds []string
		for _, part := range aux.Response.Manifest.Parts {
			kinds = append(kinds, part.Kind+" "+part.Handle)
		}
		h.a.Equal([]string{"resources ", "project " + p.Handle}, kinds)

		_, bb = link("namespace:" + p.Handle)
		h.a.Contains(bb, "belongs to project "+p.Handle+": choose project:"+p.Handle)
	})

	t.Run("a stand-in names a provider this instance has", func(t *testing.T) {
		sessionID := h.bundleImportUpload(bundleImportNamespace, "ns.yaml")
		plan := func(providers ...string) string {
			body, err := json.Marshal(map[string]any{"llmProviders": providers})
			h.noError(err)
			out := h.apiInit().Post("/import/"+sessionID+"/plan").Header("Accept", "application/json").JSON(string(body)).Expect(h.t).End()
			defer out.Response.Body.Close()
			bb, err := io.ReadAll(out.Response.Body)
			h.noError(err)
			return string(bb)
		}
		h.a.Contains(plan("123=no-such-provider"), `no LLM provider \"no-such-provider\" here`)
		h.a.Contains(plan("nonsense"), "names no stand-in")
		h.a.NotContains(plan(), "stand-in", "no stand-in is no error")
	})
}
