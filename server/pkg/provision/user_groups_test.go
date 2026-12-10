package provision

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

func TestNewPeopleLandInTheDefaultSubUserGroup(t *testing.T) {
	// Super users are provisioned outside production only.
	t.Setenv("ENVIRONMENT", "dev")
	ctx := context.Background()
	id.Init(ctx)
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	authOpt := options.AuthOpt{
		DefaultClient:       "human-webapp",
		DefaultUserGroup:    "default-root",
		DefaultSubUserGroup: "default-sub-root",
		ProvisionSuperUser:  "boss@example.test",
	}

	log := zap.NewNop()
	require.NoError(t, defaultUserGroup(ctx, log, s, authOpt))
	require.NoError(t, defaultAuthClient(ctx, log, s, authOpt))

	sub, err := store.LookupUserGroupByHandle(ctx, s, "default-sub-root")
	require.NoError(t, err)

	// A person and an auth client a past version left without a group.
	stray := &types.User{ID: id.Next(), Email: "stray@example.test", Handle: "stray", CreatedAt: *now()}
	require.NoError(t, store.CreateUser(ctx, s, stray))
	client := &types.AuthClient{ID: id.Next(), Handle: "other", Security: &types.AuthClientSecurity{}, CreatedAt: *now()}
	require.NoError(t, store.CreateAuthClient(ctx, s, client))

	require.NoError(t, addAuthSuperUsers(ctx, log, s, authOpt))
	require.NoError(t, setDefaultUserGroupRefs(ctx, log, s, authOpt))

	boss, err := store.LookupUserByEmail(ctx, s, "boss@example.test")
	require.NoError(t, err)
	require.Equal(t, sub.ID, boss.UserGroupID, "the provisioned super user")

	stray, err = store.LookupUserByID(ctx, s, stray.ID)
	require.NoError(t, err)
	require.Equal(t, sub.ID, stray.UserGroupID, "a person without a group")

	client, err = store.LookupAuthClientByID(ctx, s, client.ID)
	require.NoError(t, err)
	require.Equal(t, sub.ID, client.Security.UserGroup, "an auth client without a group")
}
