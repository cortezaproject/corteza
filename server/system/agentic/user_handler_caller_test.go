package agentic

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/stretchr/testify/require"
)

// A model asking who it is passes ${userID}, as it would in a record filter.
func TestCallerUserRef(t *testing.T) {
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(517))

	require.Equal(t, "517", callerUserRef(ctx, "${userID}"))
	require.Equal(t, "517", callerUserRef(ctx, " ${userID} "))
	require.Equal(t, "ann@example.com", callerUserRef(ctx, "ann@example.com"))
	require.Equal(t, "0", callerUserRef(context.Background(), "${userID}"), "nobody signed in finds nobody")
}

// A caller refused the user list is told how to read their own account.
func TestUserListErrorPointsAtSelf(t *testing.T) {
	var coded toolkit.Coded
	require.ErrorAs(t, userListError(sysService.UserErrNotAllowedToSearch()), &coded)
	require.Equal(t, toolkit.CodeForbidden, coded.ToolErrorCode())
	require.Contains(t, coded.ToolErrorNext(), "${userID}")

	require.NotErrorAs(t, userListError(errors.Internal("boom")), &coded)
}
