package compose

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// An export carries the namespace's role rules only for a caller who may grant
func TestNamespaceExportRulesNeedGrant(t *testing.T) {
	ctx, h, s := setup(t)
	loadScenarioWithName(ctx, defStore, t, h, "namespace_export_simple")
	grantImportExport(h)

	ns, _, _, _, _, err := fetchEntireNamespace(ctx, s, "ns1")
	h.a.NoError(err)

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "export")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "modules.export")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "charts.export")

	role := &sysTypes.Role{ID: id.Next(), Handle: "export_rules_" + rs(), Name: "export rules", CreatedAt: time.Now()}
	h.a.NoError(store.CreateRole(ctx, s, role))
	defer store.DeleteRoleByID(ctx, s, role.ID)
	h.mockPermissions(rbac.AllowRule(role.ID, ns.RbacResource(), "read"))

	exported := func() string {
		arch := namespaceExportSafe(t, h, ns.ID)
		zr, err := zip.NewReader(bytes.NewReader(arch), int64(len(arch)))
		h.a.NoError(err)
		h.a.Len(zr.File, 1)
		f, err := zr.File[0].Open()
		h.a.NoError(err)
		defer f.Close()
		bb, err := io.ReadAll(f)
		h.a.NoError(err)
		return string(bb)
	}

	helpers.DenyMe(h, sysTypes.ComponentRbacResource(), "roles.search")
	h.a.NotContains(exported(), role.Handle)

	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "roles.search")
	helpers.AllowMe(h, types.ComponentRbacResource(), "grant")
	h.a.Contains(exported(), role.Handle)

	// a rule naming a role the exporter cannot see is left out
	h.mockPermissions(rbac.AllowRule(id.Next(), ns.RbacResource(), "read"))
	h.a.Contains(exported(), role.Handle)

	cleanup(t)
}
