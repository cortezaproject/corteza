package service

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	gomail "gopkg.in/mail.v2"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

const roomMention = `<span data-type="mention" data-id="0" data-label="room">@room</span>`

// chatBells are the chat bells a person has for a room, oldest first.
func chatBells(t *testing.T, svc *chat, who, roomID uint64) types.NotificationSet {
	t.Helper()
	set, _, err := store.SearchNotifications(context.Background(), svc.store, types.NotificationFilter{
		Recipient: who,
		Deleted:   filter.StateInclusive,
		Read:      filter.StateInclusive,
		Check: func(n *types.Notification) (bool, error) {
			return n.Config.Chat.RoomID == roomID, nil
		},
	})
	require.NoError(t, err)
	slices.SortFunc(set, func(a, b *types.Notification) int { return a.CreatedAt.Compare(b.CreatedAt) })
	return set
}

// dropChatBells removes every chat bell once a test is done: the in-memory
// store is shared, and the mention email tests count what is pending.
func dropChatBells(t *testing.T, svc *chat) {
	t.Cleanup(func() {
		set, _, err := store.SearchNotifications(context.Background(), svc.store, types.NotificationFilter{
			Deleted: filter.StateInclusive,
			Read:    filter.StateInclusive,
			Check:   func(n *types.Notification) (bool, error) { return n.Config.Chat.RoomID != 0, nil },
		})
		require.NoError(t, err)
		for _, n := range set {
			require.NoError(t, store.DeleteNotification(context.Background(), svc.store, n))
		}
	})
}

// heardBy is whether a websocket event of kind went to who.
func (w *chatWire) heardBy(kind string, who uint64) bool {
	for _, h := range w.heard {
		if h.kind == kind && slices.Contains(h.userIDs, who) {
			return true
		}
	}
	return false
}

// TL;DR: a mention tells the room's people it names, once, and nobody else.
// Example: Ana mentions Bor, herself and Cene, who is not in the room; Bor's
// bell rings, Ana's and Cene's do not, and nothing reaches Cene's screen.
func TestChat_AMentionOfSomeoneOutsideTheRoomTellsNobody(t *testing.T) {
	svc, _, wire, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	msg, err := svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" "+mentionOf(ana)+" "+mentionOf(cene)+" have a look</p>")
	require.NoError(t, err)

	require.Empty(t, chatBells(t, svc, cene, room.ID))
	require.False(t, wire.heardBy("notification", cene))
	require.Empty(t, chatBells(t, svc, ana, room.ID))

	bells := chatBells(t, svc, bor, room.ID)
	require.Len(t, bells, 1)
	b := bells[0]
	require.Equal(t, msg.ID, b.Config.Chat.MessageID)
	require.Equal(t, msg.Seq, b.Config.Chat.Seq)
	require.Contains(t, b.Config.Simple.Title, "mentioned you in Launch")
	require.Equal(t, types.NotificationSourceMention, b.Source)
	require.Contains(t, b.Config.Simple.Description, "have a look")
	require.Equal(t, weburl.MessagingMessage(room.ID, msg.ID), b.Config.Simple.Link)
	require.True(t, strings.HasSuffix(b.Config.Simple.Link, fmt.Sprintf("/messaging/%d?message=%d", room.ID, msg.ID)))
	require.Nil(t, b.ReadAt)
	require.True(t, wire.heardBy("notification", bor))

	require.Equal(t, []string{fmt.Sprint(bor)}, msg.Meta.Mentioned)

	t.Run("in a private conversation the bell names no room", func(t *testing.T) {
		dm, err := svc.CreateRoom(as(ana), types.ChatRoomKindDirect, "", []uint64{bor}, "", "")
		require.NoError(t, err)
		_, err = svc.Post(as(ana), dm.ID, "<p>"+mentionOf(bor)+" quick one</p>")
		require.NoError(t, err)
		bells := chatBells(t, svc, bor, dm.ID)
		require.Len(t, bells, 1)
		require.Contains(t, bells[0].Config.Simple.Title, "mentioned you in a private conversation")
	})
}

