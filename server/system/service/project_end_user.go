package service

import (
	"context"
	"strconv"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// End-users of a project: the people added to it (project_end_user, on the
// chain root), with the end-user roles (system roles with the version's
// projectID) they hold directly or through one of the project's user groups,
// and the privacy notice versions each has accepted, recorded on the chain
// root.

type (
	projectUserCreator interface {
		Create(ctx context.Context, u *types.User) (*types.User, error)
	}

	projectRoleMembers interface {
		MemberAdd(ctx context.Context, roleID, userID uint64) error
		MemberRemove(ctx context.Context, roleID, userID uint64) error
	}

	projectDefaultUserGroup interface {
		DefaultUserGroupID(ctx context.Context) (uint64, error)
	}

	projectGroupMembers interface {
		MemberRemove(ctx context.Context, userGroupID, userID uint64) error
	}
)

// ListPrivacyNotices lists the privacy notice acceptances recorded on the
// project's chain, every version's.
func (svc *project) ListPrivacyNotices(ctx context.Context, projectID uint64) (types.ProjectPrivacyNoticeSet, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	set, _, err := store.SearchProjectPrivacyNotices(ctx, svc.store, types.ProjectPrivacyNoticeFilter{
		ProjectID: p.RootProjectID(),
		Check: func(n *types.ProjectPrivacyNotice) (bool, error) {
			return n.AcceptedAt != nil, nil
		},
	})
	return set, err
}

// SetPrivacyNotice records on the user's behalf that they accepted the
// current privacy notice version, with a note on how (a signed paper copy),
// or withdraws their acceptance of it. An acceptance already recorded keeps
// its date and method. A withdrawal returns nil.
func (svc *project) SetPrivacyNotice(ctx context.Context, projectID, userID uint64, accepted bool, note string, versionID uint64) (out *types.ProjectPrivacyNotice, err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	out, err = svc.setPrivacyNotice(ctx, projectID, userID, accepted, note, versionID, aProps)
	return out, svc.recordAction(ctx, aProps, ProjectActionRecordPrivacyAcceptance, err)
}

// setPrivacyNotice records or withdraws userID's acceptance of the current
// version; versionID, when sent, must be that version, so a record is never
// made for a text the recorder was not shown.
func (svc *project) setPrivacyNotice(ctx context.Context, projectID, userID uint64, accepted bool, note string, versionID uint64, aProps *projectActionProps) (*types.ProjectPrivacyNotice, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	aProps.setProject(p)

	if ok, err := svc.canManageEndUsers(ctx, p); err != nil {
		return nil, err
	} else if !ok {
		return nil, RoleErrNotAllowedToManageMembers()
	}

	if userID == 0 {
		return nil, UserErrInvalidID()
	}

	if _, err = store.LookupUserByID(ctx, svc.store, userID); errors.IsNotFound(err) {
		return nil, UserErrNotFound()
	} else if err != nil {
		return nil, err
	}

	v, err := currentPrivacyNotice(ctx, svc.store, p)
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, ProjectErrPrivacyNoticeNone()
	}
	if versionID != 0 && versionID != v.ID {
		return nil, ProjectErrPrivacyNoticeNotCurrent()
	}

	if accepted {
		return recordAcceptance(ctx, svc.store, p, userID, v, types.PrivacyNoticeMethodRecorded, strings.TrimSpace(note))
	}

	n, err := acceptanceOf(ctx, svc.store, p, userID, v.ID)
	if err != nil || n == nil {
		return nil, err
	}
	return nil, store.DeleteProjectPrivacyNoticeByID(ctx, svc.store, n.ID)
}

// CreateEndUser makes a platform user with the name and email, in the
// default user group for new users, and adds them to the project's
// end-users. roleIDs, when given, must be this version's own and are given to
// them besides. privacyAccepted records on their behalf that they accepted
// the current privacy notice version, when there is one. Creating the user
// takes the caller's user.create.
func (svc *project) CreateEndUser(ctx context.Context, projectID uint64, name, email string, roleIDs []uint64, privacyAccepted bool) (out *types.User, err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	out, err = svc.createEndUser(ctx, projectID, name, email, roleIDs, privacyAccepted, aProps)
	return out, svc.recordAction(ctx, aProps, ProjectActionCreateEndUser, err)
}

