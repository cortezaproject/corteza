package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mention"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// chatEveryoneTold in a message's Meta.Mentioned: its @room has told
// everyone in the room.
const chatEveryoneTold = "0"

// chatMentions are the people a message's body newly mentions: the room's
// people it names, or all of them for @room while room mentions are on, less
// its author and whoever it has told already.
func (svc *chat) chatMentions(m *types.ChatMessage, people types.ChatMemberSet) (fresh []uint64, everyone bool) {
	told := m.Meta.Mentioned
	if slices.Contains(told, chatEveryoneTold) {
		return nil, false
	}

	named := mention.UserIDs(m.Body)
	if mention.Everyone(m.Body) && (svc.settings == nil || !svc.settings.Messaging.RoomMentionsDisabled) {
		everyone = true
		named = chatUserIDs(people)
	}
	for _, id := range named {
		key := strconv.FormatUint(id, 10)
		if id == m.CreatedBy || people.FindByUserID(id) == nil || slices.Contains(told, key) || slices.Contains(fresh, id) {
			continue
		}
		fresh = append(fresh, id)
	}
	return
}

// namedChips is body with each chip that mentions a person by ID saying
// their name when they are among people, and left as plain text when they
// are not, so it mentions nobody.
func (svc *chat) namedChips(ctx context.Context, body string, people types.ChatMemberSet) (string, error) {
	in := map[uint64]bool{}
	for _, id := range mention.UserIDs(body) {
		if people.FindByUserID(id) != nil {
			in[id] = true
		}
	}
	names, err := monitoringActorNames(ctx, svc.store, in)
	if err != nil {
		return "", err
	}
	return mention.Relabel(body, func(id uint64) (string, bool) {
		name, ok := names[strconv.FormatUint(id, 10)]
		if !ok || !in[id] {
			return "", false
		}
		if name == "" {
			name = "Someone"
		}
		return name, true
	}), nil
}

// noteMentioned records in m who it has told: everyone at once for @room.
func noteMentioned(m *types.ChatMessage, fresh []uint64, everyone bool) {
	if everyone {
		m.Meta.Mentioned = []string{chatEveryoneTold}
		return
	}
	for _, id := range fresh {
		m.Meta.Mentioned = append(m.Meta.Mentioned, strconv.FormatUint(id, 10))
	}
}

// tellMentioned rings the bell of each person m newly mentions who can sign
// in, and queues
// the mention email while mention emails are on. The bell is the room's to
// give, so it is written here rather than through the notification service,
// which lets people notify only those they may assign. The person replied
// to, replied, is told it was a reply.
func (svc *chat) tellMentioned(ctx context.Context, r *types.ChatRoom, m *types.ChatMessage, to []uint64, everyone bool, replied uint64) {
	if len(to) == 0 || r == nil || m == nil {
		return
	}
	// a deleted or suspended person is told nothing
	to, err := svc.reachable(ctx, to)
	if err != nil {
		svc.logMentionNotice(m, err)
		return
	}
	if len(to) == 0 {
		return
	}

	names, err := monitoringActorNames(ctx, svc.store, map[uint64]bool{m.CreatedBy: true})
	if err != nil {
		svc.logMentionNotice(m, err)
		return
	}
	author := names[strconv.FormatUint(m.CreatedBy, 10)]
	if author == "" {
		author = "Someone"
	}

	place := "a private conversation"
	if r.Kind != types.ChatRoomKindDirect {
		place = r.Name
	}
	title := fmt.Sprintf("%s mentioned you in %s", author, place)
	if everyone {
		title = fmt.Sprintf("%s mentioned everyone in %s", author, place)
	}
	excerpt := excerptOf(mention.PlainText(m.Body))
	emailed := svc.settings == nil || !svc.settings.Notification.MentionEmailsDisabled

	for _, id := range to {
		title := title
		if id == replied {
			title = fmt.Sprintf("%s replied to you in %s", author, place)
		}
		n := &types.Notification{
			ID:        nextID(),
			TenantID:  r.TenantID,
			Kind:      types.NotificationKindSimple,
			Recipient: id,
			CreatedBy: m.CreatedBy,
			CreatedAt: *now(),
			Config: types.NotificationConfig{
				Simple: types.SimpleNotificationConfig{
					Title:       title,
					Description: excerpt,
					Link:        weburl.MessagingRoom(r.ID),
				},
				Chat: types.ChatNotificationConfig{RoomID: r.ID, MessageID: m.ID, Seq: m.Seq},
			},
		}
		if emailed {
			due := MentionEmailDue(n.CreatedAt)
			n.EmailDueAt = &due
		}
		if err := store.CreateNotification(ctx, svc.store, n); err != nil {
			svc.logMentionNotice(m, err)
			continue
		}
		svc.send(ctx, "notification", n, id)
	}
}

// clearMentions marks me's unread bells for messages in a room up to seq as
// read, on all of their screens.
func (svc *chat) clearMentions(ctx context.Context, me, roomID uint64, seq int) error {
	set, _, err := store.SearchNotifications(ctx, svc.store, types.NotificationFilter{
		Recipient: me,
		Kind:      []types.NotificationKind{types.NotificationKindSimple},
		Read:      filter.StateExcluded,
		Check: func(n *types.Notification) (bool, error) {
			return n.Config.Chat.RoomID == roomID && n.Config.Chat.Seq <= seq, nil
		},
	})
	if err != nil {
		return err
	}
	for _, n := range set {
		at := *now()
		n.ReadAt, n.UpdatedAt = &at, &at
		if err = store.UpdateNotification(ctx, svc.store, n); err != nil {
			return err
		}
		svc.send(ctx, "notification.read", n, me)
	}
	return nil
}

// blankMentions takes a deleted message's text off every bell it rang, read
// or not, and calls off the emails still due for them.
func blankMentions(ctx context.Context, s store.Storer, messageID uint64) error {
	set, _, err := store.SearchNotifications(ctx, s, types.NotificationFilter{
		Kind:    []types.NotificationKind{types.NotificationKindSimple},
		Read:    filter.StateInclusive,
		Deleted: filter.StateInclusive,
		Check: func(n *types.Notification) (bool, error) {
			return n.Config.Chat.MessageID == messageID, nil
		},
	})
	if err != nil {
		return err
	}
	for _, n := range set {
		n.Config.Simple.Description, n.EmailDueAt = "", nil
		if err = store.UpdateNotification(ctx, s, n); err != nil {
			return err
		}
	}
	return nil
}

// logMentionNotice notes a bell that could not be rung; the message itself
// stands.
func (svc *chat) logMentionNotice(m *types.ChatMessage, err error) {
	if DefaultLogger != nil {
		DefaultLogger.Named("chat").Warn("could not tell a mention",
			zap.Uint64("roomID", m.RoomID), zap.Uint64("messageID", m.ID), zap.Error(err))
	}
}
