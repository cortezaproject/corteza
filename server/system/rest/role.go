package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
)

type (
	Role struct {
		role service.RoleService
		ac   roleAccessController
	}

	roleAccessController interface {
		CanGrant(context.Context) bool

		CanCreateRole(context.Context) bool
		CanUpdateRole(context.Context, *types.Role) bool
		CanExportRole(context.Context, *types.Role) bool
		CanDeleteRole(context.Context, *types.Role) bool
		CanManageMembersOnRole(context.Context, *types.Role) bool
	}

	rolePayload struct {
		*types.Role

		IsSystem bool `json:"isSystem"`
		IsBypass bool `json:"isBypass"`
		IsClosed bool `json:"isClosed"`

		// MemberCount is set on list rows only, and only for roles that can
		// hold members.
		MemberCount *types.RoleMemberCount `json:"memberCount,omitempty"`

		// MemberIDs is set on list rows asked for with incMembers, and only for
		// roles that can hold members.
		MemberIDs []string `json:"memberIDs,omitempty"`

		// MemberGroupIDs are the user groups among those members.
		MemberGroupIDs []string `json:"memberGroupIDs,omitempty"`

		CanGrant               bool `json:"canGrant"`
		CanUpdateRole          bool `json:"canUpdateRole"`
		CanExportRole          bool `json:"canExportRole"`
		CanDeleteRole          bool `json:"canDeleteRole"`
		CanManageMembersOnRole bool `json:"canManageMembersOnRole"`
	}

	roleSetPayload struct {
		Filter types.RoleFilter `json:"filter"`
		Set    []*rolePayload   `json:"set"`
	}
)

func (Role) New() *Role {
	return &Role{
		role: service.DefaultRole,
		ac:   service.DefaultAccessControl,
	}
}

