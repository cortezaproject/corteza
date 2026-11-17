package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"github.com/crusttech/human/server/pkg/revisions"
	"reflect"
	"time"
)

type (
	ChatReaction struct {
		MessageID uint64    `json:"messageID,string"`
		RoomID    uint64    `json:"roomID,string"`
		UserID    uint64    `json:"userID,string"`
		Emoji     string    `json:"emoji"`
		CreatedAt time.Time `json:"createdAt,omitempty"`
	}
)

func (r ChatReaction) Clone() *ChatReaction {
	dup := r
	return &dup
}

func (r ChatReaction) Diff(cmp *ChatReaction) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatReaction{}
	}
	if r.MessageID != cmp.MessageID {
		out = append(out, &revisions.Change{Key: "messageID", Old: []any{cmp.MessageID}, New: []any{r.MessageID}})
	}

	if r.RoomID != cmp.RoomID {
		out = append(out, &revisions.Change{Key: "roomID", Old: []any{cmp.RoomID}, New: []any{r.RoomID}})
	}

	if r.UserID != cmp.UserID {
		out = append(out, &revisions.Change{Key: "userID", Old: []any{cmp.UserID}, New: []any{r.UserID}})
	}

	if r.Emoji != cmp.Emoji {
		out = append(out, &revisions.Change{Key: "emoji", Old: []any{cmp.Emoji}, New: []any{r.Emoji}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	return out
}