func (svc *project) createEndUser(ctx context.Context, projectID uint64, name, email string, roleIDs []uint64, privacyAccepted bool, aProps *projectActionProps) (*types.User, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	aProps.setProject(p)

	if ok, err := svc.canManageEndUsers(ctx, p); err != nil {
		return nil, err
	} else if !ok {
		return nil, ProjectErrNotAllowedToManageEndUsers()
	}

	for _, id := range roleIDs {
		r, err := store.LookupRoleByID(ctx, svc.store, id)
		if errors.IsNotFound(err) || (err == nil && (r.ProjectID != p.ID || r.DeletedAt != nil)) {
			return nil, ProjectErrEndUserRoleNotInProject()
		}
		if err != nil {
			return nil, err
		}

		if !svc.ac.CanManageMembersOnRole(ctx, r) {
			return nil, RoleErrNotAllowedToManageMembers()
		}
	}

	groupID, err := svc.services.userGroups.DefaultUserGroupID(ctx)
	if err != nil {
		return nil, err
	}
	if groupID == 0 {
		return nil, ProjectErrNoDefaultUserGroup()
	}

	u, err := svc.services.users.Create(ctx, &types.User{Name: name, Email: email, UserGroupID: groupID})
	if err != nil {
		return nil, err
	}

	if _, err = svc.addEndUserRecord(ctx, p, u.ID); err != nil {
		return u, err
	}

	for _, id := range roleIDs {
		if err = svc.services.roles.MemberAdd(ctx, id, u.ID); err != nil {
			return u, err
		}
	}

	if privacyAccepted {
		v, err := currentPrivacyNotice(ctx, svc.store, p)
		if err != nil {
			return u, err
		}
		if v != nil {
			if _, err = recordAcceptance(ctx, svc.store, p, u.ID, v, types.PrivacyNoticeMethodRecorded, ""); err != nil {
				return u, err
			}
		}
	}

	return u, nil
}

// ListEndUsers lists the people added to the project's end-users, shared by
// every version. People who hold an end-user role or are in one of the
// project's user groups without having been added are not in it.
func (svc *project) ListEndUsers(ctx context.Context, projectID uint64) (types.ProjectEndUserSet, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	set, _, err := store.SearchProjectEndUsers(ctx, svc.store, types.ProjectEndUserFilter{ProjectID: p.RootProjectID()})
	return set, err
}

// AddEndUser adds an existing platform user to the project's end-users. It
// gives them no access; adding someone already added returns their record.
func (svc *project) AddEndUser(ctx context.Context, projectID, userID uint64) (out *types.ProjectEndUser, err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	out, err = svc.addEndUser(ctx, projectID, userID, aProps)
	return out, svc.recordAction(ctx, aProps, ProjectActionAddEndUser, err)
}

func (svc *project) addEndUser(ctx context.Context, projectID, userID uint64, aProps *projectActionProps) (*types.ProjectEndUser, error) {
	p, err := svc.manageableEndUsers(ctx, projectID, userID, aProps)
	if err != nil {
		return nil, err
	}

	return svc.addEndUserRecord(ctx, p, userID)
}

// RemoveEndUser takes a person off the project's end-users: their record,
// every end-user role of the version they hold directly (the same roles in
// every version), and their place in a user group of the project, which
// returns them to the default group. The platform user and their privacy
// notice acceptances stay.
func (svc *project) RemoveEndUser(ctx context.Context, projectID, userID uint64) (err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	err = svc.removeEndUser(ctx, projectID, userID, aProps)
	return svc.recordAction(ctx, aProps, ProjectActionRemoveEndUser, err)
}

