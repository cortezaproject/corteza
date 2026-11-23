package service

import (
	"context"
	"fmt"
	"github.com/crusttech/human/server/pkg/options"
	yaml "gopkg.in/yaml.v3"
	"io"
	"mime/quotedprintable"
	"os"
	"strconv"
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
	}, mentionEmailTemplateID(false))
	require.NoError(t, err)
	require.Equal(t, "Ana mentioned you on Account", subject)
	require.Contains(t, content, "<p>Ana mentioned you on Account:</p>")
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

type allowTemplates struct{}

func (allowTemplates) CanCreateTemplate(context.Context) bool                  { return true }
func (allowTemplates) CanSearchTemplates(context.Context) bool                 { return true }
func (allowTemplates) CanReadTemplate(context.Context, *types.Template) bool   { return true }
func (allowTemplates) CanUpdateTemplate(context.Context, *types.Template) bool { return true }
func (allowTemplates) CanDeleteTemplate(context.Context, *types.Template) bool { return true }
func (allowTemplates) CanRenderTemplate(context.Context, *types.Template) bool { return true }

// mentionRenderTest gives a test the stored templates the mention email is
// rendered from, with the shared header and footer.
func mentionRenderTest(t *testing.T) (context.Context, store.Storer, *notification) {
	ctx, s := newScenarioTestStore(t)

	prevStore, prevRenderer, prevSettings := DefaultStore, DefaultRenderer, CurrentSettings
	t.Cleanup(func() { DefaultStore, DefaultRenderer, CurrentSettings = prevStore, prevRenderer, prevSettings })
	DefaultStore = s
	r := Renderer(options.TemplateOpt{})
	r.store, r.ac = s, allowTemplates{}
	DefaultRenderer = r
	CurrentSettings = &types.AppSettings{}

	for _, p := range []*types.Template{
		{Handle: "email_general_header", Type: "text/html", Partial: true, Template: `<header>HEAD</header>`},
		{Handle: "email_general_footer", Type: "text/html", Partial: true, Template: `<footer>FOOT {{ .SignatureName }}</footer>`},
		{Handle: "email_body", Type: "text/html", Partial: true, Template: `{{template "email_general_header" .}}{{block "email_content" .}}{{end}}{{template "email_general_footer" .}}`},
	} {
		if _, err := store.LookupTemplateByHandle(ctx, s, p.Handle); err == nil {
			continue
		}
		p.ID, p.CreatedAt = nextID(), *now()
		require.NoError(t, store.CreateTemplate(ctx, s, p))
	}

	return ctx, s, &notification{store: s, services: &notificationServices{log: zap.NewNop()}}
}

