package service

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mention"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/pkg/xss"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/crusttech/human/server/system/types"
)

const (
	// chatPageDefault and chatPageMax bound one page of a room's messages.
	chatPageDefault = 50
	chatPageMax     = 100

	// The websocket kinds a room's people hear.
	chatEventMessage = "chatMessage"
	chatEventChanged = "chatMessageChanged"
	chatEventRoom    = "chatRoom"
	chatEventRead    = "chatRead"
	// A message's emoji, all of them, after one was put on or taken off.
	chatEventReactions = "chatReactions"

	// The most characters a message's text holds, and the most bytes its
	// stored markup does.
	ChatMaxMessageLength = 8000
	ChatMaxMessageMarkup = 32000

	// The most characters a room's name holds.
	ChatMaxRoomName = 200
)

// chat is messaging between people: rooms and private conversations. Only a
// conversation's people read it or post to it, each as far as their Messaging
// permissions let them; no permission reaches a conversation one is not in.
type chat struct {
	ac        chatAccessController
	actionlog actionlog.Recorder
	store     store.Storer
	ws        websocketSender
	settings  *types.AppSettings
	// keeps the files sent with messages
	files *attachment
	// answers a mention of @Human; nothing does while runtime is unset
	runtime chatAssistantRunner
	assist  *chatAssist
	// reads scans and pictures for an assistant whose agent reads them
	scans scanReader
}

// chatAccessController answers what the caller may do in Messaging, whether
// they may run an agent, and whether they may act as another person.
type chatAccessController interface {
	CanReadMessagingMessages(context.Context) bool
	CanCreateMessagingMessage(context.Context) bool
	CanUpdateMessagingMessage(context.Context) bool
	CanDeleteMessagingMessage(context.Context) bool
	CanCreateMessagingRoom(context.Context) bool
	CanUpdateMessagingRoom(context.Context) bool
	CanCreateMessagingDirect(context.Context) bool
	CanManageMessagingRooms(context.Context) bool
	CanRunAgent(context.Context, *types.Agent) bool
	CanImpersonateUser(context.Context, *types.User) bool
}

func Chat(ws websocketSender) *chat {
	files, _ := DefaultAttachment.(*attachment)
	return &chat{
		ac:        DefaultAccessControl,
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ws:        ws,
		settings:  CurrentSettings,
		files:     files,
		assist:    newChatAssist(),
	}
}

// Rooms are the caller's conversations, the one written to last first; a
// private conversation they closed is left out.
func (svc *chat) Rooms(ctx context.Context) ([]*types.ChatRoomView, error) {
	me, err := svc.caller(ctx, scope.CapRead)
	if err != nil {
		return nil, err
	}

	mine, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{UserID: me})
	if err != nil {
		return nil, err
	}
	out := []*types.ChatRoomView{}
	if len(mine) == 0 {
		return out, nil
	}

	ids := make([]uint64, 0, len(mine))
	for _, m := range mine {
		if !m.Closed {
			ids = append(ids, m.RoomID)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	rooms, _, err := store.SearchChatRooms(ctx, svc.store, types.ChatRoomFilter{ChatRoomID: ids})
	if err != nil {
		return nil, err
	}
	if out, err = svc.views(ctx, me, rooms); err != nil {
		return nil, err
	}

	sort.SliceStable(out, func(i, j int) bool { return chatLastActive(out[i].ChatRoom).After(chatLastActive(out[j].ChatRoom)) })
	return out, nil
}

// Room is one of the caller's conversations.
func (svc *chat) Room(ctx context.Context, roomID uint64) (*types.ChatRoomView, error) {
	me, err := svc.caller(ctx, scope.CapRead)
	if err != nil {
		return nil, err
	}
	r, _, err := svc.memberOf(ctx, svc.store, roomID, me)
	if err != nil {
		return nil, err
	}
	return svc.view(ctx, me, r)
}

// Unread is how many messages the caller has not read, over all their
// conversations but the muted ones; one they marked unread counts once.
func (svc *chat) Unread(ctx context.Context) (int, error) {
	rooms, err := svc.Rooms(ctx)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, r := range rooms {
		if r.Notify == types.ChatNotifyMuted {
			continue
		}
		total += r.Unread
		if r.Unread == 0 && r.MarkedUnread {
			total++
		}
	}
	return total, nil
}

// CreateRoom starts a room the caller owns, or a private conversation between
// the caller and userIDs, or the caller alone with none. A private
// conversation between the same people exists once: asking for it again
// returns it, back in the caller's list if they had closed it. Only a room takes an icon and
// a colour, both optional.
func (svc *chat) CreateRoom(ctx context.Context, kind, name string, userIDs []uint64, icon, color string) (res *types.ChatRoomView, err error) {
	var (
		aProps  = &chatActionProps{}
		r       *types.ChatRoom
		me      uint64
		created bool
	)

	err = func() error {
		if me, err = svc.caller(ctx, scope.CapWrite); err != nil {
			return err
		}

		people := chatPeople(me, userIDs)
		aProps.setPeople(len(people))
		name = strings.TrimSpace(name)

		r = &types.ChatRoom{
			TenantID:  scope.GetScopeFromContext(ctx).TenantID,
			Kind:      kind,
			CreatedAt: *now(),
			CreatedBy: me,
		}

		switch kind {
		case types.ChatRoomKindRoom:
			if !svc.ac.CanCreateMessagingRoom(ctx) {
				return ChatErrNotAllowedToCreateRoom()
			}
			if name == "" {
				return ChatErrMissingName()
			}
			if utf8.RuneCountInString(name) > ChatMaxRoomName {
				return ChatErrNameTooLong()
			}
			r.Name = name
			if err = chatTile(&r.Meta, icon, color); err != nil {
				return err
			}
		case types.ChatRoomKindDirect:
			if icon != "" || color != "" {
				return ChatErrDirectHasNoTile()
			}
			if len(people) < 1 || len(people) > types.ChatDirectMaxMembers {
				return ChatErrInvalidPeople()
			}
			r.DirectKey = chatDirectKey(people)
		default:
			return ChatErrInvalidKind()
		}

		if err = svc.checkPeople(ctx, people, me); err != nil {
			return err
		}

		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			if r.DirectKey != "" {
				found, _, err := store.SearchChatRooms(ctx, s, types.ChatRoomFilter{Kind: types.ChatRoomKindDirect, DirectKey: r.DirectKey})
				if err != nil {
					return err
				}
				if len(found) > 0 {
					r = found[0]
					return svc.reopen(ctx, s, r.ID, me)
				}
				if !svc.ac.CanCreateMessagingDirect(ctx) {
					return ChatErrNotAllowedToStartDirect()
				}
			}

			r.ID = nextID()
			if err := store.CreateChatRoom(ctx, s, r); err != nil {
				return err
			}
			created = true

			mm := make([]*types.ChatMember, 0, len(people))
			for _, id := range people {
				m := &types.ChatMember{RoomID: r.ID, UserID: id, Role: types.ChatMemberMember, CreatedAt: r.CreatedAt}
				if id == me && kind == types.ChatRoomKindRoom {
					m.Role = types.ChatMemberOwner
				}
				mm = append(mm, m)
			}
			return store.CreateChatMember(ctx, s, mm...)
		})
	}()
	if !created && err == nil {
		// an existing private conversation was returned: nothing happened
		return svc.view(ctx, me, r)
	}
	aProps.setRoom(r)
	if err = svc.record(ctx, aProps, ChatActionCreateRoom, err); err != nil {
		return nil, err
	}

	if res, err = svc.view(ctx, me, r); err != nil {
		return nil, err
	}
	svc.tellRoom(ctx, res.People(), r.ID)
	return res, nil
}

