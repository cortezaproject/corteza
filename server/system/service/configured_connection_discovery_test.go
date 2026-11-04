package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: the hourly Google discovery refresh keeps the poll state the poll
// loop saved while it was fetching. Example: the refresh saved the copy it had
// loaded minutes earlier, a new trigger's poll cursor vanished, the next poll
// took a fresh baseline and the sheet rows added in between never fired.
func TestSaveDiscovery_KeepsPollState(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &configuredConnection{store: s}

	cc := &types.ConfiguredConnection{ID: nextID(), ConnectionID: nextID(), Name: "sheets", Status: "active", CreatedAt: *now()}
	cc.Config.Discovery = map[string]json.RawMessage{"spreadsheets": json.RawMessage(`[]`)}
	require.NoError(t, store.CreateConfiguredConnection(ctx, s, cc))

	// The refresh works on the copy it loaded before the poll saved anything.
	stale, err := loadConfiguredConnection(ctx, s, cc.ID)
	require.NoError(t, err)

	require.NoError(t, svc.savePollCursor(ctx, cc.ID, "values.appended|sheetName=avengers", "9"))
	require.NoError(t, svc.saveSnapshot(ctx, cc.ID, "sheet.created|spreadsheetId=x", map[string]string{"0": "{}"}))

	require.NoError(t, svc.saveDiscovery(ctx, stale, map[string]json.RawMessage{
		"spreadsheets": json.RawMessage(`[{"value":"x","label":"Sheet"}]`),
		"tabs":         json.RawMessage(`{"x":[]}`),
	}))

	got, err := loadConfiguredConnection(ctx, s, cc.ID)
	require.NoError(t, err)
	require.Equal(t, "9", readPollCursor(got, "values.appended|sheetName=avengers"), "the poll cursor survives")
	require.NotNil(t, readSnapshot(got, "sheet.created|spreadsheetId=x"), "the poll snapshot survives")
	require.JSONEq(t, `[{"value":"x","label":"Sheet"}]`, string(got.Config.Discovery["spreadsheets"]))
	require.JSONEq(t, `{"x":[]}`, string(got.Config.Discovery["tabs"]))

	require.JSONEq(t, `{"x":[]}`, string(stale.Config.Discovery["tabs"]), "the caller's copy carries the new options")
}
