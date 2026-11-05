package expr

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// resource stands in for a record: it has the Dict() permission checks read.
type resource struct{ ID string }

func (resource) Dict() map[string]interface{} { return map[string]interface{}{"rbac": true} }

// Typed values unwrap all the way down, and a resource stays the resource
// rather than becoming its permission dict.
func TestPlain(t *testing.T) {
	vars := Must(NewVars(map[string]TypedValue{
		"name":   Must(NewString("Ana")),
		"found":  Must(NewBoolean(true)),
		"list":   Must(NewArray([]TypedValue{Must(NewInteger(1)), Must(NewString("b"))})),
		"nested": Must(NewVars(map[string]TypedValue{"n": Must(NewInteger(2))})),
		"record": Must(NewAny(resource{ID: "42"})),
	})).(*Vars)

	got := Plain(vars).(map[string]any)
	require.Equal(t, "Ana", got["name"])
	require.Equal(t, true, got["found"])
	require.Equal(t, []any{int64(1), "b"}, got["list"])
	require.Equal(t, map[string]any{"n": int64(2)}, got["nested"])
	require.Equal(t, resource{ID: "42"}, got["record"])

	require.Equal(t, map[string]interface{}{"rbac": true}, vars.Dict()["record"], "Dict does turn it into its permission dict")
}