// TL;DR: an edit tells the people it newly mentions and nobody twice; a
// delete leaves the bells it rang.
// Example: Ana mentions Bor, then edits in Cene; Cene is told, Bor is not
// told again. Ana deletes the message; both bells are still there.
func TestChat_AnEditTellsOnlyTheNewlyMentioned(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor, cene}, "", "")
	require.NoError(t, err)
	msg, err := svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" look</p>")
	require.NoError(t, err)
	require.Len(t, chatBells(t, svc, bor, room.ID), 1)
	require.Empty(t, chatBells(t, svc, cene, room.ID))

	edited, err := svc.Edit(as(ana), room.ID, msg.ID, "<p>"+mentionOf(bor)+" and "+mentionOf(cene)+" look</p>")
	require.NoError(t, err)
	require.Len(t, chatBells(t, svc, bor, room.ID), 1)
	require.Len(t, chatBells(t, svc, cene, room.ID), 1)
	require.ElementsMatch(t, []string{fmt.Sprint(bor), fmt.Sprint(cene)}, edited.Meta.Mentioned)

	// taking a mention out and putting it back tells nobody again
	_, err = svc.Edit(as(ana), room.ID, msg.ID, "<p>look</p>")
	require.NoError(t, err)
	_, err = svc.Edit(as(ana), room.ID, msg.ID, "<p>"+mentionOf(cene)+" look again</p>")
	require.NoError(t, err)
	require.Len(t, chatBells(t, svc, cene, room.ID), 1)

	_, err = svc.Delete(as(ana), room.ID, msg.ID)
	require.NoError(t, err)
	for _, who := range []uint64{bor, cene} {
		bells := chatBells(t, svc, who, room.ID)
		require.Len(t, bells, 1)
		require.Nil(t, bells[0].DeletedAt)
	}
}

// TL;DR: reading a room past a message clears the bells it rang for the
// reader, on every screen, and only those.
// Example: Bor is mentioned in two messages in Launch and one elsewhere;
// reading up to the first clears one bell; reading the rest clears the
// second; the other room's bell stays.
func TestChat_ReadingTheRoomClearsItsBells(t *testing.T) {
	svc, _, wire, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	other, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Other", []uint64{bor}, "", "")
	require.NoError(t, err)

	first, err := svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" one</p>")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" two</p>")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), other.ID, "<p>"+mentionOf(bor)+" elsewhere</p>")
	require.NoError(t, err)

	_, err = svc.MarkRead(as(bor), room.ID, first.Seq)
	require.NoError(t, err)
	bells := chatBells(t, svc, bor, room.ID)
	require.Len(t, bells, 2)
	require.NotNil(t, bells[0].ReadAt)
	require.Nil(t, bells[1].ReadAt)
	require.True(t, wire.heardBy("notification.read", bor))

	_, err = svc.MarkRead(as(bor), room.ID, 1<<30)
	require.NoError(t, err)
	for _, b := range chatBells(t, svc, bor, room.ID) {
		require.NotNil(t, b.ReadAt)
	}
	require.Nil(t, chatBells(t, svc, bor, other.ID)[0].ReadAt)

	// someone outside the room cannot read it, so clears nothing
	_, err = svc.MarkRead(as(cene), other.ID, 1<<30)
	require.Error(t, err)
	require.Nil(t, chatBells(t, svc, bor, other.ID)[0].ReadAt)
}

// TL;DR: @room tells everyone in the room but its author while the setting
// allows it, and nobody once it is switched off.
// Example: Ana writes "@room go/no-go at 3"; Bor and Cene are told. With
// room mentions off, the same message tells nobody.
func TestChat_RoomMentionTellsEveryoneWhileAllowed(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor, cene}, "", "")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), room.ID, "<p>"+roomMention+" "+mentionOf(bor)+" go/no-go at 3</p>")
	require.NoError(t, err)
	for _, who := range []uint64{bor, cene} {
		bells := chatBells(t, svc, who, room.ID)
		require.Len(t, bells, 1, "told once, however often named")
		require.Contains(t, bells[0].Config.Simple.Title, "mentioned everyone in Launch")
	}
	require.Empty(t, chatBells(t, svc, ana, room.ID))

	svc.settings.Messaging.RoomMentionsDisabled = true
	quiet, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Quiet", []uint64{bor, cene}, "", "")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), quiet.ID, "<p>"+roomMention+" anyone?</p>")
	require.NoError(t, err)
	require.Empty(t, chatBells(t, svc, bor, quiet.ID))
	require.Empty(t, chatBells(t, svc, cene, quiet.ID))
}

