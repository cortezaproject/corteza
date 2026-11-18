package types

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDalConnectionDiffStateMasksThePassword(t *testing.T) {
	conn := func(dsn string) DalConnection {
		return DalConnection{
			ID:     1,
			Handle: "c",
			Config: DalConnectionConfig{DAL: &DalConnectionConfigDAL{
				Type:   "corteza::dal:connection:dsn",
				Params: map[string]any{"dsn": dsn},
			}},
		}
	}

	for _, tc := range []struct{ dsn, want string }{
		{"postgres://admin:Hunter2@db.example:5432/x", "postgres://admin:xxxxx@db.example:5432/x"},
		{"postgres://admin@db.example:5432/x", "postgres://admin@db.example:5432/x"},
		{"postgres://db.example/x?user=a&password=Hunter2", maskedCredential},
		{"admin:Hunter2@tcp(db.example:3306)/x", maskedCredential},
		{"sqlite3+debug://file::memory:?cache=shared", "sqlite3+debug://file::memory:?cache=shared"},
	} {
		c := conn(tc.dsn)
		out, err := json.Marshal(c.DiffState())
		require.NoError(t, err)
		require.NotContains(t, string(out), "Hunter2", tc.dsn)

		var back DalConnection
		require.NoError(t, json.Unmarshal(out, &back))
		require.Equal(t, tc.want, back.Config.DAL.Params["dsn"], tc.dsn)
		require.Equal(t, tc.dsn, c.Config.DAL.Params["dsn"], "the connection itself keeps its DSN")
	}
}
