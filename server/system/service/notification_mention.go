package service

import (
	"context"
	"fmt"
	htpl "html/template"
	"io"
	"strconv"
	"strings"
	"time"

	intAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mail"
	"github.com/crusttech/human/server/pkg/sentry"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
	gomail "gopkg.in/mail.v2"
)

const (
	defaultMentionEmailDelay = 10 * time.Minute
	mentionEmailTemplate     = "notification_mention"

	// How long a mention email that failed to send is retried after it fell due
	mentionEmailRetryFor = time.Hour
)

var (
	// mentionMailSend sends a mention email
	mentionMailSend = func(m *gomail.Message) error { return mail.Send(m) }

	// mentionEmailTemplates are created on first use where an instance has
	// none, so they render inside the general email header and footer and
	// can be edited under Templates.
	mentionEmailTemplates = []*types.Template{
		{
			Handle:   mentionEmailTemplate + "_subject",
			Type:     "text/plain",
			Meta:     types.TemplateMeta{Short: "Comment mention subject"},
			Template: `{{ .Headline }}`,
		},
		{
			Handle: mentionEmailTemplate + "_content",
			Type:   "text/html",
			Meta:   types.TemplateMeta{Short: "Comment mention content"},
			Template: `{{template "email_general_header" .}}
  <h2 style="color: #E56B5B;text-align: center;">You were mentioned</h2>
  <p>Hello,</p>
  <p>{{ .Headline }}:</p>
  {{ if .Excerpt }}<blockquote style="margin: 16px 0; padding: 12px 16px; border-left: 3px solid #E56B5B; background: #F7F8FA; color: #3a393c;">{{ .Excerpt }}</blockquote>{{ end }}
  {{ if .URL }}<p style="text-align: center; margin: 28px 0;"><a href="{{ .URL }}" style="background: #E56B5B; color: #FFFFFF; padding: 10px 22px; border-radius: 6px; text-decoration: none; display: inline-block;">Open the comment</a></p>{{ end }}
  <p style="font-size: 12px; color: #71717a;">You get this email because the notification was still unread. You can turn these emails off in your profile.</p>
{{template "email_general_footer" .}}`,
		},
	}

	mentionEmailSubjectFallback = htpl.Must(htpl.New("subject").Parse(`{{ .Headline }}`))
	mentionEmailContentFallback = htpl.Must(htpl.New("content").Parse(
		`<div style="font-family: Helvetica Neue, Helvetica, Arial, sans-serif; color: #3a393c; font-size: 14px; line-height: 20px; max-width: 640px; margin: 0 auto; padding: 24px;">` +
			`<h2 style="color: #E56B5B; text-align: center;">You were mentioned</h2>` +
			`<p>{{ .Headline }}:</p>` +
			`{{ if .Excerpt }}<blockquote style="margin: 16px 0; padding: 12px 16px; border-left: 3px solid #E56B5B; background: #F7F8FA;">{{ .Excerpt }}</blockquote>{{ end }}` +
			`{{ if .URL }}<p style="text-align: center; margin: 28px 0;"><a href="{{ .URL }}" style="background: #E56B5B; color: #FFFFFF; padding: 10px 22px; border-radius: 6px; text-decoration: none; display: inline-block;">Open the comment</a></p>{{ end }}` +
			`<p style="font-size: 12px; color: #71717a;">You get this email because the notification was still unread. You can turn these emails off in your profile.</p>` +
			`</div>`))
)

// DeliverMention stores a mention notification and pushes it to the
// recipient, once per recipient and comment. The caller has verified the
// mention; the assignee check does not apply. CreatedBy is kept as given.
func (svc *notification) DeliverMention(ctx context.Context, n *types.Notification) (bool, error) {
	commentID := n.Config.Record.CommentID
	if commentID == 0 || n.Recipient == 0 {
		return false, nil
	}

	existing, _, err := store.SearchNotifications(ctx, svc.store, types.NotificationFilter{
		Recipient: n.Recipient,
		Kind:      []types.NotificationKind{types.NotificationKindRecord},
		Deleted:   filter.StateInclusive,
		Check: func(e *types.Notification) (bool, error) {
			return e.Config.Record.CommentID == commentID, nil
		},
	})
	if err != nil {
		return false, err
	}
	if len(existing) > 0 {
		return false, nil
	}

	n.ID = nextID()
	n.CreatedAt = *now()
	n.Kind = types.NotificationKindRecord

	if err = store.CreateNotification(ctx, svc.store, n); err != nil {
		return false, err
	}

	if svc.services.notificationSender != nil {
		if err = svc.services.notificationSender.Send("notification", n, n.Recipient); err != nil {
			svc.services.log.Warn("could not push mention notification", zap.Error(err))
		}
	}

	return true, nil
}

