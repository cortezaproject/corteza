package rest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	attachmentPayload struct {
		*types.Attachment
	}

	attachmentSetPayload struct {
		Filter types.AttachmentFilter `json:"filter"`
		Set    []*attachmentPayload   `json:"set"`
	}

	Attachment struct {
		attachment service.AttachmentService
		ac         attachmentAccessController
	}

	attachmentAccessController interface {
		CanManageSettings(context.Context) bool
		CanUpdateUser(context.Context, *types.User) bool
		CanReadKnowledgeBase(context.Context, *types.KnowledgeBase) bool
		CanReadChatbot(context.Context, *types.Chatbot) bool
	}
)

func (Attachment) New() *Attachment {
	return &Attachment{
		attachment: service.DefaultAttachment,
		ac:         service.DefaultAccessControl,
	}
}

func (ctrl Attachment) Read(ctx context.Context, r *request.AttachmentRead) (interface{}, error) {
	if !auth.GetIdentityFromContext(ctx).Valid() {
		return nil, fmt.Errorf("Unauthorized")
	}

	a, err := ctrl.attachment.FindByID(ctx, r.AttachmentID)
	if err == nil && (types.AttachmentServedByItsOwner(a.Kind) || !ctrl.canRead(ctx, a)) {
		return nil, service.AttachmentErrNotFound()
	}
	return makeAttachmentPayload(ctx, a, err)
}

// canRead checks if current user may have the attachment and its signed URL
//
// Settings images and avatars are public. A knowledge file goes with read on
// its knowledge base and a chatbot file with read on its chatbot; a file a
// workflow made belongs to the user it was made as. Whoever manages settings
// reads every file
func (ctrl Attachment) canRead(ctx context.Context, a *types.Attachment) bool {
	switch a.Kind {
	case types.AttachmentKindSettings, types.AttachmentKindAvatar, types.AttachmentKindAvatarInitials:
		return true
	}

	if ctrl.ac.CanManageSettings(ctx) {
		return true
	}

	switch a.Kind {
	case types.AttachmentKindKnowledge:
		kb, err := store.LookupKnowledgeBaseByID(ctx, service.DefaultStore, labelID(a, "knowledgeBaseID"))
		return err == nil && ctrl.ac.CanReadKnowledgeBase(ctx, kb)

	case types.AttachmentKindChatbot:
		cb, err := store.LookupChatbotByID(ctx, service.DefaultStore, labelID(a, "chatbotID"))
		return err == nil && ctrl.ac.CanReadChatbot(ctx, cb)
	}

	return a.OwnerID != 0 && a.OwnerID == auth.GetIdentityFromContext(ctx).Identity()
}

func labelID(a *types.Attachment, key string) uint64 {
	id, _ := strconv.ParseUint(a.Meta.Labels[key], 10, 64)
	return id
}

func (ctrl Attachment) Delete(ctx context.Context, r *request.AttachmentDelete) (interface{}, error) {
	if !auth.GetIdentityFromContext(ctx).Valid() {
		return nil, fmt.Errorf("Unauthorized")
	}

	a, err := ctrl.attachment.FindByID(ctx, r.AttachmentID)
	if err != nil {
		return nil, err
	} else if a.Kind != r.Kind || types.AttachmentServedByItsOwner(a.Kind) {
		return nil, service.AttachmentErrNotFound()
	}

	if !ctrl.canDelete(ctx, a) {
		return nil, service.AttachmentErrNotAllowedToDelete()
	}

	return api.OK(), ctrl.attachment.DeleteByID(ctx, r.AttachmentID)
}

// canDelete checks if current user can remove the attachment
//
// Avatars can be removed by their owner and by users that can update the owner,
// everything else belongs to settings
func (ctrl Attachment) canDelete(ctx context.Context, a *types.Attachment) bool {
	switch a.Kind {
	case types.AttachmentKindAvatar, types.AttachmentKindAvatarInitials:
		if a.OwnerID == auth.GetIdentityFromContext(ctx).Identity() {
			return true
		}

		return ctrl.ac.CanUpdateUser(ctx, &types.User{ID: a.OwnerID})
	}

	return ctrl.ac.CanManageSettings(ctx)
}

func (ctrl Attachment) Original(ctx context.Context, r *request.AttachmentOriginal) (interface{}, error) {
	att, err := ctrl.findForServing(ctx, r.Kind, r.AttachmentID)
	if err != nil {
		return notFound, nil
	}

	if err = ctrl.isAccessible(att, r.UserID, r.Sign); err != nil {
		return nil, err
	}

	return ctrl.serve(att, false, r.Download)
}

