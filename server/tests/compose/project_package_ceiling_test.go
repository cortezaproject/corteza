package compose

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A package's role rules on anything outside the installed copy pass the
// grant ceiling as the installer: a project creator cannot install a role
// holding a permission on the whole system they do not hold themselves. Rules
// on the copy's own resources install as they are.
func TestProjectPackageRefusesRulesBeyondTheInstaller(t *testing.T) {
	h := newHelper(t)
	sys := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	parent := &sysTypes.Project{ID: id.Next(), Handle: "pkgceil_" + rs(), Status: sysTypes.ProjectStatusActive}
	parent.Meta.Short = "Package ceiling source"
	ns := &types.Namespace{ID: id.Next(), Name: "Package ceiling source", Slug: parent.Handle, Enabled: true, ProjectID: parent.ID}
	h.noError(store.CreateComposeNamespace(sys, s, ns))
	parent.Config.NamespaceID = ns.ID
	h.noError(store.CreateProject(sys, s, parent))

	mod := &types.Module{ID: id.Next(), NamespaceID: ns.ID, ProjectID: parent.ID, Handle: "ticket", Name: "Ticket"}
	h.noError(store.CreateComposeModule(sys, s, mod))

	role := &sysTypes.Role{ID: id.Next(), ProjectID: parent.ID, Handle: "proj_" + rs(), Name: "End user"}
	h.noError(store.CreateRole(sys, s, role))
	h.noError(store.CreateRbacRule(sys, s,
		rbac.AllowRule(role.ID, mod.RbacResource(), "read"),
		rbac.AllowRule(role.ID, sysTypes.ComponentRbacResource(), "settings.manage"),
	))

	exported, err := sysService.DefaultProject.ExportPackage(sys, parent.ID)
	h.noError(err)
	doc, err := json.Marshal(exported)
	h.noError(err)
	pkg := &sysService.ProjectPackage{}
	h.noError(json.Unmarshal(doc, pkg))

	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "project.create", "projects.import")
	helpers.AllowMe(h, types.ComponentRbacResource(), "namespace.create")

	_, err = sysService.DefaultProject.InstallPackage(h.secCtx(), sysService.ProjectPackageInstall{Package: pkg, Name: "Ceiling " + rs()})
	h.a.ErrorContains(err, `allow "settings.manage" on corteza::system/`)
	h.a.NotContains(err.Error(), `"read"`, "a rule on the copy's own module is not beyond the installer")

	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "settings.manage")
	_, err = sysService.DefaultProject.InstallPackage(h.secCtx(), sysService.ProjectPackageInstall{Package: pkg, Name: "Ceiling " + rs()})
	h.noError(err)
}
