package rdbms

import (
	"context"
	"time"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/ql"
	systemType "github.com/crusttech/human/server/system/types"
	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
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

// LandChatAnswer raises answers_unread by one for every member of roomID who
// has read up to seq and returns their user IDs. The increment is the
// database's, so a read mark moved meanwhile is not written over.
func (s Store) LandChatAnswer(ctx context.Context, roomID uint64, seq int) (userIDs []uint64, err error) {
	read := goqu.Ex{"rel_room": roomID, "last_read_seq": goqu.Op{"gte": seq}}
	land := s.Dialect.GOQU().Update(chatMemberTable).
		Set(goqu.Record{"answers_unread": goqu.L("answers_unread + 1")}).
		Where(read)
	if err = s.Exec(ctx, land); err != nil {
		return nil, err
	}

	rows, err := s.Query(ctx, s.Dialect.GOQU().From(chatMemberTable).Select("rel_user").Where(read))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uint64
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, id)
	}
	return userIDs, rows.Err()
}

// DeleteChatReactionsByMessageID takes every reaction off a message.
func (s Store) DeleteChatReactionsByMessageID(ctx context.Context, messageID uint64) error {
	return s.Exec(ctx, chatReactionDeleteQuery(s.Dialect.GOQU(), goqu.C("rel_message").Eq(messageID)))
}

// ChatActivity counts the messages posted since f.Since, per day, room and
// author; deleted messages count. No message text is read.
func (s Store) ChatActivity(ctx context.Context, f systemType.ChatActivityFilter) (out []systemType.ChatActivityRow, err error) {
	created := goqu.C("created_at")
	where := []exp.Expression{created.Gte(f.Since)}
	if f.TenantID > 0 {
		where = append(where, goqu.C("rel_tenant").Eq(f.TenantID))
	}

	day, err := s.Dialect.ExprHandler(&ql.ASTNode{Ref: "date"}, created)
	if err != nil {
		return nil, err
	}

	// the day is computed in a subquery so the outer GROUP BY names plain
	// columns; grouping by an expression that holds placeholders fails on
	// postgres
	scoped := s.Dialect.GOQU().From(chatMessageTable).
		Select(exp.NewAliasExpression(day, "g_day"), goqu.C("rel_room"), goqu.C("created_by")).
		Where(where...)

	query := s.Dialect.GOQU().From(scoped.As("scoped")).
		Select(goqu.C("g_day"), goqu.C("rel_room"), goqu.C("created_by"), goqu.COUNT(goqu.Star()).As("messages")).
		GroupBy(goqu.C("g_day"), goqu.C("rel_room"), goqu.C("created_by"))

	rows, err := s.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out = make([]systemType.ChatActivityRow, 0)
	for rows.Next() {
		var (
			r   systemType.ChatActivityRow
			key any
		)
		if err = rows.Scan(&key, &r.RoomID, &r.AuthorID, &r.Messages); err != nil {
			return nil, err
		}
		r.Day = statsDay(key)
		out = append(out, r)
	}
	return out, rows.Err()
}
