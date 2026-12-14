package service

import (
	"context"
	"fmt"
	"github.com/crusttech/human/server/pkg/actionlog"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// What someone who may manage every room does: list every room and private
// conversation with who is in it and how busy and big it is, change a room's
// name, people, roles and assistant, delete, restore and erase a
// conversation, and list and delete files. Nothing here reads what a
// conversation says: no message text, quote or excerpt leaves these calls.

const (
	// The most characters a room's topic holds.
	ChatMaxRoomTopic = 500

	// How many conversations and people the overview ranks.
	chatOverviewTop = 5
)

// manager is the caller, who may manage every room.
func (svc *chat) manager(ctx context.Context, cap scope.Capability) (uint64, error) {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return 0, err
	}
	if err := scope.RequireCapability(ctx, cap); err != nil {
		return 0, err
	}
	i := a.GetIdentityFromContext(ctx)
	if i == nil || !i.Valid() {
		return 0, ChatErrNotAllowedToManage()
	}
	if !svc.ac.CanManageMessagingRooms(ctx) {
		return 0, ChatErrNotAllowedToManage()
	}
	return i.Identity(), nil
}

// managedRoom loads any room or private conversation of the caller's tenant;
// a deleted one only when deleted says so.
func (svc *chat) managedRoom(ctx context.Context, s store.Storer, roomID uint64, deleted bool) (*types.ChatRoom, error) {
	if roomID == 0 {
		return nil, ChatErrNotFound()
	}
	r, err := store.LookupChatRoomByID(ctx, s, roomID)
	if errors.IsNotFound(err) {
		return nil, ChatErrNotFound()
	} else if err != nil {
		return nil, err
	}
	if tenant := scope.GetScopeFromContext(ctx).TenantID; tenant != 0 && r.TenantID != 0 && r.TenantID != tenant {
		return nil, ChatErrNotFound()
	}
	if r.DeletedAt != nil && !deleted {
		return nil, ChatErrNotFound()
	}
	return r, nil
}

// ManagedRooms lists every room and private conversation f picks, the one
// written to last first.
func (svc *chat) ManagedRooms(ctx context.Context, f types.ChatManagedFilter) ([]*types.ChatManagedRoom, error) {
	if _, err := svc.manager(ctx, scope.CapRead); err != nil {
		return nil, err
	}

	rf := types.ChatRoomFilter{TenantID: scope.GetScopeFromContext(ctx).TenantID}
	switch f.Kind {
	case "", types.ChatRoomKindRoom, types.ChatRoomKindDirect:
		rf.Kind = f.Kind
	default:
		return nil, ChatErrInvalidKind()
	}
	if f.Status == types.ChatStatusDeleted {
		rf.Deleted = filter.StateExclusive
	}
	rooms, _, err := store.SearchChatRooms(ctx, svc.store, rf)
	if err != nil {
		return nil, err
	}

	out, err := svc.managedViews(ctx, rooms)
	if err != nil {
		return nil, err
	}

	quiet := now().AddDate(0, 0, -types.ChatQuietDays)
	query := strings.ToLower(strings.TrimSpace(f.Query))
	var people map[uint64]*types.User
	if query != "" {
		if people, err = svc.managedPeople(ctx, out); err != nil {
			return nil, err
		}
	}
	out = slices.DeleteFunc(out, func(v *types.ChatManagedRoom) bool {
		switch f.Status {
		case types.ChatStatusNoOwner:
			if v.Owned {
				return true
			}
		case types.ChatStatusQuiet:
			if !chatLastActive(v.ChatRoom).Before(quiet) {
				return true
			}
		}
		return query != "" && !chatManagedMatches(v, people, query)
	})

	sort.SliceStable(out, func(i, j int) bool { return chatLastActive(out[i].ChatRoom).After(chatLastActive(out[j].ChatRoom)) })
	return out, nil
}

// ManagedRoom is one room or private conversation, a deleted one included.
func (svc *chat) ManagedRoom(ctx context.Context, roomID uint64) (*types.ChatManagedRoom, error) {
	if _, err := svc.manager(ctx, scope.CapRead); err != nil {
		return nil, err
	}
	r, err := svc.managedRoom(ctx, svc.store, roomID, true)
	if err != nil {
		return nil, err
	}
	return svc.managedView(ctx, r)
}

// chatHistoryActions are the changes a conversation's history shows; what
// is said and sent in it (messages, reactions, uploads, @Human) is left out.
var chatHistoryActions = map[string]bool{
	"createRoom": true, "updateRoom": true, "addMember": true, "removeMember": true,
	"leave": true, "setMemberRole": true, "setRoomAssistant": true,
	"manageUpdateRoom": true, "manageSetRoomAssistant": true, "manageAddMember": true,
	"manageRemoveMember": true, "manageSetMemberRole": true,
	"deleteRoom": true, "undeleteRoom": true, "removeFile": true,
}

