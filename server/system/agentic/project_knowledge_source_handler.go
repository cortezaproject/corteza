package agentic

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/knowledge"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_knowledge_source_tools.go,
// in the same order.

// projectKnowledgeSources are the calls the knowledge source tools make; a
// variable so tests can stand in for the service.
var projectKnowledgeSources = struct {
	list    func(ctx context.Context, knowledgeBaseID uint64, paging filter.Paging) (sysTypes.KnowledgeSourceSet, sysTypes.KnowledgeSourceFilter, error)
	addFile func(ctx context.Context, knowledgeBaseID uint64, name, title string, size int64, fh io.ReadSeeker) (*sysTypes.KnowledgeSource, error)
	addURL  func(ctx context.Context, knowledgeBaseID uint64, address, title string) (*sysTypes.KnowledgeSource, error)
	refresh func(ctx context.Context, knowledgeBaseID, sourceID uint64) (*sysTypes.KnowledgeSource, error)
	remove  func(ctx context.Context, knowledgeBaseID, sourceID uint64) error
	search  func(ctx context.Context, knowledgeBaseIDs []uint64, query string, limit int) ([]sysService.KnowledgeHit, error)
}{
	list: func(ctx context.Context, id uint64, paging filter.Paging) (sysTypes.KnowledgeSourceSet, sysTypes.KnowledgeSourceFilter, error) {
		return sysService.DefaultKnowledge.Sources(ctx, id, paging)
	},
	addFile: func(ctx context.Context, id uint64, name, title string, size int64, fh io.ReadSeeker) (*sysTypes.KnowledgeSource, error) {
		return sysService.DefaultKnowledge.AddFile(ctx, id, name, title, size, fh, sysService.KnowledgeReader{})
	},
	addURL: func(ctx context.Context, id uint64, address, title string) (*sysTypes.KnowledgeSource, error) {
		return sysService.DefaultKnowledge.AddURL(ctx, id, address, title, sysService.KnowledgeReader{})
	},
	refresh: func(ctx context.Context, id, sourceID uint64) (*sysTypes.KnowledgeSource, error) {
		return sysService.DefaultKnowledge.Refresh(ctx, id, sourceID, sysService.KnowledgeReader{})
	},
	remove: func(ctx context.Context, id, sourceID uint64) error {
		return sysService.DefaultKnowledge.RemoveSource(ctx, id, sourceID)
	},
	search: func(ctx context.Context, ids []uint64, query string, limit int) ([]sysService.KnowledgeHit, error) {
		return sysService.DefaultKnowledge.Search(ctx, ids, query, limit)
	},
}

