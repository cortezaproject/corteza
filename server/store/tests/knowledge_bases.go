package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testKnowledgeBases(t *testing.T, s store.KnowledgeBases) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(handle string) *types.KnowledgeBase {
			return &types.KnowledgeBase{
				ID:        id.Next(),
				CreatedAt: time.Now(),
				Handle:    handle,
				Title:     "Test KB",
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.KnowledgeBase) {
			req := require.New(t)
			req.NoError(s.TruncateKnowledgeBases(ctx))
			res := makeNew(string(rand.Bytes(10)))
			req.NoError(s.CreateKnowledgeBase(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateKnowledgeBases(ctx))
		kb := makeNew("KnowledgeBaseCRUD")
		req.NoError(s.CreateKnowledgeBase(ctx, kb))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, kb := truncAndCreate(t)
		fetched, err := s.LookupKnowledgeBaseByID(ctx, kb.ID)
		req.NoError(err)
		req.Equal(kb.Handle, fetched.Handle)
		req.Equal(kb.ID, fetched.ID)
	})

	t.Run("lookup by project and handle", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateKnowledgeBases(ctx))
		kb := makeNew("kb_lookup")
		kb.ProjectID = 42
		req.NoError(s.CreateKnowledgeBase(ctx, kb))

		fetched, err := s.LookupKnowledgeBaseByProjectIDHandle(ctx, 42, "KB_LOOKUP")
		req.NoError(err)
		req.Equal(kb.ID, fetched.ID)

		_, err = s.LookupKnowledgeBaseByProjectIDHandle(ctx, 43, "kb_lookup")
		req.Error(err)
	})

	t.Run("handle is unique per project", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateKnowledgeBases(ctx))

		inProject := func(projectID uint64) *types.KnowledgeBase {
			kb := makeNew("kb_shared")
			kb.ProjectID = projectID
			return kb
		}

		req.NoError(s.CreateKnowledgeBase(ctx, inProject(1)))
		req.NoError(s.CreateKnowledgeBase(ctx, inProject(2)))
		req.Error(s.CreateKnowledgeBase(ctx, inProject(1)))
	})

	t.Run("search by project", func(t *testing.T) {
		req := require.New(t)
		req.NoError(s.TruncateKnowledgeBases(ctx))

		a, b := makeNew("kb_a"), makeNew("kb_b")
		a.ProjectID, b.ProjectID = 7, 8
		req.NoError(s.CreateKnowledgeBase(ctx, a, b))

		set, _, err := s.SearchKnowledgeBases(ctx, types.KnowledgeBaseFilter{ProjectID: 7})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(a.ID, set[0].ID)
	})

	t.Run("update", func(t *testing.T) {
		req, kb := truncAndCreate(t)
		kb.Title = "Updated"
		req.NoError(s.UpdateKnowledgeBase(ctx, kb))
		fetched, err := s.LookupKnowledgeBaseByID(ctx, kb.ID)
		req.NoError(err)
		req.Equal("Updated", fetched.Title)
	})

	t.Run("delete", func(t *testing.T) {
		req, kb := truncAndCreate(t)
		req.NoError(s.DeleteKnowledgeBaseByID(ctx, kb.ID))
	})
}
