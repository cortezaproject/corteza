package service

import (
	"context"
	"fmt"
	htpl "html/template"
	"io"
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

	mentionEmailSubjectFallback = htpl.Must(htpl.New("subject").Parse(`{{ .Headline }}`))
	mentionEmailContentFallback = htpl.Must(htpl.New("content").Parse(
		`<p><strong>{{ .Headline }}</strong></p>` +
			`{{ if .Excerpt }}<blockquote>{{ .Excerpt }}</blockquote>{{ end }}` +
			`{{ if .URL }}<p><a href="{{ .URL }}">Open the comment</a></p>{{ end }}` +
			`<p><small>You can turn these emails off in your profile.</small></p>`))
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

	for _, n := range nn {
		if n.ReadAt == nil {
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
		"BaseURL":     weburl.Base(),
		"Logo":        "",
	}
	if CurrentSettings != nil {
		payload["Logo"] = htpl.URL(CurrentSettings.General.Mail.Logo)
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
	content, ok := render(mentionEmailTemplate + "_content")
	return subject, content, ok
}