// UpdateRoom sets a room's name, icon and colour; an owner or a moderator
// may, where the instance lets rooms rename themselves. An empty icon or
// colour takes it away.
func (svc *chat) UpdateRoom(ctx context.Context, roomID uint64, name, icon, color string) (*types.ChatRoomView, error) {
	var (
		aProps = (&chatActionProps{}).setRoom(chatAskedFor(roomID))
		r      *types.ChatRoom
		me     uint64
		err    error
	)

	err = func() error {
		if me, err = svc.caller(ctx, scope.CapWrite); err != nil {
			return err
		}
		var mine *types.ChatMember
		if r, mine, err = svc.roomOf(ctx, roomID, me, aProps); err != nil {
			return err
		}
		if !chatModerates(mine.Role) {
			return ChatErrNotAModerator()
		}
		if !svc.ac.CanUpdateMessagingRoom(ctx) {
			return ChatErrNotAllowedToChangeRoom()
		}
		if svc.messaging().RoomNameFixed {
			return ChatErrRoomNameFixed()
		}
		if name = strings.TrimSpace(name); name == "" {
			return ChatErrMissingName()
		}
		if utf8.RuneCountInString(name) > ChatMaxRoomName {
			return ChatErrNameTooLong()
		}
		if err = chatTile(&r.Meta, icon, color); err != nil {
			return err
		}
		r.Name = name
		r.UpdatedAt = now()
		return store.UpdateChatRoom(ctx, svc.store, r)
	}()
	if err = svc.record(ctx, aProps, ChatActionUpdateRoom, err); err != nil {
		return nil, err
	}

	res, err := svc.view(ctx, me, r)
	if err != nil {
		return nil, err
	}
	svc.tellRoom(ctx, res.People(), r.ID)
	return res, nil
}

// AddMember puts a person into a room as a member; an owner or a moderator
// may, where the instance lets rooms change their people. Adding someone
// already there changes nothing.
func (svc *chat) AddMember(ctx context.Context, roomID, userID uint64) (*types.ChatRoomView, error) {
	var (
		aProps = (&chatActionProps{}).setUserID(userID).setRoom(chatAskedFor(roomID))
		r      *types.ChatRoom
		me     uint64
		added  bool
		err    error
	)

	err = func() error {
		if me, err = svc.caller(ctx, scope.CapWrite); err != nil {
			return err
		}
		var mine *types.ChatMember
		if r, mine, err = svc.roomOf(ctx, roomID, me, aProps); err != nil {
			return err
		}
		if err = svc.mayChangePeople(ctx, mine); err != nil {
			return err
		}
		if err = svc.checkPeople(ctx, []uint64{userID}, me); err != nil {
			return err
		}
		there, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{r.ID}, UserID: userID})
		if err != nil || len(there) > 0 {
			return err
		}
		added = true
		// what was said before they came is theirs to read, not to catch up on
		return store.CreateChatMember(ctx, svc.store, &types.ChatMember{
			RoomID:      r.ID,
			UserID:      userID,
			Role:        types.ChatMemberMember,
			LastReadSeq: r.LastSeq,
			CreatedAt:   *now(),
		})
	}()
	if added || err != nil {
		if err = svc.record(ctx, aProps, ChatActionAddMember, err); err != nil {
			return nil, err
		}
	}

	res, err := svc.view(ctx, me, r)
	if err != nil {
		return nil, err
	}
	if added {
		svc.tellRoom(ctx, res.People(), r.ID)
	}
	return res, nil
}

// RemoveMember takes a person out of a room: an owner removes anyone, a
// moderator removes members, where the instance lets rooms change their
// people; anyone removes themselves. When the last owner leaves, whoever has
// been there longest owns the room; when the last person leaves, the room is
// deleted.
func (svc *chat) RemoveMember(ctx context.Context, roomID, userID uint64) error {
	var (
		aProps = (&chatActionProps{}).setUserID(userID).setRoom(chatAskedFor(roomID))
		action = ChatActionRemoveMember
		told   types.ChatMemberSet
		r      *types.ChatRoom
		gone   bool
		err    error
	)

	err = func() error {
		me, err := svc.caller(ctx, scope.CapWrite)
		if err != nil {
			return err
		}
		if userID == me {
			action = ChatActionLeave
		}

		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			var mine *types.ChatMember
			if r, mine, err = svc.memberOf(ctx, s, roomID, me); err != nil {
				return err
			}
			aProps.setRoom(r)
			if r.Kind != types.ChatRoomKindRoom {
				return ChatErrPrivateIsFixed()
			}
			if userID != me {
				if err = svc.mayChangePeople(ctx, mine); err != nil {
					return err
				}
			}

			if told, _, err = store.SearchChatMembers(ctx, s, types.ChatMemberFilter{RoomID: []uint64{r.ID}}); err != nil {
				return err
			}
			them := told.FindByUserID(userID)
			if them == nil {
				return nil
			}
			if userID != me && them.Role != types.ChatMemberMember && mine.Role != types.ChatMemberOwner {
				return ChatErrNotAnOwner()
			}
			if err = store.DeleteChatMemberByRoomIDUserID(ctx, s, r.ID, userID); err != nil {
				return err
			}
			gone = true
			return svc.afterLeaving(ctx, s, r, told, userID)
		})
	}()
	if err == nil && !gone {
		// they were not in the room: nothing happened, nothing to log
		return nil
	}
	if err = svc.record(ctx, aProps, action, err); err != nil {
		return err
	}

	// the person removed hears it too: the room leaves their list
	svc.tellRoom(ctx, told, r.ID)
	return nil
}

// SetMemberRole makes a person in a room an owner, a moderator or a member;
// an owner of the room does it. A room keeps at least one owner, so its last
// owner stays one. Giving someone the role they hold changes nothing.
func (svc *chat) SetMemberRole(ctx context.Context, roomID, userID uint64, role string) (*types.ChatRoomView, error) {
	var (
		aProps  = (&chatActionProps{}).setUserID(userID).setRole(role).setRoom(chatAskedFor(roomID))
		r       *types.ChatRoom
		me      uint64
		changed bool
		err     error
	)

	err = func() error {
		if me, err = svc.caller(ctx, scope.CapWrite); err != nil {
			return err
		}
		if role != types.ChatMemberOwner && role != types.ChatMemberModerator && role != types.ChatMemberMember {
			return ChatErrInvalidRole()
		}

		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			var mine *types.ChatMember
			if r, mine, err = svc.memberOf(ctx, s, roomID, me); err != nil {
				return err
			}
			aProps.setRoom(r)
			if r.Kind != types.ChatRoomKindRoom {
				return ChatErrPrivateIsFixed()
			}
			if mine.Role != types.ChatMemberOwner {
				return ChatErrNotAnOwner()
			}
			if !svc.ac.CanUpdateMessagingRoom(ctx) {
				return ChatErrNotAllowedToChangeRoom()
			}

			people, _, err := store.SearchChatMembers(ctx, s, types.ChatMemberFilter{RoomID: []uint64{r.ID}})
			if err != nil {
				return err
			}
			them := people.FindByUserID(userID)
			if them == nil {
				return ChatErrNotInRoom()
			}
			if them.Role == role {
				return nil
			}
			if them.Role == types.ChatMemberOwner && chatOwners(people) < 2 {
				return ChatErrLastOwner()
			}
			them.Role = role
			changed = true
			return store.UpdateChatMember(ctx, s, them)
		})
	}()
	if changed || err != nil {
		if err = svc.record(ctx, aProps, ChatActionSetMemberRole, err); err != nil {
			return nil, err
		}
	}

	res, err := svc.view(ctx, me, r)
	if err != nil {
		return nil, err
	}
	if changed {
		svc.tellRoom(ctx, res.People(), r.ID)
	}
	return res, nil
}

