package system

import (
	"context"
	"fmt"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

func (h helper) clearAttachments() {
	h.noError(store.TruncateAttachments(context.Background(), service.DefaultStore))
}

func (h helper) repoMakeAttachment(ss ...string) *types.Attachment {
	var res = &types.Attachment{
		ID:        id.Next(),
		CreatedAt: time.Now(),
		Kind:      "json",
		OwnerID:   h.cUser.ID,
	}

	if len(ss) > 0 {
		res.Name = ss[0]
	} else {
		res.Name = "n_" + rs()
	}

	h.a.NoError(store.CreateAttachment(context.Background(), service.DefaultStore, res))

	return res
}

func (h helper) lookupAttachmentByID(ID uint64) *types.Attachment {
	res, err := store.LookupAttachmentByID(context.Background(), service.DefaultStore, ID)
	h.noError(err)
	return res
}

func TestAttachmentRead(t *testing.T) {
	h := newHelper(t)
	h.clearAttachments()

	a := h.repoMakeAttachment()

	h.apiInit().
		Get(fmt.Sprintf("/attachment/%s/%d", a.Kind, a.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.name`, a.Name)).
		Assert(jsonpath.Equal(`$.response.attachmentID`, fmt.Sprintf("%d", a.ID))).
		End()
}

func TestAttachmentDelete(t *testing.T) {
	h := newHelper(t)
	h.clearAttachments()

	a := h.repoMakeAttachment()
	helpers.AllowMe(h, types.ComponentRbacResource(), "settings.manage")

	h.apiInit().
		Delete(fmt.Sprintf("/attachment/%s/%d", a.Kind, a.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	a = h.lookupAttachmentByID(a.ID)
	h.a.NotNil(a)
	h.a.NotNil(a.DeletedAt)
}

// An attachment whose file is gone answers 404; once it is older than a file
// system needs to show a new file, it does so without waiting.
func TestAttachmentOriginalMissingFile(t *testing.T) {
	h := newHelper(t)
	h.clearAttachments()

	a := &types.Attachment{
		ID:        id.Next(),
		CreatedAt: time.Now().Add(-2 * time.Minute),
		Kind:      types.AttachmentKindAvatar,
		Name:      "gone",
	}
	a.Url = service.DefaultObjectStore.Original(a.ID, "png")
	h.a.NoError(store.CreateAttachment(context.Background(), service.DefaultStore, a))

	started := time.Now()
	h.apiInit().
		Get(fmt.Sprintf("/attachment/%s/%d/original/gone", a.Kind, a.ID)).
		Expect(t).
		Status(http.StatusNotFound).
		End()

	h.a.Less(time.Since(started), time.Second)
}

func (h helper) makeAttachmentFile(kind, body string) *types.Attachment {
	a := &types.Attachment{
		ID:        id.Next(),
		CreatedAt: time.Now(),
		Kind:      kind,
		Name:      "probe.txt",
	}
	a.Url = service.DefaultObjectStore.Original(a.ID, "txt")
	h.noError(service.DefaultObjectStore.Save(a.Url, strings.NewReader(body)))
	h.noError(store.CreateAttachment(context.Background(), service.DefaultStore, a))
	return a
}

// A signed-only attachment asked for under a public kind is not found, and
// only its own kind with a valid signature serves it.
func TestAttachmentOriginalServesOnlyItsOwnKind(t *testing.T) {
	h := newHelper(t)
	h.clearAttachments()

	a := h.makeAttachmentFile(types.AttachmentKindAutomation, "secret-marker")
	path := func(kind string) string {
		return fmt.Sprintf("/attachment/%s/%d/original/probe.txt", kind, a.ID)
	}

	for _, kind := range []string{types.AttachmentKindAvatar, types.AttachmentKindSettings, types.AttachmentKindAvatarInitials} {
		h.apiInit().
			Get(path(kind)).
			Expect(t).
			Status(http.StatusNotFound).
			End()
	}

	h.apiInit().
		Get(path(types.AttachmentKindAutomation)).
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("Unauthorized")).
		End()

	userID := h.cUser.ID
	h.apiInit().
		Get(path(types.AttachmentKindAutomation)).
		Query("userID", fmt.Sprintf("%d", userID)).
		Query("sign", auth.DefaultSigner.Sign(userID, a.ID)).
		Expect(t).
		Status(http.StatusOK).
		Body("secret-marker").
		End()
}

// An initials avatar is requested under the avatar path and stays public.
func TestAttachmentOriginalServesInitialsAsAvatar(t *testing.T) {
	h := newHelper(t)
	h.clearAttachments()

	a := h.makeAttachmentFile(types.AttachmentKindAvatarInitials, "initials")

	h.apiInit().
		Get(fmt.Sprintf("/attachment/%s/%d/original/probe.txt", types.AttachmentKindAvatar, a.ID)).
		Expect(t).
		Status(http.StatusOK).
		Body("initials").
		End()
}
