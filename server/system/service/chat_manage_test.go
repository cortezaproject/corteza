package service

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/crusttech/human/server/pkg/actionlog"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: managing every room is a permission of its own; without it every
// call of the admin area is refused, whatever else the caller may do.
// Example: Cene may do everything in Messaging but manage; listing rooms,
// reading one, renaming, deleting, the files and the overview are all
// refused, and the same calls answer once she may manage.
func TestChat_ManagingEveryRoomIsAPermission(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)

	refused := map[string]func() error{
		"list":     func() error { _, err := svc.ManagedRooms(as(cene), types.ChatManagedFilter{}); return err },
		"read":     func() error { _, err := svc.ManagedRoom(as(cene), room.ID); return err },
		"history":  func() error { _, err := svc.ManagedHistory(as(cene), room.ID); return err },
		"rename":   func() error { _, err := svc.ManageRoom(as(cene), room.ID, "X", "", "", ""); return err },
		"add":      func() error { _, err := svc.ManageAddMember(as(cene), room.ID, cene); return err },
		"remove":   func() error { _, err := svc.ManageRemoveMember(as(cene), room.ID, bor); return err },
		"role":     func() error { _, err := svc.ManageMemberRole(as(cene), room.ID, bor, "owner"); return err },
		"delete":   func() error { _, err := svc.DeleteRoom(as(cene), room.ID); return err },
		"restore":  func() error { _, err := svc.UndeleteRoom(as(cene), room.ID); return err },
		"purge":    func() error { return svc.PurgeRoom(as(cene), room.ID) },
		"files":    func() error { _, err := svc.ManagedFiles(as(cene), types.ChatManagedFileFilter{}); return err },
		"file":     func() error { return svc.RemoveFile(as(cene), 1) },
		"overview": func() error { _, err := svc.Overview(as(cene)); return err },
	}
	for name, call := range refused {
		r.ErrorContains(call(), "managing every room", name)
	}

	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	set, err := svc.ManagedRooms(as(cene), types.ChatManagedFilter{})
	r.NoError(err)
	r.Len(set, 1)
	_, err = svc.Overview(as(cene))
	r.NoError(err)
}

// TL;DR: whoever manages every room never reads a conversation they are not
// in: no list, room, file or figure of the admin area, and no log entry,
// carries what anyone wrote.
// Example: Ana and Bor talk in a room and in private, with a reply and a
// file; Cene manages every room and reads none of it, and still may not
// list the messages of either.
func TestChat_ManagersNeverReadMessages(t *testing.T) {
	svc, log, _, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	withChatFiles(t, svc, log)
	dropChatBells(t, svc)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	private, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	r.NoError(err)

	first, err := svc.Post(as(ana), room.ID, "<p>the secret price is 90k</p>")
	r.NoError(err)
	_, err = svc.Reply(as(bor), room.ID, first.ID, "<p>too low, ask 95k</p>")
	r.NoError(err)
	file, err := svc.Upload(as(ana), private.ID, "offer.txt", 11, bytes.NewReader([]byte("signed deal")))
	r.NoError(err)
	fileID, _ := strconv.ParseUint(file.AttachmentID, 10, 64)
	_, err = svc.Post(as(ana), private.ID, "<p>between us: the merger</p>", fileID)
	r.NoError(err)

	var seen []any
	rooms, err := svc.ManagedRooms(as(cene), types.ChatManagedFilter{})
	r.NoError(err)
	r.Len(rooms, 2)
	seen = append(seen, rooms)
	for _, id := range []uint64{room.ID, private.ID} {
		v, err := svc.ManagedRoom(as(cene), id)
		r.NoError(err)
		seen = append(seen, v)
	}
	files, err := svc.ManagedFiles(as(cene), types.ChatManagedFileFilter{})
	r.NoError(err)
	r.Len(files, 1)
	seen = append(seen, files)
	o, err := svc.Overview(as(cene))
	r.NoError(err)
	seen = append(seen, o)
	for _, a := range log.actions {
		seen = append(seen, a)
	}

	for _, v := range seen {
		raw, err := json.Marshal(v)
		r.NoError(err)
		for _, said := range []string{"secret", "90k", "95k", "merger", "between us", "signed deal"} {
			r.NotContains(string(raw), said)
		}
	}

	_, _, err = svc.Messages(as(cene), types.ChatMessageFilter{RoomID: room.ID})
	r.ErrorContains(err, "not found", "managing is not reading")
	_, _, err = svc.Messages(as(cene), types.ChatMessageFilter{RoomID: private.ID})
	r.ErrorContains(err, "not found")
}

