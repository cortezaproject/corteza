package envoy

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestTAQPartYAML(t *testing.T) {
	t.Run("written under the names the API gives", func(t *testing.T) {
		out, err := encodeTAQPart(types.NgAutomationTriggerSet{{ID: 523387418172915713, Handle: "created", Enabled: true, ResourceType: "compose:record", EventType: "afterCreate"}})
		require.NoError(t, err)
		bb, err := yaml.Marshal(out)
		require.NoError(t, err)
		require.Contains(t, string(bb), "resourceType: compose:record")
		require.Contains(t, string(bb), "eventType: afterCreate")
		require.Contains(t, string(bb), `triggerID: "523387418172915713"`)

		var back types.NgAutomationTriggerSet
		var n yaml.Node
		require.NoError(t, yaml.Unmarshal(bb, &n))
		require.NoError(t, decodeTAQPart(n.Content[0], "triggerID", &back))
		require.Equal(t, uint64(523387418172915713), back[0].ID)
		require.Equal(t, "compose:record", back[0].ResourceType)
	})

	for name, src := range map[string]string{
		"an ID as a number":   "- { stepID: 7, handle: done, kind: termination, maxRetries: 2 }",
		"a plain id":          "- { id: 7, handle: done, kind: termination, maxRetries: 2 }",
		"names in lower case": "- { stepid: \"7\", handle: done, kind: termination, maxretries: 2 }",
	} {
		t.Run("read with "+name, func(t *testing.T) {
			var n yaml.Node
			require.NoError(t, yaml.Unmarshal([]byte(src), &n))
			var steps types.NgAutomationStepSet
			require.NoError(t, decodeTAQPart(n.Content[0], "stepID", &steps))
			require.Len(t, steps, 1)
			require.Equal(t, uint64(7), steps[0].ID)
			require.Equal(t, "termination", steps[0].Kind)
			require.Equal(t, 2, steps[0].MaxRetries)
		})
	}

	t.Run("anything but a list is refused", func(t *testing.T) {
		var n yaml.Node
		require.NoError(t, yaml.Unmarshal([]byte("handle: nope"), &n))
		var steps types.NgAutomationStepSet
		require.Error(t, decodeTAQPart(n.Content[0], "stepID", &steps))
	})
}
