package rdbms

import (
	"context"
	"database/sql"

	systemType "github.com/crusttech/human/server/system/types"
)

// SearchCredentialsRaw returns every credential's ID and its value as stored,
// deleted ones included, without opening sealed values
func (s *Store) SearchCredentialsRaw(ctx context.Context) (set systemType.CredentialRawSet, err error) {
	query := s.Dialect.GOQU().
		From(credentialTable).
		Select("id", "credentials")

	rows, err := s.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			r   = &systemType.CredentialRaw{}
			val sql.NullString
		)
		if err = rows.Scan(&r.ID, &val); err != nil {
			return nil, err
		}
		r.Credentials = val.String
		set = append(set, r)
	}

	return set, rows.Err()
}
