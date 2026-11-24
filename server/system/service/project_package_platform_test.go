package service

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	composeTypes "github.com/crusttech/human/server/compose/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func TestProjectPackage_RulesOnPlatformResourcesFindThisInstancesOwn(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	fx, _ := seedPackageSource(t, s)

	// What a project role is granted outside its project, on the source
	desk := &types.Application{ID: nextID(), Name: "Namespaces", CreatedAt: *now()}
	gone := &types.Application{ID: nextID(), Name: "Retired app", CreatedAt: *now()}
	require.NoError(t, store.CreateApplication(ctx, s, desk, gone))
	shared := &composeTypes.Namespace{ID: nextID(), Slug: "shared", Name: "Shared", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, s, shared))
	contacts := &composeTypes.Module{ID: nextID(), NamespaceID: shared.ID, Handle: "contacts", Name: "Contacts", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeModule(ctx, s, contacts))

	roles, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: fx.parent.ID})
	require.NoError(t, err)
	require.NotEmpty(t, roles)
	role := roles[0]
	require.NoError(t, store.CreateRbacRule(ctx, s,
		&rbac.Rule{RoleID: role.ID, Resource: desk.RbacResource(), Operation: "access", Access: rbac.Allow},
		&rbac.Rule{RoleID: role.ID, Resource: gone.RbacResource(), Operation: "access", Access: rbac.Allow},
		&rbac.Rule{RoleID: role.ID, Resource: contacts.RbacResource(), Operation: "read", Access: rbac.Allow},
	))

	src := &project{store: s, ac: permissiveProjectAccess{}, services: &projectServices{}}
	exported, err := src.ExportPackage(ctx, fx.parent.ID)
	require.NoError(t, err)
	doc, err := json.Marshal(exported)
	require.NoError(t, err)
	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))

	// Another instance: the same application and module, under IDs of its own
	target, ts := newPackageTargetService(t)
	owner, _, _ := seedPackageTarget(t, ts, doc)
	hereDesk := &types.Application{ID: nextID(), Name: "Namespaces", CreatedAt: *now()}
	require.NoError(t, store.CreateApplication(ctx, ts, hereDesk))
	hereShared := &composeTypes.Namespace{ID: nextID(), Slug: "shared", Name: "Shared", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeNamespace(ctx, ts, hereShared))
	hereContacts := &composeTypes.Module{ID: nextID(), NamespaceID: hereShared.ID, Handle: "contacts", Name: "Contacts", CreatedAt: *now()}
	require.NoError(t, store.CreateComposeModule(ctx, ts, hereContacts))

	res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(owner.ID)), ProjectPackageInstall{Package: pkg})
	require.NoError(t, err)

	hereRoles, _, err := store.SearchRoles(ctx, ts, types.RoleFilter{ProjectID: res.Project.ID})
	require.NoError(t, err)
	var granted []string
	for _, r := range hereRoles {
		rr, _, err := store.SearchRbacRules(ctx, ts, rbac.RuleFilter{})
		require.NoError(t, err)
		for _, rule := range rr {
			if rule.RoleID == r.ID {
				granted = append(granted, rule.Resource+" "+rule.Operation)
			}
		}
	}

	require.Contains(t, granted, hereDesk.RbacResource()+" access", "the rule names this instance's application")
	require.Contains(t, granted, hereContacts.RbacResource()+" read", "the rule names this instance's module in its namespace")
	for _, g := range granted {
		require.NotContains(t, g, strconv.FormatUint(desk.ID, 10))
		require.NotContains(t, g, strconv.FormatUint(gone.ID, 10), "a rule on what this instance lacks is left out")
		require.NotContains(t, g, strconv.FormatUint(contacts.ID, 10))
	}
	require.Equal(t, []string{`application "Retired app" is not here: 1 rule left out`}, res.RulesNotCarried)
}
