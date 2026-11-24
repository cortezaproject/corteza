package envoy

import (
	"bytes"
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestExportLeavesProjectRoleRulesToThePackage(t *testing.T) {
	ctx := context.Background()
	f := platformStaging(ctx, t)
	req := require.New(t)

	roles, _, err := store.SearchRoles(ctx, defaultStore, systemTypes.RoleFilter{Handle: "proj_sales"})
	req.NoError(err)
	req.Len(roles, 1)
	// a role stored before a role needed a name
	unnamed := &systemTypes.Role{ID: id.Next(), CreatedAt: time.Now()}
	req.NoError(store.CreateRole(ctx, defaultStore, unnamed))
	req.NoError(store.CreateRbacRule(ctx, defaultStore,
		&rbac.Rule{RoleID: roles[0].ID, Resource: f.app.RbacResource(), Operation: "access", Access: rbac.Allow},
		&rbac.Rule{RoleID: f.role.ID, Resource: f.app.RbacResource(), Operation: "read", Access: rbac.Allow},
		&rbac.Rule{RoleID: unnamed.ID, Resource: f.app.RbacResource(), Operation: "delete", Access: rbac.Allow},
	))

	t.Run("the instance export", func(t *testing.T) {
		req := require.New(t)
		var file bytes.Buffer
		_, err := commands.ExportInstanceFile(ctx, defaultStore, defaultDal, defaultEnvoy, &file)
		req.NoError(err)
		req.NotContains(file.String(), "proj_sales", "a project role's rules travel in its project's package")
		req.NotContains(file.String(), strconv.FormatUint(unnamed.ID, 10), "a role nothing names is not exported")
		req.NotContains(file.String(), "- delete", "nor are its rules")
		req.Contains(file.String(), "corteza::system:application/Contacts desk")
	})

	t.Run("an export of the application", func(t *testing.T) {
		_, file := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{commands.ParseExportSelection("application", "Contacts desk")}})
		require.NotContains(t, file, "proj_sales")
		require.Contains(t, file, "corteza::system:application/Contacts desk")
	})
}
