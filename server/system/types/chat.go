package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	ChatRoomFilter struct {
		ChatRoomID []uint64     `json:"roomID"`
		TenantID   uint64       `json:"tenantID,string,omitempty"`
		Kind       string       `json:"kind,omitempty"`
		DirectKey  string       `json:"-"`
		Deleted    filter.State `json:"deleted"`

		filter.Sorting
		filter.Paging
	}

	ChatMemberFilter struct {
		RoomID []uint64
		UserID uint64
		Limit  uint
	}

	ChatMessageFilter struct {
		ChatMessageID []uint64     `json:"messageID"`
		RoomID        uint64       `json:"roomID,string,omitempty"`
		Deleted       filter.State `json:"deleted"`

		filter.Sorting
		filter.Paging
	}

	// ChatRoomView is a room as one of its members sees it.
	ChatRoomView struct {
		*ChatRoom

		Members []*ChatMember `json:"members"`
		// Messages newer than the viewer last read.
		Unread int `json:"unread"`
		// The viewer's own place in the room.
		LastReadSeq int          `json:"lastReadSeq"`
		LastMessage *ChatMessage `json:"lastMessage,omitempty"`

		CanUpdate        bool `json:"canUpdate"`
		CanManageMembers bool `json:"canManageMembers"`
		CanLeave         bool `json:"canLeave"`
	}
)

const (
	// A named room people are added to, or a private conversation between a
	// fixed set of people.
	ChatRoomKindRoom   = "room"
	ChatRoomKindDirect = "direct"

	// An owner renames the room and adds or removes people; a member reads
	// and posts.
	ChatMemberOwner  = "owner"
	ChatMemberMember = "member"

	// The most people a private conversation holds.
	ChatDirectMaxMembers = 8
)

// FindByUserID is userID's place among the members, nil when they are not
// one of them.
func (set ChatMemberSet) FindByUserID(userID uint64) *ChatMember {
	for _, m := range set {
		if m.UserID == userID {
			return m
		}
	}
	return nil
}

// DiffState is the message as the action log keeps it: that it exists and
// where, not what it says.
func (m ChatMessage) DiffState() any {
	type plain ChatMessage
	return struct {
		*plain
		Body *struct{} `json:"body,omitempty"`
	}{plain: (*plain)(&m)}
}
