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
	ChatMember struct {
		RoomID        uint64     `json:"roomID,string"`
		UserID        uint64     `json:"userID,string"`
		Role          string     `json:"role"`
		LastReadSeq   int        `json:"lastReadSeq"`
		LastReadAt    *time.Time `json:"lastReadAt,omitempty"`
		Notify        string     `json:"notify,omitempty"`
		EmailOff      bool       `json:"emailOff,omitempty"`
		MarkedUnread  bool       `json:"markedUnread,omitempty"`
		Closed        bool       `json:"closed,omitempty"`
		AnswersUnread int        `json:"answersUnread,omitempty"`
		CreatedAt     time.Time  `json:"createdAt,omitempty"`
	}
)

func (r ChatMember) Clone() *ChatMember {
	dup := r
	if r.LastReadAt != nil {
		v := *r.LastReadAt
		dup.LastReadAt = &v
	}

	return &dup
}

func (r ChatMember) Diff(cmp *ChatMember) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatMember{}
	}
	if r.RoomID != cmp.RoomID {
		out = append(out, &revisions.Change{Key: "roomID", Old: []any{cmp.RoomID}, New: []any{r.RoomID}})
	}

	if r.UserID != cmp.UserID {
		out = append(out, &revisions.Change{Key: "userID", Old: []any{cmp.UserID}, New: []any{r.UserID}})
	}

	if r.Role != cmp.Role {
		out = append(out, &revisions.Change{Key: "role", Old: []any{cmp.Role}, New: []any{r.Role}})
	}

	if r.LastReadSeq != cmp.LastReadSeq {
		out = append(out, &revisions.Change{Key: "lastReadSeq", Old: []any{cmp.LastReadSeq}, New: []any{r.LastReadSeq}})
	}

	if !reflect.DeepEqual(r.LastReadAt, cmp.LastReadAt) {
		out = append(out, &revisions.Change{Key: "lastReadAt", Old: []any{cmp.LastReadAt}, New: []any{r.LastReadAt}})
	}

	if r.Notify != cmp.Notify {
		out = append(out, &revisions.Change{Key: "notify", Old: []any{cmp.Notify}, New: []any{r.Notify}})
	}

	if r.EmailOff != cmp.EmailOff {
		out = append(out, &revisions.Change{Key: "emailOff", Old: []any{cmp.EmailOff}, New: []any{r.EmailOff}})
	}

	if r.MarkedUnread != cmp.MarkedUnread {
		out = append(out, &revisions.Change{Key: "markedUnread", Old: []any{cmp.MarkedUnread}, New: []any{r.MarkedUnread}})
	}

	if r.Closed != cmp.Closed {
		out = append(out, &revisions.Change{Key: "closed", Old: []any{cmp.Closed}, New: []any{r.Closed}})
	}

	if r.AnswersUnread != cmp.AnswersUnread {
		out = append(out, &revisions.Change{Key: "answersUnread", Old: []any{cmp.AnswersUnread}, New: []any{r.AnswersUnread}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	return out
}
