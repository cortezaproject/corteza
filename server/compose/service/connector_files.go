package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
)

type (
	// connectorFileStore keeps a connector operation's received files as
	// standalone compose attachments, the ones Create Attachment from Step
	// makes, and opens the compose or system attachments an operation sends.
	connectorFileStore struct {
		compose AttachmentService
		system  systemService.AttachmentService
		types   interface{ Type(ref string) expr.Type }
	}
)

// connectorFileListMax is the most files one input may name.
const connectorFileListMax = 50

func (s connectorFileStore) Save(ctx context.Context, f systemService.ConnectorFile) (expr.TypedValue, error) {
	att, err := s.compose.CreateAutomationAttachment(ctx, f.Name, int64(len(f.Content)), bytes.NewReader(f.Content))
	if err != nil {
		return nil, err
	}
	return s.types.Type("Attachment").Cast(att)
}

func (s connectorFileStore) Open(ctx context.Context, v any) (out []systemService.ConnectorFile, err error) {
	var add func(v any) error
	add = func(v any) error {
		if len(out) > connectorFileListMax {
			return fmt.Errorf("more than %d files", connectorFileListMax)
		}
		switch v := v.(type) {
		case nil:
			return nil
		case expr.TypedValue:
			return add(v.Get())
		case []expr.TypedValue:
			for _, item := range v {
				if err := add(item); err != nil {
					return err
				}
			}
			return nil
		case []any:
			for _, item := range v {
				if err := add(item); err != nil {
					return err
				}
			}
			return nil
		case *types.Attachment:
			f, err := s.openCompose(v)
			if err != nil {
				return err
			}
			out = append(out, f)
			return nil
		case *systemTypes.Attachment:
			f, err := s.openSystem(v)
			if err != nil {
				return err
			}
			out = append(out, f)
			return nil
		case string:
			for _, part := range strings.Split(v, ",") {
				if part = strings.TrimSpace(part); part == "" {
					continue
				}
				id := cast.ToUint64(part)
				if id == 0 {
					return fmt.Errorf("%q is not a file", part)
				}
				if err := add(id); err != nil {
					return err
				}
			}
			return nil
		}

		id, cerr := cast.ToUint64E(v)
		if cerr != nil || id == 0 {
			return fmt.Errorf("%T is not a file", v)
		}
		f, err := s.openID(ctx, id)
		if err != nil {
			return err
		}
		out = append(out, f)
		return nil
	}

	return out, add(v)
}

// openID opens an attachment by ID: a compose one (what Create Attachment
// outputs), else a system one (what the Attach Files field uploads).
func (s connectorFileStore) openID(ctx context.Context, id uint64) (systemService.ConnectorFile, error) {
	if att, err := s.compose.FindByID(ctx, 0, id); err == nil && att != nil {
		return s.openCompose(att)
	}
	att, err := s.system.FindByID(ctx, id)
	if err != nil {
		return systemService.ConnectorFile{}, fmt.Errorf("file %d: %w", id, err)
	}
	return s.openSystem(att)
}

func (s connectorFileStore) openCompose(att *types.Attachment) (systemService.ConnectorFile, error) {
	rc, err := s.compose.OpenOriginal(att)
	if err != nil {
		return systemService.ConnectorFile{}, err
	}
	return readConnectorFile(rc, att.Name, att.Meta.Original.Mimetype)
}

func (s connectorFileStore) openSystem(att *systemTypes.Attachment) (systemService.ConnectorFile, error) {
	rc, err := s.system.OpenOriginal(att)
	if err != nil {
		return systemService.ConnectorFile{}, err
	}
	return readConnectorFile(rc, att.Name, att.Meta.Original.Mimetype)
}

func readConnectorFile(rc io.ReadCloser, name, mimeType string) (systemService.ConnectorFile, error) {
	defer rc.Close()
	content, err := io.ReadAll(rc)
	if err != nil {
		return systemService.ConnectorFile{}, err
	}
	return systemService.ConnectorFile{Name: name, MimeType: mimeType, Content: content}, nil
}