const (
	chatHistoryShown = 20
	chatHistoryPage  = 200
	chatHistoryPages = 10
)

// ManagedHistory is the latest changes to a room or private conversation,
// newest first, read from the event log a page at a time past what was said
// and sent in it.
func (svc *chat) ManagedHistory(ctx context.Context, roomID uint64) ([]*types.ChatHistoryEntry, error) {
	if _, err := svc.manager(ctx, scope.CapRead); err != nil {
		return nil, err
	}
	r, err := svc.managedRoom(ctx, svc.store, roomID, true)
	if err != nil {
		return nil, err
	}

	out := []*types.ChatHistoryEntry{}
	f := actionlog.Filter{
		Resource: types.ChatRoomResourceType + "/" + strconv.FormatUint(r.ID, 10),
		TenantID: r.TenantID,
		Limit:    chatHistoryPage,
	}
	for page := 0; page < chatHistoryPages && len(out) < chatHistoryShown; page++ {
		set, _, err := store.SearchActionlogs(ctx, svc.store, f)
		if err != nil {
			return nil, err
		}
		for _, a := range set {
			if !chatHistoryActions[a.Action] || len(out) == chatHistoryShown {
				continue
			}
			e := &types.ChatHistoryEntry{ActionID: a.ID, Action: a.Action, ActorID: a.ActorID, Timestamp: a.Timestamp}
			e.UserID, _ = strconv.ParseUint(fmt.Sprint(a.Meta["userID"]), 10, 64)
			if role, ok := a.Meta["role"].(string); ok {
				e.Role = role
			}
			if n, err := strconv.Atoi(fmt.Sprint(a.Meta["people"])); err == nil {
				e.People = n
			}
			out = append(out, e)
		}
		if len(set) < chatHistoryPage {
			break
		}
		f.BeforeActionID = set[len(set)-1].ID
	}
	return out, nil
}

// ManageRoom sets a room's name, topic, icon and colour; an empty icon or
// colour takes it away. What the instance fixes for rooms holds for the
// rooms' own people, not for a manager.
func (svc *chat) ManageRoom(ctx context.Context, roomID uint64, name, topic, icon, color string) (*types.ChatManagedRoom, error) {
	var (
		aProps = (&chatActionProps{}).setRoom(chatAskedFor(roomID))
		r      *types.ChatRoom
		err    error
	)

	err = func() error {
		if _, err = svc.manager(ctx, scope.CapWrite); err != nil {
			return err
		}
		if r, err = svc.managedRoomOfKind(ctx, svc.store, roomID, aProps); err != nil {
			return err
		}
		if name = strings.TrimSpace(name); name == "" {
			return ChatErrMissingName()
		}
		if utf8.RuneCountInString(name) > ChatMaxRoomName {
			return ChatErrNameTooLong()
		}
		if topic = strings.TrimSpace(topic); utf8.RuneCountInString(topic) > ChatMaxRoomTopic {
			return ChatErrTopicTooLong()
		}
		if err = chatTile(&r.Meta, icon, color); err != nil {
			return err
		}
		r.Name, r.Meta.Topic = name, topic
		r.UpdatedAt = now()
		return store.UpdateChatRoom(ctx, svc.store, r)
	}()
	if err = svc.record(ctx, aProps, ChatActionManageUpdateRoom, err); err != nil {
		return nil, err
	}
	return svc.managedChanged(ctx, r)
}

// ManageRoomAssistant sets which assistant answers @Human in a room and how
// many earlier messages it is given, where the instance lets rooms choose.
func (svc *chat) ManageRoomAssistant(ctx context.Context, roomID, agentID uint64, ownContext bool, contextMessages int) (*types.ChatManagedRoom, error) {
	var (
		aProps = (&chatActionProps{}).setRoom(chatAskedFor(roomID))
		r      *types.ChatRoom
		err    error
	)

	err = func() error {
		me, err := svc.manager(ctx, scope.CapWrite)
		if err != nil {
			return err
		}
		if r, err = svc.managedRoomOfKind(ctx, svc.store, roomID, aProps); err != nil {
			return err
		}
		if !svc.messaging().RoomAssistant {
			return ChatErrNotAllowedToSetAssistant()
		}
		set, err := svc.roomAssistantOf(ctx, me, agentID, ownContext, contextMessages)
		if err != nil {
			return err
		}
		r.Meta.Assistant = set
		r.UpdatedAt = now()
		return store.UpdateChatRoom(ctx, svc.store, r)
	}()
	if err = svc.record(ctx, aProps, ChatActionManageSetRoomAssistant, err); err != nil {
		return nil, err
	}
	return svc.managedChanged(ctx, r)
}

