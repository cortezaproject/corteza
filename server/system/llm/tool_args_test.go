package llm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// An ID sent unquoted keeps its digits; a plain decode would round it into
// another ID. Numbers a float64 holds exactly stay numbers.
func TestToolArgsKeepLargeIntegersExact(t *testing.T) {
	got := toolArgs(`{"namespace":510738942305894401,"limit":3,"ratio":0.5,"ids":[524089339783020545,7],"nested":{"moduleID":18446744073709551615}}`)

	assert.Equal(t, "510738942305894401", got["namespace"])
	assert.Equal(t, float64(3), got["limit"])
	assert.Equal(t, 0.5, got["ratio"])
	assert.Equal(t, []any{"524089339783020545", float64(7)}, got["ids"])
	assert.Equal(t, map[string]any{"moduleID": "18446744073709551615"}, got["nested"])
}

func TestToolArgsOfUnreadableJSONAreEmpty(t *testing.T) {
	assert.Equal(t, map[string]any{}, toolArgs(`{"a":`))
	assert.Equal(t, map[string]any{}, toolArgs(`[1,2]`))
	assert.Equal(t, map[string]any{}, toolArgs(``))
}
