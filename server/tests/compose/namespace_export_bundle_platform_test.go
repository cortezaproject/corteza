package compose

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A role, application, template or report exported over the API needs read
// on it
func TestNamespaceExportBundlePlatformKinds(t *testing.T) {
	var (
		ctx = context.Background()
		h   = newHelper(t)
		s   = service.DefaultStore
		now = time.Now()
	)
	h.noError(store.TruncateApplications(ctx, s))
	h.noError(store.TruncateTemplates(ctx, s))
	h.noError(store.TruncateReports(ctx, s))

	role := &systemTypes.Role{ID: id.Next(), Handle: "exported_role", Name: "Exported", CreatedAt: now}
	h.noError(store.UpsertRole(ctx, s, role))
	app := &systemTypes.Application{ID: id.Next(), Name: "Exported app", Unify: &systemTypes.ApplicationUnify{}, CreatedAt: now}
	h.noError(store.CreateApplication(ctx, s, app))
	tpl := &systemTypes.Template{ID: id.Next(), Handle: "exported_tpl", Type: "text/html", CreatedAt: now}
	h.noError(store.CreateTemplate(ctx, s, tpl))
	report := &systemTypes.Report{ID: id.Next(), Handle: "exported_report", Meta: &systemTypes.ReportMeta{Name: "Exported"}, CreatedAt: now}
	h.noError(store.CreateReport(ctx, s, report))

	for _, c := range []struct {
		query, res, holds, file string
	}{
		{"select=role:exported_role", role.RbacResource(), "role exported_role", "role-exported_role.zip"},
		{"select=application:Exported app", app.RbacResource(), "application Exported app", "application-Exported-app.zip"},
		{"select=template:exported_tpl", tpl.RbacResource(), "template exported_tpl", "template-exported_tpl.zip"},
		{"select=report:exported_report", report.RbacResource(), "report exported_report", "report-exported_report.zip"},
	} {
		t.Run(c.holds, func(t *testing.T) {
			_, body := h.exportBundle(c.query)
			h.a.Contains(string(body), "not allowed to export")

			helpers.AllowMe(h, c.res, "read")
			status, body := h.exportBundle(c.query)
			h.a.Equal(http.StatusOK, status)
			r, err := bundle.OpenZip(bytes.NewReader(body), int64(len(body)))
			h.a.NoError(err, string(body))
			parts := r.Manifest().PartsOf(bundle.PartResources)
			h.a.Len(parts, 1)
			h.a.Equal(c.holds, parts[0].Holds[0].Kind+" "+parts[0].Holds[0].Handle)

			q, err := url.ParseQuery(c.query)
			h.noError(err)
			res := h.apiInit().Get("/namespace/export/bundle.zip").QueryCollection(q).Expect(h.t).Status(200).End()
			defer res.Response.Body.Close()
			h.a.Equal("attachment; filename="+c.file, res.Response.Header.Get("Content-Disposition"))
		})
	}
}