// TL;DR: the provisioned mention templates render inside the general email
// header and footer.
func TestNotification_MentionProvisionedTemplates(t *testing.T) {
	ctx, s, svc := mentionRenderTest(t)

	raw, err := os.ReadFile("../../provision/002_templates/notification.yml")
	require.NoError(t, err)
	var doc struct {
		Templates map[string]struct {
			Type     string `yaml:"type"`
			Template string `yaml:"template"`
		} `yaml:"templates"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	for handle, def := range doc.Templates {
		if _, err := store.LookupTemplateByHandle(ctx, s, handle); err == nil {
			continue
		}
		require.NoError(t, store.CreateTemplate(ctx, s, &types.Template{
			ID: nextID(), Handle: handle, Type: types.DocumentType(def.Type), Template: def.Template, CreatedAt: *now(),
		}))
	}

	subject, content, err := svc.renderMentionEmail(ctx, map[string]interface{}{
		"Headline": "Ana mentioned you on Account", "Excerpt": "look", "URL": "http://h/x",
	}, mentionEmailTemplateID(false))
	require.NoError(t, err)
	require.Equal(t, "Ana mentioned you on Account", subject)
	require.Contains(t, content, "<header>HEAD</header>")
	require.Contains(t, content, "FOOT @Human</footer>")
	require.Contains(t, content, "You were mentioned")
	require.Contains(t, content, `href="http://h/x"`)
}

// TL;DR: a template picked in the settings renders the mention email body.
func TestNotification_MentionPickedTemplate(t *testing.T) {
	ctx, s, svc := mentionRenderTest(t)

	picked := &types.Template{ID: nextID(), Handle: "our_mention", Type: "text/html", Template: `ours: {{ .Headline }}`, CreatedAt: *now()}
	require.NoError(t, store.CreateTemplate(ctx, s, picked))
	CurrentSettings.Notification.MentionEmailTemplateID = strconv.FormatUint(picked.ID, 10)

	subject, content, err := svc.renderMentionEmail(ctx, map[string]interface{}{"Headline": "Bo mentioned you on Account"}, mentionEmailTemplateID(false))
	require.NoError(t, err)
	require.Equal(t, "Bo mentioned you on Account", subject)
	require.Equal(t, "ours: Bo mentioned you on Account", content)
}

// TL;DR: with mention emails off for the instance, pending ones are dropped
// unsent.
func TestNotification_MentionEmailsDisabled(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &notification{store: s, services: &notificationServices{log: zap.NewNop()}}

	prev := CurrentSettings
	t.Cleanup(func() { CurrentSettings = prev })
	CurrentSettings = &types.AppSettings{}
	CurrentSettings.Notification.MentionEmailsDisabled = true

	sent := 0
	defer func(orig func(*gomail.Message) error) { mentionMailSend = orig }(mentionMailSend)
	mentionMailSend = func(*gomail.Message) error { sent++; return nil }

	at := time.Now().UTC().Truncate(time.Second)
	due := at.Add(-time.Minute)
	u := &types.User{ID: nextID(), Email: "x@example.test", CreatedAt: at}
	require.NoError(t, store.CreateUser(ctx, s, u))
	n := &types.Notification{ID: nextID(), Kind: types.NotificationKindRecord, Recipient: u.ID, CreatedAt: at, EmailDueAt: &due}
	require.NoError(t, store.CreateNotification(ctx, s, n))

	svc.sendDueMentionEmails(ctx, at)

	require.Zero(t, sent)
	r, err := store.LookupNotificationByID(ctx, s, n.ID)
	require.NoError(t, err)
	require.Nil(t, r.EmailDueAt)
	require.False(t, MentionEmailsEnabled())
}

// TL;DR: a ticket's mention notice is emailed with its own title, excerpt
// and link.
func TestNotification_SimpleMentionEmail(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &notification{store: s, services: &notificationServices{log: zap.NewNop()}}

	var body string
	defer func(orig func(*gomail.Message) error) { mentionMailSend = orig }(mentionMailSend)
	mentionMailSend = func(m *gomail.Message) error {
		var sb strings.Builder
		if _, err := m.WriteTo(&sb); err != nil {
			return err
		}
		_, encoded, _ := strings.Cut(sb.String(), "\r\n\r\n")
		decoded, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(encoded)))
		body = string(decoded)
		return err
	}

	u := &types.User{ID: nextID(), Email: fmt.Sprintf("mentioned-%d@example.test", nextID()), Handle: "mentioned", CreatedAt: *now()}
	require.NoError(t, store.CreateUser(ctx, s, u))
	at := time.Now().UTC().Truncate(time.Second)
	due := at.Add(-time.Minute)
	require.NoError(t, store.CreateNotification(ctx, s, &types.Notification{
		ID: nextID(), Kind: types.NotificationKindSimple, Recipient: u.ID, CreatedAt: at, EmailDueAt: &due,
		Config: types.NotificationConfig{Simple: types.SimpleNotificationConfig{
			Title:       "Bo mentioned you on INC-0001 · Export fails",
			Description: "the export is back",
			Link:        "http://h/desk/incidents?project=1&panel=2&message=3",
		}},
	}))

	svc.sendDueMentionEmails(ctx, at)

	require.Contains(t, body, "Bo mentioned you on INC-0001")
	require.Contains(t, body, "the export is back")
	require.Contains(t, body, "panel=2&amp;message=3")
}
