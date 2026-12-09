package app

import (
	"context"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/websocket"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// statusGate lets a viewer know the status of the people they share a
// conversation with: a member, with them, of a room that is not deleted.
// The reads bypass RBAC: sharing the room is the right.
func statusGate(ctx context.Context, s store.Storer) websocket.StatusGate {
	return statusGateOf(
		func(f types.ChatMemberFilter) (types.ChatMemberSet, error) {
			set, _, err := store.SearchChatMembers(ctx, s, f)
			return set, err
		},
		func(ids []uint64) (types.ChatRoomSet, error) {
			set, _, err := store.SearchChatRooms(ctx, s, types.ChatRoomFilter{ChatRoomID: ids})
			return set, err
		},
	)
}

func statusGateOf(
	members func(types.ChatMemberFilter) (types.ChatMemberSet, error),
	rooms func(ids []uint64) (types.ChatRoomSet, error),
) websocket.StatusGate {
	return func(viewer auth.Identifiable, ids []uint64) []uint64 {
		if viewer == nil || viewer.Identity() == 0 || len(ids) == 0 {
			return nil
		}

		mine, err := members(types.ChatMemberFilter{UserID: viewer.Identity()})
		if err != nil || len(mine) == 0 {
			return nil
		}
		roomIDs := make([]uint64, 0, len(mine))
		for _, m := range mine {
			roomIDs = append(roomIDs, m.RoomID)
		}

		live, err := rooms(roomIDs)
		if err != nil || len(live) == 0 {
			return nil
		}
		roomIDs = roomIDs[:0]
		for _, r := range live {
			if r.DeletedAt == nil {
				roomIDs = append(roomIDs, r.ID)
			}
		}
		if len(roomIDs) == 0 {
			return nil
		}

		shared, err := members(types.ChatMemberFilter{RoomID: roomIDs})
		if err != nil {
			return nil
		}
		known := make(map[uint64]struct{}, len(shared))
		for _, m := range shared {
			known[m.UserID] = struct{}{}
		}

		out := make([]uint64, 0, len(ids))
		for _, id := range ids {
			if _, ok := known[id]; ok {
				out = append(out, id)
			}
		}
		return out
	}
}