// HandOver gives each room userID owns, where no other owner can still sign
// in, to whoever among the people who can has been there longest, and makes
// userID a member of it. It needs no caller: it runs when a person is
// deleted or suspended.
func (svc *chat) HandOver(ctx context.Context, userID uint64) error {
	mine, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{UserID: userID})
	if err != nil {
		return err
	}
	for _, m := range mine {
		if m.Role != types.ChatMemberOwner {
			continue
		}
		var people types.ChatMemberSet
		err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
			people, err = svc.handOver(ctx, s, m.RoomID, userID)
			return err
		})
		if err != nil {
			return err
		}
		if len(people) > 0 {
			svc.tellRoom(ctx, people, m.RoomID)
		}
	}
	return nil
}

// handOver gives room roomID a new owner when userID owns it and no other
// owner can sign in; it returns the room's people when it did.
func (svc *chat) handOver(ctx context.Context, s store.Storer, roomID, userID uint64) (types.ChatMemberSet, error) {
	r, err := store.LookupChatRoomByID(ctx, s, roomID)
	if errors.IsNotFound(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if r.DeletedAt != nil || r.Kind != types.ChatRoomKindRoom {
		return nil, nil
	}

	people, _, err := store.SearchChatMembers(ctx, s, types.ChatMemberFilter{RoomID: []uint64{r.ID}})
	if err != nil {
		return nil, err
	}
	leaving := people.FindByUserID(userID)
	if leaving == nil || leaving.Role != types.ChatMemberOwner {
		return nil, nil
	}

	var staying types.ChatMemberSet
	for _, m := range people {
		if m.UserID == userID {
			continue
		}
		u, err := store.LookupUserByID(ctx, s, m.UserID)
		if errors.IsNotFound(err) {
			continue
		} else if err != nil {
			return nil, err
		}
		if !u.Valid() {
			continue
		}
		if m.Role == types.ChatMemberOwner {
			return nil, nil
		}
		staying = append(staying, m)
	}
	if len(staying) == 0 {
		return nil, nil
	}

	sort.SliceStable(staying, func(i, j int) bool { return staying[i].CreatedAt.Before(staying[j].CreatedAt) })
	staying[0].Role = types.ChatMemberOwner
	leaving.Role = types.ChatMemberMember
	if err = store.UpdateChatMember(ctx, s, staying[0], leaving); err != nil {
		return nil, err
	}
	return people, nil
}

// Messages is one page of a room's messages, newest first, to its people.
func (svc *chat) Messages(ctx context.Context, f types.ChatMessageFilter) ([]*types.ChatMessageView, types.ChatMessageFilter, error) {
	me, err := svc.caller(ctx, scope.CapRead)
	if err != nil {
		return nil, f, err
	}
	if _, _, err = svc.memberOf(ctx, svc.store, f.RoomID, me); err != nil {
		return nil, f, err
	}

	if f.Limit == 0 {
		f.Limit = chatPageDefault
	}
	f.Limit = min(f.Limit, chatPageMax)
	if f.Sorting, err = filter.NewSorting("seq DESC"); err != nil {
		return nil, f, err
	}
	f.ChatMessageID = nil
	// a deleted message keeps its place, without its text
	f.Deleted = filter.StateInclusive

	set, f, err := store.SearchChatMessages(ctx, svc.store, f)
	if err != nil {
		return nil, f, err
	}

	out := make([]*types.ChatMessageView, len(set))
	ids := make([]uint64, len(set))
	faces := svc.faces()
	for i, m := range set {
		out[i] = &types.ChatMessageView{ChatMessage: faces.message(ctx, svc.settled(m)), Reactions: []*types.ChatReactionGroup{}}
		ids[i] = m.ID
	}
	if len(ids) == 0 {
		return out, f, nil
	}

	rr, _, err := store.SearchChatReactions(ctx, svc.store, types.ChatReactionFilter{MessageID: ids})
	if err != nil {
		return nil, f, err
	}
	byMessage := map[uint64]types.ChatReactionSet{}
	for _, r := range rr {
		byMessage[r.MessageID] = append(byMessage[r.MessageID], r)
	}
	for _, v := range out {
		v.Reactions = byMessage[v.ID].Groups()
	}
	if err = svc.quote(ctx, f.RoomID, out, faces); err != nil {
		return nil, f, err
	}
	return out, f, nil
}

// quote gives each reply among views the message it answers, as it is now.
func (svc *chat) quote(ctx context.Context, roomID uint64, views []*types.ChatMessageView, faces *chatFaces) error {
	var ids []uint64
	for _, v := range views {
		if id, _ := strconv.ParseUint(v.Meta.ReplyTo, 10, 64); id != 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	set, _, err := store.SearchChatMessages(ctx, svc.store, types.ChatMessageFilter{RoomID: roomID, ChatMessageID: ids, Deleted: filter.StateInclusive})
	if err != nil {
		return err
	}
	byID := map[uint64]*types.ChatMessage{}
	for _, m := range set {
		byID[m.ID] = m
	}
	for _, v := range views {
		if id, _ := strconv.ParseUint(v.Meta.ReplyTo, 10, 64); id != 0 {
			v.Quote = chatQuoteOf(faces.message(ctx, byID[id]))
		}
	}
	return nil
}

// Post adds a message to a room; anyone in it may. The message takes the
// room's next seq, and its author has read up to it. It carries the files
// named, which the author uploaded to this room and has not sent; text or
// files, it needs one of them.
func (svc *chat) Post(ctx context.Context, roomID uint64, body string, attachmentIDs ...uint64) (*types.ChatMessage, error) {
	return svc.post(ctx, roomID, 0, body, attachmentIDs...)
}

// Reply is Post for a message that answers replyTo, a message in the same
// room that is not deleted. Whoever wrote that one is told as a mention is,
// unless it is the replier, someone no longer in the room, or the assistant.
func (svc *chat) Reply(ctx context.Context, roomID, replyTo uint64, body string, attachmentIDs ...uint64) (*types.ChatMessage, error) {
	if replyTo == 0 {
		return nil, ChatErrReplyNotFound()
	}
	return svc.post(ctx, roomID, replyTo, body, attachmentIDs...)
}

func (svc *chat) post(ctx context.Context, roomID, replyTo uint64, body string, attachmentIDs ...uint64) (res *types.ChatMessage, err error) {
	var (
		aProps   = (&chatActionProps{}).setRoom(chatAskedFor(roomID))
		r        *types.ChatRoom
		people   types.ChatMemberSet
		fresh    []uint64
		everyone bool
		asks     bool
		original *types.ChatMessage
		replied  uint64
	)

	err = func() error {
		me, err := svc.caller(ctx, scope.CapWrite)
		if err != nil {
			return err
		}
		var mine *types.ChatMember
		if r, mine, err = svc.memberOf(ctx, svc.store, roomID, me); err != nil {
			return err
		}
		aProps.setRoom(r)
		if !svc.ac.CanCreateMessagingMessage(ctx) {
			return ChatErrNotAllowedToSend()
		}
		if people, _, err = store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{r.ID}}); err != nil {
			return err
		}
		// rich text, kept to the markup a message may carry
		if body, err = svc.namedChips(ctx, xss.ChatText(strings.TrimSpace(body)), people); err != nil {
			return err
		}
		if mention.PlainText(body) == "" {
			if len(attachmentIDs) == 0 {
				return ChatErrMessageEmpty()
			}
			body = ""
		}
		if chatTooLong(body) {
			return ChatErrMessageTooLong()
		}
		if len(attachmentIDs) > types.ChatMaxAttachments {
			return ChatErrTooManyFiles()
		}
		if replyTo != 0 {
			if original, err = svc.replyOf(ctx, r.ID, replyTo); err != nil {
				return err
			}
		}

		res = &types.ChatMessage{
			ID:        nextID(),
			TenantID:  r.TenantID,
			RoomID:    r.ID,
			Body:      body,
			CreatedAt: *now(),
			CreatedBy: me,
		}
		aProps.setMessageID(res.ID)
		if original != nil {
			res.Meta.ReplyTo = strconv.FormatUint(original.ID, 10)
		}

		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			// the room's row is locked from here to the commit, so two posts
			// made at once take consecutive seqs
			if res.Seq, err = store.AdvanceChatRoom(ctx, s, r.ID, res.ID); err != nil {
				return err
			}
			if res.Meta.Attachments, err = svc.claimFiles(ctx, s, r.ID, res.ID, me, attachmentIDs); err != nil {
				return err
			}
			if people, _, err = store.SearchChatMembers(ctx, s, types.ChatMemberFilter{RoomID: []uint64{r.ID}}); err != nil {
				return err
			}
			if mine = people.FindByUserID(me); mine == nil {
				return ChatErrNotFound()
			}
			// a message brings a closed private conversation back for everyone
			for _, p := range people {
				if p.Closed {
					p.Closed = false
					if err = store.UpdateChatMember(ctx, s, p); err != nil {
						return err
					}
				}
			}
			fresh, everyone = svc.chatMentions(res, people)
			if replied = chatRepliedTo(original, me, people, fresh, everyone); replied != 0 {
				fresh = append(fresh, replied)
			}
			noteMentioned(res, fresh, everyone)
			asks = svc.asksAssistant(res, false, original)
			if err = store.CreateChatMessage(ctx, s, res); err != nil {
				return err
			}
			if mine.LastReadSeq < res.Seq {
				mine.LastReadSeq, mine.LastReadAt, mine.AnswersUnread = res.Seq, now(), 0
				return store.UpdateChatMember(ctx, s, mine)
			}
			return nil
		})
	}()
	if err = svc.record(ctx, aProps, ChatActionPostMessage, err); err != nil {
		return nil, err
	}

	event := map[string]any{
		"roomID":  strconv.FormatUint(r.ID, 10),
		"message": res,
	}
	if q := chatQuoteOf(svc.faces().message(ctx, original)); q != nil {
		event["quote"] = q
	}
	svc.send(ctx, chatEventMessage, event, chatUserIDs(people)...)
	svc.tellMentioned(ctx, r, res, fresh, everyone, replied)
	svc.tellListening(ctx, r, res, people, fresh)
	if asks {
		svc.askAssistant(ctx, r, res)
	}
	return res, nil
}

