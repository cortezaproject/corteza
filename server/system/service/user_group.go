package service

import (
	"context"
	"fmt"
	"strconv"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	userGroupAccessController interface {
		CanGrant(context.Context) bool

		CanSearchUserGroups(context.Context) bool
		CanCreateUserGroup(context.Context) bool
		CanReadUserGroup(context.Context, *types.UserGroup) bool
		CanUpdateUserGroup(context.Context, *types.UserGroup) bool
		CanDeleteUserGroup(context.Context, *types.UserGroup) bool
		CanManageMembersOnUserGroup(context.Context, *types.UserGroup) bool
		CanEditChainSection(context.Context, uint64, ...string) bool
		CanReadInProject(context.Context, uint64) bool
	}

	UserGroupService interface {
		FindByID(ctx context.Context, userGroupID uint64) (*types.UserGroup, error)
		FindByHandle(ctx context.Context, handle string) (*types.UserGroup, error)
		Search(context.Context, types.UserGroupFilter) (types.UserGroupSet, types.UserGroupFilter, error)
		MemberCounts(ctx context.Context, gg types.UserGroupSet) (map[uint64]uint, error)

		Create(ctx context.Context, userGroup *types.UserGroup) (*types.UserGroup, error)
		Update(ctx context.Context, userGroup *types.UserGroup) (*types.UserGroup, error)

		DeleteByID(ctx context.Context, ID uint64) error
		UndeleteByID(ctx context.Context, ID uint64) error

		MemberList(ctx context.Context, userGroupID uint64) (types.UserSet, error)
		MemberAdd(ctx context.Context, userGroupID, userID uint64) error
		MemberRemove(ctx context.Context, userGroupID, userID uint64) error
	}

	eventbusUserGroupChangeRegistry interface {
		Register(eventbus.HandlerFn, ...eventbus.HandlerRegOp) uintptr
	}

	rbacUserGroupService interface {
		UpdateUserGroups(rr ...rbac.GroupMembers) (err error)
		AssignGroupMembers(group id.ID, members ...id.ID) (err error)

		AddNode(id id.ID, handle string, paths ...rbac.GroupNodePath) (err error)
		UpdateNode(id id.ID, handle string, paths ...rbac.GroupNodePath) (err error)
		RemoveNode(id id.ID) (err error)
	}

	userGroupAuth interface {
		RemoveAccessTokens(context.Context, *types.User) error
	}

	userGroupServices struct {
		eventbus      eventDispatcher
		rbac          rbacUserGroupService
		user          UserService
		role          RoleService
		defaultGroup  projectDefaultUserGroup
		rootUserGroup id.ID
	}
)

func UserGroup(rbac rbacUserGroupService) *userGroup {
	return &userGroup{
		ac:        DefaultAccessControl,
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		services: &userGroupServices{
			eventbus:     eventbus.Service(),
			rbac:         rbac,
			user:         DefaultUser,
			role:         DefaultRole,
			defaultGroup: DefaultAuthClient,
		},
	}
}

