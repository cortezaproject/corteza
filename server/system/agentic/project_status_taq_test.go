package agentic

import (
	"context"
	"testing"

	autTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TL;DR: the status tool counts a project's disabled TAQs too, since a project
// TAQ is created disabled and enabled once built.
func TestProjectTAQCountFilter_CountsDisabled(t *testing.T) {
	ctx := context.Background()
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	const projectID, otherID = 9001, 9002
	for i, a := range []*autTypes.NgAutomation{
		{ID: 1, ProjectID: projectID, Handle: "on", Enabled: true},
		{ID: 2, ProjectID: projectID, Handle: "off", Enabled: false},
		{ID: 3, ProjectID: otherID, Handle: "elsewhere", Enabled: true},
	} {
		a.Meta = &autTypes.NgAutomationMeta{Short: a.Handle}
		require.NoError(t, store.CreateAutomationNgAutomation(ctx, s, a), i)
	}

	set, f, err := store.SearchAutomationNgAutomations(ctx, s, projectTAQCountFilter(projectID))
	require.NoError(t, err)
	require.Equal(t, uint(2), total(len(set), f.Total))
}