// TL;DR: a private conversation is its people: a manager lists it with them,
// deletes it, and changes nothing else about it.
// Example: Ana and Bor's private conversation is listed with both of them;
// Cene cannot rename it, add or remove anyone, or give a role.
func TestChat_ManagersLeavePrivateConversationsAsTheyAre(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	r := require.New(t)

	private, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	r.NoError(err)

	set, err := svc.ManagedRooms(as(cene), types.ChatManagedFilter{Kind: types.ChatRoomKindDirect})
	r.NoError(err)
	r.Len(set, 1)
	r.Len(set[0].Members, 2)
	r.True(set[0].Owned, "a private conversation has no owner to miss")

	_, err = svc.ManageRoom(as(cene), private.ID, "Renamed", "", "", "")
	r.ErrorContains(err, "cannot be changed")
	_, err = svc.ManageAddMember(as(cene), private.ID, cene)
	r.ErrorContains(err, "cannot be changed")
	_, err = svc.ManageRemoveMember(as(cene), private.ID, bor)
	r.ErrorContains(err, "cannot be changed")
	_, err = svc.ManageMemberRole(as(cene), private.ID, bor, types.ChatMemberOwner)
	r.ErrorContains(err, "cannot be changed")

	v, err := svc.ManagedRoom(as(cene), private.ID)
	r.NoError(err)
	r.Len(v.Members, 2, "its people are as they were")
}

// TL;DR: a manager renames a room, sets its topic, adds and removes people
// and gives roles, whatever the instance fixes for rooms' own people; the
// room's people see each change, and the log files it under the room.
// Example: rooms keep their names and people on this instance; Cene still
// renames Launch, adds herself, makes Bor an owner and removes Ana, the
// room's only other owner, and Bor's screen hears each time.
func TestChat_ManagersChangeRooms(t *testing.T) {
	svc, log, wire, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	svc.settings.Messaging.RoomNameFixed = true
	svc.settings.Messaging.RoomPeopleFixed = true
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)

	v, err := svc.ManageRoom(as(cene), room.ID, "Launch 4.2", "Everything about the release", "pi pi-bell", "amber")
	r.NoError(err)
	r.Equal("Launch 4.2", v.Name)
	r.Equal("Everything about the release", v.Meta.Topic)
	r.Equal("pi pi-bell", v.Meta.Icon)
	r.ElementsMatch([]uint64{ana, bor}, wire.last(chatEventRoom).userIDs)

	_, err = svc.ManageRoom(as(cene), room.ID, "", "", "", "")
	r.ErrorContains(err, "needs a name")

	v, err = svc.ManageAddMember(as(cene), room.ID, cene)
	r.NoError(err)
	r.Len(v.Members, 3)

	_, err = svc.ManageMemberRole(as(cene), room.ID, ana, types.ChatMemberMember)
	r.ErrorContains(err, "at least one owner")
	_, err = svc.ManageMemberRole(as(cene), room.ID, bor, types.ChatMemberOwner)
	r.NoError(err)

	v, err = svc.ManageRemoveMember(as(cene), room.ID, ana)
	r.NoError(err)
	r.Len(v.Members, 2)
	r.Contains(wire.last(chatEventRoom).userIDs, ana, "the person removed hears it: the room leaves her list")
	_, err = svc.Room(as(ana), room.ID)
	r.ErrorContains(err, "not found")

	_, err = svc.ManageRemoveMember(as(cene), room.ID, ana)
	r.ErrorContains(err, "not in this room")

	want := types.ChatRoomResourceType + "/" + strconv.FormatUint(room.ID, 10)
	filed := 0
	for _, a := range log.actions {
		if a.Action == "manageUpdateRoom" || a.Action == "manageRemoveMember" {
			r.Equal(want, a.Resource, a.Action)
			filed++
		}
	}
	r.GreaterOrEqual(filed, 2)
}

