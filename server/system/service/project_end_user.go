package service

import (
	"context"
	"strings"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// End-users of a project: the people who hold its end-user roles (system roles
// with the version's projectID), and the privacy notice versions each has
// accepted, recorded on the chain root.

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
func (svc *project) SetPrivacyNotice(ctx context.Context, projectID, userID uint64, accepted bool, note string) (out *types.ProjectPrivacyNotice, err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	out, err = svc.setPrivacyNotice(ctx, projectID, userID, accepted, note, aProps)
	return out, svc.recordAction(ctx, aProps, ProjectActionRecordPrivacyAcceptance, err)
}

func (svc *project) setPrivacyNotice(ctx context.Context, projectID, userID uint64, accepted bool, note string, aProps *projectActionProps) (*types.ProjectPrivacyNotice, error) {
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
// default user group for new users, and gives them the end-user roles; the
// roles must be this version's own. privacyAccepted records on their behalf
// that they accepted the current privacy notice version, when there is one.
// Creating the user takes the caller's user.create.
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
