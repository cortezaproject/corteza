package service

import (
	"bytes"
	"context"
	"fmt"
	"github.com/crusttech/human/server/pkg/actionlog"
	intAuth "github.com/crusttech/human/server/pkg/auth"
	files "github.com/crusttech/human/server/pkg/objstore"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/disintegration/imaging"
	"github.com/edwvee/exiffix"
	"go.uber.org/zap"
	"image"
	"image/gif"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	attachmentPreviewMaxWidth  = 320
	attachmentPreviewMaxHeight = 180
	// A picture in a conversation is drawn up to 320 × 240 on screens that
	// pack three pixels into one.
	chatPreviewMaxWidth  = 960
	chatPreviewMaxHeight = 720
	avatarWidth          = 300
	avatarHeight         = 300
)

type (
	attachment struct {
		actionlog actionlog.Recorder
		files     files.Store
		ac        attachmentAccessController
		store     store.Storer
		opt       options.AttachmentOpt
		logger    *zap.Logger
	}

	attachmentAccessController interface {
		CanManageSettings(context.Context) bool
		CanCreateApplication(context.Context) bool
	}

	AttachmentService interface {
		FindByID(ctx context.Context, ID uint64) (*types.Attachment, error)
		Find(ctx context.Context, filter types.AttachmentFilter) (types.AttachmentSet, types.AttachmentFilter, error)
		CreateSettingsAttachment(ctx context.Context, name string, size int64, fh io.ReadSeeker, labels map[string]string) (*types.Attachment, error)
		CreateApplicationAttachment(ctx context.Context, name string, size int64, fh io.ReadSeeker, labels map[string]string) (*types.Attachment, error)
		CreateAutomationAttachment(ctx context.Context, name string, size int64, fh io.ReadSeeker, labels map[string]string) (*types.Attachment, error)
		CreateChatbotAttachment(ctx context.Context, chatbotID uint64, name string, size int64, fh io.ReadSeeker) (*types.Attachment, error)
		CreateAuthAttachment(ctx context.Context, name string, size int64, fh io.ReadSeeker, labels map[string]string) (*types.Attachment, error)
		CreateKnowledgeAttachment(ctx context.Context, knowledgeBaseID uint64, name string, size int64, fh io.ReadSeeker) (*types.Attachment, error)
		OpenOriginal(att *types.Attachment) (io.ReadSeekCloser, error)
		OpenPreview(att *types.Attachment) (io.ReadSeekCloser, error)
		DeleteByID(ctx context.Context, ID uint64) error
	}
)

func Attachment(store files.Store, opt options.AttachmentOpt, log *zap.Logger) *attachment {
	return &attachment{
		files:     store,
		actionlog: DefaultActionlog,
		ac:        DefaultAccessControl,
		store:     DefaultStore,
		opt:       opt,
		logger:    log.Named("attachment"),
	}
}

func (svc attachment) FindByID(ctx context.Context, ID uint64) (att *types.Attachment, err error) {
	var (
		aaProps = &attachmentActionProps{attachment: &types.Attachment{ID: ID}}
	)

	err = func() (err error) {
		if ID == 0 {
			return AttachmentErrInvalidID()
		}

		if att, err = store.LookupAttachmentByID(ctx, svc.store, ID); err != nil {
			return err
		}

		aaProps.setAttachment(att)
		return nil
	}()

	return att, svc.recordAction(ctx, aaProps, AttachmentActionLookup, err)
}

func (svc attachment) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		att     *types.Attachment
		aaProps = &attachmentActionProps{attachment: &types.Attachment{ID: ID}}
	)

	err = func() (err error) {
		if ID == 0 {
			return AttachmentErrInvalidID()
		}

		if att, err = store.LookupAttachmentByID(ctx, svc.store, ID); err != nil {
			return err
		}

		att.DeletedAt = now()
		aaProps.setAttachment(att)

		return store.UpdateAttachment(ctx, svc.store, att)
	}()

	return svc.recordAction(ctx, aaProps, AttachmentActionDelete, err)
}

func (svc attachment) Find(ctx context.Context, filter types.AttachmentFilter) (aa types.AttachmentSet, f types.AttachmentFilter, err error) {
	var (
		aaProps = &attachmentActionProps{filter: &filter}
	)

	err = func() (err error) {
		aa, f, err = store.SearchAttachments(ctx, svc.store, filter)
		return err
	}()

	return aa, f, svc.recordAction(ctx, aaProps, AttachmentActionSearch, err)
}

func (svc attachment) OpenOriginal(att *types.Attachment) (io.ReadSeekCloser, error) {
	if len(att.Url) == 0 {
		return nil, nil
	}

	return files.OpenWritten(svc.files, att.Url, att.CreatedAt)
}

