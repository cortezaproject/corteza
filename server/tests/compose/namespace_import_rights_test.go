package compose

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

const importWithApp = `
namespace:
  withapp:
    name: With app
    enabled: true
applications:
  Trusted:
    name: Trusted
    enabled: true
    unify: { kind: custom }
    source: "<p>imported</p>"
`

const importWithForeignRule = `
namespace:
  withrules:
    name: With rules
    enabled: true
allow:
  %s:
    corteza::compose:namespace/withrules: [read]
    corteza::system/: [grant]
`

const importWithOwnRule = `
namespace:
  withrules:
    name: With rules
    enabled: true
allow:
  %s:
    corteza::compose:namespace/withrules: [read]
`

func importRightsSetup(t *testing.T) (context.Context, helper, store.Storer, *sysTypes.Application, *sysTypes.Role) {
	ctx, h, s := setup(t)
	grantImportExport(h)

	app := &sysTypes.Application{ID: id.Next(), Name: "Trusted", Enabled: true, CreatedAt: time.Now(),
		Unify: &sysTypes.ApplicationUnify{Kind: "custom"}, Source: "<p>trusted</p>"}
	h.noError(store.CreateApplication(ctx, s, app))
	role := &sysTypes.Role{ID: id.Next(), Name: "Outsiders", Handle: "outsiders_" + rs(), CreatedAt: time.Now()}
	h.noError(store.CreateRole(ctx, s, role))
	return ctx, h, s, app, role
}

func storedSource(ctx context.Context, h helper, s store.Storer, appID uint64) string {
	app, err := store.LookupApplicationByID(ctx, s, appID)
	h.noError(err)
	return app.Source
}

func rolesRules(ctx context.Context, h helper, s store.Storer, roleID uint64) (out []string) {
	rr, _, err := store.SearchRbacRules(ctx, s, rbac.RuleFilter{})
	h.noError(err)
	for _, r := range rr {
		if r.RoleID == roleID {
			out = append(out, r.Resource+" "+r.Operation)
		}
	}
	return
}

// An import replaces an application only for someone who may change it and
// its page, as the application's own editor would ask.
func Test_namespace_import_writes_an_application_only_with_its_rights(t *testing.T) {
	ctx, h, s, app, role := importRightsSetup(t)
	defer cleanup(t)
	defer store.DeleteRoleByID(ctx, s, role.ID)
	defer store.DeleteApplicationByID(ctx, s, app.ID)
	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "applications.import")

	msg := importRun(t, h, namespaceImportInitSafe(t, h, importArchive(t, h, importWithApp)), "withapp")
	h.a.Contains(msg, "importNotAllowed")
	h.a.Equal("<p>trusted</p>", storedSource(ctx, h, s, app.ID))
	_, err := store.LookupComposeNamespaceBySlug(ctx, s, "withapp")
	h.a.Error(err, "a refused import writes nothing, the namespace included")

	helpers.AllowMe(h, sysTypes.ApplicationRbacResource(0), "update")
	msg = importRun(t, h, namespaceImportInitSafe(t, h, importArchive(t, h, importWithApp)), "withapp")
	h.a.Contains(msg, "importNotAllowed", "the page needs source.manage as well")
	h.a.Equal("<p>trusted</p>", storedSource(ctx, h, s, app.ID))

	helpers.AllowMe(h, sysTypes.ApplicationRbacResource(0), "source.manage")
	h.a.Empty(importRun(t, h, namespaceImportInitSafe(t, h, importArchive(t, h, importWithApp)), "withapp"))
	h.a.Equal("<p>imported</p>", storedSource(ctx, h, s, app.ID))
}

