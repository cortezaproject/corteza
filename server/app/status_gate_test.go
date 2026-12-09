package app

import (
	"errors"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// The gate lets a viewer know about the people who share a room with them
// that is not deleted, and nobody else.
func TestStatusGate(t *testing.T) {
	req := require.New(t)
	gone := time.Now()
	membership := types.ChatMemberSet{
		{RoomID: 1, UserID: 100}, {RoomID: 1, UserID: 200},
		{RoomID: 2, UserID: 100}, {RoomID: 2, UserID: 300},
		{RoomID: 3, UserID: 400}, {RoomID: 3, UserID: 500},
	}
	members := func(f types.ChatMemberFilter) (types.ChatMemberSet, error) {
		req.True(f.UserID > 0 || len(f.RoomID) > 0, "a member search without a filter reads every member")
		out := types.ChatMemberSet{}
		for _, m := range membership {
			if f.UserID > 0 && m.UserID != f.UserID {
				continue
			}
			if len(f.RoomID) > 0 && !contains(f.RoomID, m.RoomID) {
				continue
			}
			out = append(out, m)
		}
		return out, nil
	}
	rooms := func(ids []uint64) (types.ChatRoomSet, error) {
		out := types.ChatRoomSet{}
		for _, id := range ids {
			r := &types.ChatRoom{ID: id}
			if id == 2 {
				r.DeletedAt = &gone
			}
			out = append(out, r)
		}
		return out, nil
	}

	gate := statusGateOf(members, rooms)
	req.Equal([]uint64{200}, gate(auth.Authenticated(100), []uint64{200, 300, 400}))
	req.Empty(gate(auth.Authenticated(600), []uint64{200}))
	req.Empty(gate(nil, []uint64{200}))

	failing := statusGateOf(func(types.ChatMemberFilter) (types.ChatMemberSet, error) {
		return nil, errors.New("down")
	}, rooms)
	req.Empty(failing(auth.Authenticated(100), []uint64{200}))
}

func contains(ids []uint64, id uint64) bool {
	for _, i := range ids {
		if i == id {
			return true
		}
	}
	return false
}
