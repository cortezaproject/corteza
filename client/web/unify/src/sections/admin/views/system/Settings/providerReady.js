// The fields an external sign-in provider still lacks before the server offers
// it at sign-in — the webapp's copy of ExternalAuthProvider.ValidConfiguration.
export function missingProviderFields(p, { oidc = false } = {}) {
  const required = oidc ? ['handle', 'issuer', 'key', 'secret'] : ['key', 'secret']
  return required.filter(k => !String(p?.[k] ?? '').trim())
}

// Enabled but missing a field: the server leaves it off the sign-in page.
export function providerNotConfigured(p, opts) {
  return !!p?.enabled && missingProviderFields(p, opts).length > 0
}