// WatchMentionEmails emails mention notifications still unread when they
// fall due.
func (svc *notification) WatchMentionEmails(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)

	go func() {
		defer sentry.Recover()
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				svc.sendDueMentionEmails(ctx, *now())
			}
		}
	}()
}

// MentionEmailDue is when a mention created at createdAt gets emailed.
func MentionEmailDue(createdAt time.Time) time.Time {
	delay := defaultMentionEmailDelay
	if CurrentSettings != nil && CurrentSettings.Notification.MentionEmailDelay > 0 {
		delay = time.Duration(CurrentSettings.Notification.MentionEmailDelay) * time.Minute
	}
	return createdAt.Add(delay)
}

func (svc *notification) sendDueMentionEmails(ctx context.Context, at time.Time) {
	nn, _, err := store.SearchNotifications(ctx, svc.store, types.NotificationFilter{
		EmailDueBy: &at,
		Read:       filter.StateInclusive,
	})
	if err != nil {
		svc.services.log.Error("could not load pending mention emails", zap.Error(err))
		return
	}

	enabled := MentionEmailsEnabled()
	for _, n := range nn {
		if n.ReadAt == nil && enabled {
			if err = svc.sendMentionEmail(ctx, n); err != nil {
				svc.services.log.Error("could not email mention", zap.Uint64("notificationID", n.ID), zap.Error(err))
				if at.Sub(*n.EmailDueAt) < mentionEmailRetryFor {
					continue
				}
			}
		}

		n.EmailDueAt = nil
		if err = store.UpdateNotification(ctx, svc.store, n); err != nil {
			svc.services.log.Error("could not clear mention email", zap.Uint64("notificationID", n.ID), zap.Error(err))
		}
	}
}

func (svc *notification) sendMentionEmail(ctx context.Context, n *types.Notification) error {
	u, err := store.LookupUserByID(ctx, svc.store, n.Recipient)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}
	if u.DeletedAt != nil || u.SuspendedAt != nil || u.Email == "" || (u.Meta != nil && u.Meta.MentionEmailsOff) {
		return nil
	}

	payload := map[string]interface{}{
		"Headline":    n.Config.Record.Title,
		"MentionedBy": "Someone",
		"Excerpt":     n.Config.Record.Description,
		"URL":         svc.mentionURL(ctx, n),
	}
	if by, err := store.LookupUserByID(ctx, svc.store, n.CreatedBy); err == nil {
		payload["MentionedBy"] = firstNonEmpty(by.Name, by.Handle, by.Email)
	}

	subject, content, err := svc.renderMentionEmail(ctx, payload)
	if err != nil {
		return err
	}

	msg := mail.New()
	msg.SetAddressHeader("To", u.Email, u.Name)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/html", content)
	return mentionMailSend(msg)
}

// mentionURL is the link a mention email opens: the record page or plain
// page holding the comment, with the comment selected.
func (svc *notification) mentionURL(ctx context.Context, n *types.Notification) string {
	cfg := n.Config.Record
	ns, err := store.LookupComposeNamespaceByID(ctx, svc.store, cfg.NamespaceID)
	if err != nil || cfg.PageID == 0 {
		return ""
	}

	link := weburl.ComposePage(ns.Slug, cfg.PageID)
	if cfg.RecordID != 0 {
		link = weburl.ComposeRecordOnPage(ns.Slug, cfg.PageID, cfg.RecordID)
	}
	if link == "" {
		return ""
	}
	return fmt.Sprintf("%s?comment=%d", link, cfg.CommentID)
}