func (ctrl Attachment) Preview(ctx context.Context, r *request.AttachmentPreview) (interface{}, error) {
	att, err := ctrl.findForServing(ctx, r.Kind, r.AttachmentID)
	if err != nil {
		return notFound, nil
	}

	if err = ctrl.isAccessible(att, r.UserID, r.Sign); err != nil {
		return nil, err
	}

	return ctrl.serve(att, true, false)
}

// notFound answers a missing attachment, or one asked for under another kind.
var notFound = func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotFound)
}

// findForServing loads the attachment the URL names, provided it is of the
// kind the URL says; avatar and avatar-initials are one kind here, since an
// initials avatar is requested under the avatar path. A chat or conversation
// file is served only through its room or conversation, never here.
func (ctrl Attachment) findForServing(ctx context.Context, kind string, attachmentID uint64) (*types.Attachment, error) {
	att, err := ctrl.attachment.FindByID(ctx, attachmentID)
	if err != nil {
		return nil, err
	}

	if types.AttachmentServedByItsOwner(att.Kind) || servingKind(att.Kind) != servingKind(kind) {
		return nil, service.AttachmentErrNotFound()
	}

	return att, nil
}

func servingKind(kind string) string {
	if kind == types.AttachmentKindAvatarInitials {
		return types.AttachmentKindAvatar
	}
	return kind
}

// isAccessible verifies the signature for non-public kinds
//
// Kind of the stored attachment decides, not the one from the request
func (ctrl Attachment) isAccessible(att *types.Attachment, userID uint64, signature string) error {
	switch att.Kind {
	case types.AttachmentKindSettings, types.AttachmentKindAvatar, types.AttachmentKindAvatarInitials:
		// Public Attachments
		return nil
	}

	if signature == "" {
		return fmt.Errorf("Unauthorized")
	}

	if userID == 0 {
		return fmt.Errorf("missing or invalid user ID")
	}

	if !auth.DefaultSigner.Verify(signature, userID, att.ID) {
		return fmt.Errorf("missing or invalid signature")
	}

	return nil
}

func (ctrl Attachment) serve(att *types.Attachment, preview, download bool) (interface{}, error) {
	return func(w http.ResponseWriter, req *http.Request) {
		var (
			fh  io.ReadSeekCloser
			err error
		)

		if preview {
			fh, err = ctrl.attachment.OpenPreview(att)
		} else {
			fh, err = ctrl.attachment.OpenOriginal(att)
		}

		if errors.Is(err, fs.ErrNotExist) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		defer fh.Close()

		name := url.QueryEscape(att.Name)

		if download {
			w.Header().Add("Content-Disposition", "attachment; filename="+name)
		} else {
			w.Header().Add("Content-Disposition", "inline; filename="+name)
			w.Header().Add("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
		}

		http.ServeContent(w, req, name, att.CreatedAt, fh)
	}, nil
}

func (ctrl Attachment) makeFilterPayload(ctx context.Context, aa types.AttachmentSet, f types.AttachmentFilter, err error) (*attachmentSetPayload, error) {
	if err != nil {
		return nil, err
	}

	asp := &attachmentSetPayload{Filter: f, Set: make([]*attachmentPayload, len(aa))}

	for i := range aa {
		asp.Set[i], _ = makeAttachmentPayload(ctx, aa[i], nil)
	}

	return asp, nil
}

func makeAttachmentPayload(ctx context.Context, a *types.Attachment, err error) (*attachmentPayload, error) {
	if err != nil || a == nil {
		return nil, err
	}

	var (
		userID     = auth.GetIdentityFromContext(ctx).Identity()
		signParams = ""

		preview string
		baseURL = fmt.Sprintf("/attachment/%s/%d/", a.Kind, a.ID)
	)

	if a.Meta.Preview != nil {
		var ext = a.Meta.Preview.Extension
		if ext == "" {
			ext = "jpg"
		}

		preview = baseURL + fmt.Sprintf("preview.%s", ext)
	}

	switch a.Kind {
	case types.AttachmentKindSettings:
		// No URL signing, settings attachments are public.
	default:
		signParams = fmt.Sprintf("?sign=%s&userID=%d", auth.DefaultSigner.Sign(userID, a.ID), userID)
	}

	ap := &attachmentPayload{a}

	ap.Url = baseURL + fmt.Sprintf("original/%s", url.PathEscape(a.Name)) + signParams
	ap.PreviewUrl = preview + signParams

	return ap, nil
}
