package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	execTypes "github.com/crusttech/human/server/pkg/automation_exec/types"
	"github.com/stretchr/testify/require"
)

// An error step fails the run with the message it was given, as a text or as
// an expression; stored steps come back from JSON, so neither arrives as a
// parsed node.
func TestStepConvError_message(t *testing.T) {
	fail := func(extra string) error {
		var meta types.NgAutomationStepMeta
		require.NoError(t, json.Unmarshal([]byte(`{"extra":`+extra+`}`), &meta))

		h, err := stepConvError(&types.NgAutomationStep{Kind: "error", Meta: meta})
		require.NoError(t, err)

		_, err = h.ExecN(context.Background(), &execTypes.ExecRequest{})
		return err
	}

	require.EqualError(t, fail(`{"message":"Invoice not sent"}`), "Invoice not sent")
	require.EqualError(t, fail(`{"message":{"value":{"@type":"String","@value":"From a node"}}}`), "From a node")
	require.EqualError(t, fail(`{}`), "error step triggered")
}