func (svc *userGroup) onActivate(ctx context.Context, _ *userGroupActionProps) (err error) {
	gMembers := []rbac.GroupMembers{}

	groups, _, err := svc.Search(ctx, types.UserGroupFilter{})
	if err != nil {
		return
	}

	live := make(map[uint64]bool, len(groups))
	for _, g := range groups {
		live[g.ID] = true
		if g.Config == nil || len(g.Config.Paths) == 0 {
			svc.services.rootUserGroup = id.MustNumID(g.ID)
		}
	}

	paths := make(map[uint64][]types.UserGroupPath, len(groups))
	for _, g := range groups {
		kept, dropped := liveParentPaths(g, live, svc.services.rootUserGroup.Num())
		paths[g.ID] = kept

		if len(dropped) > 0 {
			logger.Default().Warn(
				"user group reports to a deleted or missing group; the link is ignored until the group is re-parented",
				zap.Uint64("userGroupID", g.ID),
				zap.String("handle", g.Handle),
				zap.Uint64s("ignoredParents", dropped),
			)
		}
	}

	for _, ID := range breakReportingCycles(paths, svc.services.rootUserGroup.Num()) {
		logger.Default().Warn(
			"user group is part of a reporting cycle; it is placed under the root group until it is re-parented",
			zap.Uint64("userGroupID", ID),
		)
	}

	for _, g := range groups {

		roles, _, err := svc.services.role.Find(ctx, types.RoleFilter{
			Resource: fmt.Sprintf("corteza::system:user-group/%d", g.ID),
		})
		if err != nil {
			return err
		}

		var mm types.UserSet
		mm, err = svc.MemberList(ctx, g.ID)
		if err != nil {
			return err
		}

		var rr []id.ID
		for _, r := range roles {
			rr = append(rr, id.MustNumID(r.ID))
		}

		members := make([]id.ID, len(mm))
		for i, m := range mm {
			members[i] = id.MustNumID(m.ID)
		}

		pp := []rbac.GroupNodePath{}
		for _, p := range paths[g.ID] {
			pp = append(pp, rbac.GroupNodePath{
				SelfID: id.MustNumID(p.SelfID),
				Name:   p.Name,
			})
		}

		// @todo we need to reload this on specific changes
		gMembers = append(gMembers, rbac.ConvUserGroup(id.MustNumID(g.ID), g.Handle, members, rr, pp))
	}

	err = svc.services.rbac.UpdateUserGroups(gMembers...)
	if err != nil {
		return
	}

	return
}

