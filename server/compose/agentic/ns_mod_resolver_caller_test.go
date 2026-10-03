package agentic

import (
	"context"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/system/agentic/projectlink"
	"github.com/stretchr/testify/require"
)

// Inside a project, another project's namespace is neither matched nor listed.
func TestCallerNamespacesStayInTheProject(t *testing.T) {
	set := cmpTypes.NamespaceSet{
		{ID: 1, Slug: "mine", ProjectID: 10},
		{ID: 2, Slug: "theirs", ProjectID: 20},
		{ID: 3, Slug: "global"},
	}

	require.Len(t, callerNamespaces(context.Background(), set), 3, "outside a project nothing is narrowed")
	require.Len(t, listedNamespaces(context.Background(), set), 3)

	ctx := projectlink.WithCaller(context.Background(), 10)
	matched := callerNamespaces(ctx, set)
	require.Equal(t, []uint64{1, 3}, []uint64{matched[0].ID, matched[1].ID})

	listed := listedNamespaces(ctx, set)
	require.Len(t, listed, 1)
	require.Equal(t, "mine", listed[0].Slug)
}
