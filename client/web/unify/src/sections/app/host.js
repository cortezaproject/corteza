// The sandbox around a custom app: the two documents it runs in, and the rules
// every call it makes goes through. See app.intent.md.
//
// The outer document is a `srcdoc` string, so it can import nothing — its
// script is generated here as self-contained text. It holds no token and makes
// no API call: it owns the port to the app and relays each call to the shell,
// which answers it by running `dispatch` with the real clients.

// The outer document's own policy. `frame-src 'none'` is what stops the inner
// document navigating itself somewhere else; a policy on the inner document
// cannot block its own navigation.
export const CSP_OUTER = "frame-src 'none'"

// What an allowed origin may be, and nothing else: it is written into a
// policy inside an attribute, so a value that could close either is dropped.
const ORIGIN = /^https:\/\/[a-z0-9.-]+(:[0-9]{1,5})?$/

// The app's policy: no network calls of any kind; script from inline, cdnjs
// unless its project version has switched it off, and the origins the page
// lists; style, font and image from inline or data: and those origins.
export function cspInner(origins = [], { cdnjs = true } = {}) {
  const listed = (origins || []).filter(o => ORIGIN.test(o)).join(' ')
  const from = base => (listed ? `${base} ${listed}` : base)
  const script = cdnjs ? "'unsafe-inline' https://cdnjs.cloudflare.com" : "'unsafe-inline'"

  return (
    "default-src 'none'; " +
    `script-src ${from(script)}; ` +
    `style-src ${from("'unsafe-inline'")}; ` +
    `font-src ${from('data:')}; ` +
    `img-src ${from('data:')}; ` +
    "connect-src 'none'; " +
    "form-action 'none'"
  )
}

export const CSP_INNER = cspInner()

// A link or form in the app never loads another document in the frame: a
// navigating frame is one the outer host has to remove. A link is handed to the
// shell instead, which opens it (see `open`) when the app allows links, unless
// the page's own handler cancels the click; a `javascript:` link is only the
// page's handler.
export const INERT_NAVIGATION = `(function () {
  document.addEventListener('click', function (e) {
    var a = e.target && e.target.closest && e.target.closest('a[href]')
    if (!a) return
    var href = (a.getAttribute('href') || '').trim()
    if (href.charAt(0) === '#') return
    e.preventDefault()
    if (/^javascript:/i.test(href)) return
    var cancelled = false
    e.preventDefault = function () { cancelled = true }
    setTimeout(function () {
      if (cancelled) return
      try { parent.postMessage({ type: 'human:link', url: a.href }, '*') } catch (err) {}
    })
  }, true)
  document.addEventListener('submit', function (e) { e.preventDefault() }, true)
})()`

// An app that throws draws nothing, or worse, draws its headings and stops —
// which reads as a working page holding no data. The frame cannot say so
// itself, so it tells the shell, which puts it in front of the viewer.
export const REPORT_FAILURE = `(function () {
  function tell(message) {
    try { parent.postMessage({ type: 'human:failed', message: String(message).slice(0, 300) }, '*') } catch (e) {}
  }
  addEventListener('error', function (e) { tell((e && e.message) || 'the page stopped') })
  addEventListener('unhandledrejection', function (e) {
    var reason = e && e.reason
    tell((reason && reason.message) || reason || 'the page stopped')
  })
})()`

// A peer connection reaches the network through STUN and TURN, which no
// policy directive covers (`connect-src` does not, and browsers ignore
// `webrtc 'block'`), so the app's window has none. A child frame cannot hand
// one back: inside the sandbox every frame is an opaque origin of its own.
export const NO_PEER_CONNECTIONS = `(function () {
  ['RTCPeerConnection', 'webkitRTCPeerConnection', 'mozRTCPeerConnection'].forEach(function (name) {
    try { delete window[name] } catch (e) {}
  })
})()`

// The schemes a link opens with: a site in a new tab, a mail or phone number in
// the viewer's own app.
const SITE_SCHEMES = ['https:', 'http:']
const APP_SCHEMES = ['mailto:', 'tel:']

