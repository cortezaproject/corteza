package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	intAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/pkg/slice"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	roleServices struct {
		eventbus eventDispatcher
		rbac     rbacRuleService
		user     UserService
		auth     roleAuth
		// list of all system roles
		system map[string]bool
		// list of all closed roles
		closed map[string]bool
	}

	roleAccessController interface {
		CanBuildInProject(context.Context, uint64) bool
		CanGrant(context.Context) bool

		CanSearchRoles(context.Context) bool
		CanReadInProject(context.Context, uint64) bool
		CanCreateRole(context.Context) bool
		CanReadRole(context.Context, *types.Role) bool
		CanUpdateRole(context.Context, *types.Role) bool
		CanDeleteRole(context.Context, *types.Role) bool
		CanManageMembersOnRole(context.Context, *types.Role) bool

		// Membership answers "which roles does this user hold", so it is gated
		// on reading the subject rather than on each role.
		CanReadUser(context.Context, *types.User) bool
	}

	RoleService interface {
		CheckMemberAdd(ctx context.Context, roleID uint64) error
		FindByID(ctx context.Context, roleID uint64) (*types.Role, error)
		FindByName(ctx context.Context, name string) (*types.Role, error)
		FindByHandle(ctx context.Context, handle string) (*types.Role, error)
		FindByAny(ctx context.Context, identifier interface{}) (*types.Role, error)
		Find(context.Context, types.RoleFilter) (types.RoleSet, types.RoleFilter, error)
		Search(context.Context, types.RoleFilter) (types.RoleSet, types.RoleFilter, error)
		DeleteByID(ctx context.Context, ID uint64) error

		IsSystem(r *types.Role) bool
		IsClosed(r *types.Role) bool

		Create(ctx context.Context, role *types.Role) (*types.Role, error)
		Update(ctx context.Context, role *types.Role) (*types.Role, error)

		Archive(ctx context.Context, ID uint64) error
		Unarchive(ctx context.Context, ID uint64) error
		Delete(ctx context.Context, ID uint64) error
		Undelete(ctx context.Context, ID uint64) error
		UndeleteByID(ctx context.Context, ID uint64) error
		CloneRules(ctx context.Context, ID uint64, cloneToRoleID ...uint64) error

		Membership(ctx context.Context, userID uint64) (types.RoleMemberSet, error)
		MemberList(ctx context.Context, roleID uint64) (types.RoleMemberSet, error)
		MemberCounts(ctx context.Context, rr types.RoleSet) (map[uint64]types.RoleMemberCount, error)
		MembersOf(ctx context.Context, rr types.RoleSet) (users, groups map[uint64][]uint64, err error)
		MemberAdd(ctx context.Context, roleID, userID uint64) error
		MemberAddGroup(ctx context.Context, roleID, userGroupID uint64) error
		MemberRemove(ctx context.Context, roleID, userID uint64) error
		MemberRemoveGroup(ctx context.Context, roleID, userGroupID uint64) error
	}

	eventbusRoleChangeRegistry interface {
		Register(eventbus.HandlerFn, ...eventbus.HandlerRegOp) uintptr
	}

	rbacRoleUpdater interface {
		UpdateRoles(rr ...*rbac.Role)
	}

	rbacRuleService interface {
		CloneRulesByRoleID(ctx context.Context, roleID uint64, toRoleID ...uint64) error
		AddGroupRole(group id.ID, roles ...id.ID) error
		RemoveGroupRole(group id.ID, roles ...id.ID) error
	}

	roleAuth interface {
		RemoveAccessTokens(context.Context, *types.User) error
	}
)

func Role(rbac rbacRuleService) *role {
	return &role{
		ac:        DefaultAccessControl,
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		services: &roleServices{
			eventbus: eventbus.Service(),
			rbac:     rbac,
			user:     DefaultUser,
			auth:     DefaultAuth,
			system:   make(map[string]bool),
			closed:   make(map[string]bool),
		},
	}
}

// SetSystem sets list of handles for all system roles
//
// System roles can not be changed or deleted
func (svc *role) SetSystem(hh ...string) {
	svc.services.system = slice.ToStringBoolMap(hh)
	delete(svc.services.system, "")
}

func (svc role) IsSystem(r *types.Role) bool {
	return len(r.Handle) > 0 && svc.services.system[r.Handle]
}

// BuiltinRole tells a role the platform defines and protects on every
// instance: a bypass, authenticated or anonymous role, by its handle whatever
// its case. The default handles count before the role service is set up.
func BuiltinRole(r *types.Role) bool {
	h := strings.ToLower(r.Handle)
	switch h {
	case "":
		return false
	case intAuth.BypassRoleHandle, intAuth.AuthenticatedRoleHandle, intAuth.AnonymousRoleHandle:
		return true
	}
	return DefaultRole != nil && (DefaultRole.services.system[r.Handle] || DefaultRole.services.system[h])
}

// SetClosed sets list of handles for all closed roles
//
// Closed roles can not have members
func (svc *role) SetClosed(hh ...string) {
	svc.services.closed = slice.ToStringBoolMap(hh)
	delete(svc.services.closed, "")
}

func (svc role) IsClosed(r *types.Role) bool {
	return len(r.Handle) > 0 && svc.services.closed[r.Handle]
}

func (svc role) IsContextual(r *types.Role) bool {
	return r.Meta != nil && r.Meta.Context != nil && len(r.Meta.Context.Expr) > 0
}

func (svc role) Delete(ctx context.Context, ID uint64) error   { return svc.DeleteByID(ctx, ID) }
func (svc role) Undelete(ctx context.Context, ID uint64) error { return svc.UndeleteByID(ctx, ID) }

func (svc role) Find(ctx context.Context, filter types.RoleFilter) (types.RoleSet, types.RoleFilter, error) {
	return svc.Search(ctx, filter)
}

