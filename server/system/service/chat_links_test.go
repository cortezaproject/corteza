package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: a link to a room names it to the people in it and shows only that
// it is a room to anyone else; a private conversation is named after its
// other people.
// Example: Ana links "Launch" and her conversation with Bor; Bor sees
// "Launch" and Ana's name, Cene, who is in neither, sees two bare rooms.
func TestChat_LinksNameRoomsOnlyForTheirPeople(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	defer func(c *chat, s store.Storer) { DefaultChat, DefaultStore = c, s }(DefaultChat, DefaultStore)
	DefaultChat, DefaultStore = svc, svc.store
	registerWeblinks()

	launch, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	direct, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
	require.NoError(t, err)
	anaUser, err := store.LookupUserByID(as(ana), svc.store, ana)
	require.NoError(t, err)

	links := []string{weburl.MessagingRoom(launch.ID), weburl.MessagingRoom(direct.ID)}

	got, err := svc.Links(as(bor), links)
	require.NoError(t, err)
	require.Equal(t, []weblink.Preview{
		{URL: links[0], Kind: "system:chat-room", Readable: true, Label: "Launch"},
		{URL: links[1], Kind: "system:chat-room", Readable: true, Label: anaUser.Handle},
	}, got)

	got, err = svc.Links(as(cene), links)
	require.NoError(t, err)
	require.Equal(t, []weblink.Preview{
		{URL: links[0], Kind: "system:chat-room"},
		{URL: links[1], Kind: "system:chat-room"},
	}, got)
}

// TL;DR: links are named at most 50 at a time, the same link once, and only
// for someone signed in.
func TestChat_LinksAreBounded(t *testing.T) {
	svc, _, _, as, ana, _, _, _ := newChatTest(t)

	_, err := svc.Links(as(ana), strings.Split(strings.Repeat("/x,", types.ChatMaxLinks+1), ",")[:types.ChatMaxLinks+1])
	require.Error(t, err)
	require.True(t, ChatErrTooManyLinks().Is(err))

	got, err := svc.Links(as(ana), []string{"https://example.com/a", "https://example.com/a"})
	require.NoError(t, err)
	require.Equal(t, []weblink.Preview{{URL: "https://example.com/a"}, {URL: "https://example.com/a"}}, got)

	_, err = svc.Links(as(0), []string{"https://example.com/a"})
	require.Error(t, err)
}
