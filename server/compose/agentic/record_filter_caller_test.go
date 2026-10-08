package agentic

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/stretchr/testify/require"
)

// TL;DR: a record filter names the user asking as ${userID}.
// Example: a leave assistant asked "how many approved days do I have" tried
// user = '@user', which the filter took for a literal and failed on.
func TestCallerFilter(t *testing.T) {
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(517))

	got, err := callerFilter(ctx, "ownedBy = ${userID} AND status = 'approved'")
	require.NoError(t, err)
	require.Equal(t, "ownedBy = '517' AND status = 'approved'", got, "a bare variable becomes a literal")

	got, err = callerFilter(ctx, "employee.user = '${userID}'")
	require.NoError(t, err)
	require.Equal(t, "employee.user = '517'", got, "inside quotes it is the text")

	got, err = callerFilter(ctx, "status = 'approved'")
	require.NoError(t, err)
	require.Equal(t, "status = 'approved'", got, "a filter without variables is left alone")

	_, err = callerFilter(ctx, "ID = ${recordID}")
	require.ErrorContains(t, err, "${recordID} is not a variable")

	_, err = callerFilter(context.Background(), "ownedBy = ${userID}")
	require.Error(t, err, "nobody signed in")
}
