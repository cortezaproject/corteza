package service

import (
	"context"
	"io"

	systemService "github.com/crusttech/human/server/system/service"
)

// composeEmailAttachmentOpener resolves an email attachment by ID across both
// stores: compose attachments first (what Create Attachment outputs), then
// system attachments (files uploaded straight into Send Email). It is injected
// into the base and system automation packages from compose boot.
type composeEmailAttachmentOpener struct {
	compose AttachmentService
	system  systemService.AttachmentService
}

func (o composeEmailAttachmentOpener) OpenAttachment(ctx context.Context, id uint64) (io.Reader, string, error) {
	if att, err := o.compose.FindByID(ctx, 0, id); err == nil && att != nil {
		if rc, oerr := o.compose.OpenOriginal(att); oerr == nil && rc != nil {
			return rc, att.Name, nil
		}
	}

	att, err := o.system.FindByID(ctx, id)
	if err != nil {
		return nil, "", err
	}

	rc, err := o.system.OpenOriginal(att)
	if err != nil {
		return nil, "", err
	}

	return rc, att.Name, nil
}
