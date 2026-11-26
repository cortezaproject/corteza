package service

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/mention"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// messageExcerptLength is the most a notice quotes of a message, in runes.
const messageExcerptLength = 200

// Messages lists the request's team discussion, oldest first, to whoever may
// read it.
func (svc *projectRequest) Messages(ctx context.Context, ID uint64) (types.ProjectRequestMessageSet, error) {
	r, err := svc.FindByID(ctx, ID)
	if err != nil {
		return nil, err
	}
	set, _, err := store.SearchProjectRequestMessages(ctx, svc.store, types.ProjectRequestMessageFilter{RequestID: r.ID})
	if err != nil {
		return nil, err
	}
	if set == nil {
		set = types.ProjectRequestMessageSet{}
	}
	sort.SliceStable(set, func(i, j int) bool { return set[i].CreatedAt.Before(set[j].CreatedAt) })
	return set, nil
}

// PostMessage adds a message to the request's team discussion. Anyone who
// reads the request may post while its version is not archived. The people
// it mentions who read the request are told so; everyone else on the request
// but its author is told a message was posted.
func (svc *projectRequest) PostMessage(ctx context.Context, ID uint64, body string) (res *types.ProjectRequestMessage, err error) {
	aProps := &projectRequestActionProps{}
	var r *types.ProjectRequest

	err = func() error {
		if r, err = svc.messageRequest(ctx, ID, aProps); err != nil {
			return err
		}
		if body, err = messageBody(body); err != nil {
			return err
		}

		res = &types.ProjectRequestMessage{
			ID:        nextID(),
			TenantID:  r.TenantID,
			ProjectID: r.ProjectID,
			RequestID: r.ID,
			Body:      body,
			CreatedAt: *now(),
			CreatedBy: a.GetIdentityFromContext(ctx).Identity(),
		}
		aProps.setMessageID(res.ID)
		res.Meta.Mentioned = idStrings(newlyMentioned(r, res))
		return store.CreateProjectRequestMessage(ctx, svc.store, res)
	}()
	if err = svc.recordAction(ctx, aProps, ProjectRequestActionPostMessage, err); err != nil {
		return nil, err
	}

	svc.notifyMessage(ctx, r, res, parseIDs(res.Meta.Mentioned), true)
	return res, nil
}

// EditMessage changes the body of a message; only its author may, while the
// request's version is not archived. The body it replaces is kept. Only the
// people the new body mentions for the first time are told.
func (svc *projectRequest) EditMessage(ctx context.Context, ID, messageID uint64, body string) (res *types.ProjectRequestMessage, err error) {
	aProps := &projectRequestActionProps{messageID: messageID}
	var (
		r     *types.ProjectRequest
		fresh []uint64
	)

	err = func() error {
		if r, err = svc.messageRequest(ctx, ID, aProps); err != nil {
			return err
		}
		if res, err = store.LookupProjectRequestMessageByID(ctx, svc.store, messageID); err != nil {
			if errors.IsNotFound(err) {
				return ProjectRequestErrMessageNotFound()
			}
			return err
		}
		if res.RequestID != r.ID {
			return ProjectRequestErrMessageNotFound()
		}
		if res.CreatedBy != a.GetIdentityFromContext(ctx).Identity() {
			return ProjectRequestErrNotMessageAuthor()
		}
		if body, err = messageBody(body); err != nil {
			return err
		}
		if body == res.Body {
			return nil
		}

		res.Meta.History = append(res.Meta.History, types.ProjectRequestMessageVersion{Body: res.Body, ReplacedAt: *now()})
		res.Body = body
		res.UpdatedAt = now()
		fresh = newlyMentioned(r, res)
		res.Meta.Mentioned = append(res.Meta.Mentioned, idStrings(fresh)...)
		return store.UpdateProjectRequestMessage(ctx, svc.store, res)
	}()
	if err = svc.recordAction(ctx, aProps, ProjectRequestActionEditMessage, err); err != nil {
		return nil, err
	}

	svc.notifyMessage(ctx, r, res, fresh, false)
	return res, nil
}