func (svc *userGroup) Search(ctx context.Context, filter types.UserGroupFilter) (rr types.UserGroupSet, f types.UserGroupFilter, err error) {
	var (
		raProps = &userGroupActionProps{filter: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.UserGroup) (bool, error) {
		if !svc.ac.CanReadUserGroup(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		// A project's groups are listed to whoever reads the project; each is
		// still checked on its own.
		filter.ProjectID = rootProjectID(ctx, svc.store, filter.ProjectID)
		if !svc.ac.CanSearchUserGroups(ctx) && !svc.ac.CanReadInProject(ctx, filter.ProjectID) {
			return UserGroupErrNotAllowedToSearch()
		}

		if filter.Deleted > 0 {
			// If list with deleted or suspended users is requested
			// user must have access permissions to system (ie: is admin)
			//
			// not the best solution but ATM it allows us to have at least
			// some kind of control over who can see deleted or archived userGroups
			//if !svc.ac.CanAccess(ctx) {
			//	return UserGroupErrNotAllowedToListUserGroups()
			//}
		}

		if len(filter.Labels) > 0 {
			filter.LabeledIDs, err = label.Search(
				ctx,
				svc.store,
				types.UserGroup{}.LabelResourceKind(),
				filter.Labels,
			)

			if err != nil {
				return err
			}

			// labels specified but no labeled resources found
			if len(filter.LabeledIDs) == 0 {
				return nil
			}
		}

		if rr, f, err = store.SearchUserGroups(ctx, svc.store, filter); err != nil {
			return err
		}

		def := svc.defaultGroupID(ctx)
		for _, r := range rr {
			r.IsRoot = id.MustNumID(r.ID).Equal(svc.services.rootUserGroup)
			r.IsDefault = def != 0 && r.ID == def
		}

		if err = label.Load(ctx, svc.store, toLabeledUserGroups(rr)...); err != nil {
			return err
		}

		return nil
	}()

	return rr, f, svc.recordAction(ctx, raProps, UserGroupActionSearch, err)
}

// defaultGroupID is the group a new user is placed in; 0 when there is none or
// it cannot be told.
func (svc *userGroup) defaultGroupID(ctx context.Context) uint64 {
	if svc.services.defaultGroup == nil {
		return 0
	}

	def, err := svc.services.defaultGroup.DefaultUserGroupID(ctx)
	if err != nil {
		return 0
	}

	return def
}

func (svc *userGroup) FindByID(ctx context.Context, userGroupID uint64) (r *types.UserGroup, err error) {
	var (
		raProps = &userGroupActionProps{userGroup: &types.UserGroup{ID: userGroupID}}
	)

	err = func() error {
		if r, err = svc.findByID(ctx, userGroupID); err != nil {
			return err
		}

		r.IsRoot = id.MustNumID(r.ID).Equal(svc.services.rootUserGroup)
		if def := svc.defaultGroupID(ctx); def != 0 {
			r.IsDefault = r.ID == def
		}

		raProps.setUserGroup(r)
		return nil
	}()

	return r, svc.recordAction(ctx, raProps, UserGroupActionLookup, err)
}

func (svc *userGroup) findByID(ctx context.Context, userGroupID uint64) (*types.UserGroup, error) {
	r, err := loadUserGroup(ctx, svc.store, userGroupID)
	return svc.proc(ctx, r, err)
}

func (svc *userGroup) FindByHandle(ctx context.Context, h string) (r *types.UserGroup, err error) {
	var (
		raProps = &userGroupActionProps{userGroup: &types.UserGroup{Handle: h}}
	)

	err = func() error {
		r, err = store.LookupUserGroupByHandle(ctx, svc.store, h)
		if r, err = svc.proc(ctx, r, err); err != nil {
			return err
		}

		raProps.setUserGroup(r)
		return nil
	}()

	return r, svc.recordAction(ctx, raProps, UserGroupActionLookup, err)
}

// FindByAny finds userGroup by given identifier (id, handle, name)
func (svc *userGroup) FindByAny(ctx context.Context, identifier interface{}) (r *types.UserGroup, err error) {
	if ID, ok := identifier.(uint64); ok {
		return svc.FindByID(ctx, ID)
	} else if strIdentifier, ok := identifier.(string); ok {
		if ID, _ := strconv.ParseUint(strIdentifier, 10, 64); ID > 0 {
			return svc.FindByID(ctx, ID)
		} else {
			r, err = svc.FindByHandle(ctx, strIdentifier)
			return r, err
		}
	} else {
		return nil, UserGroupErrInvalidID()
	}
}

// proc is the shared post-load step for findByID and findByHandle, and so for
// FindByID/FindByHandle/FindByAny above it.
//
// The read check lives here because those three paths had none: they loaded
// straight from the store and returned, so any authenticated caller could fetch
// any group by ID or handle. Search has always checked per row (see
// filter.Check above), and onMemberList checked separately after calling
// findByID — the single-fetch path was the outlier, not the rule.
func (svc *userGroup) proc(ctx context.Context, r *types.UserGroup, err error) (*types.UserGroup, error) {
	if err != nil {
		if errors.IsNotFound(err) {
			return nil, UserGroupErrNotFound()
		}

		return nil, err
	}

	if !svc.ac.CanReadUserGroup(ctx, r) {
		return nil, UserGroupErrNotAllowedToRead()
	}

	if err = label.Load(ctx, svc.store, r); err != nil {
		return nil, err
	}

	return r, nil
}

// validate runs at the top of the generated Create, before the access check, on
// the incoming record. checkPaths additionally normalises new.Config (defaults
// it and is the reason it runs before the access check / event in the original).
func (svc *userGroup) validate(ctx context.Context, new *types.UserGroup) error {
	svc.placeProjectGroup(ctx, new)

	if !handle.IsValid(new.Handle) {
		return UserGroupErrInvalidHandle()
	}

	if err := svc.checkPaths(new); err != nil {
		return err
	}

	if err := svc.checkParents(ctx, new); err != nil {
		return err
	}

	if !svc.isValidStructure(ctx, new) {
		return UserGroupErrInvalidUpdateStructure()
	}

	return nil
}

// beforeCreate runs after the access check and before the generated Create
// assigns the ID / timestamps and persists. It fires the (synchronous)
// before-create event and then enforces handle uniqueness, matching the original
// ordering exactly.
func (svc *userGroup) beforeCreate(ctx context.Context, new *types.UserGroup) error {
	if err := svc.services.eventbus.WaitFor(ctx, event.UserGroupBeforeCreate(new, nil)); err != nil {
		return err
	}

	return svc.UniqueCheck(ctx, new)
}

// afterCreate runs after the generated Create has persisted the record and its
// labels. It registers the rbac node and then dispatches the after-create event
// asynchronously (eventbus.Dispatch), preserving the original's
// "AddNode before AfterCreate" ordering and fire-and-forget semantics.
func (svc *userGroup) afterCreate(ctx context.Context, r *types.UserGroup) error {
	pp := []rbac.GroupNodePath{}
	for _, p := range r.Config.Paths {
		pp = append(pp, rbac.GroupNodePath{
			SelfID: id.MustNumID(p.SelfID),
			Name:   p.Name,
		})
	}

	if err := svc.services.rbac.AddNode(id.MustNumID(r.ID), r.Handle, pp...); err != nil {
		return err
	}

	svc.services.eventbus.Dispatch(ctx, event.UserGroupAfterCreate(r, r))
	return nil
}

func (svc *userGroup) Update(ctx context.Context, upd *types.UserGroup) (r *types.UserGroup, err error) {
	var (
		old     *types.UserGroup
		raProps = &userGroupActionProps{update: upd}
	)

	err = func() (err error) {
		if r, err = loadUserGroup(ctx, svc.store, upd.ID); err != nil {
			return
		}

		// The stored labels, for the update to be compared against: an update
		// that carries labels replaces them, one that carries none leaves them.
		if upd.Labels != nil {
			if err = label.Load(ctx, svc.store, r); err != nil {
				return
			}
		}

		old = r.Clone()
		raProps.setUserGroup(r)

		if !handle.IsValid(upd.Handle) {
			return UserGroupErrInvalidHandle()
		}

		upd.ProjectID = r.ProjectID
		if r.ProjectID != 0 {
			upd.Config = r.Config
		}

		if !svc.ac.CanUpdateUserGroup(ctx, upd) {
			return UserGroupErrNotAllowedToUpdate()
		}

		if err = svc.checkPaths(upd); err != nil {
			return err
		}

		if err = svc.checkParents(ctx, upd); err != nil {
			return err
		}

		if !svc.isValidStructure(ctx, upd) {
			return UserGroupErrInvalidUpdateStructure()
		}

		// Test if stale (update has an older version of data)
		if isStale(upd.UpdatedAt, r.UpdatedAt, r.CreatedAt) {
			return UserGroupErrStaleData()
		}

		if err = svc.services.eventbus.WaitFor(ctx, event.UserGroupBeforeUpdate(upd, r)); err != nil {
			return
		}

		if err = svc.UniqueCheck(ctx, upd); err != nil {
			return
		}

		r.Handle = upd.Handle
		r.Meta = upd.Meta
		r.UpdatedAt = now()
		r.Config = upd.Config

		// Assign changed values
		if err = store.UpdateUserGroup(ctx, svc.store, r); err != nil {
			return err
		}

		if label.Changed(r.Labels, upd.Labels) {
			if err = label.Update(ctx, svc.store, upd); err != nil {
				return
			}

			r.Labels = upd.Labels
		}

		pp := []rbac.GroupNodePath{}
		for _, p := range r.Config.Paths {
			pp = append(pp, rbac.GroupNodePath{
				SelfID: id.MustNumID(p.SelfID),
				Name:   p.Name,
			})
		}

		err = svc.services.rbac.UpdateNode(id.MustNumID(r.ID), r.Handle, pp...)
		if err != nil {
			return
		}

		svc.services.eventbus.Dispatch(ctx, event.UserGroupAfterUpdate(upd, r))

		return nil
	}()

	return r, svc.recordAction(ctx, raProps, UserGroupActionUpdate, err, old, r)
}

func (svc *userGroup) UniqueCheck(ctx context.Context, r *types.UserGroup) (err error) {
	var (
		raProps = &userGroupActionProps{userGroup: r}
	)

	if r.Handle != "" {
		if ex, _ := store.LookupUserGroupByHandle(ctx, svc.store, r.Handle); ex != nil && ex.ID > 0 && ex.ID != r.ID {
			raProps.setExisting(ex)
			return UserGroupErrHandleNotUnique()
		}
	}

	return nil
}

func (svc *userGroup) DeleteByID(ctx context.Context, userGroupID uint64) (err error) {
	var (
		r       *types.UserGroup
		raProps = &userGroupActionProps{userGroup: &types.UserGroup{ID: userGroupID}}
	)

	err = func() (err error) {
		if r, err = svc.findByID(ctx, userGroupID); err != nil {
			return err
		}

		raProps.setUserGroup(r)

		if !svc.ac.CanDeleteUserGroup(ctx, r) {
			return UserGroupErrNotAllowedToDelete()
		}

		if err = svc.referencedByAuthClient(ctx, r.ID); err != nil {
			return err
		}

		if err = svc.checkEmpty(ctx, r.ID); err != nil {
			return err
		}

		if err = svc.services.eventbus.WaitFor(ctx, event.UserGroupBeforeDelete(nil, r)); err != nil {
			return
		}

		// out of the live tree first, so a group the tree refuses stays as it was
		if err = svc.services.rbac.RemoveNode(id.MustNumID(r.ID)); err != nil {
			return
		}

		r.DeletedAt = now()

		if err = store.UpdateUserGroup(ctx, svc.store, r); err != nil {
			return
		}

		svc.services.eventbus.Dispatch(ctx, event.UserGroupAfterDelete(nil, r))

		return
	}()

	return svc.recordAction(ctx, raProps, UserGroupActionDelete, err)
}

// referencedByAuthClient prevents deleting a user group that is used as the
// security user group on any auth client
func (svc *userGroup) referencedByAuthClient(ctx context.Context, userGroupID uint64) error {
	if userGroupID == 0 {
		return nil
	}

	cc, _, err := store.SearchAuthClients(ctx, svc.store, types.AuthClientFilter{})
	if err != nil {
		return err
	}

	for _, c := range cc {
		if c.Security != nil && c.Security.UserGroup == userGroupID {
			return UserGroupErrNotAllowedToDelete()
		}
	}

	return nil
}

func (svc *userGroup) UndeleteByID(ctx context.Context, userGroupID uint64) (err error) {
	var (
		r, upd  *types.UserGroup
		raProps = &userGroupActionProps{userGroup: &types.UserGroup{ID: userGroupID}}
	)

	err = func() (err error) {
		if r, err = svc.findByID(ctx, userGroupID); err != nil {
			return err
		}

		upd = r.Clone()
		if err = svc.services.eventbus.WaitFor(ctx, event.UserGroupBeforeUpdate(upd, r)); err != nil {
			return
		}

		raProps.setUserGroup(upd)

		if !svc.ac.CanDeleteUserGroup(ctx, upd) {
			return UserGroupErrNotAllowedToDelete()
		}

		if err = svc.checkParents(ctx, upd); err != nil {
			return err
		}

		upd.DeletedAt = nil
		if err = store.UpdateUserGroup(ctx, svc.store, upd); err != nil {
			return
		}

		pp := []rbac.GroupNodePath{}
		for _, p := range upd.Config.Paths {
			pp = append(pp, rbac.GroupNodePath{
				SelfID: id.MustNumID(p.SelfID),
				Name:   p.Name,
			})
		}

		err = svc.services.rbac.AddNode(id.MustNumID(upd.ID), upd.Handle, pp...)
		if err != nil {
			return
		}

		svc.services.eventbus.Dispatch(ctx, event.UserGroupAfterUpdate(upd, r))
		return nil
	}()

	return svc.recordAction(ctx, raProps, UserGroupActionUndelete, err, r, upd)
}

func (svc *userGroup) onMemberList(ctx context.Context, aProps *userGroupActionProps, userGroupID uint64) (mm types.UserSet, err error) {
	var (
		r *types.UserGroup
	)

	aProps.userGroup = &types.UserGroup{ID: userGroupID}

	if userGroupID == 0 {
		return nil, UserGroupErrInvalidID()
	}

	if r, err = svc.findByID(ctx, userGroupID); err != nil {
		return nil, err
	}

	if !svc.ac.CanReadUserGroup(ctx, r) {
		return nil, UserGroupErrNotAllowedToRead()
	}

	mm, _, err = store.SearchUsers(ctx, svc.store, types.UserFilter{
		UserGroupID: userGroupID,
	})

	return mm, err
}

// onMemberAdd adds member (user) to a userGroup
func (svc *userGroup) onMemberAdd(ctx context.Context, aProps *userGroupActionProps, userGroupID, memberID uint64) (err error) {
	var (
		g *types.UserGroup
		m *types.User
	)

	aProps.userGroup = &types.UserGroup{ID: userGroupID}
	aProps.member = &types.User{ID: memberID}

	if userGroupID == 0 || memberID == 0 {
		return UserGroupErrInvalidID()
	}

	if g, err = svc.findByID(ctx, userGroupID); err != nil {
		return
	}

	if g.DeletedAt != nil {
		return UserGroupErrNotFound()
	}

	aProps.setUserGroup(g)

	if m, err = svc.services.user.FindByID(ctx, memberID); err != nil {
		return
	}

	aProps.setMember(m)

	if err = checkGroupMove(ctx, svc.store, svc.ac, svc.services.defaultGroup, g, m); err != nil {
		return
	}

	m.UserGroupID = g.ID

	if err = svc.services.eventbus.WaitFor(ctx, event.UserGroupBeforeMemberAdd(g, g)); err != nil {
		return
	}

	if err = store.UpdateUser(ctx, svc.store, m); err != nil {
		return
	}
	defer forgetProjectAccess(g.ProjectID)

	err = svc.services.rbac.AssignGroupMembers(id.MustNumID(m.UserGroupID), id.MustNumID(m.ID))
	if err != nil {
		return
	}

	_ = svc.services.eventbus.WaitForEach(ctx, event.UserGroupAfterMemberAdd(g, g))
	return nil
}

// onMemberRemove takes a member out of a project's user group and puts them
// back in the default group. A person is in one group at a time, so an
// organisation group's member is moved by adding them to another group.
func (svc *userGroup) onMemberRemove(ctx context.Context, aProps *userGroupActionProps, userGroupID, memberID uint64) (err error) {
	var (
		g *types.UserGroup
		m *types.User
	)

	aProps.userGroup = &types.UserGroup{ID: userGroupID}
	aProps.member = &types.User{ID: memberID}

	if userGroupID == 0 || memberID == 0 {
		return UserGroupErrInvalidID()
	}

	if g, err = svc.findByID(ctx, userGroupID); err != nil {
		return
	}

	aProps.setUserGroup(g)

	if g.ProjectID == 0 {
		return UserGroupErrNotProjectGroup()
	}

	if !svc.ac.CanManageMembersOnUserGroup(ctx, g) {
		return UserGroupErrNotAllowedToManageMembers()
	}

	if m, err = store.LookupUserByID(ctx, svc.store, memberID); err != nil {
		return
	}

	aProps.setMember(m)

	if m.UserGroupID != g.ID {
		return nil
	}

	to, err := svc.services.defaultGroup.DefaultUserGroupID(ctx)
	if err != nil {
		return err
	}

	if to == 0 {
		return ProjectErrNoDefaultUserGroup()
	}

	m.UserGroupID = to
	if err = store.UpdateUser(ctx, svc.store, m); err != nil {
		return
	}
	defer forgetProjectAccess(g.ProjectID)

	return svc.services.rbac.AssignGroupMembers(id.MustNumID(to), id.MustNumID(m.ID))
}

// checkProjectMember lets a project's user group take only people who lose
// nothing by moving: those in the default group or in another group of the
// same project. A person is in one group at a time, so anyone else would be
// pulled out of their organisation group and the roles it gives them.
func (svc *userGroup) checkProjectMember(ctx context.Context, g *types.UserGroup, m *types.User) error {
	return checkProjectMember(ctx, svc.store, svc.services.defaultGroup, g, m)
}

func checkProjectMember(ctx context.Context, s store.UserGroups, dg userDefaultGroup, g *types.UserGroup, m *types.User) error {
	if g.ProjectID == 0 || m.UserGroupID == 0 || m.UserGroupID == g.ID {
		return nil
	}

	if dg != nil {
		def, err := dg.DefaultUserGroupID(ctx)
		if err != nil {
			return err
		}

		if m.UserGroupID == def {
			return nil
		}
	}

	cur, err := store.LookupUserGroupByID(ctx, s, m.UserGroupID)
	if errors.IsNotFound(err) {
		return nil
	}

	if err != nil {
		return err
	}

	if cur.DeletedAt == nil && cur.ProjectID != g.ProjectID {
		return UserGroupErrMemberNotInProject()
	}

	return nil
}

type groupMoveAccess interface {
	CanManageMembersOnUserGroup(context.Context, *types.UserGroup) bool
}

// checkGroupMove decides whether the caller may move m into g: members.manage
// on g, and on the group m leaves unless it is the default group everybody
// starts in; a project group takes only people from that project or the
// default group; and g's roles, with those of every group below it, may give
// nothing the caller lacks
func checkGroupMove(ctx context.Context, s store.UserGroups, ac groupMoveAccess, dg userDefaultGroup, g *types.UserGroup, m *types.User) error {
	if !ac.CanManageMembersOnUserGroup(ctx, g) {
		return UserGroupErrNotAllowedToManageMembers()
	}

	if m.UserGroupID != 0 && m.UserGroupID != g.ID {
		var def uint64
		if dg != nil {
			d, err := dg.DefaultUserGroupID(ctx)
			if err != nil {
				return err
			}
			def = d
		}

		if m.UserGroupID != def {
			cur, err := store.LookupUserGroupByID(ctx, s, m.UserGroupID)
			if err != nil && !errors.IsNotFound(err) {
				return err
			}

			if err == nil && cur.DeletedAt == nil && !ac.CanManageMembersOnUserGroup(ctx, cur) {
				return UserGroupErrNotAllowedToManageMembers()
			}
		}
	}

	if err := checkProjectMember(ctx, s, dg, g, m); err != nil {
		return err
	}

	return groupCeiling(ctx, g.ID)
}

// placeProjectGroup puts a project's group on its chain's root, which the whole
// chain shares it from, and under the root user group: a group without a parent
// is taken for the root of the org tree.
func (svc *userGroup) placeProjectGroup(ctx context.Context, g *types.UserGroup) {
	if g.ProjectID == 0 {
		return
	}

	g.ProjectID = rootProjectID(ctx, svc.store, g.ProjectID)

	if g.Config == nil {
		g.Config = &types.UserGroupConfig{}
	}

	if len(g.Config.Paths) == 0 && !svc.services.rootUserGroup.IsZero() {
		g.Config.Paths = []types.UserGroupPath{{SelfID: svc.services.rootUserGroup.Num()}}
	}
}

// liveParentPaths keeps a group's parent links to live groups. A non-root group
// whose every parent is gone is placed under the root group, so the org tree can
// still be built from data a past delete left behind.
func liveParentPaths(g *types.UserGroup, live map[uint64]bool, root uint64) (kept []types.UserGroupPath, dropped []uint64) {
	if g.Config == nil || len(g.Config.Paths) == 0 {
		return nil, nil
	}

	for _, p := range g.Config.Paths {
		if live[p.SelfID] {
			kept = append(kept, p)
			continue
		}

		dropped = append(dropped, p.SelfID)
	}

	if len(kept) == 0 && g.ID != root {
		kept = []types.UserGroupPath{{SelfID: root}}
	}

	return kept, dropped
}

// breakReportingCycles places the lowest-ID group of every reporting cycle under
// the root group, so each group reaches the root again. It returns the groups it
// moved.
func breakReportingCycles(paths map[uint64][]types.UserGroupPath, root uint64) (moved []uint64) {
	onCycle := func(start uint64) bool {
		var (
			seen  = map[uint64]bool{}
			stack = []uint64{}
		)

		for _, p := range paths[start] {
			stack = append(stack, p.SelfID)
		}

		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			if cur == start {
				return true
			}

			if seen[cur] {
				continue
			}
			seen[cur] = true

			for _, p := range paths[cur] {
				stack = append(stack, p.SelfID)
			}
		}

		return false
	}

	for {
		var lowest uint64
		for ID := range paths {
			if ID != root && (lowest == 0 || ID < lowest) && onCycle(ID) {
				lowest = ID
			}
		}

		if lowest == 0 {
			return moved
		}

		paths[lowest] = []types.UserGroupPath{{SelfID: root}}
		moved = append(moved, lowest)
	}
}

func loadUserGroup(ctx context.Context, s store.UserGroups, ID uint64) (res *types.UserGroup, err error) {
	if ID == 0 {
		return nil, UserGroupErrInvalidID()
	}

	if res, err = store.LookupUserGroupByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, UserGroupErrNotFound()
	}

	return
}

