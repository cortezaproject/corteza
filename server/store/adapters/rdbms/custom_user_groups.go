package rdbms

import (
	"context"

	systemType "github.com/crusttech/human/server/system/types"
	"github.com/doug-martin/goqu/v9"
)

// CountUserGroupMembers counts each group's live users in one grouped query.
func (s Store) CountUserGroupMembers(ctx context.Context, userGroupIDs []uint64) (map[uint64]uint, error) {
	out := make(map[uint64]uint, len(userGroupIDs))
	if len(userGroupIDs) == 0 {
		return out, nil
	}

	query := s.Dialect.GOQU().
		From(userTable).
		Select(goqu.C("rel_user_group"), goqu.COUNT(goqu.Star()).As("count")).
		Where(
			goqu.C("rel_user_group").In(userGroupIDs),
			goqu.C("deleted_at").IsNull(),
		).
		GroupBy(goqu.C("rel_user_group"))

	rows, err := s.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var (
			userGroupID uint64
			count       uint
		)

		if err = rows.Scan(&userGroupID, &count); err != nil {
			return nil, err
		}

		out[userGroupID] = count
	}

	return out, rows.Err()
}

// fillUserGroupSortValues sets MemberCount on groups a list sorts by member
// count, so paging can build its cursor from them.
func (s *Store) fillUserGroupSortValues(ctx context.Context, _ systemType.UserGroupFilter, gg ...*systemType.UserGroup) error {
	ids := make([]uint64, len(gg))
	for i, g := range gg {
		ids[i] = g.ID
	}

	counts, err := s.CountUserGroupMembers(ctx, ids)
	if err != nil {
		return err
	}

	for _, g := range gg {
		g.MemberCount = int(counts[g.ID])
	}

	return nil
}
