package sqlite_test

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TL;DR: booting on a database whose llm_usages table predates rel_chat_room
// adds the column; the calls already stored name no room, and calls recorded
// afterwards keep theirs.
// Example: one call is stored in the old table; after the upgrade it reads
// back with room 0, a call recorded for room 77 reads back with 77, and a
// second boot changes nothing.
func TestUpgradeAddsRelChatRoomOnLlmUsages(t *testing.T) {
	ctx := context.Background()
	id.Init(ctx)

	storer, err := sqlite.Connect(ctx, "sqlite3://file:upgrade_llm_usages?mode=memory&cache=shared")
	require.NoError(t, err)
	s := storer.(*rdbms.Store)

	_, err = s.DB.ExecContext(ctx, `CREATE TABLE llm_usages (
		id BIGINT NOT NULL PRIMARY KEY, rel_tenant BIGINT NOT NULL DEFAULT 0, rel_project BIGINT NOT NULL DEFAULT 0,
		rel_agent BIGINT NOT NULL, rel_conversation BIGINT NOT NULL, rel_llm_provider BIGINT NOT NULL,
		model VARCHAR(256) NOT NULL, kind VARCHAR(32) NOT NULL, input_tokens INTEGER NOT NULL,
		cache_read_tokens INTEGER NOT NULL, cache_write_tokens INTEGER NOT NULL, output_tokens INTEGER NOT NULL,
		created_at TIMESTAMP NOT NULL, created_by BIGINT NOT NULL)`)
	require.NoError(t, err)

	before := id.Next()
	_, err = s.DB.ExecContext(ctx, `INSERT INTO llm_usages VALUES (?, 0, 0, 1, 2, 3, 'opus', 'turn', 10, 0, 0, 1, ?, 4)`, before, time.Now())
	require.NoError(t, err)

	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))

	got, err := s.LookupLlmUsageByID(ctx, before)
	require.NoError(t, err)
	require.Zero(t, got.ChatRoomID)

	after := &types.LlmUsage{ID: id.Next(), AgentID: 1, ConversationID: 2, LlmProviderID: 3, ChatRoomID: 77, Kind: "turn", CreatedAt: time.Now()}
	require.NoError(t, s.CreateLlmUsage(ctx, after))
	got, err = s.LookupLlmUsageByID(ctx, after.ID)
	require.NoError(t, err)
	require.Equal(t, uint64(77), got.ChatRoomID)
}
