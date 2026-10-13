package request

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
//

import (
	"encoding/json"
	"fmt"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/go-chi/chi/v5"
	sqlxTypes "github.com/jmoiron/sqlx/types"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

// dummy vars to prevent
// unused imports complain
var (
	_ = chi.URLParam
	_ = multipart.ErrMessageTooLarge
	_ = payload.ParseUint64s
	_ = strings.ToLower
	_ = io.EOF
	_ = fmt.Errorf
	_ = json.NewEncoder
)

type (
	// Internal API interface
	NotificationEmailSend struct {
		// To POST parameter
		//
		// Email addresses
		To []string

		// Cc POST parameter
		//
		// Email addresses
		Cc []string

		// ReplyTo POST parameter
		//
		// Email address in reply-to field
		ReplyTo string

		// Subject POST parameter
		//
		// Email subject
		Subject string

		// Content POST parameter
		//
		// Message content
		Content sqlxTypes.JSONText

		// RemoteAttachments POST parameter
		//
		// Remote files to attach to the email
		RemoteAttachments []string
	}

	NotificationMentionNotify struct {
		// NamespaceID POST parameter
		//
		// Namespace ID
		NamespaceID uint64 `json:",string"`

		// PageID POST parameter
		//
		// Page holding the Comments block
		PageID uint64 `json:",string"`

		// BlockID POST parameter
		//
		// Comments block ID
		BlockID uint64 `json:",string"`

		// RecordID POST parameter
		//
		// Comment record ID
		RecordID uint64 `json:",string"`
	}

	NotificationMentionUsers struct {
		// NamespaceID GET parameter
		//
		// Namespace ID
		NamespaceID uint64 `json:",string"`

		// PageID GET parameter
		//
		// Page holding the Comments block
		PageID uint64 `json:",string"`

		// BlockID GET parameter
		//
		// Comments block ID
		BlockID uint64 `json:",string"`

		// ReferenceID GET parameter
		//
		// Record the comments belong to
		ReferenceID uint64 `json:",string"`

		// Query GET parameter
		//
		// Search by name, handle or email
		Query string
	}
)

// NewNotificationEmailSend request
func NewNotificationEmailSend() *NotificationEmailSend {
	return &NotificationEmailSend{}
}

// Auditable returns all auditable/loggable parameters
func (r NotificationEmailSend) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"to":                r.To,
		"cc":                r.Cc,
		"replyTo":           r.ReplyTo,
		"subject":           r.Subject,
		"content":           r.Content,
		"remoteAttachments": r.RemoteAttachments,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NotificationEmailSend) GetTo() []string {
	return r.To
}

// Auditable returns all auditable/loggable parameters
func (r NotificationEmailSend) GetCc() []string {
	return r.Cc
}

// Auditable returns all auditable/loggable parameters
func (r NotificationEmailSend) GetReplyTo() string {
	return r.ReplyTo
}

// Auditable returns all auditable/loggable parameters
func (r NotificationEmailSend) GetSubject() string {
	return r.Subject
}

// Auditable returns all auditable/loggable parameters
func (r NotificationEmailSend) GetContent() sqlxTypes.JSONText {
	return r.Content
}

// Auditable returns all auditable/loggable parameters
func (r NotificationEmailSend) GetRemoteAttachments() []string {
	return r.RemoteAttachments
}

