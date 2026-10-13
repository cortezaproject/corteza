package rest

import (
	"context"
	"fmt"
	"strconv"

	"github.com/crusttech/human/server/compose/rest/request"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
)

type (
	Notification struct {
		svc     notificationService
		mention mentionService
	}

	mentionService interface {
		Notify(ctx context.Context, namespaceID, pageID, blockID, recordID uint64) ([]uint64, error)
		Users(ctx context.Context, namespaceID, pageID, blockID, referenceID uint64, query string) ([]service.MentionUser, error)
	}

	mentionNotifyPayload struct {
		Notified []string `json:"notified"`
	}

	mentionUsersPayload struct {
		Set []service.MentionUser `json:"set"`
	}

	contentPayload struct {
		Plain string `json:"plain"`
		HTML  string `json:"html"`
	}

	notificationService interface {
		SendEmail(context.Context, *types.EmailNotification) error
	}
)

func (Notification) New() *Notification {
	return &Notification{
		svc:     service.DefaultNotification,
		mention: service.Mention(),
	}
}

// EmailSend assembles Email Message and pushes message to notification service
func (ctrl *Notification) EmailSend(ctx context.Context, r *request.NotificationEmailSend) (interface{}, error) {
	ntf := &types.EmailNotification{
		To:                r.To,
		Cc:                r.Cc,
		ReplyTo:           r.ReplyTo,
		Subject:           r.Subject,
		RemoteAttachments: r.RemoteAttachments,
	}

	var cp = contentPayload{}
	if err := r.Content.Unmarshal(&cp); err != nil {
		return false, fmt.Errorf("could not unmarshal content: %w", err)
	} else {
		if len(cp.HTML) > 0 {
			ntf.ContentHTML = cp.HTML

		}

		if len(cp.Plain) > 0 {
			ntf.ContentPlain = cp.Plain
		}
	}

	if err := ctrl.svc.SendEmail(ctx, ntf); err != nil {
		return false, err
	} else {
		return true, nil
	}
}

// MentionNotify notifies the people a saved comment mentions
func (ctrl *Notification) MentionNotify(ctx context.Context, r *request.NotificationMentionNotify) (interface{}, error) {
	ids, err := ctrl.mention.Notify(ctx, r.NamespaceID, r.PageID, r.BlockID, r.RecordID)
	if err != nil {
		return nil, err
	}

	out := mentionNotifyPayload{Notified: make([]string, 0, len(ids))}
	for _, id := range ids {
		out.Notified = append(out.Notified, strconv.FormatUint(id, 10))
	}
	return out, nil
}

// MentionUsers lists the people who may be mentioned in a Comments block
func (ctrl *Notification) MentionUsers(ctx context.Context, r *request.NotificationMentionUsers) (interface{}, error) {
	uu, err := ctrl.mention.Users(ctx, r.NamespaceID, r.PageID, r.BlockID, r.ReferenceID, r.Query)
	if err != nil {
		return nil, err
	}
	return mentionUsersPayload{Set: uu}, nil
}