func (svc attachment) OpenPreview(att *types.Attachment) (io.ReadSeekCloser, error) {
	if len(att.PreviewUrl) == 0 {
		return nil, nil
	}

	return files.OpenWritten(svc.files, att.PreviewUrl, att.CreatedAt)
}

func (svc attachment) CreateSettingsAttachment(ctx context.Context, name string, size int64, fh io.ReadSeeker, labels map[string]string) (att *types.Attachment, err error) {
	var (
		aaProps       = &attachmentActionProps{}
		currentUserID = intAuth.GetIdentityFromContext(ctx).Identity()
	)

	err = func() (err error) {
		if !svc.ac.CanManageSettings(ctx) {
			return AttachmentErrNotAllowedToCreate()
		}

		att = &types.Attachment{
			OwnerID: currentUserID,
			Name:    strings.TrimSpace(name),
			Kind:    types.AttachmentKindSettings,
		}

		aaProps.setAttachment(att)

		if labels != nil {
			att.Meta.Labels = labels
		}

		if err = svc.create(ctx, name, size, fh, att); err != nil {
			return err
		}

		return err
	}()

	return att, svc.recordAction(ctx, aaProps, AttachmentActionCreate, err)
}

func (svc attachment) CreateAutomationAttachment(ctx context.Context, name string, size int64, fh io.ReadSeeker, labels map[string]string) (att *types.Attachment, err error) {
	var (
		aaProps       = &attachmentActionProps{}
		currentUserID = intAuth.GetIdentityFromContext(ctx).Identity()
	)

	err = func() (err error) {
		if currentUserID == 0 {
			return AttachmentErrNotAllowedToCreate()
		}

		att = &types.Attachment{
			OwnerID: currentUserID,
			Name:    strings.TrimSpace(name),
			Kind:    types.AttachmentKindAutomation,
		}

		aaProps.setAttachment(att)

		if labels != nil {
			att.Meta.Labels = labels
		}

		if err = svc.create(ctx, name, size, fh, att); err != nil {
			return err
		}

		return err
	}()

	return att, svc.recordAction(ctx, aaProps, AttachmentActionCreate, err)
}

func (svc attachment) CreateApplicationAttachment(ctx context.Context, name string, size int64, fh io.ReadSeeker, labels map[string]string) (att *types.Attachment, err error) {
	var (
		aaProps       = &attachmentActionProps{}
		currentUserID = intAuth.GetIdentityFromContext(ctx).Identity()
	)

	err = func() (err error) {
		att = &types.Attachment{
			OwnerID: currentUserID,
			Name:    strings.TrimSpace(name),
			Kind:    types.AttachmentKindSettings,
		}

		aaProps.setAttachment(att)

		if !svc.ac.CanCreateApplication(ctx) {
			return AttachmentErrNotAllowedToCreate()
		}

		if labels != nil {
			att.Meta.Labels = labels
		}

		if err = svc.create(ctx, name, size, fh, att); err != nil {
			return err
		}

		return err
	}()

	return att, svc.recordAction(ctx, aaProps, AttachmentActionCreate, err)
}

func (svc attachment) CreateChatbotAttachment(ctx context.Context, chatbotID uint64, name string, size int64, fh io.ReadSeeker) (att *types.Attachment, err error) {
	var (
		aaProps       = &attachmentActionProps{}
		currentUserID = intAuth.GetIdentityFromContext(ctx).Identity()
	)

	ext := strings.ToLower(filepath.Ext(name))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" && ext != ".svg" && ext != ".webp" {
		return nil, AttachmentErrNotAllowedToCreate()
	}

	err = func() (err error) {
		cb, err := store.LookupChatbotByID(ctx, svc.store, chatbotID)
		if err != nil {
			return err
		}

		if err = guardProjectWritable(ctx, svc.store, cb.ProjectID); err != nil {
			return err
		}

		att = &types.Attachment{
			OwnerID: currentUserID,
			Name:    strings.TrimSpace(name),
			Kind:    types.AttachmentKindChatbot,
		}
		att.Meta.Labels = map[string]string{
			"chatbotID": strconv.FormatUint(chatbotID, 10),
		}

		aaProps.setAttachment(att)

		if err = svc.create(ctx, name, size, fh, att); err != nil {
			return err
		}

		return err
	}()

	return att, svc.recordAction(ctx, aaProps, AttachmentActionCreate, err)
}