// Fill processes request and fills internal variables
func (r *NotificationEmailSend) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["replyTo"]; ok && len(val) > 0 {
				r.ReplyTo, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["subject"]; ok && len(val) > 0 {
				r.Subject, err = val[0], nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["content"]; ok && len(val) > 0 {
				r.Content, err = payload.ParseJSONTextWithErr(val[0])
				if err != nil {
					return err
				}
			}

		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		//if val, ok := req.Form["to[]"]; ok && len(val) > 0  {
		//    r.To, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		//if val, ok := req.Form["cc[]"]; ok && len(val) > 0  {
		//    r.Cc, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}

		if val, ok := req.Form["replyTo"]; ok && len(val) > 0 {
			r.ReplyTo, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["subject"]; ok && len(val) > 0 {
			r.Subject, err = val[0], nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["content"]; ok && len(val) > 0 {
			r.Content, err = payload.ParseJSONTextWithErr(val[0])
			if err != nil {
				return err
			}
		}

		//if val, ok := req.Form["remoteAttachments[]"]; ok && len(val) > 0  {
		//    r.RemoteAttachments, err = val, nil
		//    if err != nil {
		//        return err
		//    }
		//}
	}

	return err
}

// NewNotificationMentionNotify request
func NewNotificationMentionNotify() *NotificationMentionNotify {
	return &NotificationMentionNotify{}
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionNotify) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID": r.NamespaceID,
		"pageID":      r.PageID,
		"blockID":     r.BlockID,
		"recordID":    r.RecordID,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionNotify) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionNotify) GetPageID() uint64 {
	return r.PageID
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionNotify) GetBlockID() uint64 {
	return r.BlockID
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionNotify) GetRecordID() uint64 {
	return r.RecordID
}

// Fill processes request and fills internal variables
func (r *NotificationMentionNotify) Fill(req *http.Request) (err error) {

	if strings.HasPrefix(strings.ToLower(req.Header.Get("content-type")), "application/json") {
		err = json.NewDecoder(req.Body).Decode(r)

		switch {
		case err == io.EOF:
			err = nil
		case err != nil:
			return fmt.Errorf("error parsing http request body: %w", err)
		}
	}

	{
		// Caching 32MB to memory, the rest to disk
		if err = req.ParseMultipartForm(32 << 20); err != nil && err != http.ErrNotMultipart {
			return err
		} else if err == nil {
			// Multipart params

			if val, ok := req.MultipartForm.Value["namespaceID"]; ok && len(val) > 0 {
				r.NamespaceID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["pageID"]; ok && len(val) > 0 {
				r.PageID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["blockID"]; ok && len(val) > 0 {
				r.BlockID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}

			if val, ok := req.MultipartForm.Value["recordID"]; ok && len(val) > 0 {
				r.RecordID, err = payload.ParseUint64(val[0]), nil
				if err != nil {
					return err
				}
			}
		}
	}

	{
		if err = req.ParseForm(); err != nil {
			return err
		}

		// POST params

		if val, ok := req.Form["namespaceID"]; ok && len(val) > 0 {
			r.NamespaceID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["pageID"]; ok && len(val) > 0 {
			r.PageID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["blockID"]; ok && len(val) > 0 {
			r.BlockID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}

		if val, ok := req.Form["recordID"]; ok && len(val) > 0 {
			r.RecordID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
	}

	return err
}

// NewNotificationMentionUsers request
func NewNotificationMentionUsers() *NotificationMentionUsers {
	return &NotificationMentionUsers{}
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionUsers) Auditable() map[string]interface{} {
	return map[string]interface{}{
		"namespaceID": r.NamespaceID,
		"pageID":      r.PageID,
		"blockID":     r.BlockID,
		"referenceID": r.ReferenceID,
		"query":       r.Query,
	}
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionUsers) GetNamespaceID() uint64 {
	return r.NamespaceID
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionUsers) GetPageID() uint64 {
	return r.PageID
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionUsers) GetBlockID() uint64 {
	return r.BlockID
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionUsers) GetReferenceID() uint64 {
	return r.ReferenceID
}

// Auditable returns all auditable/loggable parameters
func (r NotificationMentionUsers) GetQuery() string {
	return r.Query
}

// Fill processes request and fills internal variables
func (r *NotificationMentionUsers) Fill(req *http.Request) (err error) {

	{
		// GET params
		tmp := req.URL.Query()

		if val, ok := tmp["namespaceID"]; ok && len(val) > 0 {
			r.NamespaceID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["pageID"]; ok && len(val) > 0 {
			r.PageID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["blockID"]; ok && len(val) > 0 {
			r.BlockID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["referenceID"]; ok && len(val) > 0 {
			r.ReferenceID, err = payload.ParseUint64(val[0]), nil
			if err != nil {
				return err
			}
		}
		if val, ok := tmp["query"]; ok && len(val) > 0 {
			r.Query, err = val[0], nil
			if err != nil {
				return err
			}
		}
	}

	return err
}
