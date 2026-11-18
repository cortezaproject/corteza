package tests

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testKnowledgeSources(t *testing.T, s store.KnowledgeSources) {
	var (
		ctx = context.Background()
		req = require.New(t)
		kbA = id.Next()
		kbB = id.Next()
		att = id.Next()
	)

	src := func(kb uint64, kind, title string) *types.KnowledgeSource {
		return &types.KnowledgeSource{ID: id.Next(), KnowledgeBaseID: kb, Kind: kind, Title: title, Status: "ready"}
	}

	req.NoError(s.TruncateKnowledgeSources(ctx))

	file := src(kbA, "file", "refunds.pdf")
	file.AttachmentID = att
	page := src(kbA, "url", "Returns")
	page.URL = "https://example.com/returns"
	req.NoError(s.CreateKnowledgeSource(ctx, file, page, src(kbB, "url", "Other")))

	t.Run("by knowledge base", func(t *testing.T) {
		set, _, err := s.SearchKnowledgeSources(ctx, types.KnowledgeSourceFilter{KnowledgeBaseID: []uint64{kbA}})
		req.NoError(err)
		req.Len(set, 2)
	})

	t.Run("by attachment", func(t *testing.T) {
		set, _, err := s.SearchKnowledgeSources(ctx, types.KnowledgeSourceFilter{AttachmentID: att})
		req.NoError(err)
		req.Len(set, 1)
		req.Equal(file.ID, set[0].ID)
	})

	t.Run("update and lookup", func(t *testing.T) {
		page.Status, page.Passages, page.Error = "failed", 0, "no text found"
		req.NoError(s.UpdateKnowledgeSource(ctx, page))

		got, err := s.LookupKnowledgeSourceByID(ctx, page.ID)
		req.NoError(err)
		req.Equal("failed", got.Status)
		req.Equal("no text found", got.Error)
		req.Equal("https://example.com/returns", got.URL)
	})

	t.Run("delete", func(t *testing.T) {
		req.NoError(s.DeleteKnowledgeSource(ctx, file))
		set, _, err := s.SearchKnowledgeSources(ctx, types.KnowledgeSourceFilter{KnowledgeBaseID: []uint64{kbA}})
		req.NoError(err)
		req.Len(set, 1)
	})
}

func testKnowledgePassages(t *testing.T, s store.KnowledgePassages) {
	var (
		ctx  = context.Background()
		req  = require.New(t)
		kb   = id.Next()
		srcA = id.Next()
		srcB = id.Next()
	)

	req.NoError(s.TruncateKnowledgePassages(ctx))

	var pp []*types.KnowledgePassage
	for i, text := range []string{"one", "two", "three"} {
		pp = append(pp, &types.KnowledgePassage{ID: id.Next(), KnowledgeBaseID: kb, SourceID: srcA, Ordinal: i, Ref: "p. 1", Text: text})
	}
	pp = append(pp, &types.KnowledgePassage{ID: id.Next(), KnowledgeBaseID: kb, SourceID: srcB, Text: "other"})
	req.NoError(s.CreateKnowledgePassage(ctx, pp...))

	set, _, err := s.SearchKnowledgePassages(ctx, types.KnowledgePassageFilter{SourceID: []uint64{srcA}})
	req.NoError(err)
	req.Len(set, 3)

	set, _, err = s.SearchKnowledgePassages(ctx, types.KnowledgePassageFilter{KnowledgeBaseID: []uint64{kb}})
	req.NoError(err)
	req.Len(set, 4)

	req.NoError(s.DeleteKnowledgePassage(ctx, pp[:3]...))
	set, _, err = s.SearchKnowledgePassages(ctx, types.KnowledgePassageFilter{KnowledgeBaseID: []uint64{kb}})
	req.NoError(err)
	req.Len(set, 1)
	req.Equal("other", set[0].Text)
}
