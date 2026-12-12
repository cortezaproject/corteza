package options

import (
	"github.com/crusttech/human/server/codegen/schema"
)

credentials: schema.#optionsGroup & {
	handle: "credentials"
	title:  "Stored credentials"

	options: {
		encryption_key: {
			description: """
				Key that stored credentials (a connection's OAuth tokens, AI provider API keys, MFA secrets, external sign-in links) are encrypted with: 32 random bytes, base64 encoded (`openssl rand -base64 32`).
				Unset, credentials are stored unencrypted. Once set, existing credentials are encrypted on the next start; keep the key safe, credentials cannot be read without it.
				A secret typed into a connection's own settings (an API key, a service account key, a password) is not covered: it is stored unencrypted, with or without the key.
				"""
		}
		encryption_key_previous: {
			description: """
				The key credentials were encrypted with before the current one, to change keys: credentials are read with it and encrypted again with `CREDENTIALS_ENCRYPTION_KEY` on the next start.
				Set with `CREDENTIALS_ENCRYPTION_KEY` unset, credentials are decrypted and stored unencrypted again.
				"""
		}
	}
}