// renderMentionEmail renders the notification_mention templates, or the
// built-in text where an instance has none.
func (svc *notification) renderMentionEmail(ctx context.Context, payload map[string]interface{}) (subject, content string, err error) {
	withMentionEmailDefaults(payload)

	if s, c, ok := svc.renderMentionTemplates(ctx, payload); ok {
		return s, c, nil
	}

	var sb, cb strings.Builder
	if err = mentionEmailSubjectFallback.Execute(&sb, payload); err != nil {
		return
	}
	if err = mentionEmailContentFallback.Execute(&cb, payload); err != nil {
		return
	}
	return sb.String(), cb.String(), nil
}

func (svc *notification) renderMentionTemplates(ctx context.Context, payload map[string]interface{}) (string, string, bool) {
	if DefaultRenderer == nil {
		return "", "", false
	}

	suCtx := intAuth.SetIdentityToContext(ctx, intAuth.ServiceUser())
	if err := svc.ensureMentionTemplates(suCtx); err != nil {
		svc.services.log.Warn("could not create mention email templates", zap.Error(err))
	}

	renderID := func(id uint64) (string, bool) {
		r, err := DefaultRenderer.Render(suCtx, id, "text/plain", payload, nil, types.TemplateRenderAux{})
		if err != nil {
			return "", false
		}
		b, err := io.ReadAll(r)
		return string(b), err == nil
	}

	render := func(handle string) (string, bool) {
		t, err := DefaultRenderer.FindByHandle(suCtx, handle)
		if err != nil || t == nil {
			return "", false
		}
		r, err := DefaultRenderer.Render(suCtx, t.ID, "text/plain", payload, nil, types.TemplateRenderAux{})
		if err != nil {
			return "", false
		}
		b, err := io.ReadAll(r)
		return string(b), err == nil
	}

	subject, ok := render(mentionEmailTemplate + "_subject")
	if !ok {
		return "", "", false
	}

	if id := mentionEmailTemplateID(); id != 0 {
		if picked, err := store.LookupTemplateByID(suCtx, svc.store, id); err == nil && picked.DeletedAt == nil {
			if content, ok := renderID(picked.ID); ok {
				return subject, content, true
			}
		}
	}

	content, ok := render(mentionEmailTemplate + "_content")
	return subject, content, ok
}

// ensureMentionTemplates creates the mention email templates an instance
// does not have yet; ones it has, edited or not, are left alone.
func (svc *notification) ensureMentionTemplates(ctx context.Context) error {
	for _, def := range mentionEmailTemplates {
		_, err := store.LookupTemplateByHandle(ctx, svc.store, def.Handle)
		if err == nil {
			continue
		}
		if !errors.IsNotFound(err) {
			return err
		}

		t := *def
		t.ID = nextID()
		t.CreatedAt = *now()
		if err = store.CreateTemplate(ctx, svc.store, &t); err != nil {
			return err
		}
	}
	return nil
}

// MentionEmailsEnabled reports whether the instance sends mention emails at all.
func MentionEmailsEnabled() bool {
	return CurrentSettings == nil || !CurrentSettings.Notification.MentionEmailsDisabled
}

// smtpFrom is the sender address of the configured SMTP server.
func smtpFrom() string {
	if CurrentSettings == nil || len(CurrentSettings.SMTP.Servers) == 0 {
		return ""
	}
	return CurrentSettings.SMTP.Servers[0].From
}

// mentionEmailTemplateID is the template picked for mention email bodies, 0
// for the built-in one.
func mentionEmailTemplateID() uint64 {
	if CurrentSettings == nil {
		return 0
	}
	id, _ := strconv.ParseUint(CurrentSettings.Notification.MentionEmailTemplateID, 10, 64)
	return id
}

// withMentionEmailDefaults adds what the general email header and footer
// read, where the payload does not already carry it.
func withMentionEmailDefaults(payload map[string]interface{}) {
	set := func(k string, v interface{}) {
		if _, ok := payload[k]; !ok {
			payload[k] = v
		}
	}

	set("BaseURL", weburl.Base())
	if CurrentSettings == nil {
		set("Logo", htpl.URL(""))
		set("SignatureName", "Human")
		set("SignatureEmail", "")
		return
	}

	set("Logo", htpl.URL(CurrentSettings.General.Mail.Logo))
	set("SignatureName", firstNonEmpty(CurrentSettings.Auth.Mail.FromName, "Human"))
	set("SignatureEmail", firstNonEmpty(CurrentSettings.Auth.Mail.FromAddress, smtpFrom()))
}
