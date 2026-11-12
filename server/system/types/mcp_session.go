package types

import (
	"time"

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
		TraceID          []string `json:"traceID,omitempty"`

		filter.Sorting
		filter.Paging
	}

	// McpSessionQuery picks the sessions of a history page, newest first.
	McpSessionQuery struct {
		// RootProjectID keeps the sessions with a call into that project
		// chain, their status counted from the calls into it and those naming
		// no project; 0 keeps every session, counted from all its calls.
		RootProjectID uint64
		// ProjectIDs keeps the sessions with a call into one of these chain
		// roots; 0 among them stands for a call naming no project.
		ProjectIDs  []uint64
		UserIDs     []uint64
		ClientNames []string
		// From keeps the sessions started at or after it.
		From     *time.Time
		Statuses []string
		// Search keeps the sessions whose MCP client or one of whose tools
		// names it, ignoring case, or that one of SearchUserIDs authorised.
		Search        string
		SearchUserIDs []uint64

		BeforeSessionID uint64
		Limit           uint
	}

	// McpSessionFacets are the people, MCP clients and chain roots of the
	// sessions a query's scope holds, for its filters to offer.
	McpSessionFacets struct {
		UserIDs        []uint64
		ClientNames    []string
		RootProjectIDs []uint64
	}

	McpToolCallFilter struct {
		SessionID []uint64 `json:"sessionID,omitempty"`

		filter.Sorting
		filter.Paging
	}
)
