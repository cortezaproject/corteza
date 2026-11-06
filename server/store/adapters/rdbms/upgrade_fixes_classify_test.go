package rdbms

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_classifyMeta(t *testing.T) {
	incident := map[string]any{"fields": map[string]any{"impact": "multiple_users", "urgency": "high", "severity": "major"}}
	require.True(t, classifyMeta(incident, "critical"))
	require.Equal(t, "medium", incident["impact"])
	require.Equal(t, "high", incident["urgency"])
	require.Equal(t, map[string]any{"severity": "major"}, incident["fields"], "impact and urgency leave the fields")

	widespread := map[string]any{"fields": map[string]any{"impact": "widespread"}}
	classifyMeta(widespread, "low")
	require.Equal(t, []any{"high", "low"}, []any{widespread["impact"], widespread["urgency"]}, "urgency from the priority when the field is unset")

	for priority, want := range map[string][2]string{
		"critical": {"high", "high"}, "high": {"high", "medium"}, "medium": {"medium", "medium"}, "low": {"low", "low"},
	} {
		task := map[string]any{}
		classifyMeta(task, priority)
		require.Equal(t, []any{want[0], want[1]}, []any{task["impact"], task["urgency"]}, priority)
	}

	require.False(t, classifyMeta(incident, "low"), "a classified request is left alone")
	require.Equal(t, "medium", incident["impact"])
}

func Test_classifyRuleMeta(t *testing.T) {
	meta := map[string]any{"actions": []any{
		map[string]any{"type": "incident", "priority": "high", "fields": map[string]any{"impact": "single_user"}},
		map[string]any{"type": "task", "priority": "critical"},
	}}
	require.True(t, classifyRuleMeta(meta, ""))
	acts := meta["actions"].([]any)
	require.Equal(t, []any{"low", "high"}, []any{acts[0].(map[string]any)["impact"], acts[0].(map[string]any)["urgency"]},
		"single user at high priority: the urgency that comes closest to P2 in the low row")
	require.Equal(t, []any{"high", "high"}, []any{acts[1].(map[string]any)["impact"], acts[1].(map[string]any)["urgency"]})
	require.False(t, classifyRuleMeta(meta, ""), "classified actions are left alone")
	require.False(t, classifyRuleMeta(map[string]any{}, ""), "a rule with no actions has nothing to classify")
}
