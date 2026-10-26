package rest

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/envoy/resource"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// memberAdds refuses adding members to the roles it lists
type memberAdds struct {
	service.RoleService
	refused map[uint64]bool
	checked []uint64
}

func (m *memberAdds) CheckMemberAdd(_ context.Context, roleID uint64) error {
	m.checked = append(m.checked, roleID)
	if m.refused[roleID] {
		return service.RoleErrNotAllowedToManageMembers()
	}
	return nil
}

// A user import places users in roles the way adding them by hand does: one
// who could create users and roles imported a user straight into super-admin.
func TestUserImportMembershipsAreCheckedLikeByHand(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	prev := service.DefaultStore
	service.DefaultStore = s
	t.Cleanup(func() { service.DefaultStore = prev })

	admins := &types.Role{ID: 101, Handle: "super-admin", Name: "Super Admin"}
	staff := &types.Role{ID: 102, Handle: "staff", Name: "Staff"}
	require.NoError(t, store.CreateRole(ctx, s, admins, staff))

	ma := &memberAdds{refused: map[uint64]bool{admins.ID: true}}
	ctrl := &User{role: ma}
	user := func(roles ...string) resource.Interface {
		return resource.NewUser(&types.User{Handle: "imported", Email: "imported@example.com"}, roles...)
	}

	require.NoError(t, ctrl.checkImportedMemberships(ctx, []resource.Interface{user("staff")}), "an existing role the caller may add members to")
	require.Error(t, ctrl.checkImportedMemberships(ctx, []resource.Interface{user("super-admin")}), "by handle")
	require.Error(t, ctrl.checkImportedMemberships(ctx, []resource.Interface{user("101")}), "by ID")
	require.Error(t, ctrl.checkImportedMemberships(ctx, []resource.Interface{user("Super Admin")}), "by name")

	ma.checked = nil
	require.NoError(t, ctrl.checkImportedMemberships(ctx, []resource.Interface{
		resource.NewRole(&types.Role{Handle: "brand_new", Name: "Brand new"}),
		user("brand_new"),
	}), "a role the import creates")
	require.Empty(t, ma.checked)

	require.Error(t, ctrl.checkImportedMemberships(ctx, []resource.Interface{
		resource.NewRole(&types.Role{Handle: "brand_new", Name: "Super Admin"}),
		user("brand_new"),
	}), "an imported role that is an existing one by another identifier")
}