func (svc role) findByID(ctx context.Context, roleID uint64) (*types.Role, error) {
	r, err := loadRole(ctx, svc.store, roleID)
	return svc.proc(ctx, r, err)
}

func (svc role) FindByName(ctx context.Context, name string) (r *types.Role, err error) {
	var (
		raProps = &roleActionProps{role: &types.Role{Name: name}}
	)

	err = func() error {
		r, err = store.LookupRoleByName(ctx, svc.store, name)
		if r, err = svc.proc(ctx, r, err); err != nil {
			return err
		}

		if !svc.ac.CanReadRole(ctx, r) {
			r = nil
			return RoleErrNotAllowedToRead()
		}

		raProps.setRole(r)
		return nil
	}()

	return r, svc.recordAction(ctx, raProps, RoleActionLookup, err)
}

func (svc role) FindByHandle(ctx context.Context, h string) (r *types.Role, err error) {
	var (
		raProps = &roleActionProps{role: &types.Role{Handle: h}}
	)

	err = func() error {
		r, err = store.LookupRoleByHandle(ctx, svc.store, h)
		if r, err = svc.proc(ctx, r, err); err != nil {
			return err
		}

		if !svc.ac.CanReadRole(ctx, r) {
			r = nil
			return RoleErrNotAllowedToRead()
		}

		raProps.setRole(r)
		return nil
	}()

	return r, svc.recordAction(ctx, raProps, RoleActionLookup, err)
}

// FindByAny finds role by given identifier (id, handle, name)
func (svc role) FindByAny(ctx context.Context, identifier interface{}) (r *types.Role, err error) {
	if ID, ok := identifier.(uint64); ok {
		return svc.FindByID(ctx, ID)
	} else if strIdentifier, ok := identifier.(string); ok {
		if ID, _ := strconv.ParseUint(strIdentifier, 10, 64); ID > 0 {
			return svc.FindByID(ctx, ID)
		} else {
			r, err = svc.FindByHandle(ctx, strIdentifier)

			if (err == nil && r.ID == 0) || errors.IsNotFound(err) {
				return svc.FindByName(ctx, strIdentifier)
			}

			return r, err
		}
	} else {
		return nil, RoleErrInvalidID()
	}
}

func (svc role) proc(ctx context.Context, r *types.Role, err error) (*types.Role, error) {
	if err != nil {
		if errors.IsNotFound(err) {
			return nil, RoleErrNotFound()
		}

		return nil, err
	}

	if err = label.Load(ctx, svc.store, r); err != nil {
		return nil, err
	}

	return r, nil
}

func (svc role) UniqueCheck(ctx context.Context, r *types.Role) (err error) {
	var (
		raProps = &roleActionProps{role: r}
	)

	// Scoped to the project, matching the store's constraint check. A role
	// belongs to a project, so its handle and name only have to be unique within
	// one -- two projects may each define a "Customer" role, and a project
	// revision branch deliberately puts the same role in two revisions at once
	// (see system/service/project_revision_clone.go). Global roles all carry
	// ProjectID 0 and so keep being checked against each other.
	if r.Handle != "" {
		if ex, _ := store.LookupRoleByProjectIDHandle(ctx, svc.store, r.ProjectID, r.Handle); ex != nil && ex.ID > 0 && ex.ID != r.ID {
			raProps.setExisting(ex)
			return RoleErrHandleNotUnique()
		}
	}

	if r.Name != "" {
		if ex, _ := store.LookupRoleByProjectIDName(ctx, svc.store, r.ProjectID, r.Name); ex != nil && ex.ID > 0 && ex.ID != r.ID {
			raProps.setExisting(ex)
			return RoleErrNameNotUnique()
		}
	}

	return nil
}

// validateContext validates role context expression
func (svc role) validateContext(ctx context.Context, r *types.RoleContext) error {
	if len(strings.TrimSpace(r.Expr)) == 0 {
		return nil
	}

	_, err := expr.NewParser().Parse(r.Expr)
	if err != nil {
		return err
	}

	// this is really as much as we can validate at this point
	// any further validation of the expression through actual execution
	// would require us to bring in information about resources from non-system components
	// and figuring out the exact module structure when using this with record values
	return nil
}

// guard refuses writes to a project role unless its project is a draft;
// global roles (ProjectID 0) are always writable.
func (svc *role) guard(ctx context.Context, res *types.Role) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// guardMembers decides whether the role's members may change. Who holds a
// project role is shared by every version of its project (memberMirrors), so
// members stay open on a published version while the role itself is locked.
// Giving or taking the role needs everything it grants (rbac.EnforceRoleCeiling).
func (svc *role) guardMembers(ctx context.Context, r *types.Role) error {
	return rbac.EnforceRoleCeiling(ctx, r.ID)
}

// memberMirrors are the roles one membership change is made on: a global role
// alone; a project role together with the live role of the same handle suffix
// in every other version of its project's chain.
func (svc *role) memberMirrors(ctx context.Context, r *types.Role) (types.RoleSet, error) {
	out := types.RoleSet{r}
	if r.ProjectID == 0 {
		return out, nil
	}

	p, err := store.LookupProjectByID(ctx, svc.store, r.ProjectID)
	if errors.IsNotFound(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}

	versions, err := chainVersions(ctx, svc.store, p.RootProjectID())
	if err != nil {
		return nil, err
	}

	for _, v := range versions {
		if v.ID == r.ProjectID {
			continue
		}

		m, err := store.LookupRoleByProjectIDHandle(ctx, svc.store, v.ID, projectRoleHandle(v.ID, r.Handle))
		if errors.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}

		out = append(out, m)
	}

	return out, nil
}

