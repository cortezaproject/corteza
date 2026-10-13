package rdbms

import (
	"context"
	"slices"

	"github.com/crusttech/human/server/store/adapters/rdbms/drivers"
	"github.com/crusttech/human/server/store/adapters/rdbms/ql"
	systemType "github.com/crusttech/human/server/system/types"
	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

func (s Store) TransferRoleMembers(ctx context.Context, src, dst uint64) (err error) {
	var (
		transfer = s.Dialect.GOQU().Update(roleMemberTable).
			Set(goqu.Record{"rel_role": dst}).
			Where(goqu.Ex{"rel_role": src})
	)

	return s.Exec(ctx, transfer)
}

// CountRoleMembers counts each role's direct members in one grouped query per
// member kind; a membership row whose user or group is deleted is left out.
func (s Store) CountRoleMembers(ctx context.Context, roleIDs []uint64) (map[uint64]systemType.RoleMemberCount, error) {
	out := make(map[uint64]systemType.RoleMemberCount, len(roleIDs))
	if len(roleIDs) == 0 {
		return out, nil
	}

	users, err := s.countRoleMembersOf(ctx, roleIDs, userTable, "corteza::system:user/")
	if err != nil {
		return nil, err
	}

	groups, err := s.countRoleMembersOf(ctx, roleIDs, userGroupTable, "corteza::system:user-group/")
	if err != nil {
		return nil, err
	}

	for _, roleID := range roleIDs {
		out[roleID] = systemType.RoleMemberCount{Users: users[roleID], Groups: groups[roleID]}
	}

	return out, nil
}

// liveRoleMembers selects the membership rows ("rm") whose resource names a
// live row ("m") of tbl, the resource being prefix followed by that row's id.
func liveRoleMembers(d drivers.Dialect, tbl exp.IdentifierExpression, prefix string) (*goqu.SelectDataset, error) {
	resource, err := d.ExprHandler(&ql.ASTNode{Ref: "concat"}, goqu.V(prefix), goqu.I("m.id"))
	if err != nil {
		return nil, err
	}

	return d.GOQU().
		From(roleMemberTable.As("rm")).
		Join(tbl.As("m"), goqu.On(goqu.I("rm.rel_resource").Eq(resource))).
		Where(goqu.I("m.deleted_at").IsNull()), nil
}

// roleMemberCountExpr is the live users holding the outer query's role
// directly, as a correlated subquery to sort roles by; a role that cannot
// hold members (closed or contextual) is -1, below the roles with none.
func roleMemberCountExpr(d drivers.Dialect, f any) (goqu.Expression, error) {
	members, err := liveRoleMembers(d, userTable, "corteza::system:user/")
	if err != nil {
		return nil, err
	}

	count := members.
		Select(goqu.COUNT(goqu.Star())).
		Where(goqu.I("rm.rel_role").Eq(goqu.I("roles.id")))

	contextual, err := jsonPathExpr(d, "meta.context.expr")
	if err != nil {
		return nil, err
	}

	memberless := []exp.Expression{contextual.Neq("")}
	if rf, ok := f.(systemType.RoleFilter); ok && len(rf.ClosedHandles) > 0 {
		memberless = append(memberless, goqu.I("roles.handle").In(rf.ClosedHandles))
	}

	return goqu.Case().When(goqu.Or(memberless...), -1).Else(count), nil
}

// fillRoleSortValues sets MemberCount on roles a list sorts by member count,
// so paging can build its cursor from them; it matches roleMemberCountExpr.
func (s *Store) fillRoleSortValues(ctx context.Context, f systemType.RoleFilter, rr ...*systemType.Role) error {
	ids := make([]uint64, len(rr))
	for i, r := range rr {
		ids[i] = r.ID
	}

	counts, err := s.CountRoleMembers(ctx, ids)
	if err != nil {
		return err
	}

	for _, r := range rr {
		contextual := r.Meta != nil && r.Meta.Context != nil && r.Meta.Context.Expr != ""
		if contextual || slices.Contains(f.ClosedHandles, r.Handle) {
			r.MemberCount = -1
		} else {
			r.MemberCount = int(counts[r.ID].Users)
		}
	}

	return nil
}

// countRoleMembersOf counts membership rows per role whose resource names a
// live row of tbl, the resource being prefix followed by that row's id.
func (s Store) countRoleMembersOf(ctx context.Context, roleIDs []uint64, tbl exp.IdentifierExpression, prefix string) (map[uint64]uint, error) {
	members, err := liveRoleMembers(s.Dialect, tbl, prefix)
	if err != nil {
		return nil, err
	}

	query := members.
		Select(goqu.I("rm.rel_role"), goqu.COUNT(goqu.Star()).As("count")).
		Where(goqu.I("rm.rel_role").In(roleIDs)).
		GroupBy(goqu.I("rm.rel_role"))

	rows, err := s.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	out := make(map[uint64]uint)
	for rows.Next() {
		var (
			roleID uint64
			count  uint
		)

		if err = rows.Scan(&roleID, &count); err != nil {
			return nil, err
		}

		out[roleID] = count
	}

	return out, rows.Err()
}
