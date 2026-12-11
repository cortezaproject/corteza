package compose

import (
	"bytes"
	"context"
	"fmt"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func (h helper) clearAttachment() {
	h.clearNamespaces()
	h.noError(store.TruncateAttachments(context.Background(), service.DefaultStore))
}

func (h helper) repoMakeAttachment(namespaceID uint64, ss ...string) *types.Attachment {
	var res = &types.Attachment{
		ID:          id.Next(),
		CreatedAt:   time.Now(),
		Kind:        types.RecordAttachment,
		NamespaceID: namespaceID,
	}

	if len(ss) > 0 {
		res.Name = ss[0]
	} else {
		res.Name = "n_" + rs()
	}

	h.a.NoError(store.CreateComposeAttachment(context.Background(), service.DefaultStore, res))

	return res
}

func (h helper) lookupAttachmentByID(ID uint64) *types.Attachment {
	res, err := store.LookupComposeAttachmentByID(context.Background(), service.DefaultStore, ID)
	h.noError(err)
	return res
}

func TestAttachmentRead(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("some-namespace")
	a := h.repoMakeAttachment(ns.ID)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d", ns.ID, a.Kind, a.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.name`, a.Name)).
		Assert(jsonpath.Equal(`$.response.attachmentID`, fmt.Sprintf("%d", a.ID))).
		End()
}

func TestAttachmentDelete(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("some-namespace")
	a := h.repoMakeAttachment(ns.ID)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "update")

	h.apiInit().
		Delete(fmt.Sprintf("/namespace/%d/attachment/%s/%d", ns.ID, a.Kind, a.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	a = h.lookupAttachmentByID(a.ID)
	h.a.NotNil(a)
	h.a.NotNil(a.DeletedAt)
}

func TestAttachmentServedOnlyUnderItsOwnKind(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("attachment kind namespace")
	page := h.repoMakePage(ns, "some-page")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read", "update")

	var uploaded struct {
		Response struct {
			ID uint64 `json:"attachmentID,string"`
		} `json:"response"`
	}

	helpers.InitFileUpload(t, h.apiInit(),
		fmt.Sprintf("/namespace/%d/page/%d/attachment", ns.ID, page.ID),
		nil,
		[]byte("private"),
		"private.txt",
		"text/plain",
	).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&uploaded)

	a := h.lookupAttachmentByID(uploaded.Response.ID)
	pageURL := fmt.Sprintf("/namespace/%d/attachment/%s/%d/original/private.txt", ns.ID, types.PageAttachment, a.ID)

	h.apiInit().
		Get(pageURL).
		Query("sign", auth.DefaultSigner.Sign(h.cUser.ID, ns.ID, a.ID)).
		Query("userID", fmt.Sprintf("%d", h.cUser.ID)).
		Expect(t).
		Status(http.StatusOK).
		Body("private").
		End()

	a.Kind = types.RecordAttachment
	h.noError(store.UpdateComposeAttachment(context.Background(), service.DefaultStore, a))

	h.apiInit().Get(pageURL).Expect(t).Status(http.StatusNotFound).End()

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d/original/private.txt", ns.ID, types.RecordAttachment, a.ID)).
		Query("sign", auth.DefaultSigner.Sign(h.cUser.ID, ns.ID, a.ID)).
		Query("userID", fmt.Sprintf("%d", h.cUser.ID)).
		Expect(t).
		Status(http.StatusOK).
		Body("private").
		End()
}

// A page file is served only through a signed link, to a signed-in caller too
func TestAttachmentPageFileNeedsSignature(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("page file signature")
	page := h.repoMakePage(ns, "some-page")

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read", "update")

	var uploaded struct {
		Response struct {
			ID  uint64 `json:"attachmentID,string"`
			URL string `json:"url"`
		} `json:"response"`
	}

	helpers.InitFileUpload(t, h.apiInit(),
		fmt.Sprintf("/namespace/%d/page/%d/attachment", ns.ID, page.ID),
		nil,
		[]byte("salaries"),
		"salaries.txt",
		"text/plain",
	).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&uploaded)

	unsigned := fmt.Sprintf("/namespace/%d/attachment/%s/%d/original/salaries.txt", ns.ID, types.PageAttachment, uploaded.Response.ID)

	apitest.New().Handler(r).
		Get(unsigned).
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("missing signature")).
		End()

	h.apiInit().
		Get(unsigned).
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("missing signature")).
		End()

	apitest.New().Handler(r).
		Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d/original/salaries.txt", ns.ID, types.PageAttachment, uploaded.Response.ID)).
		Query("sign", auth.DefaultSigner.Sign(h.cUser.ID+1, ns.ID, uploaded.Response.ID)).
		Query("userID", fmt.Sprintf("%d", h.cUser.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("missing or invalid signature")).
		End()

	// The link the upload answers with is signed
	signed, err := url.Parse(uploaded.Response.URL)
	h.noError(err)
	h.a.NotEmpty(signed.Query().Get("sign"))

	apitest.New().Handler(r).
		Get(signed.Path).
		Query("sign", signed.Query().Get("sign")).
		Query("userID", signed.Query().Get("userID")).
		Expect(t).
		Status(http.StatusOK).
		Body("salaries").
		End()

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d", ns.ID, types.PageAttachment, uploaded.Response.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Contains(`$.response.url`, "sign=")).
		End()
}

