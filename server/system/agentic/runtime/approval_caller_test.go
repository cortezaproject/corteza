package runtime

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/auth"
)

type callersFunc func(uint64) (string, string)

func (f callersFunc) CallerName(_ context.Context, id uint64) (string, string) { return f(id) }

// A person asked to approve a call reads who it is for, not the variable the
// tool fills in when it runs.
func TestApprovalArgsNameTheUserAsking(t *testing.T) {
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(7, 1))
	args := map[string]any{
		"filter": "owner = ${userID} AND contact = '${user.email}'",
		"values": []any{map[string]any{"name": "bookedBy", "value": "${userID}"}},
		"limit":  5,
	}

	r := &runtime{}
	require.Equal(t, args, r.approvalArgs(ctx, args), "nobody to ask")

	r.SetCallers(callersFunc(func(id uint64) (string, string) {
		require.Equal(t, uint64(7), id)
		return "Iris Zupan", "iris@example.org"
	}))
	got := r.approvalArgs(ctx, args)
	require.Equal(t, "owner = Iris Zupan AND contact = 'iris@example.org'", got["filter"])
	require.Equal(t, "Iris Zupan", got["values"].([]any)[0].(map[string]any)["value"])
	require.Equal(t, 5, got["limit"])
	require.Equal(t, "${userID}", args["values"].([]any)[0].(map[string]any)["value"], "the call keeps its variables")

	r.SetCallers(callersFunc(func(uint64) (string, string) { return "", "iris@example.org" }))
	require.Equal(t, "iris@example.org", r.approvalArgs(ctx, args)["values"].([]any)[0].(map[string]any)["value"])

	r.SetCallers(callersFunc(func(uint64) (string, string) { return "", "" }))
	require.Equal(t, args, r.approvalArgs(ctx, args), "an unknown user leaves the variables")
}
