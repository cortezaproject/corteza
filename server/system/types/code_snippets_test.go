package types

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSettingValue_FillCodeSnippetIDs(t *testing.T) {
	seq := 0
	next := func() string { seq++; return []string{"", "n1", "n2"}[seq] }

	t.Run("snippets without an id get one, the rest keep theirs and every field", func(t *testing.T) {
		v := &SettingValue{Name: CodeSnippetsSettingName}
		require.NoError(t, v.SetRawSetting(`[
			{"id":"keep","name":"a","script":"<script>1<2</script>","enabled":true},
			{"name":"b","script":"","enabled":false,"extra":1}
		]`))

		added, err := v.FillCodeSnippetIDs(next)
		require.NoError(t, err)
		require.True(t, added)
		require.JSONEq(t, `[
			{"id":"keep","name":"a","script":"<script>1<2</script>","enabled":true},
			{"id":"n1","name":"b","script":"","enabled":false,"extra":1}
		]`, v.Value.String())
		require.Contains(t, v.Value.String(), "1<2", "markup is stored unescaped")
	})

	t.Run("nothing to add leaves the value untouched", func(t *testing.T) {
		v := &SettingValue{Name: CodeSnippetsSettingName}
		require.NoError(t, v.SetRawSetting(`[{"id":"x","name":"a"}]`))

		added, err := v.FillCodeSnippetIDs(next)
		require.NoError(t, err)
		require.False(t, added)
		require.Equal(t, `[{"id":"x","name":"a"}]`, v.Value.String())
	})

	t.Run("other settings and empty values are ignored", func(t *testing.T) {
		other := &SettingValue{Name: "ui.studio.themes"}
		require.NoError(t, other.SetRawSetting(`[{"name":"a"}]`))
		added, err := other.FillCodeSnippetIDs(next)
		require.NoError(t, err)
		require.False(t, added)

		null := &SettingValue{Name: CodeSnippetsSettingName}
		require.NoError(t, null.SetRawSetting(`null`))
		added, err = null.FillCodeSnippetIDs(next)
		require.NoError(t, err)
		require.False(t, added)
	})
}

func TestSettingValue_StampCodeSnippets(t *testing.T) {
	var (
		t1   = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		t2   = t1.Add(time.Hour)
		next = func() string { return "minted" }
	)

	value := func(raw string) *SettingValue {
		v := &SettingValue{Name: CodeSnippetsSettingName}
		require.NoError(t, v.SetRawSetting(raw))
		return v
	}

	stored := value(`[
		{"id":"same","name":"a","createdAt":"2025-01-01T00:00:00Z"},
		{"id":"edited","name":"b","createdAt":"2025-01-01T00:00:00Z","updatedAt":"2025-06-01T00:00:00Z"},
		{"id":"legacy","name":"c"}
	]`)

	in := value(`[
		{"id":"same","name":"a","createdAt":"1999-01-01T00:00:00Z","updatedAt":"1999-01-01T00:00:00Z"},
		{"id":"edited","name":"b2"},
		{"id":"legacy","name":"c"},
		{"id":"fresh","name":"d"},
		{"name":"e"}
	]`)

	require.NoError(t, in.StampCodeSnippets(stored, next, t2))
	require.JSONEq(t, `[
		{"id":"same","name":"a","createdAt":"2025-01-01T00:00:00Z"},
		{"id":"edited","name":"b2","createdAt":"2025-01-01T00:00:00Z","updatedAt":"2026-01-02T04:04:05Z"},
		{"id":"legacy","name":"c"},
		{"id":"fresh","name":"d","createdAt":"2026-01-02T04:04:05Z"},
		{"id":"minted","name":"e","createdAt":"2026-01-02T04:04:05Z"}
	]`, in.Value.String(), "the caller's timestamps are ignored; unchanged snippets keep theirs")

	first := value(`[{"id":"x","name":"a"}]`)
	require.NoError(t, first.StampCodeSnippets(nil, next, t1))
	require.JSONEq(t, `[{"id":"x","name":"a","createdAt":"2026-01-02T03:04:05Z"}]`, first.Value.String())

	other := &SettingValue{Name: "ui.studio.themes"}
	require.NoError(t, other.SetRawSetting(`[{"name":"a"}]`))
	require.NoError(t, other.StampCodeSnippets(nil, next, t1))
	require.Equal(t, `[{"name":"a"}]`, other.Value.String())
}