// ManageAddMember puts a person into a room as a member; adding someone
// already there changes nothing.
func (svc *chat) ManageAddMember(ctx context.Context, roomID, userID uint64) (*types.ChatManagedRoom, error) {
	var (
		aProps = (&chatActionProps{}).setUserID(userID).setRoom(chatAskedFor(roomID))
		r      *types.ChatRoom
		added  bool
		err    error
	)

	err = func() error {
		if _, err = svc.manager(ctx, scope.CapWrite); err != nil {
			return err
		}
		if r, err = svc.managedRoomOfKind(ctx, svc.store, roomID, aProps); err != nil {
			return err
		}
		if err = svc.checkPeople(ctx, []uint64{userID}, 0); err != nil {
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
		if err = svc.record(ctx, aProps, ChatActionManageAddMember, err); err != nil {
			return nil, err
		}
	}
	return svc.managedChanged(ctx, r)
}

// ManageRemoveMember takes a person out of a room. When its last owner goes,
// whoever has been there longest owns it; when its last person goes, it is
// deleted. The person removed hears it too: the room leaves their list.
func (svc *chat) ManageRemoveMember(ctx context.Context, roomID, userID uint64) (*types.ChatManagedRoom, error) {
	var (
		aProps = (&chatActionProps{}).setUserID(userID).setRoom(chatAskedFor(roomID))
		told   types.ChatMemberSet
		r      *types.ChatRoom
		gone   bool
		err    error
	)

	err = func() error {
		if _, err = svc.manager(ctx, scope.CapWrite); err != nil {
			return err
		}
		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			if r, err = svc.managedRoomOfKind(ctx, s, roomID, aProps); err != nil {
				return err
			}
			if told, _, err = store.SearchChatMembers(ctx, s, types.ChatMemberFilter{RoomID: []uint64{r.ID}}); err != nil {
				return err
			}
			if told.FindByUserID(userID) == nil {
				return ChatErrNotInRoom()
			}
			if err = store.DeleteChatMemberByRoomIDUserID(ctx, s, r.ID, userID); err != nil {
				return err
			}
			gone = true
			return svc.afterLeaving(ctx, s, r, told, userID)
		})
	}()
	if err == nil && !gone {
		return svc.managedView(ctx, r)
	}
	if err = svc.record(ctx, aProps, ChatActionManageRemoveMember, err); err != nil {
		return nil, err
	}
	svc.tellRoom(ctx, told, r.ID)
	return svc.managedView(ctx, r)
}