// replyOf is the message in room roomID a reply answers; one deleted, or in
// another room, cannot be replied to.
func (svc *chat) replyOf(ctx context.Context, roomID, messageID uint64) (*types.ChatMessage, error) {
	m, err := store.LookupChatMessageByID(ctx, svc.store, messageID)
	if errors.IsNotFound(err) {
		return nil, ChatErrReplyNotFound()
	} else if err != nil {
		return nil, err
	}
	if m.RoomID != roomID || m.DeletedAt != nil {
		return nil, ChatErrReplyNotFound()
	}
	return m, nil
}

// chatRepliedTo is who a reply to original tells, beside those it mentions:
// the person who wrote it, while in the room, unless that is the replier,
// the message is the assistant's answer, or everyone is called on anyway.
func chatRepliedTo(original *types.ChatMessage, me uint64, people types.ChatMemberSet, fresh []uint64, everyone bool) uint64 {
	if original == nil || everyone || original.Meta.Assistant != nil {
		return 0
	}
	who := original.CreatedBy
	if who == 0 || who == me || people.FindByUserID(who) == nil || slices.Contains(fresh, who) {
		return 0
	}
	return who
}

// chatQuoteOf is message m as a reply shows it: its text as it is now, none
// once it was deleted.
func chatQuoteOf(m *types.ChatMessage) *types.ChatQuote {
	if m == nil {
		return nil
	}
	q := &types.ChatQuote{MessageID: m.ID, CreatedBy: m.CreatedBy}
	if a := m.Meta.Assistant; a != nil {
		q.Assistant = a.Name
		if a.System != "" || a.Icon != "" || a.Color != "" {
			q.AssistantFace = &types.ChatAgentFace{System: a.System, Icon: a.Icon, Color: a.Color}
		}
	}
	if m.DeletedAt != nil {
		q.Deleted = true
		return q
	}
	q.Body = m.Body
	q.Attachments = len(m.Meta.Attachments)
	return q
}

// Edit replaces what a message says; only the person who wrote it may, while
// they are in the room. The room's people see it change and that it did.
func (svc *chat) Edit(ctx context.Context, roomID, messageID uint64, body string) (res *types.ChatMessage, err error) {
	var (
		aProps   = &chatActionProps{}
		people   types.ChatMemberSet
		fresh    []uint64
		everyone bool
		asks     bool
	)

	err = func() error {
		if res, people, err = svc.ownMessage(ctx, scope.CapWrite, roomID, messageID, aProps); err != nil {
			return err
		}
		if !svc.ac.CanUpdateMessagingMessage(ctx) {
			return ChatErrNotAllowedToEdit()
		}
		if body, err = svc.namedChips(ctx, xss.ChatText(strings.TrimSpace(body)), people); err != nil {
			return err
		}
		if mention.PlainText(body) == "" {
			if len(res.Meta.Attachments) == 0 {
				return ChatErrMessageEmpty()
			}
			body = ""
		}
		if chatTooLong(body) {
			return ChatErrMessageTooLong()
		}
		if body == res.Body {
			return nil
		}
		res.Body = body
		res.UpdatedAt = now()
		asked := chatAsked(res)
		fresh, everyone = svc.chatMentions(res, people)
		noteMentioned(res, fresh, everyone)
		asks = svc.asksAssistant(res, asked, nil)
		return store.UpdateChatMessage(ctx, svc.store, res)
	}()
	if err = svc.record(ctx, aProps, ChatActionEditMessage, err); err != nil {
		return nil, err
	}

	svc.tellChanged(ctx, res, people)
	if len(fresh) > 0 || asks {
		r, err := store.LookupChatRoomByID(ctx, svc.store, res.RoomID)
		if err != nil {
			svc.logMentionNotice(res, err)
			return res, nil
		}
		svc.tellMentioned(ctx, r, res, fresh, everyone, 0)
		if asks {
			svc.askAssistant(ctx, r, res)
		}
	}
	return res, nil
}