// The longest address an app may ask @Human to open.
export const MAX_LINK = 2048

// What a link the app opens is: its full address, and whether it is a page of
// this @Human (`human`), another site (`site`) or a mail or phone number
// (`app`). A relative address or another scheme is refused.
export function linkTarget(raw, origin) {
  const text = String(raw ?? '').trim()
  if (text.length > MAX_LINK) throw new Error(`a link is at most ${MAX_LINK} characters`)

  let url = null
  try {
    url = new URL(text)
  } catch {
    // Not a full address; refused below.
  }
  const shown = text.slice(0, 200)
  if (!url || ![...SITE_SCHEMES, ...APP_SCHEMES].includes(url.protocol)) {
    throw new Error(
      `"${shown}" is not a link @Human opens; give a full https://, http://, mailto: or tel: address`,
    )
  }

  if (APP_SCHEMES.includes(url.protocol)) return { url: url.href, kind: 'app' }
  return { url: url.href, kind: url.origin === origin ? 'human' : 'site' }
}

// Opens an address outside the sandbox, from the shell: a site in a new tab
// that cannot reach back to @Human, a mail or phone number where it is.
export function openOutside(url, newTab) {
  const link = document.createElement('a')
  link.href = url
  if (newTab) {
    link.target = '_blank'
    link.rel = 'noopener noreferrer'
  }
  document.body.appendChild(link)
  link.click()
  link.remove()
}

// The bridge contract a page gets when it names none. See app.intent.md, Bridge.
export const BRIDGE_VERSION = 2

// The largest file an app may hand the viewer.
export const MAX_DOWNLOAD = 5 * 1024 * 1024

// A file name of the app's choosing, reduced to one: no path of its own, no
// leading dot, and a name when it offers none.
export function downloadName(name) {
  const cleaned = String(name || '')
    .replace(/[\\/]/g, '-')
    .replace(/^\.+/, '')
    .trim()
    .slice(0, 120)
  return cleaned || 'download.txt'
}

