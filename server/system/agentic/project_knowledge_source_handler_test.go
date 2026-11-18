package agentic

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/crusttech/human/server/pkg/filter"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ksCalls struct {
	files   map[string]string // name -> text
	titles  []string
	urls    []string
	removed []uint64
	limits  []int
	kbIDs   []uint64
}

// withKSFakes stands in for the knowledge service on top of withKBFakes.
func withKSFakes(t *testing.T) *ksCalls {
	t.Helper()
	withKBFakes(t)

	calls := &ksCalls{files: map[string]string{}}
	orig := projectKnowledgeSources
	t.Cleanup(func() { projectKnowledgeSources = orig })

	projectKnowledgeSources.list = func(_ context.Context, id uint64, p filter.Paging) (sysTypes.KnowledgeSourceSet, sysTypes.KnowledgeSourceFilter, error) {
		calls.kbIDs = append(calls.kbIDs, id)
		calls.limits = append(calls.limits, int(p.Limit))
		return sysTypes.KnowledgeSourceSet{
			{ID: 1, Kind: "url", Title: "Returns", URL: "https://example.com/r", Status: "ready", Passages: 3},
			{ID: 2, Kind: "file", Title: "scan.pdf", Status: "failed", Error: "no text was found"},
		}, sysTypes.KnowledgeSourceFilter{}, nil
	}
	projectKnowledgeSources.addFile = func(_ context.Context, id uint64, name, title string, _ int64, fh io.ReadSeeker) (*sysTypes.KnowledgeSource, error) {
		b, _ := io.ReadAll(fh)
		calls.files[name] = string(b)
		calls.titles = append(calls.titles, title)
		calls.kbIDs = append(calls.kbIDs, id)
		return &sysTypes.KnowledgeSource{ID: 9, Kind: "file", Title: name, Status: "ready", Passages: 1}, nil
	}
	projectKnowledgeSources.addURL = func(_ context.Context, id uint64, address, _ string) (*sysTypes.KnowledgeSource, error) {
		calls.urls = append(calls.urls, address)
		src := &sysTypes.KnowledgeSource{ID: 10, Kind: "url", URL: address, Status: "failed", Error: "the page could not be fetched"}
		return src, errors.New("the page could not be fetched")
	}
	projectKnowledgeSources.refresh = func(_ context.Context, _, sourceID uint64) (*sysTypes.KnowledgeSource, error) {
		if sourceID != 1 {
			return nil, errors.New("knowledge source not found")
		}
		return &sysTypes.KnowledgeSource{ID: 1, Kind: "url", Status: "ready"}, nil
	}
	projectKnowledgeSources.remove = func(_ context.Context, _, sourceID uint64) error {
		calls.removed = append(calls.removed, sourceID)
		return nil
	}
	projectKnowledgeSources.search = func(_ context.Context, ids []uint64, _ string, limit int) ([]sysService.KnowledgeHit, error) {
		calls.kbIDs = append(calls.kbIDs, ids...)
		calls.limits = append(calls.limits, limit)
		return []sysService.KnowledgeHit{{Kind: "url", KnowledgeBaseID: 300, Title: "Returns", Text: "Send items back within 30 days."}}, nil
	}
	return calls
}

func TestProjectKnowledgeSourceTools(t *testing.T) {
	reg := projectTools(t)

	t.Run("lookup lists a knowledge base's sources with their status", func(t *testing.T) {
		calls := withKSFakes(t)
		out, err := reg.call(t, "system_project_knowledge_source_lookup", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "limit": "10",
		})
		require.NoError(t, err)
		assert.Equal(t, []uint64{300}, calls.kbIDs)
		assert.Equal(t, []int{10}, calls.limits)
		sources := out["sources"].([]any)
		require.Len(t, sources, 2)
		failed := sources[1].(map[string]any)
		assert.Equal(t, "failed", failed["status"])
		assert.Equal(t, "no text was found", failed["error"])
	})

	t.Run("text is stored as a file named after the title", func(t *testing.T) {
		calls := withKSFakes(t)
		_, err := reg.call(t, "system_project_knowledge_source_create", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "title": "Opening hours / summer", "text": "# Hours\n\nNine to five.",
		})
		require.NoError(t, err)
		assert.Equal(t, map[string]string{"Opening hours - summer.md": "# Hours\n\nNine to five."}, calls.files)
		assert.Equal(t, []string{"Opening hours / summer"}, calls.titles)

		_, err = reg.call(t, "system_project_knowledge_source_create", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "text": "a,b", "name": "prices.csv",
		})
		require.NoError(t, err)
		assert.Contains(t, calls.files, "prices.csv")

		_, err = reg.call(t, "system_project_knowledge_source_create", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "text": "x", "name": "report.pdf",
		})
		require.ErrorContains(t, err, "must end .md, .txt, .csv or .html")
	})

	t.Run("a page that fails is returned with its reason, not as an error", func(t *testing.T) {
		calls := withKSFakes(t)
		out, err := reg.call(t, "system_project_knowledge_source_create", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "300", "url": "https://example.com/missing",
		})
		require.NoError(t, err)
		assert.Equal(t, []string{"https://example.com/missing"}, calls.urls)
		assert.Equal(t, "failed", out["status"])
		assert.Equal(t, "the page could not be fetched", out["error"])
	})

	t.Run("create takes exactly one of url and text", func(t *testing.T) {
		calls := withKSFakes(t)
		_, err := reg.call(t, "system_project_knowledge_source_create", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "url": "https://example.com", "text": "x",
		})
		require.ErrorContains(t, err, "not both")
		_, err = reg.call(t, "system_project_knowledge_source_create", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics",
		})
		require.ErrorContains(t, err, "give 'url'")
		assert.Empty(t, calls.urls)
		assert.Empty(t, calls.files)
	})

	t.Run("writes need a draft and the project's own knowledge base", func(t *testing.T) {
		calls := withKSFakes(t)
		_, err := reg.call(t, "system_project_knowledge_source_delete", map[string]any{
			"projectID": pid(activeProjectID), "knowledgeBase": "300", "source": "1",
		})
		require.ErrorContains(t, err, "not a draft")
		_, err = reg.call(t, "system_project_knowledge_source_delete", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "400", "source": "1",
		})
		require.ErrorContains(t, err, "does not belong to project")
		assert.Empty(t, calls.removed)

		_, err = reg.call(t, "system_project_knowledge_source_delete", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "source": "1",
		})
		require.NoError(t, err)
		assert.Equal(t, []uint64{1}, calls.removed)
	})

	t.Run("refresh of an unknown source is an error", func(t *testing.T) {
		withKSFakes(t)
		_, err := reg.call(t, "system_project_knowledge_source_refresh", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "source": "77",
		})
		require.ErrorContains(t, err, "knowledge source not found")
	})

	t.Run("search passes the limit", func(t *testing.T) {
		calls := withKSFakes(t)
		out, err := reg.call(t, "system_project_knowledge_base_search", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "query": "send back", "limit": "3",
		})
		require.NoError(t, err)
		assert.Equal(t, []int{3}, calls.limits)
		assert.Equal(t, []uint64{300}, calls.kbIDs)
		hits := out["hits"].([]any)
		require.Len(t, hits, 1)
		assert.Equal(t, "Returns", hits[0].(map[string]any)["title"])

		_, err = reg.call(t, "system_project_knowledge_base_search", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "query": "x", "limit": "zero",
		})
		require.ErrorContains(t, err, "limit must be")
	})
}
