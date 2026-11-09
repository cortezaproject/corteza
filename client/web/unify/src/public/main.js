// A custom application opened by its public link. The page runs in the same
// two frames the app view uses (sections/app/host.js); its data calls go to
// the server bridge, which runs them as the application's run-as user.
import { getThemeVariables, setThemes } from '@planetcrust/human-vue/src/composables/themeVariables'
import { BRIDGE_SCRIPT } from '../sections/app/bridge'
import {
  bridgeVersion,
  buildOuterDocument,
  cspInner,
  hostScriptSource,
  openOutside,
} from '../sections/app/host'
import { dispatchRemote } from '../sections/app/remote'
import { keyFromPath, refusal, translate } from './shell'
import './public.css'

const api = String(window.HumanAPI || '').replace(/\/$/, '')
const openedHash = window.location.hash
const base = `${api}/public/v1/apps/${keyFromPath(window.location.pathname)}`
const root = document.getElementById('public-app')

let strings = {}
const t = (path, params) => translate(strings, path, params)

async function loadStrings() {
  const lang = (navigator.language || 'en').split('-')[0]
  for (const l of [...new Set([lang, 'en'])]) {
    const res = await fetch(`${api}/system/locale/${l}/human-webapp`).catch(() => null)
    if (res?.ok) {
      const body = await res.json()
      return body[l] || body.response?.[l] || {}
    }
  }
  return {}
}

const dark = () => window.matchMedia?.('(prefers-color-scheme: dark)').matches

function themeInfo() {
  const colors = {}
  for (const [name, value] of Object.entries(getThemeVariables(dark() ? 'dark' : 'light'))) {
    if (typeof value === 'string') colors[name] = value
  }
  const vars = {
    '--human-bg': colors['body-bg'],
    '--human-primary': colors.primary,
    '--human-success': colors.success,
    '--human-warning': colors.warning,
    '--human-danger': colors.danger,
  }
  return {
    dark: dark(),
    colors,
    vars: Object.fromEntries(Object.entries(vars).filter(([, v]) => v)),
  }
}

function element(tag, attrs = {}, ...children) {
  const el = document.createElement(tag)
  for (const [k, v] of Object.entries(attrs)) {
    if (k === 'text') el.textContent = v
    else el.setAttribute(k, v)
  }
  el.append(...children)
  return el
}

function notice(text) {
  root.replaceChildren(
    element('p', { class: 'public-notice', 'data-test-id': 'public-notice', text }),
  )
}

function toast(severity, message, title) {
  const el = element(
    'div',
    {
      class: `public-toast public-toast-${severity}`,
      role: 'status',
      'data-test-id': 'public-toast',
    },
    ...(title ? [element('strong', { text: title }), document.createTextNode(' ')] : []),
    message,
  )
  document.body.append(el)
  setTimeout(() => el.remove(), 4000)
}

// One question at a time, drawn by the shell: the sandbox suppresses the
// browser's own dialogs.
let asked = Promise.resolve()

function ask(kind, { message, title, accept, reject, value }) {
  const answer = asked.then(
    () =>
      new Promise(resolve => {
        const input =
          kind === 'prompt'
            ? element('input', { type: 'text', 'data-test-id': 'public-prompt-input' })
            : null
        if (input) input.value = value || ''

        const dialog = element('dialog', { class: 'public-dialog', 'data-test-id': 'public-ask' })
        const done = result => {
          dialog.close()
          dialog.remove()
          resolve(result)
        }
        const cancel = element('button', {
          type: 'button',
          class: 'secondary',
          text: reject || t('app.public.cancel'),
        })
        const ok = element('button', { type: 'button', text: accept || t('app.public.ok') })
        cancel.onclick = () => done(null)
        ok.onclick = () => done(input ? input.value : true)
        dialog.addEventListener('cancel', () => done(null))

        dialog.append(
          ...(title ? [element('h2', { text: title })] : []),
          element('p', { text: message }),
          ...(input ? [input] : []),
          element('div', { class: 'public-dialog-actions' }, cancel, ok),
        )
        document.body.append(dialog)
        dialog.showModal()
        ;(input || ok).focus()
      }),
  )
  asked = answer.catch(() => {})
  return answer
}