// ManageMemberRole makes a person in a room an owner, a moderator or a
// member. A room keeps at least one owner.
func (svc *chat) ManageMemberRole(ctx context.Context, roomID, userID uint64, role string) (*types.ChatManagedRoom, error) {
	var (
		aProps  = (&chatActionProps{}).setUserID(userID).setRole(role).setRoom(chatAskedFor(roomID))
		r       *types.ChatRoom
		changed bool
		err     error
	)

	err = func() error {
		if _, err = svc.manager(ctx, scope.CapWrite); err != nil {
			return err
		}
		if role != types.ChatMemberOwner && role != types.ChatMemberModerator && role != types.ChatMemberMember {
			return ChatErrInvalidRole()
		}
		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			if r, err = svc.managedRoomOfKind(ctx, s, roomID, aProps); err != nil {
				return err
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
		if err = svc.record(ctx, aProps, ChatActionManageSetMemberRole, err); err != nil {
			return nil, err
		}
	}
	if !changed {
		return svc.managedView(ctx, r)
	}
	return svc.managedChanged(ctx, r)
}

// DeleteRoom deletes a room or a private conversation: it leaves its
// people's lists and keeps everything, so it can be restored.
func (svc *chat) DeleteRoom(ctx context.Context, roomID uint64) (*types.ChatManagedRoom, error) {
	return svc.setDeleted(ctx, roomID, true)
}

// UndeleteRoom restores a deleted room or private conversation to its
// people's lists.
func (svc *chat) UndeleteRoom(ctx context.Context, roomID uint64) (*types.ChatManagedRoom, error) {
	return svc.setDeleted(ctx, roomID, false)
}

func (svc *chat) setDeleted(ctx context.Context, roomID uint64, deleted bool) (*types.ChatManagedRoom, error) {
	var (
		aProps  = (&chatActionProps{}).setRoom(chatAskedFor(roomID))
		action  = ChatActionUndeleteRoom
		r       *types.ChatRoom
		changed bool
		err     error
	)
	if deleted {
		action = ChatActionDeleteRoom
	}

	err = func() error {
		if _, err = svc.manager(ctx, scope.CapWrite); err != nil {
			return err
		}
		if r, err = svc.managedRoom(ctx, svc.store, roomID, true); err != nil {
			return err
		}
		aProps.setRoom(r)
		if (r.DeletedAt != nil) == deleted {
			return nil
		}
		if deleted {
			r.DeletedAt = now()
		} else {
			r.DeletedAt = nil
		}
		changed = true
		return store.UpdateChatRoom(ctx, svc.store, r)
	}()
	if changed || err != nil {
		if err = svc.record(ctx, aProps, action, err); err != nil {
			return nil, err
		}
	}
	if changed {
		svc.tellPeople(ctx, r.ID)
	}
	return svc.managedView(ctx, r)
}

// PurgeRoom erases a deleted room or private conversation for good: its
// messages, their emoji, its people, the files sent or uploaded there and
// the bells its messages rang.
func (svc *chat) PurgeRoom(ctx context.Context, roomID uint64) error {
	var (
		aProps = (&chatActionProps{}).setRoom(chatAskedFor(roomID))
		files  []*types.Attachment
		bells  types.NotificationSet
		err    error
	)

	err = func() error {
		if _, err = svc.manager(ctx, scope.CapWrite); err != nil {
			return err
		}
		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			r, err := svc.managedRoom(ctx, s, roomID, true)
			if err != nil {
				return err
			}
			aProps.setRoom(r)
			if r.DeletedAt == nil {
				return ChatErrNotDeleted()
			}

			mm, _, err := store.SearchChatMessages(ctx, s, types.ChatMessageFilter{RoomID: r.ID, Deleted: filter.StateInclusive})
			if err != nil {
				return err
			}
			for _, m := range mm {
				if err = store.DeleteChatReactionsByMessageID(ctx, s, m.ID); err != nil {
					return err
				}
			}
			if len(mm) > 0 {
				if err = store.DeleteChatMessage(ctx, s, mm...); err != nil {
					return err
				}
			}
			people, _, err := store.SearchChatMembers(ctx, s, types.ChatMemberFilter{RoomID: []uint64{r.ID}})
			if err != nil {
				return err
			}
			if len(people) > 0 {
				if err = store.DeleteChatMember(ctx, s, people...); err != nil {
					return err
				}
			}
			if files, err = svc.roomFiles(ctx, s, r.ID, true); err != nil {
				return err
			}
			for _, att := range files {
				if err = store.DeleteAttachmentByID(ctx, s, att.ID); err != nil {
					return err
				}
			}
			if bells, err = roomBells(ctx, s, r.ID); err != nil {
				return err
			}
			if len(bells) > 0 {
				if err = store.DeleteNotification(ctx, s, bells...); err != nil {
					return err
				}
			}
			return store.DeleteChatRoomByID(ctx, s, r.ID)
		})
	}()
	if err = svc.record(ctx, aProps, ChatActionPurgeRoom, err); err != nil {
		return err
	}

	for _, n := range bells {
		if n.DeletedAt == nil {
			svc.send(ctx, "notification.delete", n, n.Recipient)
		}
	}

	// the rows are gone; what is stored for them goes after
	for _, att := range files {
		for _, url := range []string{att.Url, att.PreviewUrl} {
			if url != "" && svc.files != nil {
				_ = svc.files.files.Remove(url)
			}
		}
	}
	return nil
}

// ManagedFiles lists every file sent or uploaded in Messaging that f picks,
// the largest first.
func (svc *chat) ManagedFiles(ctx context.Context, f types.ChatManagedFileFilter) ([]*types.ChatManagedFile, error) {
	if _, err := svc.manager(ctx, scope.CapRead); err != nil {
		return nil, err
	}

	files, err := svc.roomFiles(ctx, svc.store, f.RoomID, false)
	if err != nil {
		return nil, err
	}

	files = slices.DeleteFunc(files, func(att *types.Attachment) bool {
		switch {
		case f.MinSize > 0 && att.Meta.Original.Size < f.MinSize:
			return true
		case f.Unsent && att.Meta.Labels[chatFileMessageLabel] != "":
			return true
		}
		return false
	})

	roomIDs := make([]uint64, 0, len(files))
	for _, att := range files {
		roomIDs = append(roomIDs, chatFileRoom(att))
	}
	rooms, people, err := svc.roomsAndPeople(ctx, roomIDs)
	if err != nil {
		return nil, err
	}

	out := make([]*types.ChatManagedFile, 0, len(files))
	for _, att := range files {
		roomID := chatFileRoom(att)
		messageID, _ := strconv.ParseUint(att.Meta.Labels[chatFileMessageLabel], 10, 64)
		mf := &types.ChatManagedFile{
			AttachmentID: att.ID,
			Type:         chatFileType(att.Name, att.Meta.Original.Mimetype),
			Mimetype:     att.Meta.Original.Mimetype,
			Size:         att.Meta.Original.Size,
			OwnerID:      att.OwnerID,
			CreatedAt:    att.CreatedAt,
			RoomID:       roomID,
			MessageID:    messageID,
		}
		if r := rooms[roomID]; r != nil {
			mf.RoomKind, mf.RoomName = r.Kind, r.Name
			if r.Kind == types.ChatRoomKindDirect {
				mf.People = people[roomID]
			}
		}
		out = append(out, mf)
	}

	if query := strings.ToLower(strings.TrimSpace(f.Query)); query != "" {
		ids := map[uint64]bool{}
		for _, mf := range out {
			ids[mf.OwnerID] = true
			for _, p := range mf.People {
				if id, _ := strconv.ParseUint(p, 10, 64); id > 0 {
					ids[id] = true
				}
			}
		}
		users, err := svc.usersByID(ctx, ids)
		if err != nil {
			return nil, err
		}
		out = slices.DeleteFunc(out, func(mf *types.ChatManagedFile) bool {
			return !chatManagedFileMatches(mf, users, query)
		})
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].Size > out[j].Size })
	return out, nil
}