// setMember adds (held) or removes the member resource on every role in rr;
// a row already in the wanted state is left as it is.
func setMember(ctx context.Context, s store.Storer, rr types.RoleSet, resource string, held bool) error {
	// Who holds a project's end-user role is who works with its members.
	defer forgetProjectAccess(0)

	return store.Tx(ctx, s, func(ctx context.Context, s store.Storer) error {
		for _, r := range rr {
			m := &types.RoleMember{RoleID: r.ID, Resource: resource}
			if !held {
				if err := store.DeleteRoleMember(ctx, s, m); err != nil {
					return err
				}
				if err := markTokensRole(ctx, s, userOfResource(resource), r.ID, true); err != nil {
					return err
				}
				continue
			}

			if err := markTokensRole(ctx, s, userOfResource(resource), r.ID, false); err != nil {
				return err
			}

			ex, _, err := store.SearchRoleMembers(ctx, s, types.RoleMemberFilter{RoleID: r.ID, Resource: resource})
			if err != nil {
				return err
			}
			if len(ex) > 0 {
				continue
			}

			if err = store.CreateRoleMember(ctx, s, m); err != nil {
				return err
			}
		}

		return nil
	})
}

// canManageMembersOnAll reports whether the caller may manage members on every
// role in rr.
func (svc *role) canManageMembersOnAll(ctx context.Context, rr types.RoleSet) bool {
	for _, r := range rr {
		if !svc.ac.CanManageMembersOnRole(ctx, r) {
			return false
		}
	}
	return true
}

// guardByID applies guard to the role with this ID; a missing role passes.
func (svc *role) guardByID(ctx context.Context, roleID uint64) error {
	r, err := store.LookupRoleByID(ctx, svc.store, roleID)
	if errors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	return svc.guard(ctx, r)
}

// mintProjectRoleHandle gives a project role its proj_<projectID>_<suffix>
// handle: the given handle is the suffix, or a slug of the name when none is
// given. A slug is numbered when another role of the project holds it.
func (svc *role) mintProjectRoleHandle(ctx context.Context, r *types.Role) error {
	if r.ProjectID == 0 {
		return nil
	}

	if r.Handle != "" {
		r.Handle = projectRoleHandle(r.ProjectID, r.Handle)
		return nil
	}

	base := projectRoleHandle(r.ProjectID, roleHandleSlug(r.Name))
	r.Handle = base
	for n := 2; ; n++ {
		ex, err := store.LookupRoleByProjectIDHandle(ctx, svc.store, r.ProjectID, r.Handle)
		if errors.IsNotFound(err) || (err == nil && (ex == nil || ex.ID == r.ID)) {
			return nil
		}
		if err != nil {
			return err
		}

		r.Handle = fmt.Sprintf("%s_%d", base, n)
	}
}

// roleHandleSlug is a name in lower case with every run of other characters
// turned into one underscore; "role" when nothing usable is left.
func roleHandleSlug(name string) string {
	var (
		b   strings.Builder
		sep bool
	)

	for _, c := range strings.ToLower(name) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			if sep && b.Len() > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(c)
			sep = false
			continue
		}
		sep = true
	}

	if b.Len() == 0 {
		return "role"
	}

	return b.String()
}

// -- hooks --

func (svc *role) validate(ctx context.Context, new *types.Role) error {
	if err := svc.guard(ctx, new); err != nil {
		return err
	}

	if err := svc.mintProjectRoleHandle(ctx, new); err != nil {
		return err
	}

	if !handle.IsValid(new.Handle) {
		return RoleErrInvalidHandle()
	}

	if strings.TrimSpace(new.Name) == "" {
		return RoleErrInvalidName()
	}

	if new.Meta != nil && new.Meta.Context != nil {
		if err := svc.validateContext(ctx, new.Meta.Context); err != nil {
			return err
		}
	}

	if err := guardProjectRoleContext(ctx, svc.store, new); err != nil {
		return err
	}

	return svc.UniqueCheck(ctx, new)
}

// beforeSearch narrows the search to one user's or one group's memberships.
func (svc *role) beforeSearch(ctx context.Context, filter *types.RoleFilter) error {
	if filter.MemberID > 0 && filter.UserGroupID > 0 {
		return RoleErrSearchByMemberUserGroup()
	}

	filter.ClosedHandles = filter.ClosedHandles[:0]
	for h := range svc.services.closed {
		filter.ClosedHandles = append(filter.ClosedHandles, h)
	}

	filter.Kind = slices.DeleteFunc(filter.Kind, func(k string) bool { return k == "" })
	if len(filter.Kind) > 0 {
		for _, k := range filter.Kind {
			if !slices.Contains(roleKinds, k) {
				return errors.InvalidData("invalid role kind %q", k)
			}
		}

		check := filter.Check
		filter.Check = func(r *types.Role) (bool, error) {
			if check != nil {
				if ok, err := check(r); !ok || err != nil {
					return ok, err
				}
			}

			return svc.hasKind(r, filter.Kind), nil
		}
	}

	if filter.Resource == "" {
		if filter.MemberID > 0 {
			// listing the roles of a user tells as much as reading the user
			if filter.MemberID != intAuth.GetIdentityFromContext(ctx).Identity() && !svc.ac.CanReadUser(ctx, &types.User{ID: filter.MemberID}) {
				return RoleErrNotAllowedToRead()
			}

			filter.Resource = fmt.Sprintf("corteza::system:user/%d", filter.MemberID)
		}
		if filter.UserGroupID > 0 {
			filter.Resource = fmt.Sprintf("corteza::system:user-group/%d", filter.UserGroupID)
		}
	}

	return nil
}

// roleKinds are the kinds a role list can be filtered by; plain is a role of
// none of the others.
var roleKinds = []string{"system", "bypass", "closed", "contextual", "plain"}