function download(name, text) {
  const url = URL.createObjectURL(new Blob([text], { type: 'text/plain' }))
  const link = element('a', { href: url, download: name })
  link.click()
  URL.revokeObjectURL(url)
}

// A link the page opens: another site in a new tab, after the visitor agreed
// unless the app says never to ask; a page of this @Human in a new tab too,
// since none is around the page; a mail or phone number where it is.
async function openLink({ url, kind }, askLinks) {
  if (kind === 'site' && askLinks !== 'never') {
    const agreed = await ask('confirm', {
      title: t('app.link.header'),
      message: t('app.link.message', { name: document.title, url }),
      accept: t('app.link.accept'),
      reject: t('app.link.reject'),
    })
    if (agreed !== true) return false
  }
  openOutside(url, kind !== 'app')
  return true
}

async function call(op, args) {
  const res = await fetch(`${base}/bridge`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ op, args }),
  })
  const body = await res.json().catch(() => ({}))
  if (!res.ok || body.error) throw new Error(refusal(res.status, body, t))
  return body.result
}

async function start() {
  const [loaded, res] = await Promise.all([
    loadStrings(),
    fetch(`${base}/source`).catch(() => null),
  ])
  strings = loaded

  if (!res?.ok) {
    notice(t('app.public.unavailable'))
    return
  }

  const { response: app = {} } = await res.json()
  setThemes(app.themes || [])
  document.title = app.name || document.title
  document.documentElement.classList.toggle('dark', dark())

  const theme = themeInfo()
  for (const [name, value] of Object.entries(theme.vars)) {
    document.documentElement.style.setProperty(name, value)
  }

  const frame = element('iframe', { class: 'public-frame', title: app.name || '' })
  const footer = element('footer', {
    class: 'public-footer',
    'data-test-id': 'public-footer',
    text: t('app.public.poweredBy', { name: app.name || '' }),
  })
  root.replaceChildren(frame, footer)

  const ctx = {
    public: true,
    version: bridgeVersion(app.source || ''),
    meta: {
      modules: app.modules,
      writes: app.writes,
      deletes: app.deletes,
      chatbots: app.chatbots,
      automations: app.automations,
      links: !!app.links,
    },
    call,
    toast,
    ask,
    download,
    origin: window.location.origin,
    openLink: target => openLink(target, app.askLinks),
    setTitle: text => {
      document.title = text || app.name || document.title
    },
    theme: themeInfo,
    // The link's #fragment, as the visitor opened it: the part of a link the
    // browser never sends to the server.
    context: () => ({ public: true, hash: openedHash }),
    resize: () => {},
    user: () => null,
    openChatbot: () => {
      throw new Error('a chatbot cannot be opened on a public page yet')
    },
    closeChatbot: () => {},
  }

  const reply = payload =>
    frame.contentWindow?.postMessage({ type: 'human:result', ...payload }, window.location.origin)

  window.addEventListener('message', async event => {
    if (event.origin !== window.location.origin || event.source !== frame.contentWindow) return
    const data = event.data || {}

    if (data.type === 'human:navigated') {
      notice(t('app.public.navigated'))
      return
    }
    if (data.type === 'human:failed') {
      toast('error', t('app.public.failed', { message: data.message || '' }))
      return
    }
    if (data.type === 'human:link') {
      if (!app.links) return
      dispatchRemote('open', { url: data.url }, ctx).catch(error =>
        toast('error', error?.message || String(error)),
      )
      return
    }
    if (data.type !== 'human:call') return

    try {
      reply({ id: data.id, result: await dispatchRemote(data.op, data.args || {}, ctx) })
    } catch (error) {
      reply({ id: data.id, error: error?.message || String(error) })
    }
  })

  frame.srcdoc = buildOuterDocument({
    source: app.source || '',
    bridgeScript: BRIDGE_SCRIPT,
    hostScript: hostScriptSource({ origin: window.location.origin }),
    cspInner: cspInner(app.origins, { cdnjs: !app.noCdnjs }),
    theme,
  })
}

start()