// RemoveFile deletes a file sent or uploaded in Messaging. The message it was
// sent with keeps its name and says it was removed; nobody is served it.
func (svc *chat) RemoveFile(ctx context.Context, attachmentID uint64) error {
	var (
		aProps  = (&chatActionProps{}).setAttachmentID(attachmentID)
		changed *types.ChatMessage
		people  types.ChatMemberSet
		err     error
	)

	err = func() error {
		if _, err = svc.manager(ctx, scope.CapWrite); err != nil {
			return err
		}
		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			att, err := store.LookupAttachmentByID(ctx, s, attachmentID)
			if errors.IsNotFound(err) || (err == nil && (att.Kind != types.AttachmentKindChat || att.DeletedAt != nil)) {
				return ChatErrFileNotFound()
			} else if err != nil {
				return err
			}
			r, err := svc.managedRoom(ctx, s, chatFileRoom(att), true)
			if err != nil {
				return ChatErrFileNotFound()
			}
			aProps.setRoom(r)

			if id, _ := strconv.ParseUint(att.Meta.Labels[chatFileMessageLabel], 10, 64); id != 0 {
				m, err := store.LookupChatMessageByID(ctx, s, id)
				if err != nil && !errors.IsNotFound(err) {
					return err
				}
				if m != nil && chatMarkRemoved(m, att.ID) {
					m.UpdatedAt = now()
					if err = store.UpdateChatMessage(ctx, s, m); err != nil {
						return err
					}
					changed = m
				}
			}
			if changed != nil && changed.DeletedAt == nil {
				if people, _, err = store.SearchChatMembers(ctx, s, types.ChatMemberFilter{RoomID: []uint64{r.ID}}); err != nil {
					return err
				}
			}
			return svc.removeFiles(ctx, s, att)
		})
	}()
	if err = svc.record(ctx, aProps, ChatActionRemoveFile, err); err != nil {
		return err
	}
	if len(people) > 0 {
		svc.tellChanged(ctx, svc.settled(changed), people)
	}
	return nil
}

