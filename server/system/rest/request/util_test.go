package request

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseMapStringString(t *testing.T) {
	out, err := parseMapStringString([]string{`{"12":"34"}`})
	require.NoError(t, err)
	require.Equal(t, map[string]string{"12": "34"}, out)

	out, err = parseMapStringString([]string{`{}`})
	require.NoError(t, err)
	require.Empty(t, out)

	out, err = parseMapStringString(nil)
	require.NoError(t, err)
	require.Nil(t, out)
}
