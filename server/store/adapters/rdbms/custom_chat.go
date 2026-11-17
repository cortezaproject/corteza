package rdbms

import (
	"context"
	"time"

	"github.com/crusttech/human/server/store"
	"github.com/doug-martin/goqu/v9"
)

// AdvanceChatRoom raises the room's message counter by one, records messageID
// as its newest message, posted now, and returns the new count. The increment is the
// database's, so two posts never share a seq; called inside the transaction
// that stores the message, the row stays locked until the read below.
func (s Store) AdvanceChatRoom(ctx context.Context, roomID, messageID uint64) (seq int, err error) {
	advance := s.Dialect.GOQU().Update(chatRoomTable).
		Set(goqu.Record{
			"last_seq":         goqu.L("last_seq + 1"),
			"rel_last_message": messageID,
			"last_message_at":  time.Now().UTC().Truncate(time.Second),
		}).
		Where(goqu.Ex{"id": roomID})

	if err = s.Exec(ctx, advance); err != nil {
		return 0, err
	}

	rows, err := s.Query(ctx, s.Dialect.GOQU().
		From(chatRoomTable).
		Select("last_seq").
		Where(goqu.Ex{"id": roomID}))
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	if !rows.Next() {
		if err = rows.Err(); err != nil {
			return 0, err
		}
		return 0, store.ErrNotFound
	}

	return seq, rows.Scan(&seq)
}

// DeleteChatReactionsByMessageID takes every reaction off a message.
func (s Store) DeleteChatReactionsByMessageID(ctx context.Context, messageID uint64) error {
	return s.Exec(ctx, chatReactionDeleteQuery(s.Dialect.GOQU(), goqu.C("rel_message").Eq(messageID)))
}
