package types

import (
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
)

type (
	AiConversationMessages []AiConversationMessage

	AiConversationFilter struct {
		AiConversationID id.Uint64s   `json:"aiConversationID"`
		AgentID          uint64       `json:"agentID,string"`
		CreatedBy        uint64       `json:"createdBy,string"`
		CreatedFrom      *time.Time   `json:"createdFrom,omitempty"`
		Query            string       `json:"query"`
		Deleted          filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*AiConversation) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

// DiffState is the conversation as the action log keeps it: how many messages
// it holds, not what they say.
func (c AiConversation) DiffState() any {
	type plain AiConversation
	return struct {
		*plain
		Messages     *struct{} `json:"messages,omitempty"`
		MessageCount int       `json:"messageCount"`
	}{plain: (*plain)(&c), MessageCount: len(c.Messages)}
}