// Overview is Messaging on the instance in figures: conversations, people
// who post, messages over the last 30 days, the busiest conversations and
// whose files take most room.
func (svc *chat) Overview(ctx context.Context) (*types.ChatOverview, error) {
	if _, err := svc.manager(ctx, scope.CapRead); err != nil {
		return nil, err
	}
	tenant := scope.GetScopeFromContext(ctx).TenantID

	rooms, _, err := store.SearchChatRooms(ctx, svc.store, types.ChatRoomFilter{TenantID: tenant})
	if err != nil {
		return nil, err
	}
	views, err := svc.managedViews(ctx, rooms)
	if err != nil {
		return nil, err
	}
	out := &types.ChatOverview{Days: []*types.ChatDayCount{}, Busiest: []*types.ChatRoomCount{}, Storage: []*types.ChatUserBytes{}}
	byID := map[uint64]*types.ChatManagedRoom{}
	for _, v := range views {
		byID[v.ID] = v
		if v.Kind == types.ChatRoomKindDirect {
			out.Direct++
		} else {
			out.Rooms++
			if !v.Owned {
				out.Unowned++
			}
		}
	}

	today := now().UTC().Truncate(24 * time.Hour)
	since := today.AddDate(0, 0, -29)
	week := today.AddDate(0, 0, -6).Format("2006-01-02")
	rows, err := store.ChatActivity(ctx, svc.store, types.ChatActivityFilter{TenantID: tenant, Since: since})
	if err != nil {
		return nil, err
	}
	perDay := map[string]int{}
	perRoom := map[uint64]int{}
	active7, active30 := map[uint64]bool{}, map[uint64]bool{}
	for _, row := range rows {
		if byID[row.RoomID] == nil {
			// a deleted conversation counts for nothing here
			continue
		}
		perDay[row.Day] += row.Messages
		active30[row.AuthorID] = true
		if row.Day >= week {
			out.Messages7 += row.Messages
			perRoom[row.RoomID] += row.Messages
			active7[row.AuthorID] = true
		}
	}
	for d := since; !d.After(today); d = d.AddDate(0, 0, 1) {
		day := d.Format("2006-01-02")
		out.Days = append(out.Days, &types.ChatDayCount{Day: day, Messages: perDay[day]})
	}
	if out.Active7, out.Active30, err = svc.countPosting(ctx, active7, active30); err != nil {
		return nil, err
	}
	people, err := store.CountUsers(ctx, svc.store, types.UserFilter{Kind: types.NormalUser})
	if err != nil {
		return nil, err
	}
	out.People = int(people)

	for id, n := range perRoom {
		v := byID[id]
		rc := &types.ChatRoomCount{RoomID: id, Kind: v.Kind, Name: v.Name, Messages: n}
		if v.Kind == types.ChatRoomKindDirect {
			for _, m := range v.Members {
				rc.People = append(rc.People, strconv.FormatUint(m.UserID, 10))
			}
		}
		out.Busiest = append(out.Busiest, rc)
	}
	sort.SliceStable(out.Busiest, func(i, j int) bool {
		if out.Busiest[i].Messages != out.Busiest[j].Messages {
			return out.Busiest[i].Messages > out.Busiest[j].Messages
		}
		return out.Busiest[i].RoomID < out.Busiest[j].RoomID
	})
	out.Busiest = out.Busiest[:min(len(out.Busiest), chatOverviewTop)]

	files, err := svc.roomFiles(ctx, svc.store, 0, false)
	if err != nil {
		return nil, err
	}
	byOwner := map[uint64]*types.ChatUserBytes{}
	for _, att := range files {
		out.Files++
		out.FileBytes += att.Meta.Original.Size
		ub := byOwner[att.OwnerID]
		if ub == nil {
			ub = &types.ChatUserBytes{UserID: att.OwnerID}
			byOwner[att.OwnerID] = ub
			out.Storage = append(out.Storage, ub)
		}
		ub.Files++
		ub.Bytes += att.Meta.Original.Size
	}
	sort.SliceStable(out.Storage, func(i, j int) bool {
		if out.Storage[i].Bytes != out.Storage[j].Bytes {
			return out.Storage[i].Bytes > out.Storage[j].Bytes
		}
		return out.Storage[i].UserID < out.Storage[j].UserID
	})
	out.Storage = out.Storage[:min(len(out.Storage), chatOverviewTop)]
	return out, nil
}

// countPosting is how many of the people who posted in the last 7 and 30
// days are people, not the assistant or another system account.
func (svc *chat) countPosting(ctx context.Context, week, month map[uint64]bool) (int, int, error) {
	if len(month) == 0 {
		return 0, 0, nil
	}
	ids := make([]string, 0, len(month))
	for id := range month {
		ids = append(ids, strconv.FormatUint(id, 10))
	}
	uu, _, err := store.SearchUsers(ctx, svc.store, types.UserFilter{UserID: ids, Deleted: filter.StateInclusive, Suspended: filter.StateInclusive})
	if err != nil {
		return 0, 0, err
	}
	w, m := 0, 0
	for _, u := range uu {
		if u.Kind != types.NormalUser {
			continue
		}
		m++
		if week[u.ID] {
			w++
		}
	}
	return w, m, nil
}

// managedRoomOfKind loads a room that is not deleted; a private
// conversation's people and settings are fixed.
func (svc *chat) managedRoomOfKind(ctx context.Context, s store.Storer, roomID uint64, aProps *chatActionProps) (*types.ChatRoom, error) {
	r, err := svc.managedRoom(ctx, s, roomID, false)
	if err != nil {
		return nil, err
	}
	aProps.setRoom(r)
	if r.Kind != types.ChatRoomKindRoom {
		return nil, ChatErrPrivateIsFixed()
	}
	return r, nil
}

// managedChanged tells a room's people it changed and returns it as its
// manager sees it.
func (svc *chat) managedChanged(ctx context.Context, r *types.ChatRoom) (*types.ChatManagedRoom, error) {
	v, err := svc.managedView(ctx, r)
	if err != nil {
		return nil, err
	}
	svc.tellPeople(ctx, r.ID)
	return v, nil
}

// tellPeople has the screens of a room's people load it again.
func (svc *chat) tellPeople(ctx context.Context, roomID uint64) {
	people, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{roomID}})
	if err == nil {
		svc.tellRoom(ctx, people, roomID)
	}
}

func (svc *chat) managedView(ctx context.Context, r *types.ChatRoom) (*types.ChatManagedRoom, error) {
	vv, err := svc.managedViews(ctx, types.ChatRoomSet{r})
	if err != nil {
		return nil, err
	}
	return vv[0], nil
}

