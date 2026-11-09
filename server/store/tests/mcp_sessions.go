package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testMcpSessions(t *testing.T, s store.McpSessions) {
	var (
		ctx  = context.Background()
		req  = require.New(t)
		user = id.Next()
	)

	req.NoError(s.TruncateMcpSessions(ctx))

	ses := &types.McpSession{ID: id.Next(), TransportSession: "mcp-abc", UserID: user, ClientName: "claude-code", CreatedAt: time.Now(), LastCallAt: time.Now()}
	req.NoError(s.CreateMcpSession(ctx, ses, &types.McpSession{ID: id.Next(), TransportSession: "mcp-abc", UserID: id.Next(), CreatedAt: time.Now(), LastCallAt: time.Now()}))

	got, err := s.LookupMcpSessionByID(ctx, ses.ID)
	req.NoError(err)
	req.Equal("claude-code", got.ClientName)

	set, _, err := s.SearchMcpSessions(ctx, types.McpSessionFilter{TransportSession: "mcp-abc", UserID: user})
	req.NoError(err)
	req.Len(set, 1)
	req.Equal(ses.ID, set[0].ID)
}

func testMcpToolCalls(t *testing.T, s store.McpToolCalls) {
	var (
		ctx   = context.Background()
		req   = require.New(t)
		root  = id.Next()
		other = id.Next()
		s1    = id.Next()
		s2    = s1 + 10
		s3    = s1 + 20
	)

	call := func(session, rootProject uint64) *types.McpToolCall {
		return &types.McpToolCall{ID: id.Next(), SessionID: session, RootProjectID: rootProject, Tool: "system_project_lookup", CreatedAt: time.Now()}
	}

	req.NoError(s.TruncateMcpToolCalls(ctx))
	req.NoError(s.CreateMcpToolCall(ctx,
		call(s1, root), call(s1, root),
		call(s2, other),
		call(s3, root), call(s3, other),
	))

	t.Run("sessions in a project, newest first", func(t *testing.T) {
		ids, err := s.McpSessionIDsInProject(ctx, root, 0, 0)
		req.NoError(err)
		req.Equal([]uint64{s3, s1}, ids)
	})

	t.Run("paged", func(t *testing.T) {
		ids, err := s.McpSessionIDsInProject(ctx, root, 0, 1)
		req.NoError(err)
		req.Equal([]uint64{s3}, ids)

		ids, err = s.McpSessionIDsInProject(ctx, root, s3, 1)
		req.NoError(err)
		req.Equal([]uint64{s1}, ids)
	})

	t.Run("calls of a session", func(t *testing.T) {
		set, _, err := s.SearchMcpToolCalls(ctx, types.McpToolCallFilter{SessionID: []uint64{s3}})
		req.NoError(err)
		req.Len(set, 2)
	})
}