// Delete takes a message's text away for good and leaves its place in the
// room; only the person who wrote it may, while they are in the room.
func (svc *chat) Delete(ctx context.Context, roomID, messageID uint64) (res *types.ChatMessage, err error) {
	var (
		aProps = &chatActionProps{}
		people types.ChatMemberSet
	)

	err = func() error {
		if res, people, err = svc.ownMessage(ctx, scope.CapWrite, roomID, messageID, aProps); err != nil {
			return err
		}
		if !svc.ac.CanDeleteMessagingMessage(ctx) {
			return ChatErrNotAllowedToDelete()
		}
		files := res.Meta.Attachments
		res.Body = ""
		res.Meta = types.ChatMessageMeta{}
		res.DeletedAt = now()
		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			if err := store.UpdateChatMessage(ctx, s, res); err != nil {
				return err
			}
			if err := svc.dropFiles(ctx, s, res.RoomID, files); err != nil {
				return err
			}
			if err := blankMentions(ctx, s, res.ID); err != nil {
				return err
			}
			return store.DeleteChatReactionsByMessageID(ctx, s, res.ID)
		})
	}()
	if err = svc.record(ctx, aProps, ChatActionDeleteMessage, err); err != nil {
		return nil, err
	}

	svc.tellChanged(ctx, res, people)
	return res, nil
}

// chatTooLong is whether a message's stored markup is over either limit: its
// text in characters, or the markup itself in bytes.
func chatTooLong(body string) bool {
	return len(body) > ChatMaxMessageMarkup || utf8.RuneCountInString(mention.PlainText(body)) > ChatMaxMessageLength
}

// ownMessage loads a message the caller wrote in a room they are in, and the
// room's people. A message already deleted is gone to everyone.
func (svc *chat) ownMessage(ctx context.Context, cap scope.Capability, roomID, messageID uint64, aProps *chatActionProps) (*types.ChatMessage, types.ChatMemberSet, error) {
	aProps.setRoom(chatAskedFor(roomID))
	aProps.setMessageID(messageID)
	me, err := svc.caller(ctx, cap)
	if err != nil {
		return nil, nil, err
	}
	r, _, err := svc.memberOf(ctx, svc.store, roomID, me)
	if err != nil {
		return nil, nil, err
	}
	aProps.setRoom(r)

	m, err := store.LookupChatMessageByID(ctx, svc.store, messageID)
	if errors.IsNotFound(err) || (err == nil && (m.RoomID != r.ID || m.DeletedAt != nil)) {
		return nil, nil, ChatErrMessageNotFound()
	} else if err != nil {
		return nil, nil, err
	}
	if m.CreatedBy != me {
		return nil, nil, ChatErrNotYourMessage()
	}

	people, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{r.ID}})
	if err != nil {
		return nil, nil, err
	}
	return m, people, nil
}

// tellChanged shows a room's people a message as it is after an edit or a
// delete.
func (svc *chat) tellChanged(ctx context.Context, m *types.ChatMessage, people types.ChatMemberSet) {
	svc.send(ctx, chatEventChanged, map[string]any{
		"roomID":  strconv.FormatUint(m.RoomID, 10),
		"message": m,
	}, chatUserIDs(people)...)
}

// React puts one emoji on a message in a room the caller is in, once per
// person and emoji; a message holds at most ChatMaxReactionEmoji different
// ones. Reacting again with the same emoji changes nothing. The room's people
// hear of it; nobody's unread count moves.
func (svc *chat) React(ctx context.Context, roomID, messageID uint64, emoji string) (res []*types.ChatReactionGroup, err error) {
	var (
		aProps = &chatActionProps{}
		people types.ChatMemberSet
	)

	err = func() error {
		var (
			me uint64
			m  *types.ChatMessage
		)
		if me, m, people, err = svc.reactable(ctx, roomID, messageID, emoji, aProps); err != nil {
			return err
		}

		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			rr, _, err := store.SearchChatReactions(ctx, s, types.ChatReactionFilter{MessageID: []uint64{m.ID}})
			if err != nil {
				return err
			}
			emojis := map[string]bool{}
			for _, r := range rr {
				if r.UserID == me && r.Emoji == emoji {
					res = rr.Groups()
					return nil
				}
				emojis[r.Emoji] = true
			}
			if !emojis[emoji] && len(emojis) >= types.ChatMaxReactionEmoji {
				return ChatErrTooManyReactions()
			}

			r := &types.ChatReaction{MessageID: m.ID, RoomID: m.RoomID, UserID: me, Emoji: emoji, CreatedAt: *now()}
			if err = store.CreateChatReaction(ctx, s, r); err != nil {
				return err
			}
			res = append(rr, r).Groups()
			return nil
		})
	}()
	if err = svc.record(ctx, aProps, ChatActionReact, err); err != nil {
		return nil, err
	}

	svc.tellReactions(ctx, roomID, messageID, res, people)
	return res, nil
}

// Unreact takes the caller's emoji off a message; taking off one that is not
// there changes nothing.
func (svc *chat) Unreact(ctx context.Context, roomID, messageID uint64, emoji string) (res []*types.ChatReactionGroup, err error) {
	var (
		aProps = &chatActionProps{}
		people types.ChatMemberSet
	)

	err = func() error {
		var (
			me uint64
			m  *types.ChatMessage
		)
		if me, m, people, err = svc.reactable(ctx, roomID, messageID, emoji, aProps); err != nil {
			return err
		}
		if err = store.DeleteChatReactionByMessageIDUserIDEmoji(ctx, svc.store, m.ID, me, emoji); err != nil {
			return err
		}
		rr, _, err := store.SearchChatReactions(ctx, svc.store, types.ChatReactionFilter{MessageID: []uint64{m.ID}})
		if err != nil {
			return err
		}
		res = rr.Groups()
		return nil
	}()
	if err = svc.record(ctx, aProps, ChatActionUnreact, err); err != nil {
		return nil, err
	}

	svc.tellReactions(ctx, roomID, messageID, res, people)
	return res, nil
}

