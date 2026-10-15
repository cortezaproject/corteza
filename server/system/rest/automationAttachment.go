package rest

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
)

type (
	AutomationAttachment struct {
		attachment service.AttachmentService
	}
)

func (AutomationAttachment) New() *AutomationAttachment {
	return &AutomationAttachment{
		attachment: service.DefaultAttachment,
	}
}

// Upload stores a file so an automation step (e.g. Send Email) can attach it by
// ID at execution time.
func (ctrl *AutomationAttachment) Upload(ctx context.Context, r *request.AutomationAttachmentUpload) (interface{}, error) {
	if r.Upload == nil {
		return nil, fmt.Errorf("no file uploaded")
	}

	file, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	a, err := ctrl.attachment.CreateAutomationAttachment(
		ctx,
		r.Upload.Filename,
		r.Upload.Size,
		file,
		nil,
	)
	if err != nil {
		return nil, err
	}

	return makeAttachmentPayload(ctx, a, err)
}