// hasKind tells whether the role is of any of the given kinds.
func (svc *role) hasKind(r *types.Role, kinds []string) bool {
	is := map[string]bool{
		"system":     svc.IsSystem(r),
		"bypass":     intAuth.BypassRoles().FindByID(r.ID) != nil,
		"closed":     svc.IsClosed(r),
		"contextual": svc.IsContextual(r),
	}
	is["plain"] = !is["system"] && !is["bypass"] && !is["closed"] && !is["contextual"]

	for _, k := range kinds {
		if is[k] {
			return true
		}
	}

	return false
}

func (svc *role) beforeCreate(ctx context.Context, new *types.Role) error {
	return svc.services.eventbus.WaitFor(ctx, event.RoleBeforeCreate(new, nil))
}

func (svc *role) afterCreate(ctx context.Context, res *types.Role) error {
	svc.services.eventbus.Dispatch(ctx, event.RoleAfterCreate(res, res))
	return nil
}

func (svc *role) onLookup(ctx context.Context, roleID uint64, aProps *roleActionProps) (*types.Role, error) {
	r, err := svc.findByID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanReadRole(ctx, r) {
		return nil, RoleErrNotAllowedToRead()
	}

	aProps.setRole(r)
	return r, nil
}

func (svc *role) onUpdate(ctx context.Context, _ store.Storer, upd *types.Role, res *types.Role, _ *roleActionProps, _ func() error, _ func() error) error {
	// Permission first, identity second. The system-role branch below returns nil
	// when handle and name are unchanged, so this check has to precede it or an
	// edit to a system role’s description or meta lands without update permission.
	// Whether a system role may be touched is a separate question from whether this
	// caller may touch any role.
	if !svc.ac.CanUpdateRole(ctx, res) {
		return RoleErrNotAllowedToUpdate()
	}

	if strings.TrimSpace(upd.Name) == "" {
		return RoleErrInvalidName()
	}

	if svc.IsSystem(res) {
		// prevent system role updates unless handle and name are unchanged
		if res.Handle == upd.Handle && res.Name == upd.Name {
			return nil
		}
		return RoleErrNotAllowedToUpdate()
	}

	// A role's project never changes; a project role keeps a proj_ handle.
	upd.ProjectID = res.ProjectID
	if res.ProjectID > 0 {
		if upd.Handle == "" {
			upd.Handle = res.Handle
		} else {
			upd.Handle = projectRoleHandle(res.ProjectID, upd.Handle)
		}
	}

	if err := svc.services.eventbus.WaitFor(ctx, event.RoleBeforeUpdate(upd, res)); err != nil {
		return err
	}

	if upd.Meta != nil && upd.Meta.Context != nil {
		if err := svc.validateContext(ctx, upd.Meta.Context); err != nil {
			return err
		}
	}

	upd.ID = res.ID
	if err := guardProjectRoleContext(ctx, svc.store, upd); err != nil {
		return err
	}

	if err := svc.UniqueCheck(ctx, upd); err != nil {
		return err
	}

	// res is still the pre-update role here and the generated wrapper writes it
	// after this returns, so the event's old side is cloned before it changes.
	old := res.Clone()
	store.AfterCommit(ctx, func() {
		svc.services.eventbus.Dispatch(ctx, event.RoleAfterUpdate(upd, old))
	})
	return nil
}

func (svc *role) onDelete(ctx context.Context, s store.Storer, res *types.Role, _ *roleActionProps) error {
	if svc.IsSystem(res) {
		return RoleErrNotAllowedToDelete()
	}

	if !svc.ac.CanDeleteRole(ctx, res) {
		return RoleErrNotAllowedToDelete()
	}

	if err := svc.services.eventbus.WaitFor(ctx, event.RoleBeforeDelete(nil, res)); err != nil {
		return err
	}

	// A deleted role's owner roles go with it.
	owners, err := ownerRolesOf(ctx, s, res, filter.StateExcluded)
	if err != nil {
		return err
	}

	res.DeletedAt = now()
	for _, r := range append(types.RoleSet{res}, owners...) {
		r.DeletedAt = res.DeletedAt
		if err := store.UpdateRole(ctx, s, r); err != nil {
			return err
		}
	}

	store.AfterCommit(ctx, func() {
		for _, r := range append(types.RoleSet{res}, owners...) {
			svc.services.eventbus.Dispatch(ctx, event.RoleAfterDelete(nil, r))
		}
	})
	return nil
}

func (svc *role) onUndelete(ctx context.Context, s store.Storer, res *types.Role, _ *roleActionProps) error {
	if svc.IsSystem(res) {
		return RoleErrNotAllowedToUndelete()
	}

	upd := res.Clone()
	if err := svc.services.eventbus.WaitFor(ctx, event.RoleBeforeUpdate(upd, res)); err != nil {
		return err
	}

	if !svc.ac.CanDeleteRole(ctx, upd) {
		return RoleErrNotAllowedToDelete()
	}

	if _, ok := OwnerRoleBase(upd); ok {
		if err := guardProjectRoleContext(ctx, s, upd); err != nil {
			return err
		}
	}

	// Owner roles deleted with the role come back with it.
	owners, err := ownerRolesOf(ctx, s, res, filter.StateExclusive)
	if err != nil {
		return err
	}

	upd.DeletedAt = nil
	if err := store.UpdateRole(ctx, s, upd); err != nil {
		return err
	}

	var restored types.RoleSet
	for _, r := range owners {
		if r.DeletedAt == nil || res.DeletedAt == nil || !r.DeletedAt.Equal(*res.DeletedAt) {
			continue
		}
		r.DeletedAt = nil
		if err := store.UpdateRole(ctx, s, r); err != nil {
			return err
		}
		restored = append(restored, r)
	}

	store.AfterCommit(ctx, func() {
		svc.services.eventbus.Dispatch(ctx, event.RoleAfterUpdate(upd, res))
		for _, r := range restored {
			svc.services.eventbus.Dispatch(ctx, event.RoleAfterUpdate(r, r))
		}
	})
	return nil
}