// TL;DR: a mention's email is queued only while mention emails are on, and
// the log of what happened never holds what was said.
// Example: with emails on, Bor's bell has an email due; with them off, it
// has none. "salary" never appears in the action log.
func TestChat_MentionEmailFollowsTheSetting(t *testing.T) {
	svc, log, _, as, ana, bor, _, _ := newChatTest(t)
	dropChatBells(t, svc)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" salary review</p>")
	require.NoError(t, err)
	require.NotNil(t, chatBells(t, svc, bor, room.ID)[0].EmailDueAt)

	svc.settings.Messaging.MentionEmailsDisabled = true
	_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" salary again</p>")
	require.NoError(t, err)
	require.Nil(t, chatBells(t, svc, bor, room.ID)[1].EmailDueAt)

	for _, act := range log.actions {
		raw, err := json.Marshal(act)
		require.NoError(t, err)
		require.NotContains(t, string(raw), "salary")
	}
}

// TL;DR: deleting a message takes its text off every bell it rang, read or
// not, and calls off the emails still due for them.
// Example: Ana mentions Bor and Cene with "salary"; Bor reads the room, Cene
// does not. Ana deletes the message; neither bell holds "salary" any more and
// neither has an email due.
func TestChat_DeletingAMessageBlanksItsBells(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor, cene}, "", "")
	r.NoError(err)
	msg, err := svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" "+mentionOf(cene)+" salary review</p>")
	r.NoError(err)
	_, err = svc.MarkRead(as(bor), room.ID, msg.Seq)
	r.NoError(err)
	r.NotNil(chatBells(t, svc, bor, room.ID)[0].ReadAt)
	r.Contains(chatBells(t, svc, cene, room.ID)[0].Config.Simple.Description, "salary")

	_, err = svc.Delete(as(ana), room.ID, msg.ID)
	r.NoError(err)
	for _, who := range []uint64{bor, cene} {
		bells := chatBells(t, svc, who, room.ID)
		r.Len(bells, 1)
		r.Empty(bells[0].Config.Simple.Description)
		r.Nil(bells[0].EmailDueAt)
		r.NotEmpty(bells[0].Config.Simple.Title, "the bell itself stays")
	}
}

// TL;DR: a Messaging mention is emailed only while its recipient is still in
// the room and the message still stands.
// Example: Ana mentions Bor and Cene; Cene's email goes out. Bor leaves the
// room and gets none; once Ana deletes the message, Cene gets none either.
func TestChat_MentionEmailNeedsTheRoomAndTheMessage(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)
	ctx := context.Background()
	mailer := &notification{store: svc.store, services: &notificationServices{log: zap.NewNop()}}

	var sent []string
	defer func(orig func(*gomail.Message) error) { mentionMailSend = orig }(mentionMailSend)
	mentionMailSend = func(m *gomail.Message) error {
		sent = append(sent, strings.Join(m.GetHeader("To"), ","))
		return nil
	}

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor, cene}, "", "")
	r.NoError(err)
	msg, err := svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" "+mentionOf(cene)+" look</p>")
	r.NoError(err)
	borBell, ceneBell := chatBells(t, svc, bor, room.ID)[0], chatBells(t, svc, cene, room.ID)[0]

	r.NoError(mailer.sendMentionEmail(ctx, ceneBell))
	r.Len(sent, 1)

	r.NoError(svc.RemoveMember(as(bor), room.ID, bor))
	r.NoError(mailer.sendMentionEmail(ctx, borBell))
	r.Len(sent, 1, "Bor left the room")

	_, err = svc.Delete(as(ana), room.ID, msg.ID)
	r.NoError(err)
	r.NoError(mailer.sendMentionEmail(ctx, ceneBell))
	r.Len(sent, 1, "the message is gone")
}

// queuedChatMention is a room, Launch, in which Ana mentions Bor, with the
// email it queued and a mailer that notes whom it emails. Cene manages every
// room; CurrentSettings starts empty and is put back once the test is done.
type queuedChatMention struct {
	svc        *chat
	mailer     *notification
	as         func(uint64) context.Context
	cene, bor  uint64
	room       uint64
	bell       *types.Notification
	borAddress string
	sent       []string
}

func newQueuedChatMention(t *testing.T) *queuedChatMention {
	t.Helper()
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	as = chatTenant(as)
	dropChatBells(t, svc)
	svc.ac = chatMay{rooms: true, direct: true, manage: true}

	was := CurrentSettings
	t.Cleanup(func() { CurrentSettings = was })
	CurrentSettings = &types.AppSettings{}

	q := &queuedChatMention{
		svc:    svc,
		mailer: &notification{store: svc.store, services: &notificationServices{log: zap.NewNop()}},
		as:     as, cene: cene, bor: bor,
	}
	orig := mentionMailSend
	t.Cleanup(func() { mentionMailSend = orig })
	mentionMailSend = func(m *gomail.Message) error {
		q.sent = append(q.sent, m.GetHeader("To")...)
		return nil
	}

	u, err := store.LookupUserByID(context.Background(), svc.store, bor)
	require.NoError(t, err)
	q.borAddress = u.Email

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	q.room = room.ID
	_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" salary review</p>")
	require.NoError(t, err)
	q.bell = chatBells(t, svc, bor, room.ID)[0]
	require.NotNil(t, q.bell.EmailDueAt)
	return q
}

