package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// A project's privacy notice: numbered versions on the chain root, at most
// one of them an unpublished draft. The current version is the published one
// with the highest number; an end-user of the project accepts it before they
// use the project's application, and accepts again when a newer one is
// published.

// PrivacyNotice reads the project's privacy notice versions.
func (svc *project) PrivacyNotice(ctx context.Context, projectID uint64) (*types.ProjectPrivacyNoticeState, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return privacyNoticeState(ctx, svc.store, p)
}

// SavePrivacyNoticeDraft writes the title, text and ticked checklist of the
// draft version, starting the next numbered version when there is no draft.
// A nil checklist keeps the draft's, and a new draft starts with the ticks of
// the version before it.
func (svc *project) SavePrivacyNoticeDraft(ctx context.Context, projectID uint64, title, body string, checklist []string, updatedAt *time.Time) (out *types.ProjectPrivacyNoticeVersion, err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	out, err = svc.savePrivacyNoticeDraft(ctx, projectID, title, body, checklist, updatedAt, aProps)
	return out, svc.recordAction(ctx, aProps, ProjectActionSavePrivacyNotice, err)
}

// savePrivacyNoticeDraft writes the draft, refusing as stale when updatedAt is
// sent and the newest version -- the draft, else the current one, which is
// what an editor opens -- has changed since.
func (svc *project) savePrivacyNoticeDraft(ctx context.Context, projectID uint64, title, body string, checklist []string, updatedAt *time.Time, aProps *projectActionProps) (*types.ProjectPrivacyNoticeVersion, error) {
	p, err := svc.noticeManageableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	aProps.setProject(p)

	if title = strings.TrimSpace(title); title == "" {
		return nil, ProjectErrPrivacyNoticeTitleMissing()
	}

	st, err := privacyNoticeState(ctx, svc.store, p)
	if err != nil {
		return nil, err
	}

	if len(st.Versions) > 0 && isStale(updatedAt, st.Versions[0].UpdatedAt, st.Versions[0].CreatedAt) {
		return nil, ProjectErrStaleData()
	}

	by := a.GetIdentityFromContext(ctx).Identity()

	if d := st.Draft; d != nil {
		d.Title, d.Body = title, body
		if checklist != nil {
			d.Meta.Checklist = types.PrivacyNoticeChecklistOf(checklist)
		}
		d.UpdatedAt, d.UpdatedBy = now(), by
		return d, store.UpdateProjectPrivacyNoticeVersion(ctx, svc.store, d)
	}

	number := 1
	if len(st.Versions) > 0 {
		number = st.Versions[0].Number + 1
		if checklist == nil {
			checklist = st.Versions[0].Meta.Checklist
		}
	}

	d := &types.ProjectPrivacyNoticeVersion{
		ID:        nextID(),
		TenantID:  p.TenantID,
		ProjectID: p.RootProjectID(),
		Number:    number,
		Title:     title,
		Body:      body,
		Meta:      types.ProjectPrivacyNoticeVersionMeta{Checklist: types.PrivacyNoticeChecklistOf(checklist)},
		CreatedAt: *now(),
		CreatedBy: by,
	}
	return d, store.CreateProjectPrivacyNoticeVersion(ctx, svc.store, d)
}

// PublishPrivacyNotice publishes the draft version, which makes it the
// current notice every end-user accepts.
func (svc *project) PublishPrivacyNotice(ctx context.Context, projectID uint64) (out *types.ProjectPrivacyNoticeVersion, err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	out, err = svc.publishPrivacyNotice(ctx, projectID, aProps)
	return out, svc.recordAction(ctx, aProps, ProjectActionPublishPrivacyNotice, err)
}

func (svc *project) publishPrivacyNotice(ctx context.Context, projectID uint64, aProps *projectActionProps) (*types.ProjectPrivacyNoticeVersion, error) {
	p, err := svc.noticeManageableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	aProps.setProject(p)

	st, err := privacyNoticeState(ctx, svc.store, p)
	if err != nil {
		return nil, err
	}

	d := st.Draft
	if d == nil {
		return nil, ProjectErrPrivacyNoticeNoDraft()
	}
	if strings.TrimSpace(d.Body) == "" {
		return nil, ProjectErrPrivacyNoticeBodyMissing()
	}

	by := a.GetIdentityFromContext(ctx).Identity()
	d.PublishedAt, d.PublishedBy = now(), by
	d.UpdatedAt, d.UpdatedBy = d.PublishedAt, by
	return d, store.UpdateProjectPrivacyNoticeVersion(ctx, svc.store, d)
}

// PrivacyNoticeGate says whether the caller has to accept the current notice
// version before they use the project's application: only someone holding
// one of the version's end-user roles does, and only until they have
// accepted that version. It needs no access to the project itself.
func (svc *project) PrivacyNoticeGate(ctx context.Context, projectID uint64) (*types.ProjectPrivacyNoticeGate, error) {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}

	me := a.GetIdentityFromContext(ctx).Identity()
	gate := &types.ProjectPrivacyNoticeGate{}
	if me == 0 {
		return gate, nil
	}

	if gate.EndUser, err = holdsEndUserRole(ctx, svc.store, p.ID, me); err != nil || !gate.EndUser {
		return gate, err
	}

	st, err := privacyNoticeState(ctx, svc.store, p)
	if err != nil || st.Current == nil {
		return gate, err
	}

	gate.Notice = st.Current
	gate.Accepted, err = acceptanceOf(ctx, svc.store, p, me, st.Current.ID)
	gate.Required = gate.Accepted == nil
	return gate, err
}