// managedViews are rooms as a manager sees them.
func (svc *chat) managedViews(ctx context.Context, rooms types.ChatRoomSet) ([]*types.ChatManagedRoom, error) {
	out := make([]*types.ChatManagedRoom, 0, len(rooms))
	if len(rooms) == 0 {
		return out, nil
	}
	roomIDs := make([]uint64, 0, len(rooms))
	for _, r := range rooms {
		roomIDs = append(roomIDs, r.ID)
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

	files, err := svc.roomFiles(ctx, svc.store, 0, false)
	if err != nil {
		return nil, err
	}
	fileCount, fileBytes := map[uint64]int{}, map[uint64]int64{}
	for _, att := range files {
		id := chatFileRoom(att)
		fileCount[id]++
		fileBytes[id] += att.Meta.Original.Size
	}

	fixed := svc.messaging()
	byRoom := map[uint64][]*types.ChatManagedMember{}
	owned := map[uint64]bool{}
	for _, m := range people {
		mm := &types.ChatManagedMember{UserID: m.UserID, Role: m.Role, CreatedAt: m.CreatedAt, Inactive: !active[m.UserID]}
		if !fixed.ReadReceiptsHidden {
			mm.LastReadAt = m.LastReadAt
		}
		if mm.Inactive {
			mm.Name = goneNames[strconv.FormatUint(m.UserID, 10)]
		} else if m.Role == types.ChatMemberOwner {
			owned[m.RoomID] = true
		}
		byRoom[m.RoomID] = append(byRoom[m.RoomID], mm)
	}

	for _, r := range rooms {
		v := &types.ChatManagedRoom{
			ChatRoom:        r,
			Members:         byRoom[r.ID],
			Messages:        r.LastSeq,
			Files:           fileCount[r.ID],
			FileBytes:       fileBytes[r.ID],
			Owned:           r.Kind != types.ChatRoomKindRoom || owned[r.ID],
			AssistantChoice: fixed.RoomAssistant,
		}
		if v.Members == nil {
			v.Members = []*types.ChatManagedMember{}
		}
		sort.SliceStable(v.Members, func(i, j int) bool { return v.Members[i].CreatedAt.Before(v.Members[j].CreatedAt) })
		out = append(out, v)
	}
	return out, nil
}

// managedPeople are the people of the rooms, by ID, for matching a query.
func (svc *chat) managedPeople(ctx context.Context, rooms []*types.ChatManagedRoom) (map[uint64]*types.User, error) {
	ids := map[uint64]bool{}
	for _, v := range rooms {
		for _, m := range v.Members {
			ids[m.UserID] = true
		}
	}
	return svc.usersByID(ctx, ids)
}

// usersByID are the people with these IDs, deleted and suspended ones
// included.
func (svc *chat) usersByID(ctx context.Context, ids map[uint64]bool) (map[uint64]*types.User, error) {
	out := map[uint64]*types.User{}
	if len(ids) == 0 {
		return out, nil
	}
	list := make([]string, 0, len(ids))
	for id := range ids {
		list = append(list, strconv.FormatUint(id, 10))
	}
	uu, _, err := store.SearchUsers(ctx, svc.store, types.UserFilter{UserID: list, Deleted: filter.StateInclusive, Suspended: filter.StateInclusive})
	if err != nil {
		return nil, err
	}
	for _, u := range uu {
		out[u.ID] = u
	}
	return out, nil
}

// roomFiles are the chat files of a room, or with roomID 0 of every room
// of the caller's tenant; deleted files only with deleted.
func (svc *chat) roomFiles(ctx context.Context, s store.Storer, roomID uint64, deleted bool) ([]*types.Attachment, error) {
	set, _, err := store.SearchAttachments(ctx, s, types.AttachmentFilter{Kind: types.AttachmentKindChat})
	if err != nil {
		return nil, err
	}
	rooms := map[uint64]bool{roomID: true}
	if roomID == 0 {
		rr, _, err := store.SearchChatRooms(ctx, s, types.ChatRoomFilter{TenantID: scope.GetScopeFromContext(ctx).TenantID, Deleted: filter.StateInclusive})
		if err != nil {
			return nil, err
		}
		for _, r := range rr {
			rooms[r.ID] = true
		}
	}
	return slices.DeleteFunc(set, func(att *types.Attachment) bool {
		return (att.DeletedAt != nil && !deleted) || !rooms[chatFileRoom(att)]
	}), nil
}

// roomsAndPeople loads rooms, deleted ones included, and each one's people
// as decimal IDs.
func (svc *chat) roomsAndPeople(ctx context.Context, ids []uint64) (map[uint64]*types.ChatRoom, map[uint64][]string, error) {
	rooms, people := map[uint64]*types.ChatRoom{}, map[uint64][]string{}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	if len(ids) == 0 {
		return rooms, people, nil
	}
	rr, _, err := store.SearchChatRooms(ctx, svc.store, types.ChatRoomFilter{ChatRoomID: ids, Deleted: filter.StateInclusive})
	if err != nil {
		return nil, nil, err
	}
	for _, r := range rr {
		rooms[r.ID] = r
	}
	mm, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: ids})
	if err != nil {
		return nil, nil, err
	}
	for _, m := range mm {
		people[m.RoomID] = append(people[m.RoomID], strconv.FormatUint(m.UserID, 10))
	}
	return rooms, people, nil
}