func (svc *role) onArchive(ctx context.Context, aProps *roleActionProps, roleID uint64) error {
	r, err := svc.findByID(ctx, roleID)
	if err != nil {
		return err
	}
	aProps.setRole(r)

	if err = svc.guard(ctx, r); err != nil {
		return err
	}

	if svc.IsSystem(r) {
		return RoleErrNotAllowedToArchive()
	}

	upd := r.Clone()
	if err = svc.services.eventbus.WaitFor(ctx, event.RoleBeforeUpdate(upd, r)); err != nil {
		return err
	}

	if !svc.ac.CanUpdateRole(ctx, upd) {
		return RoleErrNotAllowedToArchive()
	}

	upd.ArchivedAt = now()
	if err = store.UpdateRole(ctx, svc.store, upd); err != nil {
		return err
	}

	svc.services.eventbus.Dispatch(ctx, event.RoleAfterUpdate(upd, r))
	return nil
}

func (svc *role) onUnarchive(ctx context.Context, aProps *roleActionProps, roleID uint64) error {
	r, err := svc.findByID(ctx, roleID)
	if err != nil {
		return err
	}
	aProps.setRole(r)

	if err = svc.guard(ctx, r); err != nil {
		return err
	}

	if svc.IsSystem(r) {
		return RoleErrNotAllowedToUnarchive()
	}

	upd := r.Clone()
	if err = svc.services.eventbus.WaitFor(ctx, event.RoleBeforeUpdate(upd, r)); err != nil {
		return err
	}

	if !svc.ac.CanDeleteRole(ctx, upd) {
		return RoleErrNotAllowedToUndelete()
	}

	upd.ArchivedAt = nil
	if err = store.UpdateRole(ctx, svc.store, upd); err != nil {
		return err
	}

	svc.services.eventbus.Dispatch(ctx, event.RoleAfterUpdate(upd, r))
	return nil
}

func (svc *role) onCloneRules(ctx context.Context, _ *roleActionProps, roleID uint64, cloneToRoleID ...uint64) error {
	for _, id := range cloneToRoleID {
		if err := svc.guardByID(ctx, id); err != nil {
			return err
		}
	}

	if err := svc.guardClonedRules(ctx, roleID, cloneToRoleID...); err != nil {
		return err
	}

	return svc.services.rbac.CloneRulesByRoleID(ctx, roleID, cloneToRoleID...)
}

// guardClonedRules runs the rule guard and the grant ceiling over what a
// clone writes: the source's rules on each target role, and an inherit for
// every rule the target loses.
func (svc *role) guardClonedRules(ctx context.Context, fromRoleID uint64, toRoleIDs ...uint64) error {
	rr, _, err := store.SearchRbacRules(ctx, svc.store, rbac.RuleFilter{})
	if err != nil {
		return err
	}

	var out []*rbac.Rule
	for _, to := range toRoleIDs {
		for _, r := range rr {
			cp := *r
			switch r.RoleID {
			case fromRoleID:
				cp.RoleID = to
			case to:
				cp.Access = rbac.Inherit
			default:
				continue
			}
			out = append(out, &cp)
		}
	}

	if err = rbac.EnforceRuleGuard(ctx, out...); err != nil {
		return err
	}
	return rbac.EnforceGrantCeiling(ctx, out...)
}

// onMembership returns every role a user holds.
//
// The read check is on the subject, not on each role: this answers "what does
// this user have", so the caller must be allowed to read that user. Without it
// any authenticated caller could enumerate anyone’s roles.
//
// A caller reading their own memberships is always permitted — that is the
// self-service case the webapp relies on.
//
// Deleted and archived roles are left out: neither is part of a security
// context, so listing one would claim access the user does not have. The
// membership rows outlive the role, so restoring it restores the membership.
func (svc *role) onMembership(ctx context.Context, _ *roleActionProps, userID uint64) (types.RoleMemberSet, error) {
	if userID == 0 {
		return nil, RoleErrInvalidID()
	}

	if userID != intAuth.GetIdentityFromContext(ctx).Identity() {
		u, err := store.LookupUserByID(ctx, svc.store, userID)
		if err != nil {
			return nil, err
		}

		if !svc.ac.CanReadUser(ctx, u) {
			return nil, RoleErrNotAllowedToRead()
		}
	}

	// Same query the login path builds a session from, so the two can not disagree
	resource := fmt.Sprintf("corteza::system:user/%d", userID)
	rr, _, err := store.SearchRoles(ctx, svc.store, types.RoleFilter{Resource: resource})
	if err != nil {
		return nil, err
	}

	mm := make(types.RoleMemberSet, 0, len(rr))
	for _, r := range rr {
		mm = append(mm, &types.RoleMember{RoleID: r.ID, Resource: resource})
	}

	return mm, nil
}

func (svc *role) onMemberList(ctx context.Context, aProps *roleActionProps, roleID uint64) (mm types.RoleMemberSet, err error) {
	if roleID == 0 {
		return nil, RoleErrInvalidID()
	}

	r, err := svc.findByID(ctx, roleID)
	if err != nil {
		return nil, err
	}
	aProps.setRole(r)

	if svc.IsClosed(r) || svc.IsContextual(r) {
		return nil, RoleErrNotAllowedToManageMembers()
	}

	if !svc.ac.CanReadRole(ctx, r) {
		return nil, RoleErrNotAllowedToRead()
	}

	mm, _, err = store.SearchRoleMembers(ctx, svc.store, types.RoleMemberFilter{RoleID: roleID})
	return mm, err
}

