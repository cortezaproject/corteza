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

func testMcpToolCalls(t *testing.T, s store.Storer) {
	var (
		ctx     = context.Background()
		req     = require.New(t)
		root    = id.Next()
		other   = id.Next()
		u1, u2  = id.Next(), id.Next()
		base    = id.Next()
		s1      = base + 10
		s2      = base + 20
		s3      = base + 30
		s4      = base + 40
		s5      = base + 50
		s6      = base + 60
		s7      = base + 70
		now     = time.Now()
		weekAgo = now.Add(-7 * 24 * time.Hour)
	)

	session := func(sid, user uint64, client string, at time.Time) *types.McpSession {
		return &types.McpSession{ID: sid, TransportSession: "t", UserID: user, ClientName: client, TraceID: "trace-" + client, CreatedAt: at, LastCallAt: at}
	}
	call := func(sid, rootProject uint64, outcome string) *types.McpToolCall {
		return &types.McpToolCall{ID: id.Next(), SessionID: sid, RootProjectID: rootProject, Tool: "system_project_lookup", Outcome: outcome, CreatedAt: now}
	}

	req.NoError(s.TruncateMcpSessions(ctx))
	req.NoError(s.TruncateMcpToolCalls(ctx))
	req.NoError(s.CreateMcpSession(ctx,
		session(s1, u1, "Claude Code", weekAgo),
		session(s2, u2, "Claude Desktop", now),
		session(s3, u1, "Claude Desktop", now),
		session(s4, u2, "Claude Code", now),
		session(s5, u2, "Claude Code", now),
		session(s6, u1, "Claude Code", now),
		session(s7, u1, "Claude Code", now),
	))
	req.NoError(s.CreateMcpToolCall(ctx,
		call(s1, root, types.McpCallWrite),
		call(s2, other, types.McpCallRead),
		call(s3, root, types.McpCallRead), call(s3, other, types.McpCallWrite),
		call(s4, root, types.McpCallDenied), call(s4, 0, types.McpCallFailed),
		call(s5, 0, types.McpCallFailed),
		call(s6, root, types.McpCallRead), call(s6, 0, types.McpCallFailed),
		call(s7, root, types.McpCallDenied), call(s7, root, types.McpCallWrite),
	))

	ids := func(q types.McpSessionQuery) []uint64 {
		out, err := s.McpSessionIDs(ctx, q)
		req.NoError(err)
		return out
	}
	inRoot := func(q types.McpSessionQuery) types.McpSessionQuery {
		q.RootProjectID = root
		return q
	}

	t.Run("sessions in a project chain, newest first", func(t *testing.T) {
		req.Equal([]uint64{s7, s6, s4, s3, s1}, ids(inRoot(types.McpSessionQuery{})))
	})

	t.Run("paged", func(t *testing.T) {
		req.Equal([]uint64{s7}, ids(inRoot(types.McpSessionQuery{Limit: 1})))
		req.Equal([]uint64{s3}, ids(inRoot(types.McpSessionQuery{BeforeSessionID: s4, Limit: 1})))
	})

	t.Run("status counts the chain's calls and those naming no project", func(t *testing.T) {
		req.Equal([]uint64{s7, s1}, ids(inRoot(types.McpSessionQuery{Statuses: []string{types.McpSessionApplied}})), "a write applies a session a refusal also marks")
		req.Equal([]uint64{s3}, ids(inRoot(types.McpSessionQuery{Statuses: []string{types.McpSessionReadOnly}})))
		req.Equal([]uint64{s4}, ids(inRoot(types.McpSessionQuery{Statuses: []string{types.McpSessionDenied}})))
		req.Equal([]uint64{s6}, ids(inRoot(types.McpSessionQuery{Statuses: []string{types.McpSessionFailed}})))
		req.Equal([]uint64{s7, s6, s1}, ids(inRoot(types.McpSessionQuery{Statuses: []string{types.McpSessionApplied, types.McpSessionFailed}})))
	})

	t.Run("person, client and start", func(t *testing.T) {
		req.Equal([]uint64{s4}, ids(inRoot(types.McpSessionQuery{UserIDs: []uint64{u2}})))
		req.Equal([]uint64{s3}, ids(inRoot(types.McpSessionQuery{ClientNames: []string{"Claude Desktop"}})))
		from := now.Add(-24 * time.Hour)
		req.Equal([]uint64{s7, s6, s4, s3}, ids(inRoot(types.McpSessionQuery{From: &from})))
	})

	t.Run("search: a tool, the client, or a person it names", func(t *testing.T) {
		req.Equal([]uint64{s3}, ids(inRoot(types.McpSessionQuery{Search: "desktop"})), "the client, ignoring case")
		req.Equal([]uint64{s7, s6, s4, s3, s1}, ids(inRoot(types.McpSessionQuery{Search: "PROJECT_LOOKUP"})), "a tool")
		req.Equal([]uint64{s4}, ids(inRoot(types.McpSessionQuery{Search: "nobody", SearchUserIDs: []uint64{u2}})), "a person")
		req.Empty(ids(inRoot(types.McpSessionQuery{Search: "nothing like it"})))
		req.Equal([]uint64{s3}, ids(inRoot(types.McpSessionQuery{Search: "desktop", Limit: 1})), "and paged")
	})

	t.Run("every session, counted from all its calls", func(t *testing.T) {
		req.Equal([]uint64{s7, s6, s5, s4, s3, s2, s1}, ids(types.McpSessionQuery{}))
		req.Equal([]uint64{s7, s3, s1}, ids(types.McpSessionQuery{Statuses: []string{types.McpSessionApplied}}))
		req.Equal([]uint64{s6, s5}, ids(types.McpSessionQuery{Statuses: []string{types.McpSessionFailed}}))
	})

	t.Run("by the chains called into, 0 for no project", func(t *testing.T) {
		req.Equal([]uint64{s6, s5, s4}, ids(types.McpSessionQuery{ProjectIDs: []uint64{0}}))
		req.Equal([]uint64{s3, s2}, ids(types.McpSessionQuery{ProjectIDs: []uint64{other}}))
	})

	t.Run("facets", func(t *testing.T) {
		fc, err := s.McpSessionFacets(ctx, types.McpSessionQuery{RootProjectID: root})
		req.NoError(err)
		req.ElementsMatch([]uint64{u1, u2}, fc.UserIDs)
		req.Equal([]string{"Claude Code", "Claude Desktop"}, fc.ClientNames)
		req.Empty(fc.RootProjectIDs)

		fc, err = s.McpSessionFacets(ctx, types.McpSessionQuery{})
		req.NoError(err)
		req.ElementsMatch([]uint64{0, root, other}, fc.RootProjectIDs)
	})

	t.Run("sessions by trace", func(t *testing.T) {
		set, _, err := s.SearchMcpSessions(ctx, types.McpSessionFilter{TraceID: []string{"trace-Claude Desktop"}})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("calls of a session", func(t *testing.T) {
		set, _, err := s.SearchMcpToolCalls(ctx, types.McpToolCallFilter{SessionID: []uint64{s3}})
		req.NoError(err)
		req.Len(set, 2)
	})
}
