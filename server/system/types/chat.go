package types

import (
	"slices"
	"strconv"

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

	ChatReactionFilter struct {
		MessageID []uint64
		Limit     uint
	}

	// ChatReactionGroup is one emoji on a message and the people who put it
	// there, in the order they did.
	ChatReactionGroup struct {
		Emoji   string   `json:"emoji"`
		UserIDs []string `json:"userIDs"`
	}

	// ChatMessageView is a message with the emoji on it, and the message it
	// replies to as that message is now.
	ChatMessageView struct {
		*ChatMessage

		Reactions []*ChatReactionGroup `json:"reactions"`
		Quote     *ChatQuote           `json:"quote,omitempty"`
	}

	// ChatQuote is the message a reply answers: who wrote it and its text as
	// it is now, none once it was deleted.
	ChatQuote struct {
		MessageID   uint64 `json:"messageID,string"`
		CreatedBy   uint64 `json:"createdBy,string"`
		Body        string `json:"body"`
		Deleted     bool   `json:"deleted,omitempty"`
		Attachments int    `json:"attachments,omitempty"`
		// The assistant's name, when the message is its answer.
		Assistant string `json:"assistant,omitempty"`
		// The assistant's face, when the message is its answer.
		AssistantFace *ChatAgentFace `json:"assistantFace,omitempty"`
	}

	// ChatAgentFace is how an agent is drawn: the release's marker on a
	// shipped agent, else its own icon and colour.
	ChatAgentFace struct {
		System string `json:"system,omitempty"`
		Icon   string `json:"icon,omitempty"`
		Color  string `json:"color,omitempty"`
	}

	// ChatRoomView is a room as one of its members sees it.
	ChatRoomView struct {
		*ChatRoom

		Members []*ChatRoomMember `json:"members"`
		// Messages newer than the viewer last read.
		Unread int `json:"unread"`
		// The viewer's own place in the room.
		LastReadSeq int `json:"lastReadSeq"`
		// Members carry how far each has read; their lastReadSeq is 0 otherwise.
		ReadReceipts bool         `json:"readReceipts"`
		LastMessage  *ChatMessage `json:"lastMessage,omitempty"`
		// The face of the agent that answers @Human in the room; none while
		// no agent can.
		AssistantFace *ChatAgentFace `json:"assistantFace,omitempty"`

		// How loudly the room reaches the viewer: all, muted, or empty for
		// mentions and replies only.
		Notify string `json:"notify"`
		// The viewer's unread bells from the room are also emailed.
		Email bool `json:"email"`
		// The instance sends such emails at all.
		EmailsOn bool `json:"emailsOn"`
		// The instance lets conversations ring the bell at all.
		BellsOn bool `json:"bellsOn"`
		// The viewer asked to see the room as unread until they open it again.
		MarkedUnread bool `json:"markedUnread"`

		// Posts, replies, reacts and sends files.
		CanSend bool `json:"canSend"`
		// Changes the text of messages the viewer wrote.
		CanEdit bool `json:"canEdit"`
		// Deletes messages the viewer wrote.
		CanDelete bool `json:"canDelete"`
		// Renames the room and changes its icon.
		CanUpdate bool `json:"canUpdate"`
		// Adds people and removes members; an owner removes anyone.
		CanManageMembers bool `json:"canManageMembers"`
		CanLeave         bool `json:"canLeave"`
		// Makes people owners, moderators or members.
		CanSetRoles bool `json:"canSetRoles"`
		// Chooses the room's assistant and how much it reads.
		CanSetAssistant bool `json:"canSetAssistant"`
	}

	// ChatRoomMember is a person in a room as the room's view lists them.
	ChatRoomMember struct {
		*ChatMember

		// Deleted or suspended: they can be read about, not reached.
		Inactive bool `json:"inactive,omitempty"`

		// An inactive person's name, whom a list of people no longer holds.
		Name string `json:"name,omitempty"`
	}
)

// People are the room's members as stored.
func (v *ChatRoomView) People() ChatMemberSet {
	out := make(ChatMemberSet, 0, len(v.Members))
	for _, m := range v.Members {
		out = append(out, m.ChatMember)
	}
	return out
}

const (
	// A named room people are added to, or a private conversation between a
	// fixed set of people.
	ChatRoomKindRoom   = "room"
	ChatRoomKindDirect = "direct"

	// A person's role in a room. An owner does everything and gives roles;
	// a moderator renames the room, adds people and removes members; a member
	// reads and posts. What the instance fixes for every room, no role does.
	ChatMemberOwner     = "owner"
	ChatMemberModerator = "moderator"
	ChatMemberMember    = "member"

	// How loudly a room reaches one of its people; empty is mentions and
	// replies only.
	ChatNotifyAll   = "all"
	ChatNotifyMuted = "muted"

	// The most people a private conversation holds.
	ChatDirectMaxMembers = 8

	// The most different emoji one message holds.
	ChatMaxReactionEmoji = 20

	// The most files one message carries.
	ChatMaxAttachments = 10

	// The most links named in one call.
	ChatMaxLinks = 50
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
// where, and which files it carries, not what it says or what they are called.
func (m ChatMessage) DiffState() any {
	type plain ChatMessage
	if len(m.Meta.Attachments) > 0 {
		meta := *m.Meta.Clone()
		for i, a := range meta.Attachments {
			meta.Attachments[i] = ChatAttachment{AttachmentID: a.AttachmentID}
		}
		m.Meta = meta
	}
	return struct {
		*plain
		Body *struct{} `json:"body,omitempty"`
	}{plain: (*plain)(&m)}
}

// Groups is the reactions as one entry per emoji, in the order each emoji
// first appeared, its people in the order they reacted.
func (set ChatReactionSet) Groups() []*ChatReactionGroup {
	sorted := slices.Clone(set)
	slices.SortStableFunc(sorted, func(a, b *ChatReaction) int { return a.CreatedAt.Compare(b.CreatedAt) })

	out := []*ChatReactionGroup{}
	byEmoji := map[string]*ChatReactionGroup{}
	for _, r := range sorted {
		g := byEmoji[r.Emoji]
		if g == nil {
			g = &ChatReactionGroup{Emoji: r.Emoji, UserIDs: []string{}}
			byEmoji[r.Emoji] = g
			out = append(out, g)
		}
		g.UserIDs = append(g.UserIDs, strconv.FormatUint(r.UserID, 10))
	}
	return out
}
