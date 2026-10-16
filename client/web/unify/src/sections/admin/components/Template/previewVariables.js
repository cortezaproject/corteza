// Reads the variables a Go template uses, for the preview's sample data.
// `{{.order.total}}` is a field `order.total`; `{{range .items}}` makes
// `items` a list whose element fields are the dotted names used inside it;
// inside `{{with .order}}` a `.total` is `order.total`. `$.name` always
// reaches the root. Anything the scan cannot place is left to the JSON view.

// Filled by the server on every render from the current settings: `.System`
// and the older flat names the general email layout read before it.
export const SYSTEM_VARIABLES = ['Name', 'Email', 'URL', 'Logo', 'Icon', 'PrimaryColor']
const SERVER_FILLED = new Set(['Logo', 'BaseURL', 'SignatureName', 'SignatureEmail'])

export function serverFilled(path) {
  return path === 'System' || path.startsWith('System.') || SERVER_FILLED.has(path)
}

// The snippet that includes a partial, passing it the template's data
export function partialSnippet(handle) {
  return `{{template "${handle}" .}}`
}

const ACTION = /\{\{-?\s*([\s\S]*?)\s*-?\}\}/g
const FIELD = /(\$?)(?<![\w)\]])\.([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)/g
const OPENS = /^(range|with|if|block|define)\b/
const DOTTED = /^\.([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)\s*$/

// Returns { fields: ['name', 'order.total'], lists: { items: ['name', 'qty'] } }
export function templateVariables(source = '') {
  const fields = new Set()
  const lists = {}
  // Each scope is { prefix } for the root or a `with`, { list } inside a range
  const scopes = [{ prefix: '' }]

  const add = (path, scope) => {
    if (scope.list) {
      lists[scope.list].add(path)
    } else {
      fields.add(scope.prefix ? `${scope.prefix}.${path}` : path)
    }
  }

  for (const [, raw] of source.matchAll(ACTION)) {
    const action = raw.trim()
    if (action.startsWith('/*')) continue

    if (/^end\b/.test(action)) {
      if (scopes.length > 1) scopes.pop()
      continue
    }

    const scope = scopes[scopes.length - 1]
    const opener = action.match(OPENS)?.[1]

    if (opener === 'range' || opener === 'with') {
      const arg = action.slice(opener.length).trim()
      const path = arg.match(DOTTED)?.[1]
      const full = path && !scope.list ? (scope.prefix ? `${scope.prefix}.${path}` : path) : null

      if (opener === 'range' && full) {
        lists[full] = lists[full] || new Set()
        scopes.push({ list: full })
      } else if (opener === 'with' && full) {
        scopes.push({ prefix: full })
      } else {
        // A range or with over something the scan cannot follow
        scopes.push({ list: null, opaque: true })
      }
      continue
    }

    if (opener) scopes.push({ ...scope })

    for (const [, root, path] of action.matchAll(FIELD)) {
      if (root) {
        fields.add(path)
      } else if (!scope.opaque) {
        add(path, scope)
      }
    }
  }

  // A path that is the parent of another is an object, not a field
  const all = [...fields].filter(f => !Object.keys(lists).includes(f))
  const leaves = all.filter(f => !all.some(o => o.startsWith(`${f}.`)) && !serverFilled(f))

  return {
    fields: leaves.sort(),
    lists: Object.fromEntries(
      Object.entries(lists)
        .filter(([k]) => !serverFilled(k))
        .map(([k, v]) => [k, [...v].sort()]),
    ),
  }
}

export function getPath(obj, path) {
  return path.split('.').reduce((o, k) => (o && typeof o === 'object' ? o[k] : undefined), obj)
}

export function setPath(obj, path, value) {
  const keys = path.split('.')
  let o = obj
  for (const k of keys.slice(0, -1)) {
    if (!o[k] || typeof o[k] !== 'object' || Array.isArray(o[k])) o[k] = {}
    o = o[k]
  }
  o[keys[keys.length - 1]] = value
}

// Fills every detected variable that has no value yet with its own name, so
// the preview shows where each one lands; returns whether anything changed.
export function fillMissing(variables, { fields, lists }) {
  let changed = false
  for (const path of fields) {
    if (getPath(variables, path) === undefined) {
      setPath(variables, path, path.split('.').pop())
      changed = true
    }
  }
  for (const [path, inner] of Object.entries(lists)) {
    if (getPath(variables, path) === undefined) {
      const item = {}
      for (const f of inner) setPath(item, f, f.split('.').pop())
      setPath(variables, path, [item])
      changed = true
    }
  }
  return changed
}