type ksItem struct {
	SourceID  string     `json:"sourceID"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	URL       string     `json:"url,omitempty"`
	Status    string     `json:"status"`
	Error     string     `json:"error,omitempty"`
	Passages  int        `json:"passages"`
	IndexedAt *time.Time `json:"indexedAt,omitempty"`
}

func ksItemOf(s *sysTypes.KnowledgeSource) ksItem {
	return ksItem{
		SourceID:  idStr(s.ID),
		Kind:      s.Kind,
		Title:     s.Title,
		URL:       s.URL,
		Status:    s.Status,
		Error:     s.Error,
		Passages:  s.Passages,
		IndexedAt: s.IndexedAt,
	}
}

func (h *projectHandler) knowledgeSourceLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	p, kb, args, err := knowledgeSourceArgs(ctx, req, false)
	if err != nil {
		return nil, err
	}

	pg, err := paging(args)
	if err != nil {
		return nil, err
	}
	set, out, err := projectKnowledgeSources.list(ctx, kb.ID, pg)
	if err != nil {
		return nil, toolkit.Errf("knowledge source list", err)
	}
	items := make([]ksItem, 0, len(set))
	for _, s := range set {
		items = append(items, ksItemOf(s))
	}
	return toolkit.JSONResultWith(map[string]any{
		"knowledgeBaseID": idStr(kb.ID),
		"sources":         items,
		"nextPageCursor":  out.NextPage,
	}, kbLinks(p))
}

func (h *projectHandler) knowledgeSourceCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	p, kb, args, err := knowledgeSourceArgs(ctx, req, true)
	if err != nil {
		return nil, err
	}

	var (
		address = strings.TrimSpace(toolkit.Str(args, "url"))
		text    = toolkit.Str(args, "text")
		title   = strings.TrimSpace(toolkit.Str(args, "title"))
		src     *sysTypes.KnowledgeSource
	)
	switch {
	case address != "" && text != "":
		return nil, fmt.Errorf("give 'url' or 'text', not both")
	case address != "":
		src, err = projectKnowledgeSources.addURL(ctx, kb.ID, address, title)
	case strings.TrimSpace(text) != "":
		name, nameErr := knowledgeTextName(toolkit.Str(args, "name"), title)
		if nameErr != nil {
			return nil, nameErr
		}
		src, err = projectKnowledgeSources.addFile(ctx, kb.ID, name, title, int64(len(text)), strings.NewReader(text))
	default:
		return nil, fmt.Errorf("give 'url' (a web page) or 'text' (the text to store)")
	}

	if src == nil {
		return nil, toolkit.Errf("knowledge source create", err)
	}
	return toolkit.JSONResultWith(ksItemOf(src), kbLinks(p))
}

func (h *projectHandler) knowledgeSourceRefresh(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	p, kb, args, err := knowledgeSourceArgs(ctx, req, true)
	if err != nil {
		return nil, err
	}
	sourceID, err := toolkit.ReqID(args, "source")
	if err != nil {
		return nil, err
	}

	src, err := projectKnowledgeSources.refresh(ctx, kb.ID, sourceID)
	if src == nil {
		return nil, toolkit.Errf("knowledge source refresh", err)
	}
	return toolkit.JSONResultWith(ksItemOf(src), kbLinks(p))
}

func (h *projectHandler) knowledgeSourceDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	_, kb, args, err := knowledgeSourceArgs(ctx, req, true)
	if err != nil {
		return nil, err
	}
	sourceID, err := toolkit.ReqID(args, "source")
	if err != nil {
		return nil, err
	}

	if err = projectKnowledgeSources.remove(ctx, kb.ID, sourceID); err != nil {
		return nil, toolkit.Errf("knowledge source delete", err)
	}
	return toolkit.Done("source %d removed from knowledge base %d", sourceID, kb.ID), nil
}

func (h *projectHandler) knowledgeBaseSearch(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	p, kb, args, err := knowledgeSourceArgs(ctx, req, false)
	if err != nil {
		return nil, err
	}
	query, err := toolkit.ReqStr(args, "query")
	if err != nil {
		return nil, err
	}
	limit := 5
	if raw := strings.TrimSpace(toolkit.Str(args, "limit")); raw != "" {
		if limit, err = strconv.Atoi(raw); err != nil || limit < 1 {
			return nil, fmt.Errorf("limit must be a whole number of at least 1")
		}
	}

	hits, err := projectKnowledgeSources.search(ctx, []uint64{kb.ID}, query, limit)
	if err != nil {
		return nil, toolkit.Errf("knowledge base search", err)
	}
	if hits == nil {
		hits = []sysService.KnowledgeHit{}
	}
	return toolkit.JSONResultWith(map[string]any{
		"knowledgeBaseID": idStr(kb.ID),
		"hits":            hits,
	}, kbLinks(p))
}

// knowledgeSourceArgs loads the project and its knowledge base a source tool
// names; a write needs the project to be a draft.
func knowledgeSourceArgs(ctx context.Context, req mcp.CallToolRequest, write bool) (*sysTypes.Project, *sysTypes.KnowledgeBase, map[string]any, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, nil, nil, err
	}

	var p *sysTypes.Project
	if write {
		p, err = requireDraftProject(ctx, projectID)
	} else if p, err = findProject(ctx, projectID); err != nil {
		err = toolkit.Errf("project lookup", err)
	}
	if err != nil {
		return nil, nil, nil, err
	}

	ref, err := toolkit.ReqRef(args, "knowledgeBase")
	if err != nil {
		return nil, nil, nil, err
	}
	kb, err := knowledgeBaseOf(ctx, p, ref, filter.StateExcluded)
	if err != nil {
		return nil, nil, nil, err
	}
	return p, kb, args, nil
}

// knowledgeTextName is the file name text is stored under: the name given,
// which must be of a text format, or the title as a Markdown file.
func knowledgeTextName(name, title string) (string, error) {
	if name = strings.TrimSpace(name); name == "" {
		base := strings.Map(func(r rune) rune {
			if strings.ContainsRune(`/\:*?"<>|`, r) {
				return '-'
			}
			return r
		}, title)
		if base == "" {
			base = "text"
		}
		return base + ".md", nil
	}

	switch knowledge.FormatOf(name, "") {
	case knowledge.FormatText, knowledge.FormatMarkdown, knowledge.FormatCSV, knowledge.FormatHTML:
		return name, nil
	}
	return "", fmt.Errorf("name %q must end .md, .txt, .csv or .html", name)
}
