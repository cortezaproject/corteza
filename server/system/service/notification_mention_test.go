package service

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	gomail "gopkg.in/mail.v2"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: a comment mention lands once per person and comment, whoever
// re-saves the comment.
func TestNotification_DeliverMentionOncePerComment(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &notification{store: s, services: &notificationServices{log: zap.NewNop()}}

	mention := func(recipient, comment uint64) *types.Notification {
		return &types.Notification{Recipient: recipient, CreatedBy: 1, Config: types.NotificationConfig{
			Record: types.RecordNotificationConfig{CommentID: comment, PageID: 9},
		}}
	}

	recipient, comment := nextID(), nextID()
	ok, err := svc.DeliverMention(ctx, mention(recipient, comment))
	require.NoError(t, err)
	require.True(t, ok, "first mention")

	ok, err = svc.DeliverMention(ctx, mention(recipient, comment))
	require.NoError(t, err)
	require.False(t, ok, "same comment saved again")

	ok, err = svc.DeliverMention(ctx, mention(recipient, nextID()))
	require.NoError(t, err)
	require.True(t, ok, "another comment")

	nn, _, err := store.SearchNotifications(ctx, s, types.NotificationFilter{Recipient: recipient})
	require.NoError(t, err)
	require.Len(t, nn, 2)
	require.Equal(t, uint64(1), nn[0].CreatedBy, "the mentioner stays the creator")
}

// TL;DR: a mention is emailed only once it falls due and only while unread,
// to people who have not opted out; every handled one stops being pending.
func TestNotification_SendDueMentionEmails(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &notification{store: s, services: &notificationServices{log: zap.NewNop()}}

	var sent []string
	defer func(orig func(*gomail.Message) error) { mentionMailSend = orig }(mentionMailSend)
	mentionMailSend = func(m *gomail.Message) error {
		sent = append(sent, strings.Join(m.GetHeader("To"), ","))
		return nil
	}

	user := func(email string, off bool) uint64 {
		u := &types.User{ID: nextID(), Email: email, Handle: email, Meta: &types.UserMeta{MentionEmailsOff: off}, CreatedAt: *now()}
		require.NoError(t, store.CreateUser(ctx, s, u))
		return u.ID
	}

	at := time.Now().UTC().Truncate(time.Second)
	past, future := at.Add(-time.Minute), at.Add(time.Hour)

	pending := func(recipient uint64, due time.Time, read bool) *types.Notification {
		n := &types.Notification{ID: nextID(), Kind: types.NotificationKindRecord, Recipient: recipient, CreatedAt: at, EmailDueAt: &due}
		if read {
			n.ReadAt = &at
		}
		require.NoError(t, store.CreateNotification(ctx, s, n))
		return n
	}

	pending(user("due@example.test", false), past, false)
	notYet := pending(user("later@example.test", false), future, false)
	pending(user("read@example.test", false), past, true)
	pending(user("off@example.test", true), past, false)

	svc.sendDueMentionEmails(ctx, at)

	require.Equal(t, []string{"due@example.test"}, sent)

	nn, _, err := store.SearchNotifications(ctx, s, types.NotificationFilter{Read: filter.StateInclusive, Check: func(n *types.Notification) (bool, error) {
		return n.EmailDueAt != nil, nil
	}})
	require.NoError(t, err)
	require.Len(t, nn, 1, "only the one not yet due stays pending")
	require.Equal(t, notYet.ID, nn[0].ID)

	all, _, err := store.SearchNotifications(ctx, s, types.NotificationFilter{Recipient: notYet.Recipient})
	require.NoError(t, err)
	require.Len(t, all, 1, "a pending email does not hide a notification")
}

// TL;DR: the email links to the record page holding the comment, with the
// comment selected, and falls back to built-in text when no template exists.
func TestNotification_MentionEmailContent(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &notification{store: s, services: &notificationServices{log: zap.NewNop()}}

	subject, content, err := svc.renderMentionEmail(ctx, map[string]interface{}{
		"Headline":    "Ana mentioned you on Account",
		"MentionedBy": "Ana",
		"Excerpt":     "<b>see</b> this",
		"URL":         "http://h/compose/namespace/crm/pages/1/records/2?comment=3",
	})
	require.NoError(t, err)
	require.Equal(t, "Ana mentioned you on Account", subject)
	require.Contains(t, content, "<strong>Ana mentioned you on Account</strong>")
	require.Equal(t, 1, strings.Count(content, "mentioned you"), "the headline appears once")
	require.Contains(t, content, `href="http://h/compose/namespace/crm/pages/1/records/2?comment=3"`)
	require.Contains(t, content, "&lt;b&gt;see&lt;/b&gt;", "the excerpt is escaped")
}

// TL;DR: a mention email that fails to send stays pending and is retried,
// until an hour after it fell due.
func TestNotification_RetryFailedMentionEmails(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &notification{store: s, services: &notificationServices{log: zap.NewNop()}}

	defer func(orig func(*gomail.Message) error) { mentionMailSend = orig }(mentionMailSend)
	mentionMailSend = func(*gomail.Message) error { return fmt.Errorf("smtp down") }

	at := time.Now().UTC().Truncate(time.Second)
	pending := func(due time.Time) *types.Notification {
		u := &types.User{ID: nextID(), Email: fmt.Sprintf("u%d@example.test", nextID()), CreatedAt: at}
		require.NoError(t, store.CreateUser(ctx, s, u))
		n := &types.Notification{ID: nextID(), Kind: types.NotificationKindRecord, Recipient: u.ID, CreatedAt: at, EmailDueAt: &due}
		require.NoError(t, store.CreateNotification(ctx, s, n))
		return n
	}

	recent := pending(at.Add(-time.Minute))
	stale := pending(at.Add(-2 * time.Hour))

	svc.sendDueMentionEmails(ctx, at)

	reload := func(n *types.Notification) *types.Notification {
		r, err := store.LookupNotificationByID(ctx, s, n.ID)
		require.NoError(t, err)
		return r
	}
	require.NotNil(t, reload(recent).EmailDueAt, "retried on the next pass")
	require.Nil(t, reload(stale).EmailDueAt, "given up on")
}
