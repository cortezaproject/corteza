package customapp

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// What a page hands an automation arrives typed: a whole number as an
// Integer, any other number as a Float.
func TestAutomationInputTypes(t *testing.T) {
	vars, err := automationInput(json.RawMessage(`{"a":"x","n":2,"f":1.5,"b":true}`), nil)
	require.NoError(t, err)

	enc, err := json.Marshal(vars)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"a": {"@type": "String", "@value": "x"},
		"n": {"@type": "Integer", "@value": 2},
		"f": {"@type": "Float", "@value": 1.5},
		"b": {"@type": "Boolean", "@value": true}
	}`, string(enc))

	empty, err := automationInput(nil, nil)
	require.NoError(t, err)
	require.Equal(t, 0, empty.Len())
}