func (svc *userGroup) isValidStructure(ctx context.Context, g *types.UserGroup) (ok bool) {
	// @todo :)
	return true
}

// checkParents refuses parent links to groups that do not exist or are deleted,
// and links that would place the group below itself.
func (svc *userGroup) checkParents(ctx context.Context, g *types.UserGroup) error {
	if g.Config == nil {
		return nil
	}

	for _, p := range g.Config.Paths {
		if p.SelfID == g.ID {
			return UserGroupErrCyclicPath()
		}

		parent, err := store.LookupUserGroupByID(ctx, svc.store, p.SelfID)
		if errors.IsNotFound(err) || (err == nil && parent.DeletedAt != nil) {
			return UserGroupErrParentNotFound()
		}

		if err != nil {
			return err
		}
	}

	if g.ID == 0 {
		return nil
	}

	// walk up from every parent; reaching the group itself means it would sit below itself
	var (
		seen  = map[uint64]bool{}
		queue = make([]uint64, 0, len(g.Config.Paths))
	)

	for _, p := range g.Config.Paths {
		queue = append(queue, p.SelfID)
	}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur == g.ID {
			return UserGroupErrCyclicPath()
		}

		if seen[cur] {
			continue
		}
		seen[cur] = true

		ancestor, err := store.LookupUserGroupByID(ctx, svc.store, cur)
		if errors.IsNotFound(err) {
			continue
		}

		if err != nil {
			return err
		}

		if ancestor.Config == nil {
			continue
		}

		for _, p := range ancestor.Config.Paths {
			queue = append(queue, p.SelfID)
		}
	}

	return nil
}

