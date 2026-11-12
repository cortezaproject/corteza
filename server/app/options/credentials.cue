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
				Key that stored credentials (OAuth tokens, API keys, service account keys, MFA secrets) are encrypted with: 32 random bytes, base64 encoded (`openssl rand -base64 32`).
				Unset, credentials are stored unencrypted. Once set, existing credentials are encrypted on the next start; keep the key safe, credentials cannot be read without it.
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