// MemberCounts counts the direct members of each listed role that can hold
// members; closed and contextual roles are left out.
func (svc *role) MemberCounts(ctx context.Context, rr types.RoleSet) (map[uint64]types.RoleMemberCount, error) {
	ids := make([]uint64, 0, len(rr))
	for _, r := range rr {
		if !svc.IsClosed(r) && !svc.IsContextual(r) {
			ids = append(ids, r.ID)
		}
	}

	return store.CountRoleMembers(ctx, svc.store, ids)
}

// MembersOf lists the direct members of each listed role in one query, the
// users and the user groups apart: the members MemberList would answer for
// every readable role that can hold members.
func (svc *role) MembersOf(ctx context.Context, rr types.RoleSet) (users, groups map[uint64][]uint64, err error) {
	ids := make([]uint64, 0, len(rr))
	for _, r := range rr {
		if !svc.IsClosed(r) && !svc.IsContextual(r) && svc.ac.CanReadRole(ctx, r) {
			ids = append(ids, r.ID)
		}
	}

	users = make(map[uint64][]uint64, len(ids))
	groups = make(map[uint64][]uint64, len(ids))
	if len(ids) == 0 {
		return users, groups, nil
	}

	mm, _, err := store.SearchRoleMembers(ctx, svc.store, types.RoleMemberFilter{RoleIDs: ids})
	if err != nil {
		return nil, nil, err
	}

	for _, id := range ids {
		users[id] = []uint64{}
		groups[id] = []uint64{}
	}

	for _, m := range mm {
		switch {
		case strings.HasPrefix(m.Resource, types.UserGroupResourceType+"/"):
			groups[m.RoleID] = append(groups[m.RoleID], rbac.ResourceID(m.Resource))
		case strings.HasPrefix(m.Resource, types.UserResourceType+"/"):
			users[m.RoleID] = append(users[m.RoleID], rbac.ResourceID(m.Resource))
		}
	}

	return users, groups, nil
}

// CheckMemberAdd answers whether the caller may add members to the role
// with roleID, by the checks adding one by hand takes
func (svc *role) CheckMemberAdd(ctx context.Context, roleID uint64) error {
	r, err := svc.findByID(ctx, roleID)
	if err != nil {
		return err
	}

	if err = svc.guardMembers(ctx, r); err != nil {
		return err
	}

	if svc.IsClosed(r) || svc.IsContextual(r) {
		return RoleErrNotAllowedToManageMembers()
	}

	rr, err := svc.memberMirrors(ctx, r)
	if err != nil {
		return err
	}

	if !svc.canManageMembersOnAll(ctx, rr) {
		return RoleErrNotAllowedToManageMembers()
	}
	return nil
}

func (svc *role) onMemberAdd(ctx context.Context, aProps *roleActionProps, roleID, memberID uint64) error {
	if roleID == 0 || memberID == 0 {
		return RoleErrInvalidID()
	}

	r, err := svc.findByID(ctx, roleID)
	if err != nil {
		return err
	}
	aProps.setRole(r)

	if err = svc.guardMembers(ctx, r); err != nil {
		return err
	}

	if svc.IsClosed(r) || svc.IsContextual(r) {
		return RoleErrNotAllowedToManageMembers()
	}

	m, err := svc.services.user.FindByID(ctx, memberID)
	if err != nil {
		return err
	}
	aProps.setMember(m)
	aProps.setDiff([]*revisions.Change{
		{Key: "member", New: []any{strconv.FormatUint(m.ID, 10)}},
		{Key: "roleName", New: []any{r.Name}},
	})

	rr, err := svc.memberMirrors(ctx, r)
	if err != nil {
		return err
	}

	for _, x := range rr {
		if err = svc.services.eventbus.WaitFor(ctx, event.RoleMemberBeforeAdd(m, x)); err != nil {
			return err
		}
	}

	if !svc.canManageMembersOnAll(ctx, rr) {
		return RoleErrNotAllowedToManageMembers()
	}

	resource := fmt.Sprintf("corteza::system:user/%d", m.ID)
	if err = setMember(ctx, svc.store, rr, resource, true); err != nil {
		return err
	}

	for _, x := range rr {
		_ = svc.services.eventbus.WaitForEach(ctx, event.RoleMemberAfterAdd(m, x))
	}
	return nil
}

func (svc *role) onMemberAddGroup(ctx context.Context, aProps *roleActionProps, roleID, userGroupID uint64) error {
	if roleID == 0 || userGroupID == 0 {
		return RoleErrInvalidID()
	}

	r, err := svc.findByID(ctx, roleID)
	if err != nil {
		return err
	}
	aProps.setRole(r)
	aProps.setGroup(&types.UserGroup{ID: userGroupID})

	if err = svc.guardMembers(ctx, r); err != nil {
		return err
	}

	// Closed and contextual roles refuse membership changes. onMemberAdd and
	// onMemberRemove have always enforced this for users; the group variants
	// did not, so a closed role could gain members by adding a group instead
	// of a user — a bypass of the same rule, by a different door.
	if svc.IsClosed(r) || svc.IsContextual(r) {
		return RoleErrNotAllowedToManageMembers()
	}

	rr, err := svc.memberMirrors(ctx, r)
	if err != nil {
		return err
	}

	if !svc.canManageMembersOnAll(ctx, rr) {
		return RoleErrNotAllowedToManageMembers()
	}

	g, err := store.LookupUserGroupByID(ctx, svc.store, userGroupID)
	if errors.IsNotFound(err) || (err == nil && g.DeletedAt != nil) {
		return UserGroupErrNotFound()
	}

	if err != nil {
		return err
	}

	// A project's role goes only to the project's own groups.
	if r.ProjectID != 0 && g.ProjectID != rootProjectID(ctx, svc.store, r.ProjectID) {
		return RoleErrGroupNotInProject()
	}

	resource := fmt.Sprintf("corteza::system:user-group/%d", userGroupID)
	if err = setMember(ctx, svc.store, rr, resource, true); err != nil {
		return err
	}

	return svc.services.rbac.AddGroupRole(id.MustNumID(userGroupID), roleNumIDs(rr)...)
}

