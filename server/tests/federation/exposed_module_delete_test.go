package federation

import (
	"context"
	"testing"
	"time"

	ct "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/federation/service"
	"github.com/crusttech/human/server/federation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	st "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A deleted exposure is no longer served to the node, and the module can be
// exposed to it again

func TestExposedModuleDeleteStopsExposing(t *testing.T) {
	h := newHelper(t)
	h.clearNodes()
	helpers.AllowMe(h, types.NodeRbacResource(0), "manage", "module.create")
	helpers.AllowMe(h, types.ExposedModuleRbacResource(0, 0), "manage")
	helpers.AllowMe(h, ct.ComponentRbacResource(), "grant")
	helpers.AllowMe(h, ct.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, ct.ModuleRbacResource(0, 0), "read", "update")

	var (
		ctx  = context.Background()
		node = h.createNode()
		ns   = &ct.Namespace{ID: id.Next(), Slug: "fed_del", Name: "Fed del", Enabled: true, CreatedAt: time.Now()}
		mod  = &ct.Module{ID: id.Next(), NamespaceID: ns.ID, Handle: "fed_del", Name: "fed_del", CreatedAt: time.Now()}
	)
	h.noError(store.TruncateFederationExposedModules(ctx, service.DefaultStore))
	h.ensureFederationRole()
	h.noError(store.CreateComposeNamespace(ctx, service.DefaultStore, ns))
	h.noError(store.CreateComposeModule(ctx, service.DefaultStore, mod))

	expose := func() *types.ExposedModule {
		em, err := service.DefaultExposedModule.Create(h.secCtx(), &types.ExposedModule{
			NodeID:             node.ID,
			ComposeModuleID:    mod.ID,
			ComposeNamespaceID: ns.ID,
			Handle:             "fed_del",
			Name:               "fed_del",
			Fields:             types.ModuleFieldSet{{Kind: "String", Name: "name"}},
		})
		h.noError(err)
		return em
	}

	em := expose()
	h.noError(service.DefaultExposedModule.DeleteByID(h.secCtx(), node.ID, em.ID))

	set, _, err := service.DefaultExposedModule.Search(h.secCtx(), types.ExposedModuleFilter{NodeID: node.ID})
	h.noError(err)
	h.a.Empty(set)

	_, err = service.DefaultExposedModule.FindByID(h.secCtx(), node.ID, em.ID)
	h.a.ErrorContains(err, "does not exist")

	again := expose()
	h.a.NotEqual(em.ID, again.ID)
}

// ensureFederationRole provides, for the test, the role exposing a module
// grants record read access to; without it exposing fails
func (h helper) ensureFederationRole() {
	ctx := context.Background()
	if r, _ := store.LookupRoleByHandle(ctx, service.DefaultStore, "federation"); r != nil {
		return
	}

	r := &st.Role{ID: id.Next(), Name: "Federation", Handle: "federation"}
	h.noError(store.CreateRole(ctx, service.DefaultStore, r))
	h.t.Cleanup(func() { _ = store.DeleteRoleByID(ctx, service.DefaultStore, r.ID) })
}

// Exposing a module without the federation role fails instead of reporting a
// success it did not store

func TestExposedModuleCreateWithoutFederationRole(t *testing.T) {
	h := newHelper(t)
	h.clearNodes()
	helpers.AllowMe(h, types.NodeRbacResource(0), "manage", "module.create")
	helpers.AllowMe(h, types.ExposedModuleRbacResource(0, 0), "manage")
	helpers.AllowMe(h, ct.ComponentRbacResource(), "grant")
	helpers.AllowMe(h, ct.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, ct.ModuleRbacResource(0, 0), "read", "update")

	var (
		ctx  = context.Background()
		node = h.createNode()
		ns   = &ct.Namespace{ID: id.Next(), Slug: "fed_norole", Name: "Fed no role", Enabled: true, CreatedAt: time.Now()}
		mod  = &ct.Module{ID: id.Next(), NamespaceID: ns.ID, Handle: "fed_norole", Name: "fed_norole", CreatedAt: time.Now()}
	)
	h.noError(store.TruncateFederationExposedModules(ctx, service.DefaultStore))
	if r, _ := store.LookupRoleByHandle(ctx, service.DefaultStore, "federation"); r != nil {
		h.noError(store.DeleteRoleByID(ctx, service.DefaultStore, r.ID))
		h.t.Cleanup(func() { _ = store.CreateRole(ctx, service.DefaultStore, r) })
	}
	h.noError(store.CreateComposeNamespace(ctx, service.DefaultStore, ns))
	h.noError(store.CreateComposeModule(ctx, service.DefaultStore, mod))

	_, err := service.DefaultExposedModule.Create(h.secCtx(), &types.ExposedModule{
		NodeID:             node.ID,
		ComposeModuleID:    mod.ID,
		ComposeNamespaceID: ns.ID,
		Handle:             "fed_norole",
		Name:               "fed_norole",
		Fields:             types.ModuleFieldSet{{Kind: "String", Name: "name"}},
	})
	h.a.Error(err)

	set, _, err := service.DefaultExposedModule.Search(h.secCtx(), types.ExposedModuleFilter{NodeID: node.ID})
	h.noError(err)
	h.a.Empty(set)
}
