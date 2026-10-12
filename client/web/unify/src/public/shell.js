// The parts of the public shell that need no browser: where the key is, and
// the shell's own wording.

// The key a public link carries: `/p/<key>`, under whatever base the webapp
// is served from.
export function keyFromPath(pathname = '') {
  const match = /\/p\/([A-Za-z0-9_-]+)\/?$/.exec(pathname)
  return match ? match[1] : ''
}

// One string of the webapp's locale bundle by its dotted path, with `{name}`
// placeholders filled; the path itself when the bundle lacks it.
export function translate(bundle, path, params = {}) {
  const value = path.split('.').reduce((node, part) => node?.[part], bundle)
  if (typeof value !== 'string') return path
  return value.replace(/\{(\w+)\}/g, (all, name) => (name in params ? String(params[name]) : all))
}

// What a refused call tells the page, by the bridge's HTTP answer.
export function refusal(status, body, t) {
  if (status === 429) return t('app.public.tooMany')
  if (status === 404) return t('app.public.unavailable')
  const error = body?.error
  if (typeof error === 'string') return error
  return error?.message || `HTTP ${status}`
}