// afterLeaving keeps a room in order once userID left it: deleted when
// nobody is left, handed to whoever has been there longest when no owner is.
func (svc *chat) afterLeaving(ctx context.Context, s store.Storer, r *types.ChatRoom, before types.ChatMemberSet, userID uint64) error {
	var left types.ChatMemberSet
	owned := false
	for _, m := range before {
		if m.UserID != userID {
			left = append(left, m)
			owned = owned || m.Role == types.ChatMemberOwner
		}
	}
	switch {
	case len(left) == 0:
		r.DeletedAt = now()
		return store.UpdateChatRoom(ctx, s, r)
	case !owned:
		sort.SliceStable(left, func(i, j int) bool { return left[i].CreatedAt.Before(left[j].CreatedAt) })
		left[0].Role = types.ChatMemberOwner
		return store.UpdateChatMember(ctx, s, left[0])
	}
	return nil
}

// chatOwners is how many of people own the room.
func chatOwners(people types.ChatMemberSet) int {
	n := 0
	for _, m := range people {
		if m.Role == types.ChatMemberOwner {
			n++
		}
	}
	return n
}

// chatFileRoom is the room a chat file was uploaded to.
func chatFileRoom(att *types.Attachment) uint64 {
	id, _ := strconv.ParseUint(att.Meta.Labels[chatFileRoomLabel], 10, 64)
	return id
}

// chatMarkRemoved marks file attachmentID on m as removed; false when m does
// not carry it or it already is.
func chatMarkRemoved(m *types.ChatMessage, attachmentID uint64) bool {
	id := strconv.FormatUint(attachmentID, 10)
	for i, f := range m.Meta.Attachments {
		if f.AttachmentID != id || f.Removed {
			continue
		}
		m.Meta.Attachments[i] = types.ChatAttachment{AttachmentID: f.AttachmentID, Name: f.Name, Size: f.Size, Mimetype: f.Mimetype, Removed: true}
		return true
	}
	return false
}

// chatManagedMatches is whether query is part of a room's name or of the
// name, handle or email of someone in it.
func chatManagedMatches(v *types.ChatManagedRoom, people map[uint64]*types.User, query string) bool {
	if strings.Contains(strings.ToLower(v.Name), query) {
		return true
	}
	for _, m := range v.Members {
		if chatPersonMatches(people[m.UserID], query) {
			return true
		}
	}
	return false
}

// chatManagedFileMatches is whether query is part of the name of the room a
// file was sent in, or of the name, handle or email of who sent it or of the
// people of the private conversation it was sent in. Never of the file's
// own name.
func chatManagedFileMatches(mf *types.ChatManagedFile, people map[uint64]*types.User, query string) bool {
	if mf.RoomKind == types.ChatRoomKindRoom && strings.Contains(strings.ToLower(mf.RoomName), query) {
		return true
	}
	if chatPersonMatches(people[mf.OwnerID], query) {
		return true
	}
	for _, p := range mf.People {
		if id, _ := strconv.ParseUint(p, 10, 64); chatPersonMatches(people[id], query) {
			return true
		}
	}
	return false
}

// chatPersonMatches is whether query is part of someone's name, handle or
// email.
func chatPersonMatches(u *types.User, query string) bool {
	if u == nil {
		return false
	}
	for _, s := range []string{u.Name, u.Handle, u.Email} {
		if s != "" && strings.Contains(strings.ToLower(s), query) {
			return true
		}
	}
	return false
}

var chatFileExt = regexp.MustCompile(`(?i)\.([a-z0-9]{1,5})$`)

// chatFileType is a file's type as its extension writes it, else its media
// subtype when that is short and says something; empty otherwise.
func chatFileType(name, mimetype string) string {
	if m := chatFileExt.FindStringSubmatch(name); m != nil {
		return strings.ToUpper(m[1])
	}
	_, sub, _ := strings.Cut(mimetype, "/")
	if i := strings.IndexAny(sub, ";+.-"); i >= 0 {
		sub = sub[:i]
	}
	if sub == "" || len(sub) > 5 || sub == "octet" {
		return ""
	}
	return strings.ToUpper(sub)
}
