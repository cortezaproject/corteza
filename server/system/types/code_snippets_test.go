package types

import (
	"testing"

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