// reactable loads a message the caller may react to: one not deleted, in a
// room they are in while their access includes sending, with emoji being a
// single emoji. It returns the caller and
// the room's people.
func (svc *chat) reactable(ctx context.Context, roomID, messageID uint64, emoji string, aProps *chatActionProps) (uint64, *types.ChatMessage, types.ChatMemberSet, error) {
	aProps.setRoom(chatAskedFor(roomID))
	aProps.setMessageID(messageID)
	aProps.setEmoji(emoji)
	me, err := svc.caller(ctx, scope.CapWrite)
	if err != nil {
		return 0, nil, nil, err
	}
	r, _, err := svc.memberOf(ctx, svc.store, roomID, me)
	if err != nil {
		return 0, nil, nil, err
	}
	aProps.setRoom(r)
	if !svc.ac.CanCreateMessagingMessage(ctx) {
		return 0, nil, nil, ChatErrNotAllowedToSend()
	}

	if !isOneEmoji(emoji) {
		return 0, nil, nil, ChatErrInvalidReaction()
	}

	m, err := store.LookupChatMessageByID(ctx, svc.store, messageID)
	if errors.IsNotFound(err) || (err == nil && (m.RoomID != r.ID || m.DeletedAt != nil)) {
		return 0, nil, nil, ChatErrMessageNotFound()
	} else if err != nil {
		return 0, nil, nil, err
	}

	people, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{r.ID}})
	if err != nil {
		return 0, nil, nil, err
	}
	return me, m, people, nil
}

// tellReactions shows a room's people all of a message's emoji as they now
// are.
func (svc *chat) tellReactions(ctx context.Context, roomID, messageID uint64, groups []*types.ChatReactionGroup, people types.ChatMemberSet) {
	svc.send(ctx, chatEventReactions, map[string]any{
		"roomID":    strconv.FormatUint(roomID, 10),
		"messageID": strconv.FormatUint(messageID, 10),
		"reactions": groups,
	}, chatUserIDs(people)...)
}

// MarkRead records that the caller has read a room up to seq, and when. It
// never moves back, and never past the room's last message. The room's people are told,
// so their screens move the reader's receipt; only the caller's own screens
// are while read receipts are hidden.
func (svc *chat) MarkRead(ctx context.Context, roomID uint64, seq int) (*types.ChatRoomView, error) {
	me, err := svc.caller(ctx, scope.CapRead)
	if err != nil {
		return nil, err
	}
	r, mine, err := svc.memberOf(ctx, svc.store, roomID, me)
	if err != nil {
		return nil, err
	}

	if (mine.MarkedUnread || mine.AnswersUnread > 0) && seq <= mine.LastReadSeq {
		// opened again: the mark and the answers landed since have done their work
		mine.MarkedUnread, mine.AnswersUnread = false, 0
		if err = store.UpdateChatMember(ctx, svc.store, mine); err != nil {
			return nil, err
		}
		svc.tellRoom(ctx, []*types.ChatMember{mine}, r.ID)
	}
	if seq = min(seq, r.LastSeq); seq > mine.LastReadSeq {
		mine.LastReadSeq, mine.LastReadAt, mine.MarkedUnread, mine.AnswersUnread = seq, now(), false, 0
		if err = store.UpdateChatMember(ctx, svc.store, mine); err != nil {
			return nil, err
		}
		to := []uint64{me}
		if !svc.messaging().ReadReceiptsHidden {
			people, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{r.ID}})
			if err != nil {
				return nil, err
			}
			to = chatUserIDs(people)
		}
		svc.send(ctx, chatEventRead, map[string]any{
			"roomID":      strconv.FormatUint(r.ID, 10),
			"userID":      strconv.FormatUint(me, 10),
			"lastReadSeq": seq,
			"lastReadAt":  mine.LastReadAt,
		}, to...)
	}
	// a mention edited into a message already read is cleared by the next read
	if err = svc.clearMentions(ctx, me, r.ID, mine.LastReadSeq); err != nil {
		return nil, err
	}
	return svc.view(ctx, me, r)
}

// SetNotifications is the caller's own choice for a room: how loudly it
// reaches them (all, mentions or muted) and whether its unread bells are also
// emailed. Their other screens are told; nobody else is.
func (svc *chat) SetNotifications(ctx context.Context, roomID uint64, level string, email bool) (*types.ChatRoomView, error) {
	me, err := svc.caller(ctx, scope.CapWrite)
	if err != nil {
		return nil, err
	}
	r, mine, err := svc.memberOf(ctx, svc.store, roomID, me)
	if err != nil {
		return nil, err
	}
	switch level {
	case "", "mentions":
		level = ""
	case types.ChatNotifyAll, types.ChatNotifyMuted:
	default:
		return nil, ChatErrInvalidNotify()
	}
	if mine.Notify != level || mine.EmailOff == email {
		mine.Notify, mine.EmailOff = level, !email
		if err = store.UpdateChatMember(ctx, svc.store, mine); err != nil {
			return nil, err
		}
		svc.tellRoom(ctx, []*types.ChatMember{mine}, r.ID)
	}
	return svc.view(ctx, me, r)
}

// Close takes a private conversation out of the caller's list until a message
// arrives in it or they start it again; nobody else sees a change. A room is
// left instead.
func (svc *chat) Close(ctx context.Context, roomID uint64) error {
	me, err := svc.caller(ctx, scope.CapWrite)
	if err != nil {
		return err
	}
	r, mine, err := svc.memberOf(ctx, svc.store, roomID, me)
	if err != nil {
		return err
	}
	if r.Kind != types.ChatRoomKindDirect {
		return ChatErrRoomNotClosable()
	}
	if mine.Closed {
		return nil
	}
	mine.Closed = true
	if err = store.UpdateChatMember(ctx, svc.store, mine); err != nil {
		return err
	}
	// the caller's other screens let it go too
	svc.tellRoom(ctx, []*types.ChatMember{mine}, r.ID)
	return nil
}

// reopen puts a private conversation userID closed back in their list.
func (svc *chat) reopen(ctx context.Context, s store.Storer, roomID, userID uint64) error {
	_, mine, err := svc.memberOf(ctx, s, roomID, userID)
	if err != nil || !mine.Closed {
		return err
	}
	mine.Closed = false
	return store.UpdateChatMember(ctx, s, mine)
}

// MarkUnread shows a room as unread to the caller until they open it again.
// How far they have read stays where it is, so nobody's receipt moves.
func (svc *chat) MarkUnread(ctx context.Context, roomID uint64) (*types.ChatRoomView, error) {
	me, err := svc.caller(ctx, scope.CapRead)
	if err != nil {
		return nil, err
	}
	r, mine, err := svc.memberOf(ctx, svc.store, roomID, me)
	if err != nil {
		return nil, err
	}
	if !mine.MarkedUnread {
		mine.MarkedUnread = true
		if err = store.UpdateChatMember(ctx, svc.store, mine); err != nil {
			return nil, err
		}
		svc.tellRoom(ctx, []*types.ChatMember{mine}, r.ID)
	}
	return svc.view(ctx, me, r)
}

// caller is the signed-in person making the call, once messaging is on,
// their credentials carry cap and their access includes reading messages.
func (svc *chat) caller(ctx context.Context, cap scope.Capability) (uint64, error) {
	if svc.settings != nil && svc.settings.Messaging.Disabled {
		return 0, ChatErrDisabled()
	}
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return 0, err
	}
	if err := scope.RequireCapability(ctx, cap); err != nil {
		return 0, err
	}
	i := a.GetIdentityFromContext(ctx)
	if i == nil || !i.Valid() {
		return 0, ChatErrNotAMember()
	}
	if !svc.ac.CanReadMessagingMessages(ctx) {
		return 0, ChatErrNotAllowedToRead()
	}
	return i.Identity(), nil
}