// TL;DR: a room whose owners can no longer sign in shows as having no owner,
// and a manager gives it one.
// Example: Ana owns Launch and is suspended without the hand-over running;
// it is listed under no owner until Cene makes Bor its owner.
func TestChat_ManagersFindRoomsWithoutAnOwner(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	_, err = svc.CreateRoom(as(bor), types.ChatRoomKindRoom, "Owned", nil, "", "")
	r.NoError(err)
	chatChangeUser(t, svc, ana, func(u *types.User) { u.SuspendedAt = now() })

	set, err := svc.ManagedRooms(as(cene), types.ChatManagedFilter{Status: types.ChatStatusNoOwner})
	r.NoError(err)
	r.Len(set, 1)
	r.Equal(room.ID, set[0].ID)

	_, err = svc.ManageMemberRole(as(cene), room.ID, bor, types.ChatMemberOwner)
	r.NoError(err)
	set, err = svc.ManagedRooms(as(cene), types.ChatManagedFilter{Status: types.ChatStatusNoOwner})
	r.NoError(err)
	r.Empty(set)

	found, err := svc.ManagedRooms(as(cene), types.ChatManagedFilter{Query: "laun"})
	r.NoError(err)
	r.Len(found, 1, "found by its name")
}

// TL;DR: a deleted conversation leaves its people's lists and can be
// restored; only a deleted one is erased, and erasing it leaves nothing:
// no message, emoji, person or file.
// Example: Cene deletes Launch; Bor no longer has it and it is listed as
// deleted; she restores it and Bor has it again. Erasing it while it stands
// is refused; deleted again and erased, its rows and its file are gone.
func TestChat_ManagersDeleteRestoreAndEraseRooms(t *testing.T) {
	svc, log, wire, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	withChatFiles(t, svc, log)
	dropChatBells(t, svc)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	r := require.New(t)
	ctx := context.Background()

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	file, err := svc.Upload(as(ana), room.ID, "plan.txt", 4, bytes.NewReader([]byte("plan")))
	r.NoError(err)
	fileID, _ := strconv.ParseUint(file.AttachmentID, 10, 64)
	msg, err := svc.Post(as(ana), room.ID, "<p>plan</p>", fileID)
	r.NoError(err)
	_, err = svc.React(as(bor), room.ID, msg.ID, "👍")
	r.NoError(err)

	v, err := svc.DeleteRoom(as(cene), room.ID)
	r.NoError(err)
	r.NotNil(v.DeletedAt)
	r.ElementsMatch([]uint64{ana, bor}, wire.last(chatEventRoom).userIDs, "its people's screens drop it")
	mine, err := svc.Rooms(as(bor))
	r.NoError(err)
	r.Empty(mine)
	gone, err := svc.ManagedRooms(as(cene), types.ChatManagedFilter{})
	r.NoError(err)
	r.Empty(gone)
	deleted, err := svc.ManagedRooms(as(cene), types.ChatManagedFilter{Status: types.ChatStatusDeleted})
	r.NoError(err)
	r.Len(deleted, 1)

	_, err = svc.UndeleteRoom(as(cene), room.ID)
	r.NoError(err)
	mine, err = svc.Rooms(as(bor))
	r.NoError(err)
	r.Len(mine, 1)

	r.ErrorContains(svc.PurgeRoom(as(cene), room.ID), "delete it first")

	_, err = svc.DeleteRoom(as(cene), room.ID)
	r.NoError(err)
	att, err := store.LookupAttachmentByID(ctx, svc.store, fileID)
	r.NoError(err)
	url := att.Url
	r.NoError(svc.PurgeRoom(as(cene), room.ID))

	_, err = store.LookupChatRoomByID(ctx, svc.store, room.ID)
	r.Error(err, "the room is gone")
	mm, _, err := store.SearchChatMessages(ctx, svc.store, types.ChatMessageFilter{RoomID: room.ID, Deleted: filter.StateInclusive})
	r.NoError(err)
	r.Empty(mm)
	rr, _, err := store.SearchChatReactions(ctx, svc.store, types.ChatReactionFilter{MessageID: []uint64{msg.ID}})
	r.NoError(err)
	r.Empty(rr)
	people, _, err := store.SearchChatMembers(ctx, svc.store, types.ChatMemberFilter{RoomID: []uint64{room.ID}})
	r.NoError(err)
	r.Empty(people)
	_, err = store.LookupAttachmentByID(ctx, svc.store, fileID)
	r.Error(err, "the file's record is gone")
	_, err = svc.files.files.Open(url)
	r.Error(err, "and what was stored for it")
}

