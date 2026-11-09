package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

// How an MCP tool call ended.
const (
	McpCallRead   = "read"
	McpCallWrite  = "write"
	McpCallDenied = "denied"
	McpCallFailed = "failed"
)

// What an MCP session amounts to, as one project sees it.
const (
	McpSessionApplied  = "applied"
	McpSessionReadOnly = "readOnly"
	McpSessionDenied   = "denied"
	McpSessionFailed   = "failed"
)

type (
	McpSessionFilter struct {
		SessionID        []uint64 `json:"sessionID,omitempty"`
		TransportSession string   `json:"transportSession,omitempty"`
		UserID           uint64   `json:"userID,string,omitempty"`

		filter.Sorting
		filter.Paging
	}

	McpToolCallFilter struct {
		SessionID []uint64 `json:"sessionID,omitempty"`

		filter.Sorting
		filter.Paging
	}
)
