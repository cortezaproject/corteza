package types

import "time"

type (
	// EncryptionReport is how the server protects data in transit and at
	// rest, as its own configuration says when it starts. It holds labels and
	// switches only: never a host, a key or a connection string.
	EncryptionReport struct {
		// HTTPS is terminated in front of the server
		HTTPS bool `json:"https"`

		// The certificate is issued by Let's Encrypt
		LetsEncrypt bool `json:"letsEncrypt"`

		// Session cookies are sent over HTTPS only
		SecureCookies bool `json:"secureCookies"`

		// The database driver (postgres, mysql, sqlite, …) and the TLS mode of
		// its connection: a postgres sslmode, a mysql tls value, or "local"
		// for a database file on the server itself
		Database    string `json:"database"`
		DatabaseTLS string `json:"databaseTLS"`

		// Where files are kept (local or minio), whether the object store is
		// reached over TLS, and whether it encrypts them with a customer key
		FileStorage    string `json:"fileStorage"`
		FileStorageTLS bool   `json:"fileStorageTLS"`
		FilesEncrypted bool   `json:"filesEncrypted"`

		// Certificates are checked on outbound HTTP and on the mail server
		OutboundVerified bool `json:"outboundVerified"`
		EmailVerified    bool `json:"emailVerified"`

		// How passwords are stored
		PasswordHash string `json:"passwordHash"`

		// The credentials table (a connection's OAuth tokens, AI provider API
		// keys, MFA secrets, external sign-in links) is encrypted with
		// CREDENTIALS_ENCRYPTION_KEY; a connection's own params, the data
		// connection it provisions and secrets kept in settings are not
		CredentialsEncrypted bool `json:"credentialsEncrypted"`

		// When the server read its configuration
		ReadAt time.Time `json:"readAt"`
	}
)
