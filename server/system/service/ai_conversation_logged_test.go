package service

import (
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// An action-log entry for a conversation says how many messages it holds,
// never what they say.
func TestAiConversation_LoggedWithoutItsMessages(t *testing.T) {
	req := require.New(t)
	old := &types.AiConversation{ID: 3, AgentID: 7, Messages: types.AiConversationMessages{{Role: "user", Content: "my salary is 90k"}}}
	upd := old.Clone()
	upd.Messages = append(upd.Messages, types.AiConversationMessage{Role: "assistant", Content: "noted, 90k"})

	snapshot, err := json.Marshal(actionlog.LoggedState(old))
	req.NoError(err)
	req.NotContains(string(snapshot), "90k")
	req.Contains(string(snapshot), `"messageCount":1`)
	req.Contains(string(snapshot), `"aiConversationID":"3"`)

	delta, err := json.Marshal(actionlog.DiffResourceState(old, upd))
	req.NoError(err)
	req.NotContains(string(delta), "90k")
	req.Contains(string(delta), "messageCount")
}
