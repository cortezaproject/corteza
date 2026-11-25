// Reads the variables a Go template uses, so a form can lay them out already.
// `{{.order.total}}` is a field `order.total`; `{{range .items}}` makes
// `items` a list whose element fields are the dotted names used inside it;
// inside `{{with .order}}` a `.total` is `order.total`. `$.name` always
// reaches the root. `{{template "h" .customer}}` reads partial `h` with
// `customer` as its data. Anything the scan cannot place is left to the caller.

const ACTION = /\{\{-?\s*([\s\S]*?)\s*-?\}\}/g
const FIELD = /(\$?)(?<![\w)\]])\.([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)/g
const OPENS = /^(range|with|if|block|define)\b/
const DOTTED = /^\.([A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*)\s*$/
const CALL = /^template\s+"([^"]+)"\s*([\s\S]*)$/
const DEFINES = /^\s*\{\{-?\s*define\s+"([^"]+)"/
// How deep partials calling partials are followed
const MAX_DEPTH = 10

// Filled by the server on every render: `.System` from the current settings,
// and the older flat names when the caller leaves them unset.
const SERVER_FILLED = new Set(['Logo', 'BaseURL', 'SignatureName', 'SignatureEmail'])

export function serverFilled(path) {
  return path === 'System' || path.startsWith('System.') || SERVER_FILLED.has(path)
}

const join = (prefix, path) => (prefix ? `${prefix}.${path}` : path)

// The scope a partial called with `arg` reads its data from; null when the
// scan cannot follow it
function callScope(arg, scope, root) {
  if (scope.opaque) return null
  if (arg === '.') return { ...scope }
  if (arg === '$') return { ...root }

  const own = arg.match(DOTTED)?.[1]
  if (own && !scope.list) return { prefix: join(scope.prefix, own) }

  const rooted = arg.match(/^\$(\.[\s\S]+)$/)?.[1]?.match(DOTTED)?.[1]
  if (rooted && !root.list) return { prefix: join(root.prefix, rooted) }

  return null
}

function scan(source, root, ctx, depth) {
  // Each scope is { prefix } for the root or a `with`, { list } inside a range
  const scopes = [root]

  const add = (path, scope) => {
    if (scope.list) {
      ctx.lists[scope.list].add(path)
    } else {
      ctx.fields.add(join(scope.prefix, path))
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

    const call = action.match(CALL)
    if (call) {
      const [, name, arg] = call
      const inner = callScope(arg.trim(), scope, root)
      const partial = ctx.partials[name]
      if (inner && typeof partial === 'string') {
        const key = `${name}|${inner.list || ''}|${inner.prefix || ''}`
        if (!ctx.seen.has(key) && depth < MAX_DEPTH) {
          ctx.seen.add(key)
          scan(partial, inner, ctx, depth + 1)
        }
        continue
      }
    }

    const opener = action.match(OPENS)?.[1]

    if (opener === 'range' || opener === 'with') {
      const arg = action.slice(opener.length).trim()
      const path = arg.match(DOTTED)?.[1]
      const full = path && !scope.list ? join(scope.prefix, path) : null

      if (opener === 'range' && full) {
        ctx.lists[full] = ctx.lists[full] || new Set()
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

    for (const [, dollar, path] of action.matchAll(FIELD)) {
      if (dollar) {
        add(path, root)
      } else if (!scope.opaque) {
        add(path, scope)
      }
    }
  }
}

// Returns { fields: ['name', 'order.total'], lists: { items: ['name', 'qty'] } }
// for one source or several rendered with the same data (a body with its
// header and footer). `partials` maps a partial's name to its source.
export function templateVariables(sources = '', { partials = {} } = {}) {
  const ctx = { fields: new Set(), lists: {}, partials, seen: new Set() }

  for (const source of [sources].flat()) {
    if (source) scan(source, { prefix: '' }, ctx, 0)
  }

  // A path that is the parent of another is an object, not a field
  const all = [...ctx.fields].filter(f => !Object.keys(ctx.lists).includes(f))
  const leaves = all.filter(f => !all.some(o => o.startsWith(`${f}.`)))

  return {
    fields: leaves.sort(),
    lists: Object.fromEntries(Object.entries(ctx.lists).map(([k, v]) => [k, [...v].sort()])),
  }
}

// Drops the variables the server fills in itself
export function withoutServerFilled({ fields, lists }) {
  return {
    fields: fields.filter(f => !serverFilled(f)),
    lists: Object.fromEntries(Object.entries(lists).filter(([k]) => !serverFilled(k))),
  }
}

// Partial sources by the name a `{{template}}` call reaches them under: the
// handle, or the name the source defines itself as. `skipID` leaves out the
// template being scanned, the way the server does when rendering it.
export function partialSources(templates = [], skipID = null) {
  const out = {}
  for (const t of templates) {
    if (!t?.partial || typeof t.template !== 'string') continue
    if (skipID && String(t.templateID) === String(skipID)) continue
    const defined = t.template.match(DEFINES)?.[1]
    if (t.handle) out[t.handle] = t.template
    if (defined) out[defined] = t.template
  }
  return out
}

async function readSource(api, ID) {
  if (!ID || ID === '0') return ''
  try {
    const tpl = await api.templateRead({ templateID: String(ID) })
    return tpl?.template || ''
  } catch {
    return ''
  }
}

// Everything rendered alongside a template: every partial it may call, and
// the source of its Header and Footer templates. What cannot be read is
// left empty.
export async function loadIncludes(api, { templateID, headerTemplateID, footerTemplateID } = {}) {
  const list = async () => {
    try {
      const result = await api.templateList({ partial: true, limit: 0 })
      return result?.set || []
    } catch {
      return []
    }
  }

  const [templates, header, footer] = await Promise.all([
    list(),
    readSource(api, headerTemplateID),
    readSource(api, footerTemplateID),
  ])

  return { partials: partialSources(templates, templateID), header, footer }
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
