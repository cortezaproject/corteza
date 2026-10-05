package service

import (
	"context"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// End-users of a project: the people who hold its end-user roles (system roles
// with the version's projectID), and the privacy notice acceptance recorded
// for each on the chain root.

type (
	projectUserCreator interface {
		Create(ctx context.Context, u *types.User) (*types.User, error)
	}

	projectRoleMembers interface {
		MemberAdd(ctx context.Context, roleID, userID uint64) error
	}

	projectDefaultUserGroup interface {
		DefaultUserGroupID(ctx context.Context) (uint64, error)
	}
)

// ListPrivacyNotices lists the privacy notice records of the project's chain.
func (svc *project) ListPrivacyNotices(ctx context.Context, projectID uint64) (types.ProjectPrivacyNoticeSet, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	set, _, err := store.SearchProjectPrivacyNotices(ctx, svc.store, types.ProjectPrivacyNoticeFilter{ProjectID: p.RootProjectID()})
	return set, err
}

// SetPrivacyNotice records that the user accepted the project's privacy
// notice, or clears the record. An acceptance already recorded keeps its date.
func (svc *project) SetPrivacyNotice(ctx context.Context, projectID, userID uint64, accepted bool) (*types.ProjectPrivacyNotice, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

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

	return setPrivacyNotice(ctx, svc.store, p, userID, accepted)
}

func setPrivacyNotice(ctx context.Context, s store.Storer, p *types.Project, userID uint64, accepted bool) (*types.ProjectPrivacyNotice, error) {
	var (
		by = a.GetIdentityFromContext(ctx).Identity()
		n  *types.ProjectPrivacyNotice
	)

	n, err := store.LookupProjectPrivacyNoticeByProjectIDUserID(ctx, s, p.RootProjectID(), userID)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}

	if n == nil {
		n = &types.ProjectPrivacyNotice{
			ID:        nextID(),
			TenantID:  p.TenantID,
			ProjectID: p.RootProjectID(),
			UserID:    userID,
			CreatedAt: *now(),
		}
		if accepted {
			n.AcceptedAt, n.RecordedBy = now(), by
		}
		return n, store.CreateProjectPrivacyNotice(ctx, s, n)
	}

	switch {
	case accepted && n.AcceptedAt == nil:
		n.AcceptedAt, n.RecordedBy = now(), by
	case !accepted && n.AcceptedAt != nil:
		n.AcceptedAt, n.RecordedBy = nil, by
	default:
		return n, nil
	}

	n.UpdatedAt = now()
	return n, store.UpdateProjectPrivacyNotice(ctx, s, n)
}

// CreateEndUser makes a platform user with the name and email, in the
// default user group for new users, and gives them the end-user roles; the
// roles must be this version's own. Creating the user takes the caller's
// user.create.
func (svc *project) CreateEndUser(ctx context.Context, projectID uint64, name, email string, roleIDs []uint64, privacyAccepted bool) (*types.User, error) {
	p, err := svc.readableProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	if len(roleIDs) == 0 {
		return nil, ProjectErrEndUserRolesMissing()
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

	for _, id := range roleIDs {
		if err = svc.services.roles.MemberAdd(ctx, id, u.ID); err != nil {
			return u, err
		}
	}

	if privacyAccepted {
		if _, err = setPrivacyNotice(ctx, svc.store, p, u.ID, true); err != nil {
			return u, err
		}
	}

	return u, nil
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

// canManageEndUsers reports whether the caller may manage the members of at
// least one of the version's end-user roles.
func (svc *project) canManageEndUsers(ctx context.Context, p *types.Project) (bool, error) {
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
