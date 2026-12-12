package options

import (
	"crypto/md5"
	"fmt"
	"net/url"
	"strings"
)

func getSecretFromEnv(salt string) string {
	gen := salt
	// generate default secrets from virtualhost/hostname and DB_DSN value.
	// this will keep the secret the same through restarts
	gen += EnvString("DB_DSN", "memory")
	// pick one of the env that holds hostname
	gen += EnvString("HOSTNAME", "localhost")

	return fmt.Sprintf("%x", md5.Sum([]byte(gen)))
}

// PublishedJwtSecrets are AUTH_JWT_SECRET values that appeared in published
// examples; anyone can sign a token with one of them.
var PublishedJwtSecrets = []string{
	"replace-me-with-a-long-random-string",
}

// CheckSecret refuses an AUTH_JWT_SECRET that is a published example value.
// An empty secret passes: whether one is needed is the signer's concern.
func (o AuthOpt) CheckSecret() error {
	secret := strings.TrimSpace(o.Secret)

	for _, published := range PublishedJwtSecrets {
		if strings.EqualFold(secret, published) {
			return fmt.Errorf(
				"AUTH_JWT_SECRET is set to %q, an example value published in the documentation: "+
					"anyone who knows it can sign tokens for any user and role. "+
					"Set AUTH_JWT_SECRET to a long random string of your own, "+
					"for example the output of `openssl rand -hex 64`, and start the server again",
				published,
			)
		}
	}

	return nil
}

// GetDefaultRedirectURIs returns redirect URIs allowed for auth clients without their own
//
// Origins of auth base URL and webapp are always on the list
func (o AuthOpt) GetDefaultRedirectURIs() (out []string) {
	var (
		seen = make(map[string]bool)
		add  = func(uri string) {
			if uri != "" && !seen[uri] {
				seen[uri] = true
				out = append(out, uri)
			}
		}
	)

	add(urlOrigin(o.BaseURL))
	add(urlOrigin(FullWebappURL()))

	for _, uri := range strings.Fields(o.DefaultRedirectURIs) {
		add(uri)
	}

	return
}

// urlOrigin returns scheme and host of the absolute URL
func urlOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || !u.IsAbs() || u.Host == "" {
		return ""
	}

	return u.Scheme + "://" + u.Host
}
