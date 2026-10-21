package service

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
)

// Boot stores the issues it finds, so a TAQ that stops being registered says
// why, and one whose stored issues no longer hold is registered again.
func TestNgAutomationLoad_StoresTheIssuesItFinds(t *testing.T) {
	h := newTAQProjectHarness(t)

	// stored clean; its trigger names no namespace, which no TAQ outside a
	// project may leave out
	unscoped := h.seedTAQ(t, validTAQ(0, "boot_unscoped", true))

	// stored with an issue its definition no longer has
	stale := unscopedValidTAQ("boot_stale", true)
	stale.Issues = types.NgAutomationIssueSet{{Code: types.IssueCodeGraphNoEntry, Message: "no entry steps"}}
	stale = h.seedTAQ(t, stale)

	require.NoError(t, h.svc.onLoad(h.ctx, nil))

	got, err := store.LookupAutomationNgAutomationByID(h.ctx, h.s, unscoped.ID)
	require.NoError(t, err)
	require.Len(t, got.Issues, 1)
	require.Equal(t, types.IssueCodeTriggerConstraintRequired, got.Issues[0].Code)
	require.False(t, h.registered(unscoped))

	got, err = store.LookupAutomationNgAutomationByID(h.ctx, h.s, stale.ID)
	require.NoError(t, err)
	require.Empty(t, got.Issues)
	require.True(t, h.registered(stale))
}
