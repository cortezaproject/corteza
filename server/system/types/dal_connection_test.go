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
		{"postgres://db.example/x?user=a&password=Hunter2", "postgres://db.example/x?user=a&password=xxxxx"},
		{"admin:Hunter2@tcp(db.example:3306)/x", "admin:xxxxx@tcp(db.example:3306)/x"},
		{"mysql://admin:Hun@ter2@tcp(db.example:3306)/x?tls=true", "mysql://admin:xxxxx@tcp(db.example:3306)/x?tls=true"},
		{"rest://api.example/v1?auth=bearer&token=Hunter2&timeout=5s", "rest://api.example/v1?auth=bearer&token=xxxxx&timeout=5s"},
		{"rest://api.example/v1?apikey=Hunter2&client_secret=Hunter2", "rest://api.example/v1?apikey=xxxxx&client_secret=xxxxx"},
		{"host=db.example user=a password='Hunter2' dbname=x", "host=db.example user=a password=xxxxx dbname=x"},
		{"sqlserver://db.example;user id=a;Password=Hunter2", "sqlserver://db.example;user id=a;Password=xxxxx"},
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

func TestConnectionParamsMaskAndUnmask(t *testing.T) {
	stored := map[string]any{
		"dsn": "mysql://admin:Hunter2@tcp(db.example:3306)/x?tls=true",
		"url": "rest://svc:Hunter2@api.example/v1?auth=bearer&token=Hunter2",
		"auth": map[string]any{
			"method": "oauth2",
			"params": map[string]any{
				"username":     "svc",
				"clientSecret": "Hunter2",
				"accessToken":  "Hunter2",
				"refreshToken": "Hunter2",
				"tokenUrl":     "https://auth.example/token",
			},
		},
		"defaultOps": map[string]any{"list": "GET"},
	}

	masked := MaskConnectionParams(stored)
	bb, err := json.Marshal(masked)
	require.NoError(t, err)
	require.NotContains(t, string(bb), "Hunter2")
	require.Contains(t, string(bb), "auth.example/token")
	require.Equal(t, "Hunter2", authParams(stored)["clientSecret"], "masking leaves the original alone")

	t.Run("saved as read, every credential is kept", func(t *testing.T) {
		require.Equal(t, stored, UnmaskConnectionParams(masked, stored))
	})

	t.Run("a changed host keeps the masked password", func(t *testing.T) {
		sent := cloneConnectionParams(masked)
		sent["dsn"] = "mysql://admin:xxxxx@tcp(db2.example:3306)/x?tls=true"
		out := UnmaskConnectionParams(sent, stored)
		require.Equal(t, "mysql://admin:Hunter2@tcp(db2.example:3306)/x?tls=true", out["dsn"])
	})

	t.Run("a typed credential replaces the stored one", func(t *testing.T) {
		sent := cloneConnectionParams(masked)
		sent["url"] = "rest://svc:New1@api.example/v1?auth=bearer&token=New2"
		authParams(sent)["clientSecret"] = "New3"
		out := UnmaskConnectionParams(sent, stored)
		require.Equal(t, "rest://svc:New1@api.example/v1?auth=bearer&token=New2", out["url"])
		require.Equal(t, "New3", authParams(out)["clientSecret"])
		require.Equal(t, "Hunter2", authParams(out)["accessToken"])
	})

	t.Run("a mask with nothing stored stays as sent", func(t *testing.T) {
		out := UnmaskConnectionParams(map[string]any{"dsn": "postgres://a:xxxxx@h/x"}, map[string]any{"dsn": "postgres://a@h/x"})
		require.Equal(t, "postgres://a:xxxxx@h/x", out["dsn"])
	})
}
