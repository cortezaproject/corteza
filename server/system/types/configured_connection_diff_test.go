package types_test

import (
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
)

func diffProbe() types.ConfiguredConnection {
	return types.ConfiguredConnection{
		Connection: types.Connection{Service: types.ConnectionService{
			Auth: types.ConnectionAuth{Method: "apikey", Params: map[string]types.ConnectionTemplate{
				"header": {Value: "Bearer {{apikey}}"},
			}},
		}},
		Config: types.ConfiguredConnectionConfig{Params: []types.ConfiguredConnectionParam{
			{Name: "apikey", Value: "sk-live-1"},
		}},
	}
}

// The update diff is what the action log stores; a changed credential shows
// in it as masked on both sides.
func TestConfiguredConnectionUpdateDiffHasNoCredentials(t *testing.T) {
	old := diffProbe()
	upd := diffProbe()
	upd.Config.Params[0].Value = "sk-live-2"

	raw, _ := json.Marshal(actionlog.DiffResourceState(&old, &upd))
	assert.NotContains(t, string(raw), "sk-live-1")
	assert.NotContains(t, string(raw), "sk-live-2")
}