// AcceptPrivacyNotice records that the caller, an end-user of the project,
// accepted the current notice version. An earlier acceptance of the same
// version is kept as it was.
func (svc *project) AcceptPrivacyNotice(ctx context.Context, projectID, versionID uint64) (*types.ProjectPrivacyNotice, error) {
	// consent is the end-user's own; an impersonator cannot give it
	if err := DenyWhileImpersonating(ctx); err != nil {
		return nil, err
	}

	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}

	me := a.GetIdentityFromContext(ctx).Identity()
	if ok, err := holdsEndUserRole(ctx, svc.store, p.ID, me); err != nil {
		return nil, err
	} else if me == 0 || !ok {
		return nil, ProjectErrPrivacyNoticeNotEndUser()
	}

	st, err := privacyNoticeState(ctx, svc.store, p)
	if err != nil {
		return nil, err
	}
	if st.Current == nil {
		return nil, ProjectErrPrivacyNoticeNone()
	}
	if st.Current.ID != versionID {
		return nil, ProjectErrPrivacyNoticeNotCurrent()
	}

	return recordAcceptance(ctx, svc.store, p, me, st.Current, types.PrivacyNoticeMethodSelf, "")
}

// noticeManageableProject reads the project for a change to its privacy
// notice: by an editor of one of its privacy notice sections, or anyone
// outside the project who may update it.
func (svc *project) noticeManageableProject(ctx context.Context, projectID uint64) (*types.Project, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanEditChainSection(ctx, p.ID, types.ProjectPrivacyNoticeSections...) && !svc.ac.CanUpdateProject(ctx, p) {
		return nil, ProjectErrNotAllowedToManagePrivacyNotice()
	}

	return p, nil
}

// privacyNoticeState reads the chain's notice versions, newest first.
func privacyNoticeState(ctx context.Context, s store.Storer, p *types.Project) (*types.ProjectPrivacyNoticeState, error) {
	vv, _, err := store.SearchProjectPrivacyNoticeVersions(ctx, s, types.ProjectPrivacyNoticeVersionFilter{ProjectID: p.RootProjectID()})
	if err != nil {
		return nil, err
	}

	sort.SliceStable(vv, func(i, j int) bool { return vv[i].Number > vv[j].Number })

	st := &types.ProjectPrivacyNoticeState{Versions: vv}
	if st.Versions == nil {
		st.Versions = types.ProjectPrivacyNoticeVersionSet{}
	}
	for _, v := range vv {
		switch {
		case !v.Published() && st.Draft == nil:
			st.Draft = v
		case v.Published() && st.Current == nil:
			st.Current = v
		}
	}
	return st, nil
}

// currentPrivacyNotice is the chain's latest published notice version, nil
// when none is published.
func currentPrivacyNotice(ctx context.Context, s store.Storer, p *types.Project) (*types.ProjectPrivacyNoticeVersion, error) {
	st, err := privacyNoticeState(ctx, s, p)
	if err != nil {
		return nil, err
	}
	return st.Current, nil
}

// acceptanceOf is the user's acceptance of the notice version, nil when they
// have not accepted it.
func acceptanceOf(ctx context.Context, s store.Storer, p *types.Project, userID, versionID uint64) (*types.ProjectPrivacyNotice, error) {
	n, err := store.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, s, p.RootProjectID(), userID, versionID)
	if errors.IsNotFound(err) || (err == nil && n.AcceptedAt == nil) {
		return nil, nil
	}
	return n, err
}

// recordAcceptance records that the user accepted the notice version, by
// themselves or recorded by the caller on their behalf. An acceptance already
// recorded for the version is kept as it was.
func recordAcceptance(ctx context.Context, s store.Storer, p *types.Project, userID uint64, v *types.ProjectPrivacyNoticeVersion, method, note string) (*types.ProjectPrivacyNotice, error) {
	n, err := store.LookupProjectPrivacyNoticeByProjectIDUserIDVersionID(ctx, s, p.RootProjectID(), userID, v.ID)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}

	if n != nil && n.AcceptedAt != nil {
		return n, nil
	}

	by := a.GetIdentityFromContext(ctx).Identity()
	if n != nil {
		n.AcceptedAt, n.RecordedBy, n.Method, n.Note = now(), by, method, note
		n.UpdatedAt = now()
		return n, store.UpdateProjectPrivacyNotice(ctx, s, n)
	}

	n = &types.ProjectPrivacyNotice{
		ID:         nextID(),
		TenantID:   p.TenantID,
		ProjectID:  p.RootProjectID(),
		UserID:     userID,
		VersionID:  v.ID,
		AcceptedAt: now(),
		RecordedBy: by,
		Method:     method,
		Note:       note,
		CreatedAt:  *now(),
	}
	return n, store.CreateProjectPrivacyNotice(ctx, s, n)
}

// holdsEndUserRole reports whether the user holds one of the version's
// end-user roles.
func holdsEndUserRole(ctx context.Context, s store.Storer, projectID, userID uint64) (bool, error) {
	if userID == 0 {
		return false, nil
	}

	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: projectID})
	if err != nil || len(rr) == 0 {
		return false, err
	}

	mm, _, err := store.SearchRoleMembers(ctx, s, types.RoleMemberFilter{Resource: fmt.Sprintf("corteza::system:user/%d", userID)})
	if err != nil {
		return false, err
	}

	held := make(map[uint64]bool, len(mm))
	for _, m := range mm {
		held[m.RoleID] = true
	}
	for _, r := range rr {
		if r.ProjectID == projectID && r.DeletedAt == nil && r.ArchivedAt == nil && held[r.ID] {
			return true, nil
		}
	}
	return false, nil
}
