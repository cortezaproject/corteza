package rest

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: the settings every signed-in person reads do not say whose access
// answers to @Human are read with; the server's own settings still do.
// Example: run-as is 4242; GET /settings/current carries no 4242, and the
// server keeps 4242.
func TestSettingsCurrentHidesTheRunAsPerson(t *testing.T) {
	defer func(cur *types.AppSettings) { service.CurrentSettings = cur }(service.CurrentSettings)
	set := &types.AppSettings{}
	set.Messaging.Assistant.RunAs = "4242"
	set.Messaging.Assistant.AgentID = "77"
	service.CurrentSettings = set

	out, err := (&Settings{}).Current(context.Background(), &request.SettingsCurrent{})
	require.NoError(t, err)
	raw, err := json.Marshal(out)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "4242")
	require.Contains(t, string(raw), `"agentID":"77"`)

	require.Equal(t, "4242", service.CurrentSettings.Messaging.Assistant.RunAs)
}