// memberOf loads a room and userID's place in it. A room the person is not in
// is reported the same way as one that does not exist: not found.
func (svc *chat) memberOf(ctx context.Context, s store.Storer, roomID, userID uint64) (*types.ChatRoom, *types.ChatMember, error) {
	return chatMemberOf(ctx, s, roomID, userID)
}

// chatMemberOf is memberOf for a caller outside Messaging.
func chatMemberOf(ctx context.Context, s store.Storer, roomID, userID uint64) (*types.ChatRoom, *types.ChatMember, error) {
	if roomID == 0 {
		return nil, nil, ChatErrNotFound()
	}
	r, err := store.LookupChatRoomByID(ctx, s, roomID)
	if errors.IsNotFound(err) || (err == nil && r.DeletedAt != nil) {
		return nil, nil, ChatErrNotFound()
	} else if err != nil {
		return nil, nil, err
	}
	if tenant := scope.GetScopeFromContext(ctx).TenantID; tenant != 0 && r.TenantID != 0 && r.TenantID != tenant {
		return nil, nil, ChatErrNotFound()
	}

	mm, _, err := store.SearchChatMembers(ctx, s, types.ChatMemberFilter{RoomID: []uint64{r.ID}, UserID: userID})
	if err != nil {
		return nil, nil, err
	}
	if len(mm) == 0 {
		return nil, nil, ChatErrNotFound()
	}
	return r, mm[0], nil
}

// roomOf loads a room userID is in, and their place in it; a private
// conversation has no roles and nothing about it changes.
func (svc *chat) roomOf(ctx context.Context, roomID, userID uint64, aProps *chatActionProps) (*types.ChatRoom, *types.ChatMember, error) {
	r, mine, err := svc.memberOf(ctx, svc.store, roomID, userID)
	if err != nil {
		return nil, nil, err
	}
	aProps.setRoom(r)
	if r.Kind != types.ChatRoomKindRoom {
		return nil, nil, ChatErrPrivateIsFixed()
	}
	return r, mine, nil
}

// mayChangePeople holds that mine may add people to their room and remove
// its members: an owner or a moderator whose access includes changing rooms,
// where the instance lets rooms change their people.
func (svc *chat) mayChangePeople(ctx context.Context, mine *types.ChatMember) error {
	if !chatModerates(mine.Role) {
		return ChatErrNotAModerator()
	}
	if !svc.ac.CanUpdateMessagingRoom(ctx) {
		return ChatErrNotAllowedToChangeRoom()
	}
	if svc.messaging().RoomPeopleFixed {
		return ChatErrRoomPeopleFixed()
	}
	return nil
}

// messaging is the instance's messaging settings; none read, the defaults.
func (svc *chat) messaging() (out chatMessagingSettings) {
	if svc.settings == nil {
		return
	}
	m := svc.settings.Messaging
	return chatMessagingSettings{
		RoomNameFixed:      m.RoomNameFixed,
		RoomPeopleFixed:    m.RoomPeopleFixed,
		RoomAssistant:      m.RoomAssistant,
		ReadReceiptsHidden: m.ReadReceiptsHidden,

		MentionBellsDisabled:  m.MentionBellsDisabled,
		MentionEmailsDisabled: m.MentionEmailsDisabled,
	}
}

// chatMessagingSettings is what the instance fixes for every room.
type chatMessagingSettings struct {
	RoomNameFixed      bool
	RoomPeopleFixed    bool
	RoomAssistant      bool
	ReadReceiptsHidden bool

	MentionBellsDisabled  bool
	MentionEmailsDisabled bool
}

// chatPermitted is what the caller's Messaging permissions let them do in
// any conversation they are in.
type chatPermitted struct {
	send, edit, delete, changeRoom bool
}

func (svc *chat) permitted(ctx context.Context) chatPermitted {
	return chatPermitted{
		send:       svc.ac.CanCreateMessagingMessage(ctx),
		edit:       svc.ac.CanUpdateMessagingMessage(ctx),
		delete:     svc.ac.CanDeleteMessagingMessage(ctx),
		changeRoom: svc.ac.CanUpdateMessagingRoom(ctx),
	}
}

// chatModerates is whether a role renames a room and changes its people.
func chatModerates(role string) bool {
	return role == types.ChatMemberOwner || role == types.ChatMemberModerator
}

// checkPeople holds that everyone in ids but the caller is a person who can
// sign in, in the caller's tenant.
func (svc *chat) checkPeople(ctx context.Context, ids []uint64, me uint64) error {
	tenant := scope.GetScopeFromContext(ctx).TenantID
	for _, id := range ids {
		if id == me {
			continue
		}
		u, err := store.LookupUserByID(ctx, svc.store, id)
		if errors.IsNotFound(err) {
			return ChatErrUnknownPerson()
		} else if err != nil {
			return err
		}
		if !u.Valid() || u.Kind != types.NormalUser || (tenant != 0 && u.TenantID != 0 && u.TenantID != tenant) {
			return ChatErrUnknownPerson()
		}
	}
	return nil
}

func (svc *chat) view(ctx context.Context, me uint64, r *types.ChatRoom) (*types.ChatRoomView, error) {
	vv, err := svc.views(ctx, me, types.ChatRoomSet{r})
	if err != nil {
		return nil, err
	}
	if len(vv) == 0 {
		return nil, ChatErrNotFound()
	}
	return vv[0], nil
}

