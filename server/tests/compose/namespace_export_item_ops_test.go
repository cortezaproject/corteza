package compose

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/tests/helpers"
)

// A page or chart in a bundle takes its own export and its namespace's
// pages.export or charts.export; reading or exporting the namespace is not
// enough
func TestNamespaceExportBundleItemOperations(t *testing.T) {
	h := newHelper(t)
	h.clearNamespaces()

	ns := h.makeNamespace("itemops")
	page := &types.Page{ID: id.Next(), NamespaceID: ns.ID, Handle: "home", Title: "Home", CreatedAt: time.Now()}
	h.noError(store.CreateComposePage(context.Background(), service.DefaultStore, page))
	chart := h.makeChart(ns, "pipeline")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "export")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.ChartRbacResource(0, 0), "read")

	for _, c := range []struct {
		query, toggle, res string
	}{
		{"select=page:itemops/home&depth=alone", "pages.export", page.RbacResource()},
		{"select=chart:itemops/pipeline&depth=alone", "charts.export", chart.RbacResource()},
	} {
		t.Run(c.query, func(t *testing.T) {
			_, body := h.exportBundle(c.query)
			h.a.Contains(string(body), "not allowed to export", "namespace export and read are not enough")

			helpers.AllowMe(h, c.res, "export")
			_, body = h.exportBundle(c.query)
			h.a.Contains(string(body), "not allowed to export", "the item's export without the namespace's toggle")

			helpers.AllowMe(h, types.NamespaceRbacResource(ns.ID), c.toggle)
			status, body := h.exportBundle(c.query)
			h.a.Equal(http.StatusOK, status, string(body))
			h.a.Equal("PK", string(body[:2]), "a zip")
		})
	}
}
