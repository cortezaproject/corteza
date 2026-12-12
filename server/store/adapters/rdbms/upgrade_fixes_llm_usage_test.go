package rdbms_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store/adapters/rdbms"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/postgres"
	systemModel "github.com/crusttech/human/server/system/model"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/testdb"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TL;DR: on Postgres, a database whose llm_usages table predates rel_chat_room
// gains the column on upgrade; its existing calls name no room, and new calls
// keep theirs. Runs only when the test database (testdb) is PostgreSQL;
// drivers/sqlite has the same check through a whole upgrade.
// Example: a call stored before the column existed reads back with room 0
// after the fix; a call recorded for room 77 afterwards reads back with 77; a
// second run of the fix changes nothing.
func TestFixAddRelChatRoomOnLlmUsages(t *testing.T) {
	dsn := testdb.DSN()
	if !strings.HasPrefix(dsn, postgres.SCHEMA) {
		t.Skip("PostgreSQL only, and INTEGRATION_DSN names none")
	}

	ctx := context.Background()
	id.Init(ctx)

	storer, err := postgres.Connect(ctx, dsn)
	require.NoError(t, err)
	s := storer.(*rdbms.Store)
	_, err = s.DB.ExecContext(ctx, "DROP TABLE IF EXISTS llm_usages")
	require.NoError(t, err)
	addRelChatRoomOnLlmUsages(t, s)
}

func addRelChatRoomOnLlmUsages(t *testing.T, s *rdbms.Store) {
	var (
		ctx = context.Background()
		req = require.New(t)
		err error
	)

	old := *systemModel.LlmUsage
	old.Attributes = nil
	for _, a := range systemModel.LlmUsage.Attributes {
		if a.Ident != "ChatRoomID" {
			old.Attributes = append(old.Attributes, a)
		}
	}
	req.NoError(rdbms.CreateTablesFromModels(ctx, zap.NewNop(), s.DataDefiner, dal.ModelSet{&old}))

	before := id.Next()
	_, err = s.DB.ExecContext(ctx, s.DB.Rebind(`INSERT INTO llm_usages
		(id, rel_tenant, rel_project, rel_agent, rel_conversation, rel_llm_provider, model, kind,
		 input_tokens, cache_read_tokens, cache_write_tokens, output_tokens, created_at, created_by)
		VALUES (?, 0, 0, 1, 2, 3, 'opus', 'turn', 10, 0, 0, 1, ?, 4)`), before, time.Now())
	req.NoError(err)

	_, err = s.LookupLlmUsageByID(ctx, before)
	req.Error(err, "the model reads a column the old table lacks")

	req.NoError(rdbms.Fix_2026_11_19_addRelChatRoomOnLlmUsages(ctx, s))
	req.NoError(rdbms.Fix_2026_11_19_addRelChatRoomOnLlmUsages(ctx, s))

	got, err := s.LookupLlmUsageByID(ctx, before)
	req.NoError(err)
	req.Zero(got.ChatRoomID)

	after := &types.LlmUsage{ID: id.Next(), AgentID: 1, ConversationID: 2, LlmProviderID: 3, ChatRoomID: 77, Kind: "turn", CreatedAt: time.Now()}
	req.NoError(s.CreateLlmUsage(ctx, after))
	got, err = s.LookupLlmUsageByID(ctx, after.ID)
	req.NoError(err)
	req.Equal(uint64(77), got.ChatRoomID)
}
