package sqlite_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// The applications table the way Corteza leaves it, with the launcher entries
// it provisions and one an admin added. The tenancy columns are already there:
// SQLite cannot add them to an existing table.
func cortezaApplicationsStore(t *testing.T, name string) *rdbms.Store {
	ctx := context.Background()
	s, err := sqlite.Connect(ctx, "sqlite3://file:"+name+"?mode=memory&cache=shared")
	require.NoError(t, err)

	rs := s.(*rdbms.Store)
	_, err = rs.DB.ExecContext(ctx, `CREATE TABLE applications (
		id INTEGER NOT NULL PRIMARY KEY, name TEXT NOT NULL, rel_owner INTEGER NOT NULL, enabled BOOLEAN NOT NULL,
		weight INTEGER NOT NULL, unify TEXT, created_at TIMESTAMP NOT NULL, updated_at TIMESTAMP, deleted_at TIMESTAMP,
		rel_tenant INTEGER NOT NULL DEFAULT 0, rel_project INTEGER NOT NULL DEFAULT 0)`)
	require.NoError(t, err)

	for _, a := range []struct {
		id      int
		name    string
		enabled bool
		url     string
	}{
		{1, "Namespaces", true, "compose/"},
		{2, "Reporter", true, "reporter/"},
		{3, "Privacy", true, "privacy/"},
		{4, "Jitsi Video Conferencing", true, "bridge/jitsi/"},
		{5, "Reports", true, "https://reports.example.com/reporter/"},
	} {
		_, err = rs.DB.ExecContext(ctx, `INSERT INTO applications VALUES (?, ?, 0, ?, 0, ?, CURRENT_TIMESTAMP, NULL, NULL, 0, 0)`,
			a.id, a.name, a.enabled, `{"url":"`+a.url+`","listed":true,"icon":"applications/app.png"}`)
		require.NoError(t, err)
	}

	return rs
}

func listedApplications(t *testing.T, s *rdbms.Store) (names []string) {
	rows, err := s.DB.QueryContext(context.Background(), `SELECT name, unify FROM applications ORDER BY id`)
	require.NoError(t, err)
	defer rows.Close()

	for rows.Next() {
		var (
			name  string
			raw   string
			unify struct {
				Listed bool   `json:"listed"`
				Icon   string `json:"icon"`
			}
		)
		require.NoError(t, rows.Scan(&name, &raw))
		require.NoError(t, json.Unmarshal([]byte(raw), &unify))
		require.Equal(t, "applications/app.png", unify.Icon, "the rest of %s's launcher entry is kept", name)
		if unify.Listed {
			names = append(names, name)
		}
	}

	require.NoError(t, rows.Err())
	return
}

func enabledApplications(t *testing.T, s *rdbms.Store) (names []string) {
	rows, err := s.DB.QueryContext(context.Background(), `SELECT name FROM applications WHERE enabled ORDER BY id`)
	require.NoError(t, err)
	defer rows.Close()

	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		names = append(names, name)
	}

	require.NoError(t, rows.Err())
	return
}

// The first boot on a Corteza database disables and unlists the webapps @Human
// does not serve; a later boot leaves alone whatever an admin turned back on.
func TestUpgradeDisablesCortezaOnlyApplications(t *testing.T) {
	ctx := context.Background()
	s := cortezaApplicationsStore(t, "upgrade_corteza_applications")

	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	require.Equal(t, []string{"Namespaces", "Reports"}, enabledApplications(t, s))
	require.Equal(t, []string{"Namespaces", "Reports"}, listedApplications(t, s))

	_, err := s.DB.ExecContext(ctx, `UPDATE applications SET enabled = true, unify = '{"url":"reporter/","listed":true,"icon":"applications/app.png"}' WHERE id = 2`)
	require.NoError(t, err)

	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	require.Equal(t, []string{"Namespaces", "Reporter", "Reports"}, enabledApplications(t, s))
	require.Equal(t, []string{"Namespaces", "Reporter", "Reports"}, listedApplications(t, s))
}
