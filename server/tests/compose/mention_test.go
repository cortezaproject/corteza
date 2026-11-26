package compose

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/service/values"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
	"github.com/steinfletcher/apitest-jsonpath"
)

type mentionFixture struct {
	ns       *types.Namespace
	page     *types.Page
	comments *types.Module
	parent   *types.Record
	reader   *sysTypes.User
	stranger *sysTypes.User
}

func (h helper) mentionFixture(mentions, emails bool) mentionFixture {
	ctx := context.Background()
	ns := h.makeNamespace(fmt.Sprintf("mentions-%d", id.Next()))
	accounts := h.makeModule(ns, "accounts", &types.ModuleField{Name: "name", Kind: "String"})
	comments := h.makeModule(ns, "comments",
		&types.ModuleField{Name: "content", Kind: "String", Options: types.ModuleFieldOptions{"useRichTextEditor": true}},
		&types.ModuleField{Name: "ref", Kind: "Record", Options: types.ModuleFieldOptions{"moduleID": fmt.Sprint(accounts.ID)}},
	)

	page := &types.Page{
		ID: id.Next(), NamespaceID: ns.ID, ModuleID: accounts.ID, Title: "Account", CreatedAt: time.Now(),
		Blocks: types.PageBlocks{{BlockID: 7, Kind: "Comment", Options: map[string]interface{}{
			"moduleID": fmt.Sprint(comments.ID), "contentField": "content", "referenceField": "ref",
			"mentions": mentions, "mentionEmails": emails,
		}}},
	}
	h.noError(store.CreateComposePage(ctx, service.DefaultStore, page))

	user := func(name string) *sysTypes.User {
		u := &sysTypes.User{ID: id.Next(), Handle: fmt.Sprintf("%s_%d", name, id.Next()), Name: name, Email: fmt.Sprintf("%s_%d@example.test", name, id.Next()), CreatedAt: time.Now()}
		h.noError(store.CreateUser(ctx, service.DefaultStore, u))
		return u
	}

	readerRole := &sysTypes.Role{ID: id.Next(), Handle: fmt.Sprintf("readers_%d", id.Next()), Name: "Readers", CreatedAt: time.Now()}
	h.noError(store.CreateRole(ctx, service.DefaultStore, readerRole))
	reader := user("reader")
	for _, u := range []uint64{reader.ID, h.cUser.ID} {
		h.noError(store.CreateRoleMember(ctx, service.DefaultStore, &sysTypes.RoleMember{RoleID: readerRole.ID, Resource: fmt.Sprintf("corteza::system:user/%d", u)}))
	}
	helpers.UpdateRBAC(h.roleID, readerRole.ID)

	for _, r := range []*sysTypes.Role{readerRole, {ID: h.roleID}} {
		helpers.Allow(r, types.NamespaceRbacResource(0), "read")
		helpers.Allow(r, types.PageRbacResource(0, 0), "read")
		helpers.Allow(r, types.ModuleRbacResource(0, 0), "read", "records.search")
		helpers.Allow(r, types.RecordRbacResource(0, 0, 0), "read")
		helpers.Allow(r, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read")
	}

	return mentionFixture{
		ns: ns, page: page, comments: comments,
		parent: h.makeRecord(accounts, &types.RecordValue{Name: "name", Value: "Acme"}),
		reader: reader, stranger: user("stranger"),
	}
}

func (h helper) mentionComment(f mentionFixture, by uint64, uu ...*sysTypes.User) *types.Record {
	content := "<p>hi "
	for _, u := range uu {
		content += fmt.Sprintf(`<span data-type="mention" class="mention" data-id="%d" data-label="%s">@%s</span> `, u.ID, u.Name, u.Name)
	}
	content += "</p>"

	rec := &types.Record{
		ID: id.Next(), CreatedAt: time.Now(), CreatedBy: by, OwnedBy: by,
		ModuleID: f.comments.ID, NamespaceID: f.ns.ID,
	}
	rec.Values = values.Formatter().Run(f.comments, types.RecordValueSet{
		{RecordID: rec.ID, Name: "content", Value: content},
		{RecordID: rec.ID, Name: "ref", Value: fmt.Sprint(f.parent.ID), Ref: f.parent.ID},
	})
	rec.SetModule(f.comments)
	_, err := dalutils.ComposeRecordCreate(context.Background(), defDal, f.comments, rec)
	h.noError(err)
	return rec
}

func (h helper) mentionsOf(userID uint64) sysTypes.NotificationSet {
	nn, _, err := store.SearchNotifications(context.Background(), service.DefaultStore, sysTypes.NotificationFilter{Recipient: userID, Read: filter.StateInclusive})
	h.noError(err)
	return nn
}

func (h helper) apiMentionNotifyAny(f mentionFixture, recordID uint64) *apitest.Response {
	return h.apiInit().
		Post("/notification/mention").
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"namespaceID":"%d","pageID":"%d","blockID":"7","recordID":"%d"}`, f.ns.ID, f.page.ID, recordID)).
		Expect(h.t)
}

func (h helper) apiMentionNotify(f mentionFixture, recordID uint64) *apitest.Response {
	return h.apiMentionNotifyAny(f, recordID).Status(http.StatusOK)
}

// TL;DR: mentioning someone in a comment notifies them, linked to the record
// and the comment, once; people who cannot read it and the author are not
// notified.
func TestMentionNotifiesReaders(t *testing.T) {
	h := newHelper(t)
	f := h.mentionFixture(true, true)
	c := h.mentionComment(f, h.cUser.ID, f.reader, f.stranger, h.cUser)

	h.apiMentionNotify(f, c.ID).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len(`$.response.notified`, 1)).
		Assert(jsonpath.Equal(`$.response.notified[0]`, fmt.Sprint(f.reader.ID))).
		End()

	nn := h.mentionsOf(f.reader.ID)
	h.a.Len(nn, 1)
	h.a.Equal(sysTypes.NotificationSourceMention, nn[0].Source)
	cfg := nn[0].Config.Record
	h.a.Equal(f.parent.ID, cfg.RecordID, "links to the record the comment belongs to")
	h.a.Equal(f.page.ID, cfg.PageID)
	h.a.Equal(c.ID, cfg.CommentID)
	h.a.Equal(h.cUser.ID, nn[0].CreatedBy)
	h.a.Contains(cfg.Description, "hi @reader")
	h.a.Equal("test_user mentioned you on Account", cfg.Title)
	h.a.NotNil(nn[0].EmailDueAt, "email is queued when the block emails")

	h.a.Empty(h.mentionsOf(f.stranger.ID), "cannot read the record")
	h.a.Empty(h.mentionsOf(h.cUser.ID), "the author")

	h.apiMentionNotify(f, c.ID).Assert(jsonpath.Len(`$.response.notified`, 0)).End()
	h.a.Len(h.mentionsOf(f.reader.ID), 1, "saved again")
}

// TL;DR: only the comment's author can set off its mentions, and only on a
// block with mentions on; a block without email queues no email.
func TestMentionGuards(t *testing.T) {
	h := newHelper(t)

	off := h.mentionFixture(false, false)
	c := h.mentionComment(off, h.cUser.ID, off.reader)
	h.apiMentionNotifyAny(off, c.ID).Assert(helpers.AssertErrorP("mentions are not enabled")).End()

	f := h.mentionFixture(true, false)
	other := h.mentionComment(f, f.stranger.ID, f.reader)
	h.apiMentionNotifyAny(f, other.ID).Assert(helpers.AssertErrorP("only the comment's author")).End()
	h.a.Empty(h.mentionsOf(f.reader.ID))

	mine := h.mentionComment(f, h.cUser.ID, f.reader)
	h.apiMentionNotify(f, mine.ID).Assert(jsonpath.Len(`$.response.notified`, 1)).End()
	h.a.Nil(h.mentionsOf(f.reader.ID)[0].EmailDueAt, "the block does not email")
}

// TL;DR: the @ list offers only people who can read the record.
func TestMentionUsersAreReaders(t *testing.T) {
	h := newHelper(t)
	f := h.mentionFixture(true, false)

	find := func(u *sysTypes.User) *apitest.Response {
		return h.apiInit().
			Get("/notification/mention/users").
			Query("namespaceID", fmt.Sprint(f.ns.ID)).
			Query("pageID", fmt.Sprint(f.page.ID)).
			Query("blockID", "7").
			Query("referenceID", fmt.Sprint(f.parent.ID)).
			Query("query", u.Handle).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors)
	}

	find(f.reader).
		Assert(jsonpath.Len(`$.response.set`, 1)).
		Assert(jsonpath.Equal(`$.response.set[0].userID`, fmt.Sprint(f.reader.ID))).
		End()
	find(f.stranger).Assert(jsonpath.Len(`$.response.set`, 0)).End()
}

// TL;DR: with mention emails off for the whole instance, a block that emails
// still notifies but queues no email.
func TestMentionEmailsOffForInstance(t *testing.T) {
	h := newHelper(t)
	f := h.mentionFixture(true, true)

	prev := sysService.CurrentSettings
	t.Cleanup(func() { sysService.CurrentSettings = prev })
	off := sysTypes.AppSettings{}
	if prev != nil {
		off = *prev
	}
	off.Notification.MentionEmailsDisabled = true
	sysService.CurrentSettings = &off

	c := h.mentionComment(f, h.cUser.ID, f.reader)
	h.apiMentionNotify(f, c.ID).Assert(jsonpath.Len(`$.response.notified`, 1)).End()
	h.a.Nil(h.mentionsOf(f.reader.ID)[0].EmailDueAt)
}
