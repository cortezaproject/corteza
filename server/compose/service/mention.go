package service

import (
	"context"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

type (
	mentionDeliverer interface {
		DeliverMention(context.Context, *systemTypes.Notification) (bool, error)
	}

	mentionRbac interface {
		Can(rbac.Session, string, rbac.Resource) bool
	}

	mention struct {
		store    store.Storer
		rbac     mentionRbac
		deliver  mentionDeliverer
		emailDue func(*systemTypes.Notification)
	}

	// MentionUser is a person who may be mentioned in a Comments block.
	MentionUser struct {
		UserID uint64 `json:"userID,string"`
		Name   string `json:"name"`
		Handle string `json:"handle"`
	}

	// mentionScope is a Comments block and what its comments belong to.
	mentionScope struct {
		ns     *types.Namespace
		page   *types.Page
		block  *types.PageBlock
		module *types.Module
		emails bool
	}
)

const mentionUserLimit = 10

var (
	mentionSpan  = regexp.MustCompile(`<span\b[^>]*\bdata-type="mention"[^>]*>`)
	mentionID    = regexp.MustCompile(`\bdata-id="(\d+)"`)
	blockTag     = regexp.MustCompile(`(?i)<(/?(p|div|li|ul|ol|h[1-6]|blockquote|tr|td|th|pre)\b[^>]*|br\s*/?)>`)
	htmlTag      = regexp.MustCompile(`<[^>]*>`)
	spaceRun     = regexp.MustCompile(`\s+`)
	errNoMention = errors.InvalidData("mentions are not enabled on this comments block")
)

func Mention() *mention {
	return &mention{
		store:   DefaultStore,
		rbac:    rbac.Global(),
		deliver: systemService.DefaultNotification,
		emailDue: func(n *systemTypes.Notification) {
			due := systemService.MentionEmailDue(n.CreatedAt)
			n.EmailDueAt = &due
		},
	}
}

// MentionedUserIDs are the users a rich-text value mentions, in order of
// first mention.
func MentionedUserIDs(content string) (ids []uint64) {
	seen := map[uint64]bool{}
	for _, span := range mentionSpan.FindAllString(content, -1) {
		m := mentionID.FindStringSubmatch(span)
		if m == nil {
			continue
		}
		id, err := strconv.ParseUint(m[1], 10, 64)
		if err != nil || id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return
}

// plainText is a rich-text value as one line of text.
func plainText(content string) string {
	text := htmlTag.ReplaceAllString(blockTag.ReplaceAllString(content, " "), "")
	return strings.TrimSpace(spaceRun.ReplaceAllString(html.UnescapeString(text), " "))
}

// scope loads the Comments block as the caller sees it; mentions must be on.
func (svc mention) scope(ctx context.Context, namespaceID, pageID, blockID uint64) (*mentionScope, error) {
	ns, err := DefaultNamespace.FindByID(ctx, namespaceID)
	if err != nil {
		return nil, err
	}

	p, err := DefaultPage.FindByID(ctx, namespaceID, pageID)
	if err != nil {
		return nil, err
	}

	var b *types.PageBlock
	for i := range p.Blocks {
		if p.Blocks[i].BlockID == blockID && p.Blocks[i].Kind == "Comment" {
			b = &p.Blocks[i]
			break
		}
	}
	if b == nil || !optBool(b.Options, "mentions") {
		return nil, errNoMention
	}

	moduleID := optID(b.Options, "moduleID")
	if moduleID == 0 {
		return nil, errNoMention
	}
	m, err := DefaultModule.FindByID(ctx, namespaceID, moduleID)
	if err != nil {
		return nil, err
	}

	return &mentionScope{ns: ns, page: p, block: b, module: m, emails: optBool(b.Options, "mentionEmails")}, nil
}

// Notify notifies the readers a comment mentions, once each. Only the
// comment's author or last editor may set it off.
func (svc mention) Notify(ctx context.Context, namespaceID, pageID, blockID, recordID uint64) (notified []uint64, err error) {
	sc, err := svc.scope(ctx, namespaceID, pageID, blockID)
	if err != nil {
		return nil, err
	}

	comment, _, err := DefaultRecord.FindByID(ctx, namespaceID, sc.module.ID, recordID)
	if err != nil {
		return nil, err
	}

	caller := auth.GetIdentityFromContext(ctx).Identity()
	if caller == 0 || (comment.CreatedBy != caller && comment.UpdatedBy != caller) {
		return nil, errors.Unauthorized("only the comment's author can notify the people it mentions")
	}

	contentField := sc.module.Fields.FindByName(optString(sc.block.Options, "contentField"))
	if contentField == nil {
		return nil, errNoMention
	}
	content := recordText(comment, contentField.Name)

	parent := svc.parent(ctx, sc, comment)
	title := mentionTitle(sc)
	if by, err := store.LookupUserByID(ctx, svc.store, caller); err == nil {
		title = fmt.Sprintf("%s mentioned you on %s", firstNonEmpty(by.Name, by.Handle, by.Email), title)
	}

	for _, userID := range MentionedUserIDs(content) {
		if userID == caller {
			continue
		}

		ses, ok := svc.session(ctx, userID)
		if !ok || !svc.canSee(ses, sc, parent, comment) {
			continue
		}

		n := &systemTypes.Notification{
			Kind:      systemTypes.NotificationKindRecord,
			Recipient: userID,
			CreatedBy: caller,
			Config: systemTypes.NotificationConfig{Record: systemTypes.RecordNotificationConfig{
				Title:       title,
				NamespaceID: namespaceID,
				PageID:      sc.page.ID,
				CommentID:   comment.ID,
			}},
		}
		if parent != nil {
			n.Config.Record.ModuleID = parent.ModuleID
			n.Config.Record.RecordID = parent.ID
		}
		if svc.rbac.Can(ses, "record.value.read", contentField) {
			n.Config.Record.Description = plainText(content)
		}

		n.CreatedAt = *now()
		if sc.emails && svc.emailDue != nil && systemService.MentionEmailsEnabled() {
			svc.emailDue(n)
		}

		ok, err = svc.deliver.DeliverMention(ctx, n)
		if err != nil {
			return notified, err
		}
		if ok {
			notified = append(notified, userID)
		}
	}

	return notified, nil
}

// Users are the people matching query who can read the comments the block
// shows, the caller excluded.
func (svc mention) Users(ctx context.Context, namespaceID, pageID, blockID, referenceID uint64, query string) ([]MentionUser, error) {
	sc, err := svc.scope(ctx, namespaceID, pageID, blockID)
	if err != nil {
		return nil, err
	}

	var parent *types.Record
	if referenceID != 0 {
		if parent, err = svc.recordOnPage(ctx, sc, referenceID); err != nil {
			return nil, err
		}
	}

	caller := auth.GetIdentityFromContext(ctx).Identity()
	uu, _, err := store.SearchUsers(ctx, svc.store, systemTypes.UserFilter{
		Query:     query,
		Suspended: filter.StateExcluded,
		Deleted:   filter.StateExcluded,
		Paging:    filter.Paging{Limit: mentionUserLimit * 5},
	})
	if err != nil {
		return nil, err
	}

	out := make([]MentionUser, 0, mentionUserLimit)
	for _, u := range uu {
		if len(out) == mentionUserLimit {
			break
		}
		if u.ID == caller || u.Kind == systemTypes.SystemUser {
			continue
		}
		ses, ok := svc.session(ctx, u.ID)
		if !ok || !svc.canSee(ses, sc, parent, nil) {
			continue
		}
		out = append(out, MentionUser{UserID: u.ID, Name: u.Name, Handle: u.Handle})
	}
	return out, nil
}

// parent is the record a comment belongs to, through the block's reference
// field; nil on a page that is not a record page.
func (svc mention) parent(ctx context.Context, sc *mentionScope, comment *types.Record) *types.Record {
	refName := optString(sc.block.Options, "referenceField")
	if refName == "" || sc.page.ModuleID == 0 {
		return nil
	}
	id, _ := strconv.ParseUint(recordText(comment, refName), 10, 64)
	if id == 0 {
		return nil
	}
	r, _ := svc.recordOnPage(ctx, sc, id)
	return r
}

// recordOnPage loads a record of the page's own module, as the caller.
func (svc mention) recordOnPage(ctx context.Context, sc *mentionScope, recordID uint64) (*types.Record, error) {
	if sc.page.ModuleID == 0 {
		return nil, nil
	}
	r, _, err := DefaultRecord.FindByID(ctx, sc.ns.ID, sc.page.ModuleID, recordID)
	return r, err
}

// canSee reports whether a session can open where the comment shows and
// read the comment itself.
func (svc mention) canSee(ses rbac.Session, sc *mentionScope, parent, comment *types.Record) bool {
	if !svc.rbac.Can(ses, "read", sc.page) {
		return false
	}
	if parent != nil && !svc.rbac.Can(ses, "read", parent) {
		return false
	}
	if comment != nil {
		return svc.rbac.Can(ses, "read", comment)
	}
	return svc.rbac.Can(ses, "records.search", sc.module)
}

// session is a security session for a user other than the caller, with the
// roles they hold.
func (svc mention) session(ctx context.Context, userID uint64) (rbac.Session, bool) {
	u, err := store.LookupUserByID(ctx, svc.store, userID)
	if err != nil || u.DeletedAt != nil || u.SuspendedAt != nil {
		return nil, false
	}

	mm, _, err := store.SearchRoleMembers(ctx, svc.store, systemTypes.RoleMemberFilter{
		Resource: fmt.Sprintf("corteza::system:user/%d", userID),
	})
	if err != nil {
		return nil, false
	}

	roles := make([]uint64, 0, len(mm))
	for _, m := range mm {
		roles = append(roles, m.RoleID)
	}

	return rbac.NewSession(ctx, auth.Authenticated(userID, roles...)), true
}

func mentionTitle(sc *mentionScope) string {
	if sc.page.Title != "" {
		return sc.page.Title
	}
	return sc.ns.Name
}

func recordText(r *types.Record, field string) string {
	if v := r.Values.Get(field, 0); v != nil {
		return v.Value
	}
	return ""
}

func optBool(o map[string]interface{}, k string) bool {
	b, _ := o[k].(bool)
	return b
}

func optString(o map[string]interface{}, k string) string {
	s, _ := o[k].(string)
	return s
}

func optID(o map[string]interface{}, k string) uint64 {
	switch v := o[k].(type) {
	case string:
		id, _ := strconv.ParseUint(v, 10, 64)
		return id
	case float64:
		return uint64(v)
	}
	return 0
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}
