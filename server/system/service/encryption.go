package service

import (
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/system/types"
)

type (
	// encryptionConfig is the part of the server's configuration that says
	// how it protects data.
	encryptionConfig struct {
		HTTPServer options.HttpServerOpt
		HTTPClient options.HTTPClientOpt
		SMTP       options.SMTPOpt
		Auth       options.AuthOpt
		DB         options.DBOpt
		Storage    options.ObjectStoreOpt
	}
)

var (
	encryptionFacts types.EncryptionReport

	dsnTLS = regexp.MustCompile(`(?:^|[\s?&])(sslmode|tls)=([^\s&]+)`)
)

// EncryptionReport is how the server protects data, as read when it started.
func EncryptionReport() types.EncryptionReport {
	return encryptionFacts
}

func encryptionReport(c encryptionConfig, readAt time.Time) types.EncryptionReport {
	_, letsEncrypt := os.LookupEnv("LETSENCRYPT_HOST")
	db, dbTLS := databaseTLS(c.DB.DSN)

	r := types.EncryptionReport{
		HTTPS:            c.HTTPServer.SslTerminated,
		LetsEncrypt:      letsEncrypt,
		SecureCookies:    c.Auth.SessionCookieSecure,
		Database:         db,
		DatabaseTLS:      dbTLS,
		FileStorage:      "local",
		OutboundVerified: !c.HTTPClient.TlsInsecure,
		EmailVerified:    !c.SMTP.TlsInsecure,
		PasswordHash:     "bcrypt",
		ReadAt:           readAt,
	}
	r.CredentialsEncrypted, _ = types.CredentialKeysSet()

	if c.Storage.MinioEndpoint != "" {
		r.FileStorage = "minio"
		r.FileStorageTLS = c.Storage.MinioSecure
		r.FilesEncrypted = c.Storage.MinioSSECKey != ""
	}

	return r
}

// databaseTLS reads the driver and the TLS mode of a DSN; a mode the DSN
// does not set is the driver's default.
func databaseTLS(dsn string) (driver, mode string) {
	driver, _, _ = strings.Cut(dsn, "://")
	driver = strings.TrimSuffix(driver, "3")

	if m := dsnTLS.FindStringSubmatch(dsn); m != nil {
		mode, _ = url.QueryUnescape(m[2])
	}

	switch driver {
	case "sqlite":
		return driver, "local"
	case "postgres", "postgresql":
		if mode == "" {
			mode = "require"
		}
		return "postgres", mode
	case "mysql":
		if mode == "" {
			mode = "false"
		}
		return driver, mode
	}

	return driver, mode
}