func (svc *project) removeEndUser(ctx context.Context, projectID, userID uint64, aProps *projectActionProps) error {
	p, err := svc.manageableEndUsers(ctx, projectID, userID, aProps)
	if err != nil {
		return err
	}

	rr, _, err := store.SearchRoles(ctx, svc.store, types.RoleFilter{ProjectID: p.ID})
	if err != nil {
		return err
	}
	held := types.UserResourceType + "/" + strconv.FormatUint(userID, 10)
	for _, r := range WithoutOwnerRoles(rr) {
		mm, _, err := store.SearchRoleMembers(ctx, svc.store, types.RoleMemberFilter{RoleID: r.ID, Resource: held})
		if err != nil {
			return err
		}
		if len(mm) == 0 {
			continue
		}
		if err = svc.services.roles.MemberRemove(ctx, r.ID, userID); err != nil {
			return err
		}
	}

	u, err := store.LookupUserByID(ctx, svc.store, userID)
	if err != nil {
		return err
	}
	if u.UserGroupID != 0 {
		g, err := store.LookupUserGroupByID(ctx, svc.store, u.UserGroupID)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if err == nil && g.ProjectID == p.RootProjectID() {
			if err = svc.services.groups.MemberRemove(ctx, g.ID, userID); err != nil {
				return err
			}
		}
	}

	rec, err := store.LookupProjectEndUserByProjectIDUserID(ctx, svc.store, p.RootProjectID(), userID)
	if errors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return store.DeleteProjectEndUserByID(ctx, svc.store, rec.ID)
}

// manageableEndUsers reads the project and the user and checks the caller
// may manage the project's end-users.
func (svc *project) manageableEndUsers(ctx context.Context, projectID, userID uint64, aProps *projectActionProps) (*types.Project, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	aProps.setProject(p)

	if ok, err := svc.canManageEndUsers(ctx, p); err != nil {
		return nil, err
	} else if !ok {
		return nil, ProjectErrNotAllowedToManageEndUsers()
	}

	if userID == 0 {
		return nil, UserErrInvalidID()
	}

	if _, err = store.LookupUserByID(ctx, svc.store, userID); errors.IsNotFound(err) {
		return nil, UserErrNotFound()
	} else if err != nil {
		return nil, err
	}

	return p, nil
}

// addEndUserRecord records the user among the end-users of the project's
// chain, once.
func (svc *project) addEndUserRecord(ctx context.Context, p *types.Project, userID uint64) (*types.ProjectEndUser, error) {
	root := p.RootProjectID()
	rec, err := store.LookupProjectEndUserByProjectIDUserID(ctx, svc.store, root, userID)
	if err == nil {
		return rec, nil
	}
	if !errors.IsNotFound(err) {
		return nil, err
	}

	rec = &types.ProjectEndUser{
		ID:        nextID(),
		TenantID:  p.TenantID,
		ProjectID: root,
		UserID:    userID,
		AddedBy:   a.GetIdentityFromContext(ctx).Identity(),
		CreatedAt: *now(),
	}
	return rec, store.CreateProjectEndUser(ctx, svc.store, rec)
}

func (svc *project) readableProject(ctx context.Context, projectID uint64) (*types.Project, error) {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanReadProject(ctx, p) {
		return nil, ProjectErrNotAllowedToRead()
	}

	return p, nil
}

// canManageEndUsers reports whether the caller may manage the project's
// end-users: an editor of Build › End-users, or anyone who may manage the
// members of one of the version's end-user roles (an administrator outside
// the project).
func (svc *project) canManageEndUsers(ctx context.Context, p *types.Project) (bool, error) {
	if svc.ac.CanEditChainSection(ctx, p.ID, "build.users") {
		return true, nil
	}

	rr, _, err := store.SearchRoles(ctx, svc.store, types.RoleFilter{ProjectID: p.ID})
	if err != nil {
		return false, err
	}

	for _, r := range WithoutOwnerRoles(rr) {
		if svc.ac.CanManageMembersOnRole(ctx, r) {
			return true, nil
		}
	}

	return false, nil
}
