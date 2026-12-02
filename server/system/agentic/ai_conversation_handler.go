package agentic

import (
	"context"
	"fmt"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

const (
	conversationMessagesDefault = 30
	conversationMessagesMax     = 100
)

var (
	// findConversation reads one conversation; the service refuses a caller
	// who neither started it nor may read conversations.
	findConversation = func(ctx context.Context, id uint64) (*sysTypes.AiConversation, error) {
		return sysService.DefaultAiConversation.FindByID(ctx, id)
	}
	// searchConversations lists conversations; the service narrows the list
	// to the caller's own when they may not search everyone's.
	searchConversations = func(ctx context.Context, f sysTypes.AiConversationFilter) (sysTypes.AiConversationSet, sysTypes.AiConversationFilter, error) {
		return sysService.DefaultAiConversation.Search(ctx, f)
	}
)

// Declarations for these handlers are in ai_conversation_tools.go.
type aiConversationHandler struct {
	reg toolRegistrar
}

func AiConversationHandler(reg toolRegistrar) *aiConversationHandler {
	h := &aiConversationHandler{reg: reg}
	h.register()
	return h
}

type (
	conversationItem struct {
		src        toolkit.Resource
		ID         uint64     `json:"aiConversationID,string"`
		AgentID    uint64     `json:"agentID,string"`
		Title      string     `json:"title,omitempty"`
		Messages   int        `json:"messageCount"`
		TokenCount int        `json:"tokenCount"`
		CreatedBy  uint64     `json:"createdBy,string"`
		CreatedAt  time.Time  `json:"createdAt"`
		UpdatedAt  *time.Time `json:"updatedAt,omitempty"`
	}

	conversationMessage struct {
		N           int                                 `json:"n"`
		Role        string                              `json:"role"`
		Content     string                              `json:"content"`
		ToolCalls   []sysTypes.AiConversationToolCall   `json:"toolCalls,omitempty"`
		ToolResults []sysTypes.AiConversationToolResult `json:"toolResults,omitempty"`
		Thinking    string                              `json:"thinking,omitempty"`
		Code        string                              `json:"code,omitempty"`
		Detail      map[string]string                   `json:"detail,omitempty"`
		CreatedAt   *time.Time                          `json:"createdAt,omitempty"`
	}

	conversationView struct {
		conversationItem
		FromMessage int                   `json:"fromMessage"`
		NextMessage *int                  `json:"nextMessage,omitempty"`
		List        []conversationMessage `json:"messages"`
	}
)

func newConversationItem(c *sysTypes.AiConversation) conversationItem {
	return conversationItem{
		src: c,
		ID:  c.ID, AgentID: c.AgentID, Title: c.Title, Messages: len(c.Messages), TokenCount: c.TokenCount,
		CreatedBy: c.CreatedBy, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
}

func (h *aiConversationHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// The reference param is never Required (§8.1), so an empty ref lists.
	if toolkit.Str(args, "aiConversation") != "" {
		return h.one(ctx, args)
	}

	f := sysTypes.AiConversationFilter{Query: toolkit.Str(args, "query")}
	if ref := toolkit.Str(args, "agent"); ref != "" {
		a, err := findAgent(ctx, ref)
		if err != nil {
			return nil, err
		}
		f.AgentID = a.ID
	}

	startedBy := toolkit.Str(args, "startedBy")
	if toolkit.Bool(args, "mine") {
		if startedBy != "" {
			return nil, fmt.Errorf("ask for your own conversations with mine, or for one person's with startedBy, not both")
		}
		f.CreatedBy = auth.GetIdentityFromContext(ctx).Identity()
	} else if startedBy != "" {
		if f.CreatedBy, err = toolkit.ReqID(args, "startedBy"); err != nil {
			return nil, err
		}
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}
	if f.Sorting, err = filter.NewSorting("createdAt DESC"); err != nil {
		return nil, toolkit.Errf("conversation search", err)
	}

	set, out, err := searchConversations(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("conversation search", err)
	}

	items := make([]conversationItem, 0, len(set))
	for _, c := range set {
		items = append(items, newConversationItem(c))
	}
	return toolkit.JSONResult(map[string]any{
		"conversations":  items,
		"nextPageCursor": out.NextPage,
	})
}

func (h *aiConversationHandler) one(ctx context.Context, args map[string]any) (*mcp.CallToolResult, error) {
	id, err := toolkit.ReqID(args, "aiConversation")
	if err != nil {
		return nil, err
	}
	c, err := findConversation(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("conversation lookup", err)
	}

	from, limit := argInt(args, "fromMessage", 0), argInt(args, "messageLimit", conversationMessagesDefault)
	from = min(max(from, 0), len(c.Messages))
	limit = min(max(limit, 1), conversationMessagesMax)
	to := min(from+limit, len(c.Messages))

	out := conversationView{conversationItem: newConversationItem(c), FromMessage: from, List: make([]conversationMessage, 0, to-from)}
	for i := from; i < to; i++ {
		m := c.Messages[i]
		out.List = append(out.List, conversationMessage{
			N: i, Role: m.Role, Content: m.Content, ToolCalls: m.ToolCalls, ToolResults: m.ToolResults,
			Thinking: m.Thinking, Code: m.Code, Detail: m.Detail, CreatedAt: m.CreatedAt,
		})
	}
	if to < len(c.Messages) {
		out.NextMessage = &to
	}
	return toolkit.JSONResult(out)
}

// argInt reads a whole-number argument, def when it is absent.
func argInt(args map[string]any, key string, def int) int {
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	}
	return def
}

func (i conversationItem) ItemSource() toolkit.Resource { return i.src }