// The contract a page was written against, read from the handshake its own copy
// of the bridge sends. The shell prefixes its copy to every page, so the
// handshake that arrives always carries the shell's number; the source is the
// only place that says what the author wrote. A page with no copy of its own
// relied on the shell's, which is the current one.
export function bridgeVersion(source) {
  const text = String(source || '')
  const hello = text.match(/human:hello['"]?\s*,\s*v\s*:\s*(\d+)/)
  if (hello) return Number(hello[1])
  return /human:hello/.test(text) ? 1 : BRIDGE_VERSION
}

// A string as a JS literal safe to sit inside a `<script>` body: `</script`
// anywhere in it would end the element it is written into.
function embed(value) {
  return JSON.stringify(value).replace(/<\//g, '<\\/')
}

// The outer document's script, with the shell's origin baked in — every
// message it sends the shell, and every one it accepts, names that origin.
export function hostScriptSource({ origin }) {
  return `(function () {
  var SHELL = ${embed(origin)}
  var seq = 0
  var pending = {}
  var loads = 0
  var appPort = null

  var frame = document.createElement('iframe')
  // allow-forms is what lets a form fire its own submit event. Without it the
  // browser blocks the submission before any handler runs, so a page that
  // saves the ordinary way — a form and a submit listener — does nothing at
  // all and says nothing about it. Submitting anywhere stays impossible twice
  // over: the inner CSP sets form-action 'none', and the script above cancels
  // the navigation in the capture phase.
  frame.setAttribute('sandbox', 'allow-scripts allow-forms')
  frame.srcdoc = window.__humanInner

  // A second load is the app navigating itself: the document that answered the
  // handshake is gone, so the frame goes with it.
  frame.addEventListener('load', function () {
    if (++loads < 2) return
    frame.remove()
    parent.postMessage({ type: 'human:navigated' }, SHELL)
  })

  addEventListener('message', function (e) {
    var data = e.data || {}

    if (e.source === parent) {
      if (e.origin !== SHELL) return
      // Something happened in @Human the app may want to know about.
      if (data.type === 'human:event') {
        if (appPort) appPort.postMessage({ event: data.event, payload: data.payload })
        return
      }
      if (data.type !== 'human:result') return
      var waiting = pending[data.id]
      if (!waiting) return
      delete pending[data.id]
      waiting.port.postMessage({ id: waiting.id, result: data.result, error: data.error })
      return
    }

    if (e.source !== frame.contentWindow) return

    if (data.type === 'human:failed') {
      parent.postMessage({ type: 'human:failed', message: data.message }, SHELL)
      return
    }

    if (data.type === 'human:link') {
      parent.postMessage({ type: 'human:link', url: String(data.url || '') }, SHELL)
      return
    }

    if (data.type !== 'human:hello') return

    var channel = new MessageChannel()
    appPort = channel.port1
    channel.port1.onmessage = function (m) {
      var call = m.data || {}
      var id = ++seq
      pending[id] = { port: channel.port1, id: call.id }
      parent.postMessage({ type: 'human:call', id: id, op: call.op, args: call.args }, SHELL)
    }
    // The app's origin is opaque, so '*' is the only target there is.
    e.source.postMessage({ type: 'human:port' }, '*', [channel.port2])
  })

  document.body.appendChild(frame)
})()`
}

// The whole outer document: the inner document as a string, then the host that
// puts it in a sandboxed frame.
//
// The inner document's base is its own address: a srcdoc document otherwise
// resolves links against the shell's URL, so `#section` would load the shell
// again inside the frame instead of scrolling.
export function buildOuterDocument({
  source,
  hostScript,
  bridgeScript,
  cspInner = CSP_INNER,
  theme = null,
}) {
  const inner = `<!doctype html>
<meta charset="utf-8">
<base href="about:srcdoc">
<meta http-equiv="Content-Security-Policy" content="${cspInner}">
<script>${REPORT_FAILURE}</script>
<script>${NO_PEER_CONNECTIONS}</script>
<script>${INERT_NAVIGATION}</script>
<script>window.__humanTheme = ${embed(theme)}</script>
<script>${bridgeScript}</script>
${source}`

  // An explicit body: the host script appends to it as it runs, and a document
  // written without one has no body element until the parser reaches content.
  return `<!doctype html>
<html>
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="${CSP_OUTER}">
<style>html,body{margin:0;padding:0;height:100%;overflow:hidden}iframe{display:block;width:100%;height:100%;border:0}</style>
</head>
<body>
<script>window.__humanInner = ${embed(inner)}</script>
<script>${hostScript}</script>
</body>
</html>`
}

const TOAST_SEVERITIES = ['info', 'success', 'warn', 'error']

// The longest text an app puts in front of the viewer in @Human's own chrome.
export const MAX_TEXT = 500

// Text an app shows in @Human's chrome: plain, one value, bounded. Optional
// text may be empty; required text is refused when it is.
function shortText(value, what, optional = false) {
  const text = value === undefined || value === null ? '' : String(value).trim()
  if (!text && !optional) throw new Error(`${what} needs a message`)
  return text.slice(0, MAX_TEXT)
}

// Whether the app may delete records of a module: declared in `deletes`, and
// so one it reads.
// When the viewer is asked before an app changes records, deletes them or
// runs automations. `mode` reads the declared setting and `ask` draws the
// question, resolving to the answer: "never" agrees without asking, "always"
// asks before every call, and "once" — the default — asks on the first call
// and keeps that answer, a refusal included, until `reset`.
export function consentGate(mode, ask) {
  let answer = null
  const gate = () => {
    switch (mode()) {
      case 'never':
        return Promise.resolve(true)
      case 'always':
        return ask()
      default:
        answer ??= ask()
        return answer
    }
  }
  gate.reset = () => {
    answer = null
  }
  return gate
}

export function allowDelete(meta, module) {
  if (!(meta?.deletes || []).includes(module)) {
    return `module "${module}" is not one this app may delete records from`
  }
  return allowModule(meta, module)
}

// Where `navigate` may take the viewer, as the app named it: a page of the
// namespace the app reads, by handle or ID, or the record page of one of its
// modules; a record page always with the record to open.
export function navigationTarget(args = {}) {
  const page = args.page === undefined || args.page === null ? '' : String(args.page).trim()
  const module = String(args.module || '').trim()
  const recordID =
    args.recordID === undefined || args.recordID === null ? '' : String(args.recordID).trim()

  if (page && module) throw new Error('navigate takes a page or a module, not both')
  if (!page && !module)
    throw new Error('navigate needs a page (handle or ID), or a module and a recordID')
  if (module && !recordID)
    throw new Error('navigate to a module opens one of its records; name it with recordID')
  if (recordID && !/^[0-9]+$/.test(recordID)) throw new Error(`"${recordID}" is not a record ID`)

  return { page, module, recordID }
}

// The app-facing shape of a record: `values` keyed by field name, a repeated
// field as an array, a field with nothing in it absent.
//
// From contract 2 a value also takes its field's type: a Bool is `true` or
// `false` and always present — the store keeps false as nothing at all, which
// an app cannot tell from unset — and a Number is a number.
export function reshapeRecord(record, fields = [], version = 1) {
  const values = {}
  const kinds = version >= 2 ? kindsOf(fields) : {}

  for (const { name, value } of record?.values || []) {
    if (value === null || value === undefined || value === '') continue
    const typed = typedValue(kinds[name], value)
    if (typed === undefined) continue
    if (name in values) {
      values[name] = Array.isArray(values[name]) ? [...values[name], typed] : [values[name], typed]
    } else {
      values[name] = typed
    }
  }

  for (const [name, kind] of Object.entries(kinds)) {
    if (kind === 'Bool' && !(name in values)) values[name] = false
  }

  return {
    recordID: record?.recordID,
    values,
    ownedBy: record?.ownedBy,
    createdAt: record?.createdAt,
    updatedAt: record?.updatedAt,
  }
}

function kindsOf(fields) {
  const kinds = {}
  for (const field of fields || []) kinds[field.name] = field.kind
  return kinds
}

function typedValue(kind, value) {
  switch (kind) {
    case 'Bool':
      return value === '1' || value === 'true' || value === true
    case 'Number': {
      const n = Number(value)
      return Number.isFinite(n) ? n : undefined
    }
    default:
      return value
  }
}

// Whether the app may change records in this module: the refusal text, or null.
// Reading is not enough — changing is declared on its own.
export function allowWrite(meta, module) {
  const refusal = allowModule(meta, module)
  if (refusal) return refusal
  if (!(meta?.writes || []).includes(module)) {
    return `module "${module}" is not declared as one this app may change`
  }
  return null
}

// The app's values as the store takes them: one entry per value, a repeated
// field once per item, `true`/`false` as the webapp's own editors write them.
export function toStoreValues(values, fields) {
  const known = new Set((fields || []).map(f => f.name))
  const out = []

  for (const [name, value] of Object.entries(values || {})) {
    if (!known.has(name)) {
      throw new Error(`"${name}" is not a field of this module`)
    }
    for (const one of Array.isArray(value) ? value : [value]) {
      out.push({ name, value: storeValue(one) })
    }
  }

  return out
}

function storeValue(value) {
  if (value === true) return '1'
  if (value === false || value === null || value === undefined) return ''
  return String(value)
}

// Whether the app may touch this module: the refusal text, or null.
export function allowModule(meta, module) {
  if (!module) return 'no module was named'
  if (!(meta?.modules || []).includes(module)) {
    return `module "${module}" is not declared for this app`
  }
  return null
}

function moduleIDFor(ctx, module) {
  const refusal = allowModule(ctx.meta, module)
  if (refusal) throw new Error(refusal)

  const moduleID = ctx.moduleIDs?.[module]
  if (!moduleID) {
    throw new Error(`module "${module}" was not found in namespace "${ctx.meta?.namespace}"`)
  }
  return moduleID
}

// A field as an app needs to read it: what to call it, what it holds, and the
// options it may hold.
export function describeField(field) {
  const out = {
    name: field.name,
    label: field.label || field.name,
    kind: field.kind,
    multi: !!(field.isMulti ?? field.multi),
  }

  // An option carries its wording twice. `text` is what the module calls it and
  // what an author reading the module through the API sees; `label` is the word
  // every other field here uses. They are always the same string.
  const options = field.options?.options
  if (Array.isArray(options)) {
    out.options = options.map(o => {
      const text = o.text || o.value
      return { value: o.value, text, label: text }
    })
  }

  return out
}

// The shell's own operations: what an app asks of @Human around it. Its data
// calls go to the server bridge (remote.js), which answers them as the viewer
// or as a public app's run-as user.
// Operations after which what the rest of the page shows may be stale.
const CHANGES = ['refresh']

// Runs one operation and, once one that changes data has succeeded, tells the
// host, which brings the rest of the page up to date.
export async function dispatch(op, args = {}, ctx) {
  const result = await runOperation(op, args, ctx)
  if (CHANGES.includes(op)) ctx.changed?.()
  return result
}

async function runOperation(op, args = {}, ctx) {
  switch (op) {
    case 'download': {
      const text = String(args.text ?? '')
      if (text.length > MAX_DOWNLOAD) {
        throw new Error(
          `a download is at most ${MAX_DOWNLOAD} characters; this one is ${text.length}`,
        )
      }
      ctx.download(downloadName(args.name), text)
      return true
    }

    case 'refresh':
      return true

    case 'open': {
      const target = linkTarget(args.url, ctx.origin)
      if (!ctx.meta?.links) {
        throw new Error('this app does not allow links; turn on "Allow clickable links" for it')
      }
      return !!(await ctx.openLink(target))
    }

    case 'toast': {
      const severity = TOAST_SEVERITIES.includes(args.severity) ? args.severity : 'info'
      ctx.toast(severity, shortText(args.message, 'a toast'), shortText(args.title, '', true))
      return true
    }

    case 'confirm':
      return !!(await ctx.ask('confirm', {
        message: shortText(args.message, 'a confirmation'),
        title: shortText(args.title, '', true),
        accept: shortText(args.accept, '', true),
        reject: shortText(args.reject, '', true),
      }))

    case 'prompt': {
      const answer = await ctx.ask('prompt', {
        message: shortText(args.message, 'a prompt'),
        title: shortText(args.title, '', true),
        value: args.value === undefined || args.value === null ? '' : String(args.value),
      })
      return answer === null || answer === undefined ? null : String(answer)
    }

    case 'title':
      ctx.setTitle(shortText(args.text, '', true))
      return true

    case 'records.open': {
      if (!args.recordID || !/^[0-9]+$/.test(String(args.recordID))) {
        throw new Error('records.open needs the recordID of the record to open')
      }
      moduleIDFor(ctx, args.module)
      await ctx.openRecord({
        module: args.module,
        recordID: String(args.recordID),
        edit: !!args.edit,
      })
      return true
    }

    case 'chatbot.open':
    case 'chatbot.close': {
      const name = String(args.chatbot || '').trim()
      if (!name) throw new Error(`${op} needs the handle of a chatbot the app declared`)
      if (!(ctx.meta?.chatbots || []).includes(name)) {
        throw new Error(`chatbot "${name}" is not declared for this app`)
      }
      if (op === 'chatbot.open') await ctx.openChatbot(name)
      else ctx.closeChatbot(name)
      return true
    }

    case 'navigate':
      await ctx.navigate(navigationTarget(args))
      return true

    case 'user':
      return ctx.user()

    case 'theme':
      return ctx.theme()

    case 'context':
      return ctx.context ? ctx.context() : {}

    case 'resize':
      ctx.resize(args.height)
      return true

    default:
      throw new Error(`operation "${op}" is not available to an app`)
  }
}

// The one a handle names in the app's own project, among everything it names:
// an automation or chatbot handle is unique within a project, not across them,
// and an app outside any project ('0') reaches only what is outside one too.
export const inOwnProject = (list, handle, projectID) =>
  (list || []).find(
    x => x?.handle === handle && String(x.projectID || '0') === String(projectID || '0'),
  )