// views are rooms as me sees them: their people, their last message and how
// much of each me has not read. A room me is not in is left out.
func (svc *chat) views(ctx context.Context, me uint64, rooms types.ChatRoomSet) ([]*types.ChatRoomView, error) {
	out := make([]*types.ChatRoomView, 0, len(rooms))
	if len(rooms) == 0 {
		return out, nil
	}

	may := svc.permitted(ctx)
	var roomIDs, lastIDs []uint64
	for _, r := range rooms {
		roomIDs = append(roomIDs, r.ID)
		if r.LastMessageID != 0 {
			lastIDs = append(lastIDs, r.LastMessageID)
		}
	}

	people, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: roomIDs})
	if err != nil {
		return nil, err
	}
	active, err := svc.activePeople(ctx, chatUserIDs(people))
	if err != nil {
		return nil, err
	}
	gone := map[uint64]bool{}
	for _, m := range people {
		if !active[m.UserID] {
			gone[m.UserID] = true
		}
	}
	goneNames := map[string]string{}
	if len(gone) > 0 {
		if goneNames, err = monitoringActorNames(ctx, svc.store, gone); err != nil {
			return nil, err
		}
	}
	fixed := svc.messaging()
	byRoom := map[uint64][]*types.ChatRoomMember{}
	for _, m := range people {
		// what a room does to someone else's bell is theirs alone to know
		if m.UserID != me && (fixed.ReadReceiptsHidden || m.Notify != "" || m.EmailOff || m.MarkedUnread || m.AnswersUnread > 0) {
			m = m.Clone()
			m.Notify, m.EmailOff, m.MarkedUnread, m.AnswersUnread = "", false, false, 0
			if fixed.ReadReceiptsHidden {
				m.LastReadSeq, m.LastReadAt = 0, nil
			}
		}
		rm := &types.ChatRoomMember{ChatMember: m, Inactive: !active[m.UserID]}
		if rm.Inactive {
			rm.Name = goneNames[strconv.FormatUint(m.UserID, 10)]
		}
		byRoom[m.RoomID] = append(byRoom[m.RoomID], rm)
	}

	last := map[uint64]*types.ChatMessage{}
	if len(lastIDs) > 0 {
		mm, _, err := store.SearchChatMessages(ctx, svc.store, types.ChatMessageFilter{ChatMessageID: lastIDs, Deleted: filter.StateInclusive})
		if err != nil {
			return nil, err
		}
		for _, m := range mm {
			last[m.ID] = m
		}
	}

	faces := svc.faces()
	for _, r := range rooms {
		v := &types.ChatRoomView{ChatRoom: r, Members: byRoom[r.ID], LastMessage: svc.settled(last[r.LastMessageID])}
		mine := v.People().FindByUserID(me)
		if mine == nil {
			continue
		}
		sort.SliceStable(v.Members, func(i, j int) bool { return v.Members[i].CreatedAt.Before(v.Members[j].CreatedAt) })

		room := r.Kind == types.ChatRoomKindRoom
		owns := room && mine.Role == types.ChatMemberOwner
		moderates := room && chatModerates(mine.Role)
		v.LastReadSeq = mine.LastReadSeq
		v.AnswersUnread = mine.AnswersUnread
		v.Unread = max(r.LastSeq-mine.LastReadSeq, 0) + mine.AnswersUnread
		v.ReadReceipts = !fixed.ReadReceiptsHidden
		v.Notify, v.Email = mine.Notify, !mine.EmailOff
		v.BellsOn = !fixed.MentionBellsDisabled
		v.EmailsOn = v.BellsOn && !fixed.MentionEmailsDisabled
		v.MarkedUnread = mine.MarkedUnread
		v.CanSend, v.CanEdit, v.CanDelete = may.send, may.edit, may.delete
		v.CanUpdate = moderates && may.changeRoom && !fixed.RoomNameFixed
		v.CanManageMembers = moderates && may.changeRoom && !fixed.RoomPeopleFixed
		v.CanSetRoles = owns && may.changeRoom
		v.CanSetAssistant = owns && may.changeRoom && fixed.RoomAssistant
		v.CanLeave = room
		v.CanClose = !room
		v.Closed = mine.Closed
		v.AssistantFace = faces.room(ctx, r)
		out = append(out, v)
	}
	return out, nil
}

// tellRoom has people's screens load room again: its name or its people
// changed, or it is new to them.
func (svc *chat) tellRoom(ctx context.Context, people []*types.ChatMember, roomID uint64) {
	svc.send(ctx, chatEventRoom, map[string]any{"roomID": strconv.FormatUint(roomID, 10)}, chatUserIDs(people)...)
}

// send pushes an event to the open screens of those of userIDs who can sign
// in; nobody at all when none can, since an event with no recipients would
// reach everyone.
func (svc *chat) send(ctx context.Context, kind string, payload any, userIDs ...uint64) {
	if svc.ws == nil || len(userIDs) == 0 {
		return
	}
	userIDs, err := svc.reachable(ctx, userIDs)
	if err != nil || len(userIDs) == 0 {
		return
	}
	_ = svc.ws.Send(kind, payload, userIDs...)
}

// reachable are those of ids who can sign in and whose access includes
// reading messages: a deleted or suspended person, or one Messaging is closed
// to, is told nothing.
func (svc *chat) reachable(ctx context.Context, ids []uint64) ([]uint64, error) {
	active, err := svc.activePeople(ctx, ids)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(ids), func(id uint64) bool { return !active[id] || !svc.mayRead(ctx, id) }), nil
}

// mayRead is whether userID's roles let them read messages.
func (svc *chat) mayRead(ctx context.Context, userID uint64) bool {
	asUser, err := ImpersonateServiceAccount(ctx, svc.store, userID)
	return err == nil && svc.ac.CanReadMessagingMessages(asUser)
}

// activePeople are which of ids are people who can sign in.
func (svc *chat) activePeople(ctx context.Context, ids []uint64) (map[uint64]bool, error) {
	out := map[uint64]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	uids := make([]string, 0, len(ids))
	for _, id := range ids {
		uids = append(uids, strconv.FormatUint(id, 10))
	}
	uu, _, err := store.SearchUsers(ctx, svc.store, types.UserFilter{
		UserID:    uids,
		Deleted:   filter.StateInclusive,
		Suspended: filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}
	for _, u := range uu {
		out[u.ID] = u.Valid()
	}
	return out, nil
}

// record logs a call. A refusal is logged with aProps, what the call was
// about, in place of the empty props a chat error is made with.
func (svc *chat) record(ctx context.Context, aProps *chatActionProps, action func(...*chatActionProps) *chatAction, err error) error {
	var e *errors.Error
	if errors.As(err, &e) {
		if _, ours := e.MetaValue(chatPropsMetaKey{}); ours {
			e.Apply(errors.Meta(chatPropsMetaKey{}, aProps))
		}
	}
	rec := *svc
	if svc.actionlog != nil {
		rec.actionlog = chatRoomLog{svc.actionlog}
	}
	return rec.recordAction(ctx, aProps, action, err)
}

// chatRoomLog files each Messaging action under the room it touched, so the
// event log can show one room's history.
type chatRoomLog struct{ actionlog.Recorder }

func (l chatRoomLog) Record(ctx context.Context, a *actionlog.Action) {
	if id, ok := a.Meta["room.ID"]; ok && strings.TrimPrefix(a.Resource, "corteza::") == "system:chat-room" {
		if s := fmt.Sprint(id); s != "" && s != "0" {
			a.Resource = types.ChatRoomResourceType + "/" + s
		}
	}
	l.Recorder.Record(ctx, a)
}

// chatAskedFor is the room a call names, by its ID alone: what the log of a
// call refused before the room is known to be the caller's says of it.
func chatAskedFor(roomID uint64) *types.ChatRoom {
	return &types.ChatRoom{ID: roomID}
}

// chatPeople is the caller and others, each once, in ID order.
func chatPeople(me uint64, others []uint64) []uint64 {
	out := append([]uint64{me}, others...)
	slices.Sort(out)
	out = slices.Compact(out)
	return slices.DeleteFunc(out, func(id uint64) bool { return id == 0 })
}

// chatDirectKey names the private conversation between people, who are in ID
// order.
func chatDirectKey(people []uint64) string {
	parts := make([]string, len(people))
	for i, id := range people {
		parts[i] = strconv.FormatUint(id, 10)
	}
	return strings.Join(parts, ":")
}

func chatUserIDs(people []*types.ChatMember) []uint64 {
	out := make([]uint64, 0, len(people))
	for _, m := range people {
		out = append(out, m.UserID)
	}
	return out
}

// chatLastActive is when a room was last written to, or made.
func chatLastActive(r *types.ChatRoom) time.Time {
	if r.LastMessageAt != nil {
		return *r.LastMessageAt
	}
	return r.CreatedAt
}

// chatTile sets a room's icon and colour, from the console's presets only.
func chatTile(meta *types.ChatRoomMeta, icon, color string) error {
	icon, color = strings.TrimSpace(icon), strings.TrimSpace(color)
	if iconargs.Check(icon, color) != nil {
		return ChatErrInvalidTile()
	}
	meta.Icon, meta.Color = icon, color
	return nil
}
