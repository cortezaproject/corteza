package service

import (
	"context"
	"io"
)

// emailAttachmentOpener resolves an uploaded attachment to its content for the
// email automation steps, backed by the system attachment service. It is
// injected into the base automation package at boot.
type emailAttachmentOpener struct {
	svc AttachmentService
}

func (o emailAttachmentOpener) OpenAttachment(ctx context.Context, id uint64) (io.Reader, string, error) {
	att, err := o.svc.FindByID(ctx, id)
	if err != nil {
		return nil, "", err
	}

	rc, err := o.svc.OpenOriginal(att)
	if err != nil {
		return nil, "", err
	}

	return rc, att.Name, nil
}
