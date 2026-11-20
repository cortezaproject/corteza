package service

import (
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// TL;DR: each role does what it is for, and no more.
// Example: Ana, the owner, does everything; Bor, a moderator, renames the
// room and adds people but gives no roles and picks no assistant; Cene, a
// member, only reads and posts.
func TestChatRoles_WhatEachRoleMayDo(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)
	svc.settings.Messaging.RoomAssistant = true
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Desk", []uint64{bor, cene}, "", "")
	r.NoError(err)
	_, err = svc.SetMemberRole(as(ana), room.ID, bor, types.ChatMemberModerator)
	r.NoError(err)

	view := func(id uint64) *types.ChatRoomView {
		v, err := svc.Room(as(id), room.ID)
		r.NoError(err)
		return v
	}
	o, m, c := view(ana), view(bor), view(cene)
	r.Equal([]bool{true, true, true, true}, []bool{o.CanUpdate, o.CanManageMembers, o.CanSetRoles, o.CanSetAssistant}, "owner")
	r.Equal([]bool{true, true, false, false}, []bool{m.CanUpdate, m.CanManageMembers, m.CanSetRoles, m.CanSetAssistant}, "moderator")
	r.Equal([]bool{false, false, false, false}, []bool{c.CanUpdate, c.CanManageMembers, c.CanSetRoles, c.CanSetAssistant}, "member")

	// the moderator renames and adds; the member does neither
	_, err = svc.UpdateRoom(as(bor), room.ID, "Desk 2", "", "")
	r.NoError(err)
	_, err = svc.UpdateRoom(as(cene), room.ID, "Mine", "", "")
	r.ErrorContains(err, "owner or a moderator")
	_, err = svc.AddMember(as(cene), room.ID, ana)
	r.ErrorContains(err, "owner or a moderator")

	// the moderator gives no roles and picks no assistant
	_, err = svc.SetMemberRole(as(bor), room.ID, cene, types.ChatMemberModerator)
	r.ErrorContains(err, "only an owner")
	_, err = svc.SetRoomAssistant(as(bor), room.ID, 0, true, 5)
	r.ErrorContains(err, "only an owner")
}

// TL;DR: a moderator removes members only; an owner removes anyone.
// Example: Bor, a moderator, cannot remove Ana, the owner, but removes Cene;
// Ana removes Bor.
func TestChatRoles_WhoMayRemoveWhom(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Desk", []uint64{bor, cene}, "", "")
	r.NoError(err)
	_, err = svc.SetMemberRole(as(ana), room.ID, bor, types.ChatMemberModerator)
	r.NoError(err)

	r.ErrorContains(svc.RemoveMember(as(bor), room.ID, ana), "only an owner")
	r.NoError(svc.RemoveMember(as(bor), room.ID, cene))
	r.NoError(svc.RemoveMember(as(ana), room.ID, bor))

	v, err := svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.Len(v.Members, 1)
}

// TL;DR: a room keeps at least one owner, and only a room's people get roles.
// Example: Ana cannot step down while she is the only owner; once Bor is an
// owner too she can, and Bor can then make her a member. A role nobody has
// heard of, a stranger and a private conversation are refused.
func TestChatRoles_GivingRoles(t *testing.T) {
	svc, log, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Desk", []uint64{bor}, "", "")
	r.NoError(err)

	_, err = svc.SetMemberRole(as(ana), room.ID, ana, types.ChatMemberMember)
	r.ErrorContains(err, "at least one owner")

	v, err := svc.SetMemberRole(as(ana), room.ID, bor, types.ChatMemberOwner)
	r.NoError(err)
	r.Equal(types.ChatMemberOwner, v.People().FindByUserID(bor).Role)
	logged := false
	for _, act := range log.actions {
		logged = logged || act.Action == "setMemberRole"
	}
	r.True(logged, "a role given is logged")

	_, err = svc.SetMemberRole(as(bor), room.ID, ana, types.ChatMemberModerator)
	r.NoError(err)
	v, err = svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.False(v.CanSetRoles, "a moderator gives no roles")

	_, err = svc.SetMemberRole(as(bor), room.ID, ana, "admin")
	r.ErrorContains(err, "an owner, a moderator or a member")
	_, err = svc.SetMemberRole(as(bor), room.ID, cene, types.ChatMemberModerator)
	r.ErrorContains(err, "not in this room")

	direct, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{cene}, "", "")
	r.NoError(err)
	_, err = svc.SetMemberRole(as(ana), direct.ID, cene, types.ChatMemberOwner)
	r.Error(err)
}

// TL;DR: what the instance fixes for every room, no role in any room does.
// Example: with names and people fixed, Ana, the owner, can neither rename
// the room nor add or remove anyone, and her view says so; she can still
// give roles, and anyone can still leave. With the assistant fixed (as
// shipped) she picks none.
func TestChatRoles_TheInstanceFixesWhatRoomsMayChange(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Desk", []uint64{bor}, "", "")
	r.NoError(err)

	v, err := svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.False(v.CanSetAssistant, "rooms use the instance's assistant until it lets them choose")
	_, err = svc.SetRoomAssistant(as(ana), room.ID, 0, true, 5)
	r.ErrorContains(err, "instance's assistant")

	svc.settings.Messaging.RoomNameFixed = true
	svc.settings.Messaging.RoomPeopleFixed = true
	v, err = svc.Room(as(ana), room.ID)
	r.NoError(err)
	r.False(v.CanUpdate)
	r.False(v.CanManageMembers)
	r.True(v.CanSetRoles)

	_, err = svc.UpdateRoom(as(ana), room.ID, "Other", "", "")
	r.ErrorContains(err, "name and icon")
	_, err = svc.AddMember(as(ana), room.ID, cene)
	r.ErrorContains(err, "people they were started with")
	r.ErrorContains(svc.RemoveMember(as(ana), room.ID, bor), "people they were started with")

	_, err = svc.SetMemberRole(as(ana), room.ID, bor, types.ChatMemberModerator)
	r.NoError(err)
	r.NoError(svc.RemoveMember(as(bor), room.ID, bor), "leaving is always open")
}
