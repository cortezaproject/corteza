package automation

import (
	"context"
	"io"
)

// AttachmentOpener resolves an uploaded attachment to its content. A higher
// layer (system) injects an implementation at boot, so this base package never
// imports the attachment service — the same pattern pkg/mail uses for its SMTP
// dialer.
type AttachmentOpener interface {
	OpenAttachment(ctx context.Context, id uint64) (content io.Reader, name string, err error)
}

var attachmentOpener AttachmentOpener

// SetAttachmentOpener wires the reader that email steps use to attach uploaded
// files by ID.
func SetAttachmentOpener(o AttachmentOpener) { attachmentOpener = o }
