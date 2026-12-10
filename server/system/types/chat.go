package types

import (
	"slices"
	"strconv"
	"time"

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

	// ChatActivityFilter is the messages ChatActivity counts: those posted
	// since a time, in one tenant or, with none, every one.
	ChatActivityFilter struct {
		TenantID uint64
		Since    time.Time
	}

	// ChatActivityRow is how many messages one person posted in one room on
	// one day (YYYY-MM-DD).
	ChatActivityRow struct {
		Day      string
		RoomID   uint64
		AuthorID uint64
		Messages int
	}

	// ChatManagedFilter is which rooms and private conversations a manager
	// lists: of a kind (room, direct, or both when empty), in a state
	// (noOwner, quiet, deleted; empty for every one not deleted), and matching
	// a query against a room's name or the people in it.
	ChatManagedFilter struct {
		Kind   string `json:"kind,omitempty"`
		Status string `json:"status,omitempty"`
		Query  string `json:"query,omitempty"`
	}

	// ChatManagedRoom is a room or a private conversation as someone who
	// manages every room sees it: who is in it, how busy and how big it is,
	// never what it says.
	ChatManagedRoom struct {
		*ChatRoom

		Members []*ChatManagedMember `json:"members"`
		// Messages ever posted there, deleted ones included.
		Messages int `json:"messages"`
		// Files sent or uploaded there and not deleted, and their size.
		Files     int   `json:"files"`
		FileBytes int64 `json:"fileBytes"`
		// Someone who can still sign in owns it; a private conversation has
		// no owners and counts as owned.
		Owned bool `json:"owned"`
		// The instance lets rooms choose their own assistant.
		AssistantChoice bool `json:"assistantChoice"`
	}

	// ChatManagedMember is a person in a managed room: their role, when they
	// came and, where read receipts are shown, when they last read.
	ChatManagedMember struct {
		UserID     uint64     `json:"userID,string"`
		Role       string     `json:"role"`
		LastReadAt *time.Time `json:"lastReadAt,omitempty"`
		CreatedAt  time.Time  `json:"createdAt"`
		// Deleted or suspended, with the name a list of people no longer
		// holds.
		Inactive bool   `json:"inactive,omitempty"`
		Name     string `json:"name,omitempty"`
	}

	// ChatManagedFileFilter is which files a manager lists.
	ChatManagedFileFilter struct {
		RoomID  uint64 `json:"roomID,string,omitempty"`
		Query   string `json:"query,omitempty"`
		MinSize int64  `json:"minSize,omitempty"`
		Unsent  bool   `json:"unsent,omitempty"`
	}

	// ChatManagedFile is a file sent or uploaded in Messaging, as a manager
	// sees it: its type, how big, where and by whom, never its name or its
	// contents.
	ChatManagedFile struct {
		AttachmentID uint64 `json:"attachmentID,string"`
		// The file's type as its extension writes it (PDF, PNG), else its
		// media subtype; empty when neither says.
		Type      string    `json:"type"`
		Mimetype  string    `json:"mimetype"`
		Size      int64     `json:"size"`
		OwnerID   uint64    `json:"ownerID,string"`
		CreatedAt time.Time `json:"createdAt"`
		RoomID    uint64    `json:"roomID,string"`
		RoomKind  string    `json:"roomKind,omitempty"`
		RoomName  string    `json:"roomName,omitempty"`
		// A private conversation's people, which name it.
		People []string `json:"people,omitempty"`
		// The message it was sent with; 0 while it was never sent.
		MessageID uint64 `json:"messageID,string"`
	}

	// ChatHistoryEntry is one change to a conversation as the event log
	// keeps it: what was done, by whom, when, and to whom.
	ChatHistoryEntry struct {
		ActionID  uint64    `json:"actionID,string"`
		Action    string    `json:"action"`
		ActorID   uint64    `json:"actorID,string"`
		Timestamp time.Time `json:"timestamp"`
		UserID    uint64    `json:"userID,string,omitempty"`
		Role      string    `json:"role,omitempty"`
		People    int       `json:"people,omitempty"`
	}

	// ChatOverview is Messaging on the instance in figures.
	ChatOverview struct {
		Rooms  int `json:"rooms"`
		Direct int `json:"direct"`
		// Rooms no one who can sign in owns.
		Unowned int `json:"unowned"`
		// People who posted in the last 7 and 30 days, and everyone who can
		// sign in.
		Active7  int `json:"active7"`
		Active30 int `json:"active30"`
		People   int `json:"people"`
		// Messages posted in the last 7 days, and per day over the last 30,
		// oldest first.
		Messages7 int              `json:"messages7"`
		Days      []*ChatDayCount  `json:"days"`
		Busiest   []*ChatRoomCount `json:"busiest"`
		Files     int              `json:"files"`
		FileBytes int64            `json:"fileBytes"`
		Storage   []*ChatUserBytes `json:"storage"`
	}

	ChatDayCount struct {
		Day      string `json:"day"`
		Messages int    `json:"messages"`
	}

	// ChatRoomCount is how many messages a conversation had in the last 7
	// days; a private conversation is named by its people.
	ChatRoomCount struct {
		RoomID   uint64   `json:"roomID,string"`
		Kind     string   `json:"kind"`
		Name     string   `json:"name,omitempty"`
		People   []string `json:"people,omitempty"`
		Messages int      `json:"messages"`
	}

	// ChatUserBytes is how much one person's files take.
	ChatUserBytes struct {
		UserID uint64 `json:"userID,string"`
		Files  int    `json:"files"`
		Bytes  int64  `json:"bytes"`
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
		// Messages newer than the viewer last read, and the answers that
		// landed since on ones they had read.
		Unread int `json:"unread"`
		// Of Unread, the assistant answers that landed on a message the
		// viewer had already read past.
		AnswersUnread int `json:"answersUnread"`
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
		// Closes a private conversation: it leaves the viewer's list until
		// someone writes in it.
		CanClose bool `json:"canClose"`
		// The viewer closed it; only a conversation read by its ID shows one.
		Closed bool `json:"closed,omitempty"`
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

	// What a manager lists rooms by: no owner who can sign in, nothing posted
	// for ChatQuietDays, or deleted.
	ChatStatusNoOwner = "noOwner"
	ChatStatusQuiet   = "quiet"
	ChatStatusDeleted = "deleted"
	ChatQuietDays     = 90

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
