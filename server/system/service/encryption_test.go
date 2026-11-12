package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// The driver and TLS mode of a database connection, the driver's default
// where the DSN sets none.
func Test_encryptionDatabaseTLS(t *testing.T) {
	for dsn, want := range map[string][2]string{
		"postgres://u:p@h/db?sslmode=disable":                    {"postgres", "disable"},
		"postgres://u:p@h/db?*connMaxOpen=5&sslmode=verify-full": {"postgres", "verify-full"},
		"postgres://u:p@h/db":                                    {"postgres", "require"},
		"sqlite3://file::memory:?cache=shared&mode=memory":       {"sqlite", "local"},
		"mysql://u:p@tcp(h)/db?tls=true":                         {"mysql", "true"},
		"mysql://u:p@tcp(h)/db":                                  {"mysql", "false"},
	} {
		driver, mode := databaseTLS(dsn)
		require.Equal(t, want, [2]string{driver, mode}, dsn)
	}
}

// The report reads the server's configuration into labels and switches, and
// carries no host, key or credential.
func Test_encryptionReport(t *testing.T) {
	at := time.Date(2026, 10, 29, 9, 12, 0, 0, time.UTC)
	c := encryptionConfig{
		HTTPServer: options.HttpServerOpt{SslTerminated: true},
		HTTPClient: options.HTTPClientOpt{TlsInsecure: true},
		Auth:       options.AuthOpt{SessionCookieSecure: true},
		DB:         options.DBOpt{DSN: "postgres://admin:hunter2@db.internal/human?sslmode=verify-full"},
		Storage: options.ObjectStoreOpt{
			MinioEndpoint:  "minio.internal:9000",
			MinioSecure:    true,
			MinioSecretKey: "minio-secret",
			MinioSSECKey:   "sse-customer-key",
		},
	}

	r := encryptionReport(c, at)
	require.True(t, r.HTTPS && r.SecureCookies && r.FileStorageTLS && r.FilesEncrypted && r.EmailVerified)
	require.False(t, r.OutboundVerified)
	require.Equal(t, []string{"postgres", "verify-full", "minio", "bcrypt"}, []string{r.Database, r.DatabaseTLS, r.FileStorage, r.PasswordHash})
	require.Equal(t, at, r.ReadAt)

	raw, err := json.Marshal(r)
	require.NoError(t, err)
	for _, secret := range []string{"hunter2", "db.internal", "minio.internal", "minio-secret", "sse-customer-key"} {
		require.NotContains(t, string(raw), secret)
	}

	local := encryptionReport(encryptionConfig{DB: options.DBOpt{DSN: "sqlite3://file::memory:"}}, at)
	require.Equal(t, "local", local.FileStorage)
	require.False(t, local.FilesEncrypted || local.FileStorageTLS)
	require.False(t, local.CredentialsEncrypted, "with no credentials key")

	t.Cleanup(func() { _ = types.SetCredentialKeys("", "") })
	require.NoError(t, types.SetCredentialKeys(newCredentialsKey(t), ""))
	require.True(t, encryptionReport(c, at).CredentialsEncrypted, "with one")
}