// CreateKnowledgeAttachment stores a file added to a knowledge base. Whether
// the caller may change that knowledge base is checked by the caller of this
// method, before the file is stored.
func (svc attachment) CreateKnowledgeAttachment(ctx context.Context, knowledgeBaseID uint64, name string, size int64, fh io.ReadSeeker) (att *types.Attachment, err error) {
	var (
		aaProps       = &attachmentActionProps{}
		currentUserID = intAuth.GetIdentityFromContext(ctx).Identity()
	)

	err = func() (err error) {
		if currentUserID == 0 {
			return AttachmentErrNotAllowedToCreate()
		}

		att = &types.Attachment{
			OwnerID: currentUserID,
			Name:    strings.TrimSpace(name),
			Kind:    types.AttachmentKindKnowledge,
		}
		att.Meta.Labels = map[string]string{
			"knowledgeBaseID": strconv.FormatUint(knowledgeBaseID, 10),
		}

		aaProps.setAttachment(att)
		return svc.create(ctx, name, size, fh, att)
	}()

	return att, svc.recordAction(ctx, aaProps, AttachmentActionCreate, err)
}

// CreateAiConversationAttachment stores a file the caller sends an agent,
// owned by the caller. That the caller may run the agent and that it takes
// files is checked by the caller of this method, before the file is stored.
func (svc attachment) CreateAiConversationAttachment(ctx context.Context, tenantID uint64, labels map[string]string, name string, size int64, fh io.ReadSeeker) (att *types.Attachment, err error) {
	var (
		aaProps       = &attachmentActionProps{}
		currentUserID = intAuth.GetIdentityFromContext(ctx).Identity()
	)

	err = func() (err error) {
		if currentUserID == 0 {
			return AttachmentErrNotAllowedToCreate()
		}

		att = &types.Attachment{
			TenantID: tenantID,
			OwnerID:  currentUserID,
			Name:     strings.TrimSpace(name),
			Kind:     types.AttachmentKindAiConversation,
		}
		att.Meta.Labels = labels

		aaProps.setAttachment(att)
		return svc.create(ctx, name, size, fh, att)
	}()

	return att, svc.recordAction(ctx, aaProps, AttachmentActionCreate, err)
}

func (svc attachment) CreateAuthAttachment(ctx context.Context, name string, size int64, fh io.ReadSeeker, labels map[string]string) (att *types.Attachment, err error) {
	var (
		aaProps       = &attachmentActionProps{}
		currentUserID = intAuth.GetIdentityFromContext(ctx).Identity()
	)

	// check the file type
	ext := filepath.Ext(name)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return nil, AttachmentErrInvalidAvatarFileType()
	}

	//check the file size
	if size > svc.opt.AvatarMaxFileSize {
		return nil, AttachmentErrInvalidAvatarFileSize()
	}

	err = func() (err error) {
		att = &types.Attachment{
			OwnerID: currentUserID,
			Name:    strings.TrimSpace(name),
			Kind:    types.AttachmentKindAvatar,
		}

		aaProps.setAttachment(att)

		if labels != nil {
			att.Meta.Labels = labels
		}

		if err = svc.create(ctx, name, size, fh, att); err != nil {
			return err
		}

		return err
	}()

	return att, svc.recordAction(ctx, aaProps, AttachmentActionCreate, err)
}

func (svc attachment) create(ctx context.Context, name string, size int64, fh io.ReadSeeker, att *types.Attachment) (err error) {
	var (
		avatar  image.Image
		aaProps = &attachmentActionProps{}
	)

	att.ID = nextID()
	att.CreatedAt = *now()

	if svc.files == nil {
		return fmt.Errorf("cannot create attachment: store handler not set")
	}

	if size == 0 {
		return AttachmentErrNotAllowedToCreateEmptyAttachment(aaProps)
	}

	aaProps.setName(name)
	aaProps.setSize(size)

	// Extract extension but make sure path.Ext is not confused by any leading/trailing dots
	att.Meta.Original.Extension = strings.Trim(path.Ext(strings.Trim(name, ".")), ".")

	att.Meta.Original.Size = size
	if att.Meta.Original.Mimetype, err = svc.extractMimetype(fh); err != nil {
		return AttachmentErrFailedToExtractMimeType(aaProps).Wrap(err)
	}

	att.Url = svc.files.Original(att.ID, att.Meta.Original.Extension)
	aaProps.setUrl(att.Url)

	// process avatar
	if att.Kind == types.AttachmentKindAvatar {
		if IsTIFF(fh) {
			return fmt.Errorf("a TIFF image cannot be used as an avatar; use a PNG or JPEG image")
		}
		if avatar, err = imaging.Decode(fh); err != nil {
			return fmt.Errorf("could not decode original avatar: %w", err)
		}

		avatar = imaging.Resize(avatar, avatarWidth, avatarHeight, imaging.Lanczos)

		var buf = &bytes.Buffer{}
		if err = imaging.Encode(buf, avatar, imaging.JPEG); err != nil {
			return
		}

		if err = svc.files.Save(att.Url, buf); err != nil {
			return AttachmentErrFailedToStoreFile(aaProps).Wrap(err)
		}

		if err = store.CreateAttachment(ctx, svc.store, att); err != nil {
			return
		}

		return nil
	}

	if err = svc.files.Save(att.Url, fh); err != nil {
		return AttachmentErrFailedToStoreFile(aaProps).Wrap(err)
	}

	// Process image: extract width, height, make preview
	err = svc.processImage(fh, att)
	if err != nil && att.Kind == types.AttachmentKindChat {
		// a chat file the server cannot read as a picture is sent as a file
		att.Meta.Original.Image, att.Meta.Preview, att.PreviewUrl, err = nil, nil, "", nil
	}
	if err != nil {
		return AttachmentErrFailedToProcessImage(aaProps).Wrap(err)
	}

	if err = store.CreateAttachment(ctx, svc.store, att); err != nil {
		return
	}

	return nil
}

