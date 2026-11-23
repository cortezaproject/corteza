package rbac

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Access reads back what it writes, on a plain field and on a rule's
// `,string` field alike
func TestAccessJSON(t *testing.T) {
	for _, a := range []Access{Allow, Deny, Inherit} {
		var tr Trace
		b, err := json.Marshal(Trace{Access: a})
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(b, &tr))
		require.Equal(t, a, tr.Access, "trace: %s", b)

		var r Rule
		b, err = json.Marshal(Rule{Access: a})
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(b, &r))
		require.Equal(t, a, r.Access, "rule: %s", b)
	}
}