// TL;DR: erasing a conversation takes every bell its messages rang, read or
// not, off everyone's list, and their screens hear it; another room's bells
// stay.
// Example: in Launch Ana mentions Bor and Bor replies mentioning Ana; Bor
// reads his. Ana also mentions Bor in Budget. Cene deletes and erases
// Launch: neither Ana nor Bor has a Launch bell left, both screens hear
// "notification.delete", and Bor's Budget bell is still there.
func TestChat_ErasingARoomRemovesItsBells(t *testing.T) {
	svc, _, wire, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	dropChatBells(t, svc)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	other, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Budget", []uint64{bor}, "", "")
	r.NoError(err)
	_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" the launch date</p>")
	r.NoError(err)
	reply, err := svc.Post(as(bor), room.ID, "<p>"+mentionOf(ana)+" next week</p>")
	r.NoError(err)
	_, err = svc.MarkRead(as(bor), room.ID, reply.Seq)
	r.NoError(err)
	_, err = svc.Post(as(ana), other.ID, "<p>"+mentionOf(bor)+" the budget</p>")
	r.NoError(err)
	r.NotNil(chatBells(t, svc, bor, room.ID)[0].ReadAt)
	r.Len(chatBells(t, svc, ana, room.ID), 1)

	_, err = svc.DeleteRoom(as(cene), room.ID)
	r.NoError(err)
	r.NoError(svc.PurgeRoom(as(cene), room.ID))

	r.Empty(chatBells(t, svc, bor, room.ID), "Bor's read bell is gone")
	r.Empty(chatBells(t, svc, ana, room.ID), "Ana's unread bell is gone")
	r.Len(chatBells(t, svc, bor, other.ID), 1, "another room's bell stays")
	r.True(wire.heardBy("notification.delete", ana))
	r.True(wire.heardBy("notification.delete", bor))
}

