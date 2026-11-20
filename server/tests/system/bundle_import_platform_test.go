package system

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A role, application, template or report an API import writes needs what
// writing it by hand needs: the create operation of its kind when it is new,
// update on the one it is matched to when it is here
func TestBundleImportPlatformRights(t *testing.T) {
	ctx := context.Background()
	h := newHelper(t)
	h.noError(store.TruncateApplications(ctx, service.DefaultStore))
	h.noError(store.TruncateTemplates(ctx, service.DefaultStore))
	h.noError(store.TruncateReports(ctx, service.DefaultStore))

	now := time.Now()
	heldRole := &types.Role{ID: id.Next(), Handle: "held_role", Name: "Held", CreatedAt: now}
	h.noError(store.UpsertRole(ctx, service.DefaultStore, heldRole))
	heldApp := &types.Application{ID: id.Next(), Name: "Held app", Unify: &types.ApplicationUnify{}, CreatedAt: now}
	h.noError(store.CreateApplication(ctx, service.DefaultStore, heldApp))
	heldTpl := &types.Template{ID: id.Next(), Handle: "held_tpl", Type: "text/html", CreatedAt: now}
	h.noError(store.CreateTemplate(ctx, service.DefaultStore, heldTpl))
	heldReport := &types.Report{ID: id.Next(), Handle: "held_report", Meta: &types.ReportMeta{Name: "Held"}, CreatedAt: now}
	h.noError(store.CreateReport(ctx, service.DefaultStore, heldReport))

	for _, c := range []struct {
		kind, newFile, newLine, createOp string
		heldFile, heldLine, heldRes      string
	}{
		{
			kind:    "role",
			newFile: "roles:\n  imp_role: { name: Imported role }\n", newLine: "create role imp_role", createOp: "role.create",
			heldFile: "roles:\n  held_role: { name: Held, changed }\n", heldLine: "update role held_role", heldRes: heldRole.RbacResource(),
		},
		{
			kind:    "application",
			newFile: "applications:\n  - { name: Imported app, enabled: true }\n", newLine: "create application Imported app", createOp: "application.create",
			heldFile: "applications:\n  - { name: Held app, enabled: true }\n", heldLine: "update application Held app", heldRes: heldApp.RbacResource(),
		},
		{
			kind:    "template",
			newFile: "templates:\n  imp_tpl: { type: text/html, template: '<p>new</p>' }\n", newLine: "create template imp_tpl", createOp: "template.create",
			heldFile: "templates:\n  held_tpl: { type: text/html, template: '<p>changed</p>' }\n", heldLine: "update template held_tpl", heldRes: heldTpl.RbacResource(),
		},
		{
			kind:    "report",
			newFile: "reports:\n  imp_report: { meta: { name: Imported } }\n", newLine: "create report imp_report", createOp: "report.create",
			heldFile: "reports:\n  held_report: { meta: { name: Held, changed } }\n", heldLine: "update report held_report", heldRes: heldReport.RbacResource(),
		},
	} {
		t.Run(c.kind, func(t *testing.T) {
			h := newHelper(t)

			sessionID := h.bundleImportUpload(c.newFile, c.kind+".yaml")
			plan := h.bundleImportPlan(sessionID, nil)
			h.a.NotEmpty(plan.Refusals, "a new %s needs %s", c.kind, c.createOp)
			h.a.Contains(plan.Refusals[0], c.createOp)

			held := h.bundleImportUpload(c.heldFile, c.kind+"-held.yaml")
			helpers.AllowMe(h, types.ComponentRbacResource(), c.createOp)
			plan = h.bundleImportPlan(sessionID, nil)
			h.a.Empty(plan.Refusals)
			h.a.Equal([]string{c.newLine}, plan.lines())

			plan = h.bundleImportPlan(held, nil)
			h.a.NotEmpty(plan.Refusals, "creating is not updating the %s that is here", c.kind)
			h.a.Contains(plan.Refusals[0], "update")

			helpers.AllowMe(h, c.heldRes, "update")
			plan = h.bundleImportPlan(held, nil)
			h.a.Empty(plan.Refusals)
			h.a.Equal([]string{c.heldLine}, plan.lines())
		})
	}

	t.Run("an application's page needs source manage", func(t *testing.T) {
		h := newHelper(t)
		helpers.AllowMe(h, types.ComponentRbacResource(), "application.create")
		sessionID := h.bundleImportUpload("applications:\n  - { name: Paged app, enabled: true, source: '<p>page</p>' }\n", "paged.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals)
		h.a.Contains(plan.Refusals[0], "source.manage")

		helpers.AllowMe(h, types.ApplicationRbacResource(0), "source.manage")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
	})

	t.Run("a built-in role is kept and needs nothing", func(t *testing.T) {
		h := newHelper(t)
		admin, err := store.LookupRoleByHandle(ctx, service.DefaultStore, "super-admin")
		if err == store.ErrNotFound {
			admin = &types.Role{ID: id.Next(), Handle: "super-admin", Name: "Super admin", CreatedAt: now}
			h.noError(store.CreateRole(ctx, service.DefaultStore, admin))
		} else {
			h.noError(err)
		}

		sessionID := h.bundleImportUpload("roles:\n  super-admin: { name: Renamed by an import }\n", "builtin.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
		h.a.Equal([]string{"skip role super-admin"}, plan.lines())

		h.bundleImportCall("POST", fmt.Sprintf("/import/%s/apply", sessionID), nil, "", "")
		got, err := store.LookupRoleByID(ctx, service.DefaultStore, admin.ID)
		h.noError(err)
		h.a.Equal(admin.Name, got.Name)
	})

	t.Run("a rule on a system resource needs system grant and stays on what the import writes", func(t *testing.T) {
		h := newHelper(t)
		helpers.AllowMe(h, types.ComponentRbacResource(), "role.create")
		own := "roles:\n  ruled_role: { name: Ruled }\nallow:\n  ruled_role:\n    corteza::system:role/ruled_role: [read]\n"
		builtin := "roles:\n  ruled_role: { name: Ruled }\n  super-admin: { name: Super admin }\nallow:\n  ruled_role:\n    corteza::system:role/super-admin: [update]\n"

		sessionID := h.bundleImportUpload(own, "ruled.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals, "rules need grant")
		h.a.Contains(plan.Refusals[0], "permission rules")

		helpers.AllowMe(h, types.ComponentRbacResource(), "grant")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)

		sessionID = h.bundleImportUpload(builtin, "ruled-builtin.yaml")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals, "the built-in role is not written, so a rule on it is outside the import")
		h.a.Contains(plan.Refusals[0], "outside what it imports")
	})
}