// Permission rules come in only for someone who may grant, and only on the
// namespace the import makes.
func Test_namespace_import_writes_rules_only_inside_and_with_grant(t *testing.T) {
	ctx, h, s, app, role := importRightsSetup(t)
	defer store.DeleteApplicationByID(ctx, s, app.ID)
	defer cleanup(t)
	defer store.DeleteRoleByID(ctx, s, role.ID)

	msg := importRun(t, h, namespaceImportInitSafe(t, h, importArchive(t, h, fmt.Sprintf(importWithOwnRule, role.Handle))), "withrules")
	h.a.Contains(msg, "importNotAllowed", "rules need grant")
	h.a.Empty(rolesRules(ctx, h, s, role.ID))

	helpers.AllowMe(h, types.ComponentRbacResource(), "grant")

	msg = importRun(t, h, namespaceImportInitSafe(t, h, importArchive(t, h, fmt.Sprintf(importWithForeignRule, role.Handle))), "withrules")
	h.a.Contains(msg, "importNotAllowed", "a rule outside the namespace is refused")
	h.a.Empty(rolesRules(ctx, h, s, role.ID))
	_, err := store.LookupComposeNamespaceBySlug(ctx, s, "withrules")
	h.a.Error(err, "a refused import writes nothing, the namespace included")

	h.a.Empty(importRun(t, h, namespaceImportInitSafe(t, h, importArchive(t, h, fmt.Sprintf(importWithOwnRule, role.Handle))), "withrules"))
	ns, err := store.LookupComposeNamespaceBySlug(ctx, s, "withrules")
	h.noError(err)
	h.a.Equal([]string{ns.RbacResource() + " read"}, rolesRules(ctx, h, s, role.ID))
}

// An exported namespace with its rules imports again for someone who may
// grant, the rules bound to the copy.
func Test_namespace_import_round_trips_an_exports_rules(t *testing.T) {
	ctx, h, s := setup(t)
	defer cleanup(t)
	loadScenarioWithName(ctx, defStore, t, h, "namespace_export_simple")
	grantImportExport(h)
	grantNamespaceExport(h)
	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "roles.search")
	helpers.AllowMe(h, types.ComponentRbacResource(), "grant")

	ns, mm, _, _, _, err := fetchEntireNamespace(ctx, s, "ns1")
	h.noError(err)
	role := &sysTypes.Role{ID: id.Next(), Handle: "round_trip_" + rs(), Name: "round trip", CreatedAt: time.Now()}
	h.noError(store.CreateRole(ctx, s, role))
	defer store.DeleteRoleByID(ctx, s, role.ID)
	h.mockPermissions(rbac.AllowRule(role.ID, ns.RbacResource(), "read"), rbac.AllowRule(role.ID, mm[0].RbacResource(), "record.create"))

	h.a.Empty(importRun(t, h, namespaceImportInitSafe(t, h, namespaceExportSafe(t, h, ns.ID)), "ns1_copy"))

	copied, mmCopy, _, _, _, err := fetchEntireNamespace(ctx, s, "ns1_copy")
	h.noError(err)
	var modCopy *types.Module
	for _, m := range mmCopy {
		if m.Handle == mm[0].Handle {
			modCopy = m
		}
	}
	h.a.NotNil(modCopy)
	h.a.Subset(rolesRules(ctx, h, s, role.ID), []string{copied.RbacResource() + " read", modCopy.RbacResource() + " record.create"})
}

const importWithModule = `
namespace:
  opsns:
    name: Ops
    enabled: true
    modules:
      thing:
        name: Thing
`

// A namespace import takes namespaces import before it reads the file, and
// the check and the run take modules, pages and charts import for what the
// namespace holds
func Test_namespace_import_takes_the_import_operations(t *testing.T) {
	ctx, h, s := setup(t)
	defer cleanup(t)
	grantImportExport(h)
	arch := importArchive(t, h, importWithModule)

	helpers.DenyMe(h, types.ComponentRbacResource(), "namespaces.import")
	_, err := namespaceImportInit(t, h, arch)
	h.a.ErrorContains(err, "importNotPermitted")

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.import")
	sessionID := namespaceImportInitSafe(t, h, arch)
	helpers.DenyMe(h, types.ComponentRbacResource(), "namespaces.import")
	_, msg := importCheck(t, h, sessionID, "opsns")
	h.a.Contains(msg, "importNotPermitted")
	h.a.Contains(importRun(t, h, sessionID, "opsns"), "importNotPermitted")

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.import")
	helpers.DenyMe(h, types.NamespaceRbacResource(0), "modules.import")
	sessionID = namespaceImportInitSafe(t, h, arch)
	_, msg = importCheck(t, h, sessionID, "opsns")
	h.a.Contains(msg, "importNotPermitted")
	h.a.Contains(importRun(t, h, sessionID, "opsns"), "importNotPermitted")
	_, err = store.LookupComposeNamespaceBySlug(ctx, s, "opsns")
	h.a.Error(err, "a refused import writes nothing")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "modules.import")
	sessionID = namespaceImportInitSafe(t, h, arch)
	h.a.Empty(importRun(t, h, sessionID, "opsns"))
	_, err = store.LookupComposeNamespaceBySlug(ctx, s, "opsns")
	h.a.NoError(err)
}
