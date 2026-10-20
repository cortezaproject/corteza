package toolkit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOptTime(t *testing.T) {
	t.Run("absent and null are nil", func(t *testing.T) {
		for name, args := range map[string]map[string]any{
			"absent": {},
			"null":   {"updatedAt": nil},
			"empty":  {"updatedAt": ""},
		} {
			got, err := OptTime(args, "updatedAt")
			require.NoError(t, err, name)
			assert.Nil(t, got, name)
		}
	})

	t.Run("parses RFC 3339 with and without fractional seconds", func(t *testing.T) {
		for _, s := range []string{"2026-10-20T12:26:39+02:00", "2026-10-20T10:26:39.123456Z"} {
			got, err := OptTime(map[string]any{"updatedAt": s}, "updatedAt")
			require.NoError(t, err)
			require.NotNil(t, got)
			want, _ := time.Parse(time.RFC3339Nano, s)
			assert.True(t, got.Equal(want))
		}
	})

	t.Run("rejects what does not parse", func(t *testing.T) {
		_, err := OptTime(map[string]any{"updatedAt": "yesterday"}, "updatedAt")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "RFC 3339")
	})
}
