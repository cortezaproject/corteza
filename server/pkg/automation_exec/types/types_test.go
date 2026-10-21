package types

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/stretchr/testify/require"
)

// TL;DR: A failed step's frame carries its error's message and type, never
// the server's stack or the errors it wraps.
// Example: a template lookup that fails reads "template not found" on the run
// page, without the Go files and functions it failed in.
func TestStackFrame_ErrorWithoutStack(t *testing.T) {
	failed := errors.NotFound("template not found").Apply(
		errors.Meta("type", "notFound"),
		errors.Wrap(errors.Internal("store miss")),
	)

	raw, err := json.Marshal(StackFrame{Handle: "read", Error: failed})
	require.NoError(t, err)

	var got struct {
		Handle string         `json:"handle"`
		Error  map[string]any `json:"error"`
	}
	require.NoError(t, json.Unmarshal(raw, &got))
	require.Equal(t, "read", got.Handle)
	require.Equal(t, "template not found", got.Error["message"])
	require.Equal(t, map[string]any{"type": "notFound"}, got.Error["meta"])
	require.NotContains(t, got.Error, "stack")
	require.NotContains(t, got.Error, "wrap")
}

// TL;DR: A frame that did not fail has no error.
func TestStackFrame_NoError(t *testing.T) {
	raw, err := json.Marshal(StackFrame{Handle: "read"})
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"error"`)
}

// TL;DR: A step error of any kind reaches the client with its message.
func TestStackFrame_PlainErrorKeepsItsMessage(t *testing.T) {
	raw, err := json.Marshal(StackFrame{Error: fmt.Errorf("sequence: step must not be 0")})
	require.NoError(t, err)
	require.Contains(t, string(raw), `"error":{"message":"sequence: step must not be 0"}`)
}