func (svc *role) onMemberRemove(ctx context.Context, aProps *roleActionProps, roleID, memberID uint64) error {
	if roleID == 0 || memberID == 0 {
		return RoleErrInvalidID()
	}

	r, err := svc.findByID(ctx, roleID)
	if err != nil {
		return err
	}
	aProps.setRole(r)

	if err = svc.guardMembers(ctx, r); err != nil {
		return err
	}

	if svc.IsClosed(r) || svc.IsContextual(r) {
		return RoleErrNotAllowedToManageMembers()
	}

	m, err := svc.services.user.FindByID(ctx, memberID)
	if err != nil {
		return err
	}
	aProps.setMember(m)
	aProps.setDiff([]*revisions.Change{
		{Key: "member", New: []any{strconv.FormatUint(m.ID, 10)}},
		{Key: "roleName", New: []any{r.Name}},
	})

	rr, err := svc.memberMirrors(ctx, r)
	if err != nil {
		return err
	}

	for _, x := range rr {
		if err = svc.services.eventbus.WaitFor(ctx, event.RoleMemberBeforeRemove(m, x)); err != nil {
			return err
		}
	}

	if !svc.canManageMembersOnAll(ctx, rr) {
		return RoleErrNotAllowedToManageMembers()
	}

	resource := fmt.Sprintf("corteza::system:user/%d", m.ID)
	if err = setMember(ctx, svc.store, rr, resource, false); err != nil {
		return err
	}

	for _, x := range rr {
		_ = svc.services.eventbus.WaitForEach(ctx, event.RoleMemberAfterRemove(m, x))
	}
	return nil
}

func (svc *role) onMemberRemoveGroup(ctx context.Context, aProps *roleActionProps, roleID, userGroupID uint64) error {
	if roleID == 0 || userGroupID == 0 {
		return RoleErrInvalidID()
	}

	r, err := svc.findByID(ctx, roleID)
	if err != nil {
		return err
	}
	aProps.setRole(r)
	aProps.setGroup(&types.UserGroup{ID: userGroupID})

	if err = svc.guardMembers(ctx, r); err != nil {
		return err
	}

	// Closed and contextual roles refuse membership changes. onMemberAdd and
	// onMemberRemove have always enforced this for users; the group variants
	// did not, so a closed role could gain members by adding a group instead
	// of a user — a bypass of the same rule, by a different door.
	if svc.IsClosed(r) || svc.IsContextual(r) {
		return RoleErrNotAllowedToManageMembers()
	}

	rr, err := svc.memberMirrors(ctx, r)
	if err != nil {
		return err
	}

	if !svc.canManageMembersOnAll(ctx, rr) {
		return RoleErrNotAllowedToManageMembers()
	}

	resource := fmt.Sprintf("corteza::system:user-group/%d", userGroupID)
	if err = setMember(ctx, svc.store, rr, resource, false); err != nil {
		return err
	}

	// a deleted group has no node in the org tree, so there is nothing live to update
	live, err := svc.liveUserGroup(ctx, userGroupID)
	if err != nil || !live {
		return err
	}

	return svc.services.rbac.RemoveGroupRole(id.MustNumID(userGroupID), roleNumIDs(rr)...)
}

func roleNumIDs(rr types.RoleSet) []id.ID {
	out := make([]id.ID, len(rr))
	for i, r := range rr {
		out[i] = id.MustNumID(r.ID)
	}
	return out
}

// liveUserGroup reports whether the group exists and is not deleted.
func (svc *role) liveUserGroup(ctx context.Context, userGroupID uint64) (bool, error) {
	g, err := store.LookupUserGroupByID(ctx, svc.store, userGroupID)
	if errors.IsNotFound(err) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	return g.DeletedAt == nil, nil
}

// -- init helpers --

// Initializes roles to RBAC and default role service
//
// Sets all closed & system roles
func initRoles(ctx context.Context, log *zap.Logger, opt options.RbacOpt, eb eventbusRoleChangeRegistry, ru rbacRoleUpdater) (err error) {
	var (
		// splits space separated string into map
		s = func(l string) (map[string]bool, error) {
			m := make(map[string]bool)
			for _, r := range strings.Split(l, " ") {
				if r = strings.TrimSpace(r); len(r) == 0 {
					continue
				}

				if !handle.IsValid(r) {
					return nil, fmt.Errorf("invalid handle '%s'", r)
				}

				m[r] = true
			}

			return m, nil
		}

		// joins map keys into string slice
		j = func(mm ...map[string]bool) []string {
			o := make([]string, 0)

			for _, m := range mm {
				for r := range m {
					o = append(o, r)
				}
			}

			return o
		}

		bypass, authenticated, anonymous map[string]bool
	)

	if bypass, err = s(opt.BypassRoles); err != nil {
		return fmt.Errorf("failed to process list of bypass roles (RBAC_BYPASS_ROLES): %w", err)
	} else if !bypass[intAuth.BypassRoleHandle] {
		return fmt.Errorf("default bypass role %s (DefaultBypassRole) not in bypass role list (RBAC_BYPASS_ROLES)", intAuth.BypassRoleHandle)
	}

	if authenticated, err = s(opt.AuthenticatedRoles); err != nil {
		return fmt.Errorf("failed to process list of authenticated roles (RBAC_AUTHENTICATED_ROLES): %w", err)
	} else if !authenticated[intAuth.AuthenticatedRoleHandle] {
		return fmt.Errorf("default authenticated role %s (DefaultAuthenticatedRole) not in authenticated role list (RBAC_AUTHENTICATED_ROLES)", intAuth.AuthenticatedRoleHandle)
	}

	if anonymous, err = s(opt.AnonymousRoles); err != nil {
		return fmt.Errorf("failed to process list of anonymous roles (RBAC_ANONYMOUS_ROLES): %w", err)
	} else if !anonymous[intAuth.AnonymousRoleHandle] {
		return fmt.Errorf("default anonymous role %s (DefaultAnonymousRole) not in anonymous role list (RBAC_ANONYMOUS_ROLES)", intAuth.AnonymousRoleHandle)
	}

	for r := range authenticated {
		if bypass[r] {
			return fmt.Errorf("role %s used for authenticated users must not be used as bypass role", r)
		}
	}

	for r := range anonymous {
		if bypass[r] {
			return fmt.Errorf("role %s used for anonymous users must not be used as bypass role", r)
		}

		if authenticated[r] {
			return fmt.Errorf("role %s used for anonymous users must not be used as bypass role", r)
		}
	}

	tmp := j(bypass, authenticated, anonymous)
	log.Debug("setting system roles", zap.Strings("roles", tmp))
	DefaultRole.SetSystem(tmp...)

	tmp = j(authenticated, anonymous)
	log.Debug("setting closed roles", zap.Strings("roles", tmp))
	DefaultRole.SetClosed(tmp...)

	// Initial RBAC update
	if err = UpdateRbacRoles(ctx, log, ru, bypass, authenticated, anonymous); err != nil {
		return
	}

	// Hook to role create, update & delete events and
	// re-apply all roles to RBAC
	eb.Register(
		func(_ context.Context, ev eventbus.Event) error {
			log.Debug("role changed, updating RBAC")
			return UpdateRbacRoles(ctx, log, ru, bypass, authenticated, anonymous)
		},
		eventbus.For("system:role"),
		eventbus.On("afterUpdate", "afterCreate", "afterDelete"),
	)

	return nil
}

