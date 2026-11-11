package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/types"
)

// A version's own details (Setup › Project Summary) are written only while
// it is the draft; the live root of the chain refuses with the status lock,
// naming the open draft.
func TestProject_UpdateIsDraftOnly(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	draft, _ := seedGovernanceRevision(t, s)

	live, err := loadProject(ctx, s, draft.ProjectID)
	require.NoError(t, err)
	require.Equal(t, types.ProjectStatusActive, live.Status)

	upd := live.Clone()
	upd.Meta.Short = "Changed on live"
	err = svc.beforeUpdate(ctx, upd, live)
	require.Error(t, err)
	require.Contains(t, err.Error(), "only draft projects can be modified")
	require.Contains(t, err.Error(), "its open draft is revision")

	upd = draft.Clone()
	upd.Meta.Short = "Changed on the draft"
	require.NoError(t, svc.beforeUpdate(ctx, upd, draft))
}