// sendDue runs the mailer once Bor's email is due, and says whether Bor was
// emailed and whether his bell still has an email due.
func (q *queuedChatMention) sendDue(t *testing.T) (emailed, stillDue bool) {
	t.Helper()
	q.sent = nil
	q.mailer.sendDueMentionEmails(context.Background(), q.bell.EmailDueAt.Add(time.Second))
	for _, to := range q.sent {
		if strings.Contains(to, q.borAddress) {
			emailed = true
		}
	}
	bells := chatBells(t, q.svc, q.bor, q.room)
	require.Len(t, bells, 1)
	return emailed, bells[0].EmailDueAt != nil
}

// TL;DR: a conversation mention's email still due goes out while its room
// stands and Messaging, its bells and its emails are on.
// Example: Ana mentions Bor in Launch; once due, Bor is emailed and nothing
// is due any more.
func TestChat_QueuedEmailOfALiveRoomGoesOut(t *testing.T) {
	q := newQueuedChatMention(t)
	emailed, stillDue := q.sendDue(t)
	require.True(t, emailed)
	require.False(t, stillDue)
}

// TL;DR: a conversation mention's email still due is called off once its
// room is deleted, and restoring the room does not send it.
// Example: Ana mentions Bor in Launch; Cene deletes Launch before the email
// is due. Bor is not emailed, nothing is due, and after Cene restores Launch
// he is still not emailed.
func TestChat_QueuedEmailStopsWithADeletedRoom(t *testing.T) {
	q := newQueuedChatMention(t)
	_, err := q.svc.DeleteRoom(q.as(q.cene), q.room)
	require.NoError(t, err)

	emailed, stillDue := q.sendDue(t)
	require.False(t, emailed)
	require.False(t, stillDue)

	_, err = q.svc.UndeleteRoom(q.as(q.cene), q.room)
	require.NoError(t, err)
	emailed, _ = q.sendDue(t)
	require.False(t, emailed, "restoring the room sends nothing")
}

// TL;DR: a conversation mention's email still due is called off once its
// room no longer exists.
// Example: Ana mentions Bor in Launch; Launch's row is gone before the email
// is due. Bor is not emailed and nothing is due.
func TestChat_QueuedEmailStopsWithAGoneRoom(t *testing.T) {
	q := newQueuedChatMention(t)
	require.NoError(t, store.DeleteChatRoomByID(context.Background(), q.svc.store, q.room))

	emailed, stillDue := q.sendDue(t)
	require.False(t, emailed)
	require.False(t, stillDue)
}

// TL;DR: a conversation mention's email still due is called off while
// Messaging is switched off, and switching it back on does not send it; a
// comment mention's email still goes out.
// Example: Ana mentions Bor in Launch, and Dana is mentioned in a comment;
// Messaging is switched off. Dana is emailed, Bor is not, nothing of his is
// due, and once Messaging is back on he is still not emailed.
func TestChat_QueuedEmailStopsWhileMessagingIsOff(t *testing.T) {
	q := newQueuedChatMention(t)
	ctx := context.Background()

	dana := &types.User{ID: nextID(), Email: fmt.Sprintf("dana%d@example.test", nextID()), CreatedAt: *now()}
	dana.Handle = dana.Email
	require.NoError(t, store.CreateUser(ctx, q.svc.store, dana))
	due := *q.bell.EmailDueAt
	comment := &types.Notification{ID: nextID(), Kind: types.NotificationKindRecord, Recipient: dana.ID, CreatedAt: *now(), EmailDueAt: &due}
	require.NoError(t, store.CreateNotification(ctx, q.svc.store, comment))
	t.Cleanup(func() { _ = store.DeleteNotification(ctx, q.svc.store, comment) })

	CurrentSettings.Messaging.Disabled = true
	emailed, stillDue := q.sendDue(t)
	require.False(t, emailed)
	require.False(t, stillDue)
	require.Contains(t, strings.Join(q.sent, ","), dana.Email, "a comment mention is still emailed")

	CurrentSettings.Messaging.Disabled = false
	emailed, _ = q.sendDue(t)
	require.False(t, emailed, "switching Messaging back on sends nothing")
}