// A file workflows and connectors make (namespace kind) is served to a
// signed-in caller or through a signed link, never to an anonymous one by ID
func TestAttachmentNamespaceFileNeedsSignInOrSignature(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()
	InitTestApp()

	a, err := service.DefaultAttachment.CreateAutomationAttachment(h.secCtx(), "invoice.txt", int64(len("invoice")), bytes.NewReader([]byte("invoice")))
	h.noError(err)
	h.a.Equal(types.NamespaceAttachment, a.Kind)

	path := fmt.Sprintf("/namespace/0/attachment/%s/%d/original/invoice.txt", types.NamespaceAttachment, a.ID)

	apitest.New().Handler(r).
		Get(path).
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("missing signature")).
		End()

	h.apiInit().
		Get(path).
		Expect(t).
		Status(http.StatusOK).
		Body("invoice").
		End()

	apitest.New().Handler(r).
		Get(path).
		Query("sign", auth.DefaultSigner.Sign(h.cUser.ID, uint64(0), a.ID)).
		Query("userID", fmt.Sprintf("%d", h.cUser.ID)).
		Expect(t).
		Status(http.StatusOK).
		Body("invoice").
		End()
}

func TestAttachmentReadForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("some-namespace")
	a := h.repoMakeAttachment(ns.ID)
	helpers.DenyMe(h, types.NamespaceRbacResource(0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d", ns.ID, a.Kind, a.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("attachment.errors.notAllowedToReadNamespace")).
		End()
}

func TestAttachmentReadForeignNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	a := h.repoMakeAttachment(foreign.ID)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d", ns.ID, a.Kind, a.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("attachment.errors.notFound")).
		End()
}

func TestAttachmentReadSpoofedKind(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("some-namespace")
	a := h.repoMakeAttachment(ns.ID)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d", ns.ID, types.PageAttachment, a.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("attachment.errors.notFound")).
		End()
}

func TestAttachmentDeleteForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("some-namespace")
	a := h.repoMakeAttachment(ns.ID)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.DenyMe(h, types.NamespaceRbacResource(0), "update")

	h.apiInit().
		Delete(fmt.Sprintf("/namespace/%d/attachment/%s/%d", ns.ID, a.Kind, a.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("attachment.errors.notAllowedToUpdateNamespace")).
		End()

	a = h.lookupAttachmentByID(a.ID)
	h.a.NotNil(a)
	h.a.Nil(a.DeletedAt)
}

func TestAttachmentDeleteForeignNamespace(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("some-namespace")
	foreign := h.makeNamespace("foreign-namespace")
	a := h.repoMakeAttachment(foreign.ID)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "update")

	h.apiInit().
		Delete(fmt.Sprintf("/namespace/%d/attachment/%s/%d", ns.ID, a.Kind, a.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("attachment.errors.notFound")).
		End()

	a = h.lookupAttachmentByID(a.ID)
	h.a.NotNil(a)
	h.a.Nil(a.DeletedAt)
}

// Private attachments must not be served when public kind is put in the URL
func TestAttachmentOriginalSpoofedKindAnonymous(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("some-namespace")
	a := h.repoMakeAttachment(ns.ID)

	for _, kind := range []string{types.PageAttachment, types.IconAttachment, types.NamespaceAttachment} {
		InitTestApp()

		apitest.
			New().
			Handler(r).
			Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d/original/secret.pdf", ns.ID, kind, a.ID)).
			Expect(t).
			Status(http.StatusNotFound).
			End()
	}
}

// Private attachments must not be served without a signature
func TestAttachmentOriginalUnsignedAnonymous(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("some-namespace")
	a := h.repoMakeAttachment(ns.ID)

	InitTestApp()

	apitest.
		New().
		Handler(r).
		Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d/original/secret.pdf", ns.ID, a.Kind, a.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("missing signature")).
		End()
}

// An attachment whose file is gone answers 404; once it is older than a file
// system needs to show a new file, it does so without waiting.
func TestAttachmentOriginalMissingFile(t *testing.T) {
	h := newHelper(t)
	h.clearAttachment()

	ns := h.makeNamespace("missing-file")
	a := &types.Attachment{
		ID:          id.Next(),
		CreatedAt:   time.Now().Add(-2 * time.Minute),
		Kind:        types.PageAttachment,
		NamespaceID: ns.ID,
		Name:        "gone.txt",
	}
	a.Url = service.DefaultObjectStore.Original(a.ID, "txt")
	h.noError(store.CreateComposeAttachment(context.Background(), service.DefaultStore, a))

	started := time.Now()
	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/attachment/%s/%d/original/gone.txt", ns.ID, a.Kind, a.ID)).
		Query("sign", auth.DefaultSigner.Sign(h.cUser.ID, ns.ID, a.ID)).
		Query("userID", fmt.Sprintf("%d", h.cUser.ID)).
		Expect(t).
		Status(http.StatusNotFound).
		End()

	h.a.Less(time.Since(started), time.Second)
}