// messageRequest loads the request a discussion call is about and checks the
// caller may post to it.
func (svc *projectRequest) messageRequest(ctx context.Context, ID uint64, aProps *projectRequestActionProps) (*types.ProjectRequest, error) {
	if err := svc.checkScope(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	r, err := loadProjectRequest(ctx, svc.store, ID)
	if err != nil {
		return nil, err
	}
	aProps.setProjectRequest(r)
	if !svc.ac.CanReadProjectRequest(ctx, r) {
		return nil, ProjectRequestErrNotAllowedToRead()
	}
	return r, svc.checkNotArchived(ctx, r)
}

// messageBody is a posted body, trimmed; it must hold some text.
func messageBody(body string) (string, error) {
	body = strings.TrimSpace(body)
	if mention.PlainText(body) == "" {
		return "", ProjectRequestErrMessageEmpty()
	}
	return body, nil
}

// newlyMentioned are the people m mentions who read r, other than its author
// and those it told already.
func newlyMentioned(r *types.ProjectRequest, m *types.ProjectRequestMessage) []uint64 {
	readers := requestReaders(r)
	told := parseIDs(m.Meta.Mentioned)
	return slices.DeleteFunc(mention.UserIDs(m.Body), func(id uint64) bool {
		return id == m.CreatedBy || slices.Contains(told, id) || !slices.Contains(readers, id)
	})
}

// notifyMessage tells mentioned they were mentioned in m and, for a new
// message, tells everyone else on r but its author that m was posted.
func (svc *projectRequest) notifyMessage(ctx context.Context, r *types.ProjectRequest, m *types.ProjectRequestMessage, mentioned []uint64, posted bool) {
	if svc.notifications == nil || r == nil || m == nil {
		return
	}

	var others []uint64
	if posted {
		set, _, err := store.SearchProjectRequestPersons(ctx, svc.store, types.ProjectRequestPersonFilter{RequestID: []uint64{r.ID}})
		if err != nil {
			svc.logMessageNotice(m, err)
			return
		}
		others = []uint64{r.AssigneeID}
		for _, p := range set {
			others = append(others, p.UserID)
		}
		readers := requestReaders(r)
		inBody := mention.UserIDs(m.Body)
		others = slices.DeleteFunc(uniqueIDs(others), func(id uint64) bool {
			return id == m.CreatedBy || slices.Contains(inBody, id) || !slices.Contains(readers, id)
		})
	}
	if len(mentioned) == 0 && len(others) == 0 {
		return
	}

	names, err := monitoringActorNames(ctx, svc.store, map[uint64]bool{m.CreatedBy: true})
	if err != nil {
		svc.logMessageNotice(m, err)
		return
	}
	author := names[strconv.FormatUint(m.CreatedBy, 10)]
	if author == "" {
		author = "Someone"
	}

	subject := fmt.Sprintf("%s · %s", r.Ref(), r.Title)
	excerpt := excerptOf(mention.PlainText(m.Body))
	link := messageLink(r, m)

	// The project tells its own people, on its own authority.
	ctx = asProjectRun(ctx, r)
	send := func(to uint64, title string, emailed bool) {
		n := &types.Notification{
			ProjectID: r.ProjectID,
			Kind:      types.NotificationKindSimple,
			Source:    types.NotificationSourceRequest,
			Recipient: to,
			Config: types.NotificationConfig{Simple: types.SimpleNotificationConfig{
				Title:       title,
				Description: excerpt,
				Link:        link,
			}},
		}
		if emailed && MentionEmailsEnabled() {
			due := MentionEmailDue(*now())
			n.EmailDueAt = &due
		}
		if _, err := svc.notifications.Create(ctx, n); err != nil {
			svc.logMessageNotice(m, err)
		}
	}

	for _, id := range mentioned {
		send(id, fmt.Sprintf("%s mentioned you on %s", author, subject), true)
	}
	for _, id := range others {
		send(id, fmt.Sprintf("%s wrote on %s", author, subject), false)
	}
}

// messageLink opens r with m picked out.
func messageLink(r *types.ProjectRequest, m *types.ProjectRequestMessage) string {
	link := r.Link()
	if link == "" {
		return ""
	}
	return fmt.Sprintf("%s&message=%d", link, m.ID)
}

// excerptOf is text cut to messageExcerptLength runes.
func excerptOf(text string) string {
	if utf8.RuneCountInString(text) <= messageExcerptLength {
		return text
	}
	return strings.TrimSpace(string([]rune(text)[:messageExcerptLength])) + "…"
}

func idStrings(ids []uint64) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = strconv.FormatUint(id, 10)
	}
	return out
}

func parseIDs(ss []string) []uint64 {
	out := make([]uint64, 0, len(ss))
	for _, s := range ss {
		if id, err := strconv.ParseUint(s, 10, 64); err == nil && id != 0 {
			out = append(out, id)
		}
	}
	return out
}

func (svc *projectRequest) logMessageNotice(m *types.ProjectRequestMessage, err error) {
	if svc.log != nil {
		svc.log.Error("could not tell the people on a request about a message", zap.Uint64("messageID", m.ID), zap.Error(err))
	}
}
