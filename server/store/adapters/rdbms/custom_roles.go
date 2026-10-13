package rdbms

import (
	"context"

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

// countRoleMembersOf counts membership rows per role whose resource names a
// live row of tbl, the resource being prefix followed by that row's id.
func (s Store) countRoleMembersOf(ctx context.Context, roleIDs []uint64, tbl exp.IdentifierExpression, prefix string) (map[uint64]uint, error) {
	resource, err := s.Dialect.ExprHandler(&ql.ASTNode{Ref: "concat"}, goqu.V(prefix), goqu.I("m.id"))
	if err != nil {
		return nil, err
	}

	query := s.Dialect.GOQU().
		From(roleMemberTable.As("rm")).
		Join(tbl.As("m"), goqu.On(goqu.I("rm.rel_resource").Eq(resource))).
		Select(goqu.I("rm.rel_role"), goqu.COUNT(goqu.Star()).As("count")).
		Where(
			goqu.I("rm.rel_role").In(roleIDs),
			goqu.I("m.deleted_at").IsNull(),
		).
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