func UpdateRbacRoles(ctx context.Context, log *zap.Logger, ru rbacRoleUpdater, bypass, authenticated, anonymous map[string]bool) error {
	var (
		p  = expr.NewParser()
		f  = types.RoleFilter{}
		rr []*rbac.Role

		countBypass, countAuth, countAnony int
	)

	f.Paging.Total = 0
	roles, _, err := DefaultStore.SearchRoles(ctx, f)
	if err != nil {
		log.Error("failed to read roles", zap.Error(err))
		return nil
	}

	for _, r := range roles {
		log := log.With(
			logger.Uint64("ID", r.ID),
			zap.String("handle", r.Handle),
		)

		switch {
		case bypass[r.Handle]:
			countBypass++
			rr = append(rr, rbac.BypassRole.Make(r.ID, r.Handle))
			log.Debug("bypass role added")

		case anonymous[r.Handle]:
			countAnony++
			rr = append(rr, rbac.AnonymousRole.Make(r.ID, r.Handle))
			log.Debug("anonymous role added")

		case authenticated[r.Handle]:
			countAuth++
			rr = append(rr, rbac.AuthenticatedRole.Make(r.ID, r.Handle))
			log.Debug("authenticated role added")

		case r.Meta != nil && r.Meta.Context != nil && len(r.Meta.Context.Expr) > 0:
			log := log.With(zap.String("expr", r.Meta.Context.Expr))
			eval, err := p.Parse(r.Meta.Context.Expr)
			if err != nil {
				log.Warn("failed to parse role context expression, defaulting to deny", zap.Error(err))

				rr = append(rr, rbac.MakeContextRole(r.ID, r.Handle, func(_ map[string]interface{}) bool {
					log.Warn("role context expression not parsed, fallback to deny", zap.Error(err))
					return false
				}))
				continue
			}

			check := func(scope map[string]interface{}) bool {
				vars, err := rbac.ScopeVars(scope)
				if err != nil {
					log.Warn("failed to convert check scope to expr.Vars, fallback to deny", zap.Error(err))
					return false
				}

				test, err := eval.Test(ctx, vars)
				if err != nil {
					log.Warn("failed to evaluate role context expression, fallback to deny", zap.Error(err))
					return false
				}

				return test
			}

			rr = append(rr, rbac.MakeContextRole(r.ID, r.Handle, check, r.Meta.Context.Resource...))
			log.Debug("context role added")

		default:
			rr = append(rr, rbac.CommonRole.Make(r.ID, r.Handle))
			log.Debug("common role added")
		}
	}

	if countBypass == 0 {
		log.Warn("no bypass roles registered, Corteza might not work as expected")
	}

	if countAuth == 0 {
		log.Warn("no roles for authentication users registered, Corteza might not work as expected")
	}

	if countAnony == 0 {
		log.Warn("no roles for anonymous users registered, Corteza might not work as expected")
	}

	ru.UpdateRoles(rr...)
	return nil
}

// markTokensRole records on every token the user holds that the role was taken
// away (revoked) or given back, so a token issued before stops or resumes
// carrying it from its next request
func markTokensRole(ctx context.Context, s store.Storer, userID, roleID uint64, revoked bool) error {
	if userID == 0 {
		return nil
	}

	tt, _, err := store.SearchAuthOa2tokens(ctx, s, types.AuthOa2tokenFilter{UserID: userID})
	if err != nil {
		return err
	}

	for _, t := range tt {
		data, changed := intAuth.SetRoleRevoked(t.Data, roleID, revoked)
		if !changed {
			continue
		}
		t.Data = data
		if err = store.UpdateAuthOa2token(ctx, s, t); err != nil {
			return err
		}
	}
	return nil
}

// userOfResource is the user a role member resource names, or 0 for a group
func userOfResource(resource string) uint64 {
	const prefix = "corteza::system:user/"
	if !strings.HasPrefix(resource, prefix) {
		return 0
	}

	id, _ := strconv.ParseUint(resource[len(prefix):], 10, 64)
	return id
}
