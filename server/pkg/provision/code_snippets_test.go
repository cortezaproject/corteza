package provision

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: stored snippets without an id get one on boot and keep it on the next.
func Test_codeSnippetIDs(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)
	s, err := sqlite.ConnectInMemory(ctx)
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	require.NoError(t, codeSnippetIDs(ctx, zap.NewNop(), s), "no setting is not an error")

	v := &types.SettingValue{Name: types.CodeSnippetsSettingName}
	require.NoError(t, v.SetRawSetting(`[{"name":"a","script":"<script></script>","enabled":true},{"id":"b1","name":"b"}]`))
	require.NoError(t, store.CreateSettingValue(ctx, s, v))

	read := func() []types.CodeSnippet {
		v, err := store.LookupSettingValueByNameOwnedBy(ctx, s, types.CodeSnippetsSettingName, 0)
		require.NoError(t, err)
		var out []types.CodeSnippet
		require.NoError(t, json.Unmarshal(v.Value, &out))
		return out
	}

	require.NoError(t, codeSnippetIDs(ctx, zap.NewNop(), s))
	first := read()
	require.Len(t, first, 2)
	require.NotEmpty(t, first[0].ID)
	require.Equal(t, "a", first[0].Name)
	require.Equal(t, "<script></script>", first[0].Script)
	require.Equal(t, "b1", first[1].ID)

	require.NoError(t, codeSnippetIDs(ctx, zap.NewNop(), s))
	require.Equal(t, first, read())
}
