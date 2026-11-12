// Setting up a project's connections of one connector (Build › Connections,
// a connector open in the pane): how its parameters are entered, which ways of
// signing in it offers, and what state each connection is in.

export const OAUTH_METHOD = 'oauth2_authorization_code'

export const isOAuthMethod = method => method === OAUTH_METHOD

// The input a parameter takes: its options, else its declared type, else a
// multi-line box for a JSON-named one (a pasted key file), else a masked field
// for a secret-looking name.
export const fieldKind = param => {
  if (param?.options?.length) return 'select'
  const type = String(param?.type || '').toLowerCase()
  if (['password', 'secret'].includes(type)) return 'password'
  if (['textarea', 'multiline', 'json'].includes(type)) return 'textarea'
  if (['number', 'integer', 'int', 'float'].includes(type)) return 'number'
  if (/json$/i.test(param?.name)) return 'textarea'
  if (/(password|secret|token|apikey|api_key|private_?key|client_?secret)/i.test(param?.name)) {
    return 'password'
  }
  return 'text'
}

// The parameters a connection fills in, each once.
export const connectorParams = connection => {
  const seen = new Set()
  return (connection?.derivedParams || []).filter(p => {
    if (seen.has(p.name)) return false
    seen.add(p.name)
    return true
  })
}

// The ways of signing in the connector offers, signing in with the provider
// first.
export const authMethods = connection =>
  [...(connection?.service?.authOptions || [])].sort(
    (a, b) => Number(isOAuthMethod(b.method)) - Number(isOAuthMethod(a.method)),
  )

// The way a connection signs in when it opens: the one it saved, else signing
// in with the provider when that works here, else the first other way, else
// the connector's own.
export const defaultAuthMethod = (connection, cc, { oauthReady = true } = {}) => {
  if (cc?.config?.authMethod) return cc.config.authMethod
  const methods = authMethods(connection)
  const usable = methods.filter(m => !isOAuthMethod(m.method) || oauthReady)
  return usable[0]?.method || methods[0]?.method || connection?.service?.auth?.method || ''
}

// The values a form starts from: the saved ones, else each parameter's default.
export const initialParams = (connection, saved = []) =>
  Object.fromEntries(
    connectorParams(connection).map(p => {
      let value = saved.find(s => s.name === p.name)?.value ?? p.default ?? ''
      if (fieldKind(p) === 'number' && value !== '') value = Number(value)
      return [p.name, value]
    }),
  )

// Whether a parameter holds a saved credential the server leaves out of what
// it sends; left empty, a save keeps it.
export const savedSecret = (cc, name) => (cc?.maskedParams || []).includes(name)

// The parameters a save sends: the ones filled in.
export const paramsToSave = (connection, values) =>
  connectorParams(connection)
    .map(p => ({ scope: p.scope, name: p.name, value: values[p.name] ?? '' }))
    .map(p => ({ ...p, value: String(p.value) }))
    .filter(p => p.value !== '')

// Whether a connection holds a provider sign-in.
export const signedIn = cc => {
  const cfg = cc?.config || {}
  return isOAuthMethod(cfg.authMethod) && !!cfg.credentialID && cfg.credentialID !== '0'
}

// Where a connection stands: `connected` once enabled, `signIn` while it waits
// for a provider sign-in, `unfinished` while its check has not passed.
export const connectionState = cc => {
  if (cc?.status === 'active') return 'connected'
  if (isOAuthMethod(cc?.config?.authMethod) && !signedIn(cc)) return 'signIn'
  return 'unfinished'
}

// What a connection check found wrong, one line per part that failed. A part
// that failed for a reason an earlier part already gave is left out.
export const checkProblems = result => {
  const found = []
  if (!result?.connectivity?.ok) found.push(['connectivity', result?.connectivity?.message])
  if (!result?.auth?.ok) found.push(['auth', result?.auth?.message])
  if (result?.probe && !result.probe.ok) found.push(['probe', result.probe.message])
  return found.filter(
    ([, message], i) =>
      !message || !found.slice(0, i).some(([, earlier]) => earlier && message.includes(earlier)),
  )
}

// A name for a new connection: the connector's, numbered after the first.
export const newConnectionName = (connectorName, existing = []) => {
  const taken = new Set(existing.map(cc => cc.name))
  if (!taken.has(connectorName)) return connectorName
  let n = 2
  while (taken.has(`${connectorName} ${n}`)) n++
  return `${connectorName} ${n}`
}