// TL;DR: a manager deletes a file; the message it came with keeps its name
// and says it was removed, the room's people see that at once, and nobody is
// served the file any more.
// Example: Ana sends a report in Launch; Cene lists it among the files and
// deletes it; Bor's screen hears the message change and his download is
// refused.
func TestChat_ManagersRemoveFiles(t *testing.T) {
	svc, log, wire, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	withChatFiles(t, svc, log)
	dropChatBells(t, svc)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	sent, err := svc.Upload(as(ana), room.ID, "report.txt", 6, bytes.NewReader([]byte("report")))
	r.NoError(err)
	sentID, _ := strconv.ParseUint(sent.AttachmentID, 10, 64)
	msg, err := svc.Post(as(ana), room.ID, "<p>the report</p>", sentID)
	r.NoError(err)
	_, err = svc.Upload(as(bor), room.ID, "draft.txt", 5, bytes.NewReader([]byte("draft")))
	r.NoError(err)

	files, err := svc.ManagedFiles(as(cene), types.ChatManagedFileFilter{})
	r.NoError(err)
	r.Len(files, 2)
	unsent, err := svc.ManagedFiles(as(cene), types.ChatManagedFileFilter{Unsent: true})
	r.NoError(err)
	r.Len(unsent, 1)
	r.Equal("TXT", unsent[0].Type)
	r.Zero(unsent[0].MessageID)

	r.NoError(svc.RemoveFile(as(cene), sentID))

	h := wire.last(chatEventChanged)
	r.NotNil(h)
	r.ElementsMatch([]uint64{ana, bor}, h.userIDs)
	mm, _, err := svc.Messages(as(bor), types.ChatMessageFilter{RoomID: room.ID})
	r.NoError(err)
	r.Len(mm, 1)
	r.Equal(msg.ID, mm[0].ID)
	r.Len(mm[0].Meta.Attachments, 1)
	r.True(mm[0].Meta.Attachments[0].Removed)
	r.Equal("report.txt", mm[0].Meta.Attachments[0].Name)

	_, _, err = svc.OpenFile(as(bor), room.ID, sentID, false)
	r.ErrorContains(err, "file not found")

	files, err = svc.ManagedFiles(as(cene), types.ChatManagedFileFilter{})
	r.NoError(err)
	r.Len(files, 1, "a removed file is no longer listed")
	r.ErrorContains(svc.RemoveFile(as(cene), sentID), "file not found")
}

// TL;DR: whoever manages every room never learns what a file is called:
// the list carries its type, size, room and sender, and search finds a file
// by its room or by a person, never by its name.
// Example: Ana sends "layoffs-march.xlsx" in Launch and to Bor in private;
// Cene sees two XLSX files, finds both by "ana" and the one in Launch by
// "launch", and "layoffs" finds nothing.
func TestChat_ManagersNeverSeeFileNames(t *testing.T) {
	svc, log, _, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	withChatFiles(t, svc, log)
	dropChatBells(t, svc)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	direct, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	r.NoError(err)
	for _, in := range []uint64{room.ID, direct.ID} {
		up, err := svc.Upload(as(ana), in, "layoffs-march.xlsx", 5, bytes.NewReader([]byte("names")))
		r.NoError(err)
		id, _ := strconv.ParseUint(up.AttachmentID, 10, 64)
		_, err = svc.Post(as(ana), in, "<p>the list</p>", id)
		r.NoError(err)
	}

	files, err := svc.ManagedFiles(as(cene), types.ChatManagedFileFilter{})
	r.NoError(err)
	r.Len(files, 2)
	raw, err := json.Marshal(files)
	r.NoError(err)
	r.NotContains(string(raw), "layoffs")
	r.NotContains(string(raw), "march")
	for _, f := range files {
		r.Equal("XLSX", f.Type)
	}

	find := func(q string) int {
		got, err := svc.ManagedFiles(as(cene), types.ChatManagedFileFilter{Query: q})
		r.NoError(err)
		return len(got)
	}
	r.Zero(find("layoffs"), "a file's name finds nothing")
	r.Equal(1, find("launch"), "a room by its name")
	handle := func(id uint64) string {
		u, err := store.LookupUserByID(context.Background(), svc.store, id)
		r.NoError(err)
		return u.Handle
	}
	r.Equal(2, find(handle(ana)), "who sent it")
	r.Equal(1, find(handle(bor)), "a private conversation's people; a room's are found through its name")
}

