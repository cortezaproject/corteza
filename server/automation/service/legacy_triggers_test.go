package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// triggerProps returns a catalog trigger's properties as name → short label.
func triggerProps(t *testing.T, resourceType, eventType string) map[string]string {
	t.Helper()
	for _, tr := range ConstructLibrary().Triggers() {
		if tr.ResourceType == resourceType && tr.EventType == eventType {
			out := map[string]string{}
			for _, p := range tr.Properties {
				out[p.Name] = p.Meta.Short
			}
			return out
		}
	}
	t.Fatalf("no %s %s trigger in the catalog", resourceType, eventType)
	return nil
}

func TestRecordTriggerPropertiesFollowTheEvent(t *testing.T) {
	cases := []struct {
		event   string
		want    map[string]string
		missing []string
	}{
		{"beforeCreate", map[string]string{"record": "Created record", "recordValueErrors": "Value errors"}, []string{"oldRecord", "selected"}},
		{"afterCreate", map[string]string{"record": "Created record"}, []string{"oldRecord", "selected"}},
		{"afterUpdate", map[string]string{"record": "Updated record", "oldRecord": "Record before the update"}, []string{"selected"}},
		{"beforeDelete", map[string]string{"oldRecord": "Deleted record"}, []string{"record", "recordValueErrors", "selected"}},
		{"afterDelete", map[string]string{"oldRecord": "Deleted record"}, []string{"record", "recordValueErrors", "selected"}},
		{"afterUndelete", map[string]string{"oldRecord": "Restored record"}, []string{"record", "selected"}},
	}

	for _, c := range cases {
		t.Run(c.event, func(t *testing.T) {
			pp := triggerProps(t, "compose:record", c.event)
			for name, short := range c.want {
				require.Equal(t, short, pp[name], name)
			}
			require.Equal(t, "Module", pp["module"])
			require.Equal(t, "Namespace", pp["namespace"])
			for _, name := range c.missing {
				require.NotContains(t, pp, name)
			}
		})
	}
}

func TestUserTriggerPropertiesFollowTheEvent(t *testing.T) {
	require.Equal(t, map[string]string{"user": "Created user"}, triggerProps(t, "system:user", "afterCreate"))
	require.Equal(t, map[string]string{"oldUser": "Deleted user"}, triggerProps(t, "system:user", "afterDelete"))
	require.Equal(t,
		map[string]string{"user": "Updated user", "oldUser": "User before the update"},
		triggerProps(t, "system:user", "afterUpdate"))
	require.Equal(t,
		map[string]string{"user": "Suspended user", "oldUser": "User before the suspension"},
		triggerProps(t, "system:user", "beforeSuspend"))
}