// checkEmpty refuses a group that still has members who are not deleted, or
// groups that report to it.
func (svc *userGroup) checkEmpty(ctx context.Context, userGroupID uint64) error {
	members, _, err := store.SearchUsers(ctx, svc.store, types.UserFilter{UserGroupID: userGroupID})
	if err != nil {
		return err
	}

	if len(members) > 0 {
		return UserGroupErrHasMembers()
	}

	groups, _, err := store.SearchUserGroups(ctx, svc.store, types.UserGroupFilter{})
	if err != nil {
		return err
	}

	for _, g := range groups {
		if g.Config == nil {
			continue
		}

		for _, p := range g.Config.Paths {
			if p.SelfID == userGroupID {
				return UserGroupErrHasChildGroups()
			}
		}
	}

	return nil
}

// checkPaths requires the root group to have no parent links and every other
// group at least one, each naming a parent and each with its own relationship name.
func (svc *userGroup) checkPaths(g *types.UserGroup) error {
	if g.Config == nil {
		g.Config = &types.UserGroupConfig{}
	}

	if id.MustNumID(g.ID).Equal(svc.services.rootUserGroup) {
		if len(g.Config.Paths) > 0 {
			return UserGroupErrInvalidSelfID()
		}

		return nil
	}

	if len(g.Config.Paths) == 0 {
		return UserGroupErrMissingSelfID()
	}

	names := make(map[string]bool, len(g.Config.Paths))
	for _, p := range g.Config.Paths {
		if p.SelfID == 0 {
			return UserGroupErrInvalidSelfID()
		}

		if names[p.Name] {
			return UserGroupErrDuplicatePathName()
		}

		names[p.Name] = true
	}

	return nil
}

// MemberCounts counts the live users of each listed group.
func (svc *userGroup) MemberCounts(ctx context.Context, gg types.UserGroupSet) (map[uint64]uint, error) {
	ids := make([]uint64, len(gg))
	for i, g := range gg {
		ids[i] = g.ID
	}

	return store.CountUserGroupMembers(ctx, svc.store, ids)
}
