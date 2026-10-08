package agentic

import (
	"context"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/ql"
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

// An email may hold a quote, as o'neil@example.com does; the filter it is put
// into must still parse and compare against the whole address.
func TestCallerFilterEscapesEmail(t *testing.T) {
	defer func(orig func(context.Context, uint64) string) { callerEmail = orig }(callerEmail)
	callerEmail = func(context.Context, uint64) string { return `o'neil\x"@example.com` }

	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(517))
	for _, q := range []string{"email = ${user.email}", "email = '${user.email}'"} {
		got, err := callerFilter(ctx, q)
		require.NoError(t, err, q)

		node, err := ql.NewParser().Parse(got)
		require.NoError(t, err, got)
		require.Contains(t, node.String(), `o'neil\x"@example.com`, got)
	}
}

// A record written for "me" names the user asking, as a filter does.
// Example: a support assistant logged a ticket with reportedBy "${userID}",
// was told "invalid reference format", and invented an ID on the retry.
func TestCallerValues(t *testing.T) {
	defer func(orig func(context.Context, uint64) string) { callerEmail = orig }(callerEmail)
	callerEmail = func(context.Context, uint64) string { return "ann@example.com" }

	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(517))
	vv := cmpTypes.RecordValueSet{
		{Name: "reportedBy", Value: "${userID}"},
		{Name: "contact", Value: " ${user.email} "},
		{Name: "note", Value: "for ${userID} later"},
	}
	require.NoError(t, callerValues(ctx, vv))
	require.Equal(t, "517", vv[0].Value)
	require.Equal(t, "ann@example.com", vv[1].Value)
	require.Equal(t, "for ${userID} later", vv[2].Value, "only a whole value is a variable")

	require.Error(t, callerValues(context.Background(), cmpTypes.RecordValueSet{{Name: "reportedBy", Value: "${userID}"}}), "nobody signed in")
}