// TL;DR: a conversation's history lists what was done to it (started,
// renamed, people and roles, deleted) newest first, never what was said or
// sent in it, even when hundreds of messages came after the last change.
// Example: Ana starts Launch, adds Bor, then 450 messages and reactions are
// logged; Cene sees "added Bor" and "started", nothing else.
func TestChat_ManagersSeeChangesNotMessages(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", nil, "", "")
	r.NoError(err)
	resource := types.ChatRoomResourceType + "/" + strconv.FormatUint(room.ID, 10)
	at := time.Now()
	logged := func(action string, meta actionlog.Meta) {
		at = at.Add(time.Second)
		r.NoError(store.CreateActionlog(context.Background(), svc.store, &actionlog.Action{
			ID: nextID(), Timestamp: at, ActorID: ana, Resource: resource, Action: action,
			TenantID: room.TenantID, Meta: meta,
		}))
	}
	meta := func(kv ...any) actionlog.Meta {
		m := actionlog.Meta{}
		for i := 0; i < len(kv); i += 2 {
			m.Set(kv[i].(string), kv[i+1], true)
		}
		return m
	}
	logged("createRoom", meta("people", 1))
	logged("addMember", meta("userID", bor))
	for i := 0; i < 450; i++ {
		logged([]string{"postMessage", "react", "uploadFile"}[i%3], meta("messageID", nextID(), "emoji", "👍"))
	}

	got, err := svc.ManagedHistory(as(cene), room.ID)
	r.NoError(err)
	r.Len(got, 2)
	r.Equal("addMember", got[0].Action)
	r.Equal(bor, got[0].UserID)
	r.Equal("createRoom", got[1].Action)
	r.Equal(1, got[1].People)
}

// TL;DR: the overview counts conversations, the people who post, the last 30
// days of messages and whose files take most room; a deleted conversation
// counts for nothing.
// Example: Ana posts three times in Launch and Bor once in private, with a
// file; the overview shows one room, one private conversation, two people
// posting, four messages this week and Ana's file.
func TestChat_ManagersOverview(t *testing.T) {
	svc, log, _, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	withChatFiles(t, svc, log)
	dropChatBells(t, svc)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	private, err := svc.CreateRoom(as(bor), types.ChatRoomKindDirect, "", []uint64{ana}, "", "")
	r.NoError(err)
	gone, err := svc.CreateRoom(as(cene), types.ChatRoomKindRoom, "Gone", nil, "", "")
	r.NoError(err)
	for i := 0; i < 3; i++ {
		_, err = svc.Post(as(ana), room.ID, "<p>hi</p>")
		r.NoError(err)
	}
	f, err := svc.Upload(as(ana), room.ID, "a.txt", 3, bytes.NewReader([]byte("abc")))
	r.NoError(err)
	fid, _ := strconv.ParseUint(f.AttachmentID, 10, 64)
	_, err = svc.Post(as(bor), private.ID, "<p>psst</p>")
	r.NoError(err)
	_, err = svc.Post(as(ana), room.ID, "", fid)
	r.NoError(err)
	_, err = svc.Post(as(cene), gone.ID, "<p>alone</p>")
	r.NoError(err)
	_, err = svc.DeleteRoom(as(cene), gone.ID)
	r.NoError(err)

	o, err := svc.Overview(as(cene))
	r.NoError(err)
	r.Equal(1, o.Rooms)
	r.Equal(1, o.Direct)
	r.Equal(0, o.Unowned)
	r.Equal(5, o.Messages7)
	r.Equal(2, o.Active7)
	r.Equal(2, o.Active30)
	r.Len(o.Days, 30)
	r.Equal(5, o.Days[29].Messages, "today is the last day")
	r.Len(o.Busiest, 2)
	r.Equal(room.ID, o.Busiest[0].RoomID)
	r.Equal(4, o.Busiest[0].Messages)
	r.Equal(types.ChatRoomKindDirect, o.Busiest[1].Kind)
	r.Len(o.Busiest[1].People, 2, "a private conversation is named by its people")
	r.Equal(1, o.Files)
	r.Equal(int64(3), o.FileBytes)
	r.Len(o.Storage, 1)
	r.Equal(ana, o.Storage[0].UserID)
}

// chatTenant gives a test's calls a tenant of their own, so what other tests
// left in the shared store is not listed or counted.
func chatTenant(as func(uint64) context.Context) func(uint64) context.Context {
	tenant := nextID()
	return func(id uint64) context.Context {
		return scope.SetScopeToContext(as(id), scope.Scope{TenantID: tenant})
	}
}