func (svc attachment) extractMimetype(file io.ReadSeeker) (mimetype string, err error) {
	if _, err = file.Seek(0, 0); err != nil {
		return
	}

	// Make sure we rewind when we're done
	defer file.Seek(0, 0)

	// http.DetectContentType reads at most 512 bytes; it is given only those
	// the file has, as padding zeros would read as binary
	var buf = make([]byte, 512)
	n, err := io.ReadFull(file, buf)
	if n == 0 {
		return "", err
	}

	return http.DetectContentType(buf[:n]), nil
}

func (svc attachment) processImage(original io.ReadSeeker, att *types.Attachment) (err error) {
	if !strings.HasPrefix(att.Meta.Original.Mimetype, "image/") || att.Meta.Original.Mimetype == "image/x-icon" {
		// Only supporting previews from images (for now)
		return
	}

	if IsTIFF(original) {
		return
	}

	var (
		preview       image.Image
		opts          []imaging.EncodeOption
		format        imaging.Format
		previewFormat imaging.Format
		animated      bool
		f2m           = map[imaging.Format]string{
			imaging.JPEG: "image/jpeg",
			imaging.GIF:  "image/gif",
		}

		f2e = map[imaging.Format]string{
			imaging.JPEG: "jpg",
			imaging.GIF:  "gif",
		}
	)

	if _, err = original.Seek(0, 0); err != nil {
		return
	}

	if format, err = imaging.FormatFromExtension(att.Meta.Original.Extension); err != nil {
		return fmt.Errorf("could not get format from extension '%s': %w", att.Meta.Original.Extension, err)
	}

	previewFormat = format

	if imaging.JPEG == format {
		// Rotate image if needed
		// if preview, _, err = exiffix.Decode(original); err != nil {
		// 	return fmt.Errorf("Could not decode EXIF from JPEG", err)
		// }
		preview, _, _ = exiffix.Decode(original)
	}

	if imaging.GIF == format {
		// Decode all and check loops & delay to determine if GIF is animated or not
		if cfg, err := gif.DecodeAll(original); err == nil {
			animated = cfg.LoopCount > 0 || len(cfg.Delay) > 1

			// Use first image for the preview
			preview = cfg.Image[0]
		} else {
			return fmt.Errorf("could not decode gif config: %w", err)
		}

	} else {
		// Use GIF preview for GIFs and JPEG for everything else!
		previewFormat = imaging.JPEG

		// Store with a bit lower quality
		opts = append(opts, imaging.JPEGQuality(85))
	}

	// In case of JPEG we decode the image and rotate it beforehand
	// other cases are handled here
	if preview == nil {
		if preview, err = imaging.Decode(original); err != nil {
			return fmt.Errorf("could not decode original image: %w", err)
		}
	}

	var width, height = preview.Bounds().Max.X, preview.Bounds().Max.Y
	att.SetOriginalImageMeta(width, height, animated)

	if att.Kind == types.AttachmentKindChat {
		if width > chatPreviewMaxWidth || height > chatPreviewMaxHeight {
			preview = imaging.Fit(preview, chatPreviewMaxWidth, chatPreviewMaxHeight, imaging.Lanczos)
		}
	} else if width > attachmentPreviewMaxWidth && width > height {
		// Landscape does not fit
		preview = imaging.Resize(preview, attachmentPreviewMaxWidth, 0, imaging.Lanczos)
	} else if height > attachmentPreviewMaxHeight {
		// Height does not fit
		preview = imaging.Resize(preview, 0, attachmentPreviewMaxHeight, imaging.Lanczos)
	}

	// Get dimensions from the preview
	width, height = preview.Bounds().Max.X, preview.Bounds().Max.Y

	var buf = &bytes.Buffer{}
	if err = imaging.Encode(buf, preview, previewFormat, opts...); err != nil {
		return
	}

	meta := att.SetPreviewImageMeta(width, height, false)
	meta.Size = int64(buf.Len())
	meta.Mimetype = f2m[previewFormat]
	meta.Extension = f2e[previewFormat]

	// Can and how we make a preview of this attachment?
	att.PreviewUrl = svc.files.Preview(att.ID, meta.Extension)

	return svc.files.Save(att.PreviewUrl, buf)
}
