package service

import (
	"bytes"
	"context"
	"io"

	systemService "github.com/crusttech/human/server/system/service"
)

// automationAttachmentCreator turns content into a standalone compose attachment
// for the Create Attachment automation steps. Compose attachments are readable
// from both the email steps (cross-store opener) and the record steps, so one
// attachment works everywhere.
type automationAttachmentCreator struct {
	compose AttachmentService
	system  systemService.AttachmentService
}

// CreateAutomation stores raw content as a standalone compose attachment, for
// the Create Attachment from Step function.
func (c automationAttachmentCreator) CreateAutomation(ctx context.Context, name string, size int64, fh io.ReadSeeker) (uint64, error) {
	att, err := c.compose.CreateAutomationAttachment(ctx, name, size, fh)
	if err != nil {
		return 0, err
	}

	return att.ID, nil
}

// AdoptUpload copies a just-uploaded system attachment into the compose store,
// for the Create Attachment from Upload function — the browse widget uploads
// through the system endpoint, but the step must output a compose attachment.
func (c automationAttachmentCreator) AdoptUpload(ctx context.Context, systemAttachmentID uint64) (uint64, error) {
	src, err := c.system.FindByID(ctx, systemAttachmentID)
	if err != nil {
		return 0, err
	}

	rc, err := c.system.OpenOriginal(src)
	if err != nil {
		return 0, err
	}
	defer rc.Close()

	content, err := io.ReadAll(rc)
	if err != nil {
		return 0, err
	}

	return c.CreateAutomation(ctx, src.Name, int64(len(content)), bytes.NewReader(content))
}