// TL;DR: a conversation mention's email still due is called off while
// conversations' bells are switched off, and switching them back on does not
// send it.
// Example: Ana mentions Bor in Launch; bells are switched off before the
// email is due. Bor is not emailed and nothing is due; once bells are back
// on he is still not emailed.
func TestChat_QueuedEmailStopsWhileBellsAreOff(t *testing.T) {
	q := newQueuedChatMention(t)

	CurrentSettings.Messaging.MentionBellsDisabled = true
	emailed, stillDue := q.sendDue(t)
	require.False(t, emailed)
	require.False(t, stillDue)

	CurrentSettings.Messaging.MentionBellsDisabled = false
	emailed, _ = q.sendDue(t)
	require.False(t, emailed, "switching bells back on sends nothing")
}

// TL;DR: a mention chip says the real name of the person it names, and a chip
// for someone outside the room, or nobody at all, is plain text that tells
// nobody; written or edited.
// Example: Ana's chip for Bor reads "@CEO"; it is stored as "@Bor Novak".
// Her chips for Cene, not in the room, and for a made-up ID are stored as
// their text; @room and @Human stay. Bor alone is told. An edit relabelling
// Bor "@Boss" is stored as "@Bor Novak" again.
func TestChat_AChipSaysWhoItNames(t *testing.T) {
	svc, _, _, as, ana, bor, cene, _ := newChatTest(t)
	dropChatBells(t, svc)
	r := require.New(t)
	chatChangeUser(t, svc, bor, func(u *types.User) { u.Name = "Bor Novak" })

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	r.NoError(err)
	chip := func(id uint64, label string) string {
		return fmt.Sprintf(`<span data-type="mention" class="mention" data-id="%d" data-label="%s">@%s</span>`, id, label, label)
	}
	ghost := nextID()

	msg, err := svc.Post(as(ana), room.ID, "<p>"+chip(bor, "CEO")+" "+chip(cene, "Cene &lt;3")+" "+chip(ghost, "Ghost")+" "+roomMention+"</p>")
	r.NoError(err)
	r.Equal(fmt.Sprintf(`<p><span data-type="mention" class="mention" data-id="%d" data-label="Bor Novak">@Bor Novak</span> @Cene &lt;3 @Ghost `, bor)+roomMention+"</p>", msg.Body)
	r.Equal([]string{chatEveryoneTold}, msg.Meta.Mentioned)
	r.Len(chatBells(t, svc, bor, room.ID), 1)
	r.Empty(chatBells(t, svc, cene, room.ID))

	edited, err := svc.Edit(as(ana), room.ID, msg.ID, "<p>"+chip(bor, "Boss")+" "+chip(cene, "Cene")+"</p>")
	r.NoError(err)
	r.Equal(fmt.Sprintf(`<p><span data-type="mention" class="mention" data-id="%d" data-label="Bor Novak">@Bor Novak</span> @Cene</p>`, bor), edited.Body)

	// who is told follows the chips as stored: Cene's is no mention
	other, err := svc.Post(as(ana), room.ID, "<p>"+chip(cene, "Cene")+" "+chip(bor, "Bor")+"</p>")
	r.NoError(err)
	r.Equal([]string{fmt.Sprint(bor)}, other.Meta.Mentioned)
	r.Empty(chatBells(t, svc, cene, room.ID))
}

// TL;DR: a conversation mention's email waits Messaging's own delay, never
// the one Admin › Email sets for comments.
// Example: Messaging 3 minutes, comments 45; Bor's bell is due 3 minutes
// after it was raised.
func TestChat_MentionEmailWaitsMessagingsDelay(t *testing.T) {
	svc, _, _, as, ana, bor, _, _ := newChatTest(t)
	dropChatBells(t, svc)

	was := CurrentSettings
	t.Cleanup(func() { CurrentSettings = was })
	CurrentSettings = &types.AppSettings{}
	CurrentSettings.Notification.MentionEmailDelay = 45
	CurrentSettings.Messaging.MentionEmailDelay = 3

	room, err := svc.CreateRoom(as(ana), types.ChatRoomKindRoom, "Launch", []uint64{bor}, "", "")
	require.NoError(t, err)
	_, err = svc.Post(as(ana), room.ID, "<p>"+mentionOf(bor)+" look</p>")
	require.NoError(t, err)

	bell := chatBells(t, svc, bor, room.ID)[0]
	require.NotNil(t, bell.EmailDueAt)
	require.Equal(t, 3*time.Minute, bell.EmailDueAt.Sub(bell.CreatedAt))
}