// makeFilter builds the search filter for the generated List controller.
func (ctrl Role) makeFilter(ctx context.Context, r *request.RoleList) (types.RoleFilter, error) {
	var (
		err error
		f   = types.RoleFilter{
			Query:  r.Query,
			Handle: r.Handle,
			Name:   r.Name,
			Kind:   r.Kind,
			Labels: r.Labels,
			RoleID: r.RoleID,

			MemberID:    r.MemberID,
			UserGroupID: r.UserGroupID,
			ProjectID:   r.ProjectID,

			Archived: filter.State(r.Archived),
			Deleted:  filter.State(r.Deleted),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal
	f.IncMembers = r.IncMembers

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

func (ctrl Role) Create(ctx context.Context, r *request.RoleCreate) (interface{}, error) {
	var (
		err  error
		role = &types.Role{
			Name:      r.Name,
			Handle:    r.Handle,
			ProjectID: r.ProjectID,
			Labels:    r.Labels,
			Meta:      r.Meta,
		}
	)

	role, err = ctrl.role.Create(ctx, role)
	if err != nil {
		return nil, err
	}

	for _, userID := range payload.ParseUint64s(r.Members) {
		err := ctrl.role.MemberAdd(ctx, role.ID, userID)
		if err != nil {
			return nil, err
		}
	}
	return ctrl.makePayload(ctx, role, err)
}

func (ctrl Role) Update(ctx context.Context, r *request.RoleUpdate) (interface{}, error) {
	var (
		err  error
		role = &types.Role{
			ID:        r.RoleID,
			Name:      r.Name,
			Handle:    r.Handle,
			Labels:    r.Labels,
			Meta:      r.Meta,
			UpdatedAt: r.UpdatedAt,
		}
	)

	role, err = ctrl.role.Update(ctx, role)
	if err != nil {
		return nil, err
	}

	if len(r.Members) > 0 {
		members, err := ctrl.role.MemberList(ctx, r.RoleID)
		if err != nil {
			return nil, err
		}
		for _, member := range members {
			err := ctrl.role.MemberRemove(ctx, role.ID, rbac.ResourceID(member.Resource))
			if err != nil {
				return nil, err
			}
		}

		for _, userID := range payload.ParseUint64s(r.Members) {
			err := ctrl.role.MemberAdd(ctx, role.ID, userID)
			if err != nil {
				return nil, err
			}
		}
	}

	return ctrl.makePayload(ctx, role, err)
}

func (ctrl Role) Archive(ctx context.Context, r *request.RoleArchive) (interface{}, error) {
	return api.OK(), ctrl.role.Archive(ctx, r.RoleID)
}

func (ctrl Role) Unarchive(ctx context.Context, r *request.RoleUnarchive) (interface{}, error) {
	return api.OK(), ctrl.role.Unarchive(ctx, r.RoleID)
}

func (ctrl Role) CloneRules(ctx context.Context, r *request.RoleCloneRules) (interface{}, error) {
	// Clone rules from role S to role T
	return api.OK(), ctrl.role.CloneRules(ctx, r.RoleID, payload.ParseUint64s(r.CloneToRoleID)...)
}

// deprecated
func (ctrl Role) Merge(ctx context.Context, r *request.RoleMerge) (interface{}, error) {
	return api.OK(), nil
}

// deprecated
func (ctrl Role) Move(ctx context.Context, r *request.RoleMove) (interface{}, error) {
	return api.OK(), nil
}

func (ctrl Role) MemberList(ctx context.Context, r *request.RoleMemberList) (interface{}, error) {
	if mm, err := ctrl.role.MemberList(ctx, r.RoleID); err != nil {
		return nil, err
	} else {
		rval := make([]string, len(mm))
		for i := range mm {
			rval[i] = payload.Uint64toa(rbac.ResourceID(mm[i].Resource))
		}
		return rval, nil
	}
}

func (ctrl Role) MemberAdd(ctx context.Context, r *request.RoleMemberAdd) (interface{}, error) {
	return api.OK(), ctrl.role.MemberAdd(ctx, r.RoleID, r.UserID)
}

func (ctrl Role) MemberAddGroup(ctx context.Context, r *request.RoleMemberAddGroup) (interface{}, error) {
	return api.OK(), ctrl.role.MemberAddGroup(ctx, r.RoleID, r.UserGroupID)
}

func (ctrl Role) MemberRemove(ctx context.Context, r *request.RoleMemberRemove) (interface{}, error) {
	return api.OK(), ctrl.role.MemberRemove(ctx, r.RoleID, r.UserID)
}

func (ctrl Role) MemberRemoveGroup(ctx context.Context, r *request.RoleMemberRemoveGroup) (interface{}, error) {
	return api.OK(), ctrl.role.MemberRemoveGroup(ctx, r.RoleID, r.UserGroupID)
}

func (ctrl *Role) TriggerScript(ctx context.Context, r *request.RoleTriggerScript) (rsp interface{}, err error) {
	var (
		role *types.Role
	)

	if role, err = ctrl.role.FindByID(ctx, r.RoleID); err != nil {
		return
	}

	// @todo implement same behaviour as we have on record - role+oldRole
	err = corredor.Service().Exec(ctx, r.Script, corredor.ExtendScriptArgs(event.RoleOnManual(role, role), r.Args))
	return role, err
}

func (ctrl Role) makePayload(ctx context.Context, r *types.Role, err error) (*rolePayload, error) {
	if err != nil || r == nil {
		return nil, err
	}

	return &rolePayload{
		Role: r,

		CanGrant:               ctrl.ac.CanGrant(ctx),
		CanUpdateRole:          ctrl.ac.CanUpdateRole(ctx, r),
		CanExportRole:          ctrl.ac.CanExportRole(ctx, r),
		CanDeleteRole:          ctrl.ac.CanDeleteRole(ctx, r),
		CanManageMembersOnRole: ctrl.ac.CanManageMembersOnRole(ctx, r),

		IsSystem: ctrl.role.IsSystem(r),
		IsClosed: ctrl.role.IsClosed(r),
		IsBypass: auth.BypassRoles().FindByID(r.ID) != nil,
	}, nil
}

func (ctrl Role) makeFilterPayload(ctx context.Context, nn types.RoleSet, f types.RoleFilter, err error) (*roleSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &roleSetPayload{Filter: f, Set: make([]*rolePayload, len(nn))}

	counts, err := ctrl.role.MemberCounts(ctx, nn)
	if err != nil {
		return nil, err
	}

	var members, groups map[uint64][]uint64
	if f.IncMembers {
		if members, groups, err = ctrl.role.MembersOf(ctx, nn); err != nil {
			return nil, err
		}
	}

	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
		if c, ok := counts[nn[i].ID]; ok {
			msp.Set[i].MemberCount = &c
		}

		if ids, ok := members[nn[i].ID]; ok {
			msp.Set[i].MemberIDs = make([]string, len(ids))
			for j, id := range ids {
				msp.Set[i].MemberIDs[j] = payload.Uint64toa(id)
			}
		}

		if ids, ok := groups[nn[i].ID]; ok && len(ids) > 0 {
			msp.Set[i].MemberGroupIDs = make([]string, len(ids))
			for j, id := range ids {
				msp.Set[i].MemberGroupIDs[j] = payload.Uint64toa(id)
			}
		}
	}

	return msp, nil
}
