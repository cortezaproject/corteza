<template>
  <CNotice v-if="failure" tone="attention" class="m-4" data-test-id="custom-app-failure">
    {{ failure }}
  </CNotice>

  <CDialog
    v-model:visible="asking.visible"
    :title="asking.title || name || $t('app.title')"
    data-test-id="custom-app-ask"
    @hide="answer(null)"
    size="sm"
  >
    <p class="m-0 whitespace-pre-wrap break-words">{{ asking.message }}</p>
    <InputText
      v-if="asking.kind === 'prompt'"
      v-model="asking.value"
      class="w-full mt-3"
      autofocus
      data-test-id="custom-app-prompt-input"
      @keydown.enter="answer(asking.value)"
    />
    <template #footer>
      <Button
        size="small"
        :label="asking.reject || $t('general.label.cancel')"
        severity="secondary"
        text
        data-test-id="custom-app-ask-reject"
        @click="answer(null)"
      />
      <Button
        size="small"
        :label="asking.accept || $t('general.label.ok')"
        data-test-id="custom-app-ask-accept"
        @click="answer(asking.kind === 'prompt' ? asking.value : true)"
      />
    </template>
  </CDialog>

  <iframe
    v-if="outerDocument"
    ref="frameRef"
    :srcdoc="outerDocument"
    :title="name || $t('app.title')"
    class="block w-full border-0"
    :style="{ height: frameHeight }"
  />
</template>

<script setup>
// One custom app's HTML in the two-frame sandbox, with the host end of its
// bridge. Shared by the app view and the compose Custom block; see
// app.intent.md for the boundary it keeps.
import { components, getThemeVariables } from '@planetcrust/human-vue'
import { inject, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useConfirm } from 'primevue/useconfirm'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { mountChatbot } from 'human-webapp-chatbot-widget/mount'
import { BRIDGE_SCRIPT } from '../bridge'
import {
  bridgeVersion,
  buildOuterDocument,
  consentGate,
  cspInner,
  hostScriptSource,
  inOwnProject,
  openOutside,
} from '../host'
import { dispatchRemote } from '../remote'

const { CNotice } = components

const props = defineProps({
  source: { type: String, required: true },
  // What the source declares: namespace, modules, writes, and the IDs they
  // were resolved to when stored, where they were.
  sourceMeta: { type: Object, default: () => ({}) },
  // Named to the viewer when the app asks to change records.
  name: { type: String, default: '' },
  // What `human.context()` answers: where the app is shown.
  context: { type: Object, default: null },
  // Whether `human.resize()` sets the frame height; a host with a height of
  // its own leaves the frame filling it.
  resizable: { type: Boolean, default: true },
})

// `changed`: the app changed data, or asked for the page to catch up.
// `title`: the app named what it shows.
const emit = defineEmits(['navigated', 'changed', 'title'])

const { t } = useI18n()
const $toast = inject('$toast', null)
const route = useRoute()
const confirm = useConfirm()
const router = useRouter()

const $Auth = inject('$Auth')
const $ComposeAPI = inject('$ComposeAPI')
const $SystemAPI = inject('$SystemAPI')

// What the app itself said went wrong, shown over the page it half drew.
const failure = ref('')
const outerDocument = ref('')
// The app fills the content area unless it asks for a height of its own.
const frameHeight = ref('100%')

// What the source declares it may reach, resolved to the IDs the compose
// endpoints take.
const frameMeta = ref({})
const namespaceID = ref('')
// The project the declared namespace belongs to, '0' for a standalone one: an
// automation or chatbot handle is unique within a project, not across them.
const namespaceProjectID = ref('0')
// Whether the project version of the namespace the page reads has switched
// cdnjs off.
const namespaceNoCdnjs = ref(false)
const moduleIDs = ref({})
// Each declared module's name, keyed by handle: what a consent prompt calls it.
const moduleNames = ref({})
// The bridge contract the page was written against.
const version = ref(1)

const frameRef = ref(null)

function themeInfo() {
  const styles = getComputedStyle(document.documentElement)
  const read = name => styles.getPropertyValue(name).trim()
  const dark = document.documentElement.classList.contains('dark')

  // The instance's own palette, under the names it is read by everywhere else:
  // an app told to look the theme up through the API is shown these, and has
  // to get the same ones back here. `surface` is a set of shades rather than a
  // colour, so it is left out of what an app is handed.
  const palette = {}
  for (const [name, value] of Object.entries(getThemeVariables(dark ? 'dark' : 'light'))) {
    if (typeof value === 'string') palette[name] = value
  }

  const colors = {
    ...palette,
    primary: read('--p-primary-color') || palette.primary,
    'body-bg': read('--body-bg') || palette['body-bg'],
    'content-bg': read('--p-content-background'),
    text: read('--p-text-color'),
    'text-muted': read('--p-text-muted-color'),
    border: read('--p-content-border-color'),
  }

  return { dark, colors, vars: themeVars(colors, read) }
}

// Background and foreground pairs for the current mode, as the custom
// properties the bridge sets on the app's root.
function themeVars(colors, read) {
  const pairs = {
    '--human-bg': colors['body-bg'],
    '--human-text': colors.text,
    '--human-text-muted': colors['text-muted'],
    '--human-surface': colors['content-bg'],
    '--human-border': colors.border,
    '--human-primary': colors.primary,
    '--human-on-primary': read('--p-primary-contrast-color'),
    '--human-success': colors.success,
    '--human-warning': colors.warning,
    '--human-danger': colors.danger,
  }
  return Object.fromEntries(Object.entries(pairs).filter(([, v]) => v))
}

function userInfo() {
  const user = $Auth.user || {}
  return {
    userID: user.userID,
    name: user.name || user.username || user.email || '',
    email: user.email || '',
  }
}

// Declared module handles as a viewer reads them, by name where it is known.
const moduleList = (handles = []) => handles.map(h => moduleNames.value[h] || h).join(', ')

// One of @Human's own confirm dialogs, resolving to the viewer's answer;
// dismissing it is a refusal. One at a time, in the order asked, so a second
// question never replaces one still open.
let asked = Promise.resolve()

function confirmed(options) {
  const answer = asked.then(
    () =>
      new Promise(resolve => {
        confirm.require({
          ...options,
          acceptProps: { ...options.acceptProps, size: 'small' },
          rejectProps: {
            label: t('app.consent.reject'),
            severity: 'secondary',
            text: true,
            size: 'small',
            ...options.rejectProps,
          },
          accept: () => resolve(true),
          reject: () => resolve(false),
          onHide: () => resolve(false),
        })
      }),
  )
  asked = answer
  return answer
}

// What the viewer is asked before the app changes records, runs what it
// declared, or deletes, each on its own — a viewer who lets an app edit
// records has agreed neither to it starting workflows nor to it removing
// records — and each as often as the declaration says.
const askToChangeRecords = consentGate(
  () => frameMeta.value.askWrites,
  () =>
    confirmed({
      header: t('app.consent.header'),
      message: t('app.consent.message', {
        name: props.name,
        modules: moduleList(frameMeta.value.writes),
      }),
      icon: 'pi pi-pencil',
      acceptProps: { label: t('app.consent.accept') },
    }),
)

const askToRun = consentGate(
  () => frameMeta.value.askAutomations,
  () =>
    confirmed({
      header: t('app.consent.runHeader'),
      message: t('app.consent.runMessage', {
        name: props.name,
        automations: (frameMeta.value.automations || []).join(', '),
      }),
      icon: 'pi pi-bolt',
      acceptProps: { label: t('app.consent.runAccept') },
    }),
)

const askToDelete = consentGate(
  () => frameMeta.value.askDeletes,
  () =>
    confirmed({
      header: t('app.consent.deleteHeader'),
      message: t('app.consent.deleteMessage', {
        name: props.name,
        modules: moduleList(frameMeta.value.deletes),
      }),
      icon: 'pi pi-trash',
      acceptProps: { label: t('app.consent.deleteAccept'), severity: 'danger' },
    }),
)

// Chatbots the app opened, by handle. Each is @Human's own widget, mounted in
// the shell rather than the sandbox, under the chatbot's own settings — it
// must be enabled and allow this site's origin. They go when the app does.
const chatbots = new Map()

async function openChatbot(handle) {
  if (chatbots.has(handle)) {
    chatbots.get(handle).open()
    return
  }

  const { set = [] } = await $SystemAPI.chatbotList({ handle, limit: 50 }).catch(() => ({}))
  const chatbot = inOwnProject(set, handle, namespaceProjectID.value)
  if (!chatbot?.widgetKey) throw new Error(`there is no chatbot "${handle}" this viewer can open`)
  if (!chatbot.enabled) throw new Error(`chatbot "${handle}" is switched off`)

  const apiOrigin = new URL($SystemAPI.baseURL, window.location.href).origin
  const mounted = await mountChatbot({
    scriptSrc: `${apiOrigin}/chatbot/widget.js`,
    widgetKey: chatbot.widgetKey,
    startOpen: true,
  })
  if (!mounted) {
    throw new Error(
      `chatbot "${handle}" could not start; check that it allows ${window.location.origin}`,
    )
  }
  chatbots.set(handle, mounted)
}

function closeChatbot(handle) {
  chatbots.get(handle)?.close()
}

// A confirm or prompt the app asked for, drawn by @Human: the sandbox
// suppresses the browser's own. One at a time; the answer goes back to the
// call that asked.
const asking = reactive({
  visible: false,
  kind: '',
  title: '',
  message: '',
  value: '',
  accept: '',
  reject: '',
})
let answering = null

function ask(kind, { title, message, value = '', accept = '', reject = '' }) {
  if (answering) return Promise.reject(new Error('another question is already open'))
  Object.assign(asking, { visible: true, kind, title, message, value, accept, reject })
  return new Promise(resolve => {
    answering = resolve
  })
}

function answer(value) {
  if (!answering) return
  const resolve = answering
  answering = null
  asking.visible = false
  resolve(asking.kind === 'confirm' ? value === true : value)
}

const TOASTS = {
  info: (m, title) => $toast?.toastInfo?.(m, title || props.name || undefined),
  success: (m, title) => $toast?.toastSuccess?.(m, title || props.name || undefined),
  warn: (m, title) => $toast?.toastWarning?.(m, title || props.name || undefined),
  error: (m, title) => $toast?.toastDanger?.(m, title || props.name || undefined),
}

// A record in @Human's own record view: over the page, in the namespace's
// record modal, when the app is shown on a page of that namespace; on its own
// page otherwise.
async function openRecord({ module, recordID, edit }) {
  const slug = frameMeta.value.namespace
  const moduleID = moduleIDs.value[module] || (await moduleIDByHandle(module))
  const { set = [] } = moduleID
    ? await $ComposeAPI
        .pageList({ namespaceID: namespaceID.value, moduleID, limit: 1 })
        .catch(() => ({}))
    : {}
  const page = set[0]
  if (!page) throw new Error(`module "${module}" has no record page to open it in`)

  const onNamespacePage = slug && String(route.path || '').startsWith(`/compose/namespace/${slug}/`)
  if (onNamespacePage) {
    const query = { ...route.query, recordID, recordPageID: page.pageID }
    if (edit) query.edit = '1'
    else delete query.edit
    await router.push({ query })
    return
  }

  const path = `/compose/namespace/${slug}/pages/${page.pageID}/records/${recordID}`
  await router.push(edit ? { path, query: { edit: '1' } } : path)
}

// A link the app opens: a page of this @Human in the shell, as `navigate`
// would; another site in a new tab, after the viewer agreed unless the app
// says never to ask; a mail or phone number in the viewer's own app. Whether
// it opened: the viewer may decline.
async function openLink({ url, kind }) {
  if (kind === 'human') {
    const { pathname, search, hash } = new URL(url)
    const base = router.options.history.base || ''
    const path = base && pathname.startsWith(base) ? pathname.slice(base.length) || '/' : pathname
    await router.push(path + search + hash)
    return true
  }

  if (kind === 'site' && frameMeta.value.askLinks !== 'never') {
    const agreed = await confirmed({
      header: t('app.link.header'),
      message: t('app.link.message', { name: props.name || t('app.title'), url }),
      icon: 'pi pi-external-link',
      acceptProps: { label: t('app.link.accept') },
      rejectProps: { label: t('app.link.reject') },
    })
    if (!agreed) return false
  }

  openOutside(url, kind === 'site')
  return true
}

// Tells the app something happened in @Human, through its outer frame.
function notify(event, payload) {
  frameRef.value?.contentWindow?.postMessage(
    { type: 'human:event', event, payload },
    window.location.origin,
  )
}

defineExpose({ notify })

// One data call of the page, answered by the server bridge as the viewer, with
// the declaration as this frame resolved it and the record the page is shown
// on, which an automation it runs gets as its record input.
function call(op, args) {
  const { moduleID, recordID } = props.context || {}
  return $SystemAPI.applicationBridge({
    op,
    args,
    meta: { ...frameMeta.value, namespaceID: namespaceID.value, moduleIDs: moduleIDs.value },
    where: moduleID && recordID ? { moduleID, recordID } : undefined,
  })
}

const ctx = {
  call,
  consent: askToChangeRecords,
  get meta() {
    return frameMeta.value
  },
  get namespaceID() {
    return namespaceID.value
  },
  get moduleIDs() {
    return moduleIDs.value
  },
  get version() {
    return version.value
  },
  user: userInfo,
  theme: themeInfo,
  // A plain copy: what the host hands over is posted to the frame, and a
  // reactive object cannot be cloned across it.
  context: () => JSON.parse(JSON.stringify(props.context || {})),
  navigate,
  consentToRun: askToRun,
  consentToDelete: askToDelete,
  toast: (severity, message, title) => TOASTS[severity](message, title),
  ask,
  setTitle: text => emit('title', text),
  openRecord,
  openLink,
  origin: window.location.origin,
  openChatbot,
  closeChatbot,
  changed: () => emit('changed'),
  // The sandbox blocks a download of its own, so the shell hands the file over.
  download: (name, text) => {
    const url = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' }))
    const link = document.createElement('a')
    link.href = url
    link.download = name
    document.body.appendChild(link)
    link.click()
    link.remove()
    URL.revokeObjectURL(url)
  },
  resize: height => {
    if (!props.resizable) return
    const asked = Number(height)
    frameHeight.value = Number.isFinite(asked) && asked > 0 ? `${Math.floor(asked)}px` : '100%'
  },
}

function reply(payload) {
  frameRef.value?.contentWindow?.postMessage(
    { type: 'human:result', ...payload },
    window.location.origin,
  )
}

async function onMessage(event) {
  if (event.origin !== window.location.origin) return
  if (event.source !== frameRef.value?.contentWindow) return

  const data = event.data || {}

  if (data.type === 'human:navigated') {
    emit('navigated')
    return
  }

  if (data.type === 'human:failed') {
    failure.value = t('app.state.failed', { message: data.message || '' })
    return
  }

  // A link the app's viewer clicked: nothing, unless the app allows links;
  // nobody is waiting on the answer, so a refusal is said over the page.
  if (data.type === 'human:link') {
    if (!frameMeta.value.links) return
    dispatchRemote('open', { url: data.url }, ctx).catch(error =>
      TOASTS.warn(error?.message || String(error)),
    )
    return
  }

  if (data.type !== 'human:call') return

  try {
    reply({ id: data.id, result: await dispatchRemote(data.op, data.args || {}, ctx) })
  } catch (error) {
    reply({ id: data.id, error: error?.message || String(error) })
  }
}

// The IDs a page is stored with, and the fields of each module it declares.
//
// A page stored before the declaration was resolved carries handles only, and
// finding the namespace by slug then needs a search the viewer may not be
// allowed; those pages keep working, the rest ask nothing extra of a viewer.
async function resolveDeclared(meta) {
  if (!meta.namespace && !meta.namespaceID) return

  namespaceID.value = await namespaceIDFor(meta)
  if (!namespaceID.value) return

  for (const handle of meta.modules || []) {
    const module = await moduleFor(handle, meta.moduleIDs?.[handle])
    if (!module) continue

    moduleIDs.value[handle] = module.moduleID
    moduleNames.value[handle] = module.name || handle
  }
}

// The stored ID first, then the slug or handle: a page brought in from another
// instance carries IDs that mean nothing here, while the names it declared
// still point at the same things.
async function namespaceIDFor(meta) {
  if (meta.namespaceID) {
    const stored = await $ComposeAPI
      .namespaceRead({ namespaceID: meta.namespaceID })
      .catch(() => null)
    if (stored) {
      namespaceProjectID.value = String(stored.projectID || '0')
      namespaceNoCdnjs.value = !!stored.noCdnjs
      return stored.namespaceID
    }
  }
  return namespaceIDBySlug(meta.namespace)
}

async function moduleFor(handle, storedID) {
  const read = moduleID =>
    $ComposeAPI.moduleRead({ namespaceID: namespaceID.value, moduleID }).catch(() => null)

  const stored = storedID ? await read(storedID) : null
  if (stored) return stored

  const moduleID = await moduleIDByHandle(handle)
  return moduleID ? read(moduleID) : null
}

async function namespaceIDBySlug(slug) {
  const { set = [] } = await $ComposeAPI.namespaceList({ slug, limit: 1 }).catch(() => ({}))
  namespaceProjectID.value = String(set[0]?.projectID || '0')
  namespaceNoCdnjs.value = !!set[0]?.noCdnjs
  return set[0]?.namespaceID || ''
}

async function moduleIDByHandle(handle) {
  const { set = [] } = await $ComposeAPI
    .moduleList({
      namespaceID: namespaceID.value,
      handle,
      limit: 1,
    })
    .catch(() => ({}))
  return set[0]?.moduleID || ''
}

// Opens a page of the namespace the app reads, in the shell, as the viewer:
// the page itself still asks its own permissions.
async function navigate({ page, module, recordID }) {
  const slug = frameMeta.value.namespace
  if (!namespaceID.value || !slug) {
    throw new Error('this app reads no namespace, so there is no page for it to open')
  }

  const first = async query =>
    (
      await $ComposeAPI
        .pageList({ namespaceID: namespaceID.value, limit: 1, ...query })
        .catch(() => ({}))
    ).set?.[0]

  let target = null
  if (page && /^[0-9]+$/.test(page)) {
    target = await $ComposeAPI
      .pageRead({ namespaceID: namespaceID.value, pageID: page })
      .catch(() => null)
  } else if (page) {
    target = await first({ handle: page })
  } else {
    const moduleID = moduleIDs.value[module] || (await moduleIDByHandle(module))
    target = moduleID ? await first({ moduleID }) : null
  }

  if (!target) throw new Error(`there is no page "${page || module}" in namespace "${slug}"`)

  const recordPage = target.moduleID && target.moduleID !== '0'
  if (recordPage && !recordID)
    throw new Error(`page "${page}" shows one record; name it with recordID`)
  if (!recordPage && recordID) throw new Error(`page "${page}" is not a record page`)

  const path = `/compose/namespace/${slug}/pages/${target.pageID}`
  await router.push(recordID ? `${path}/records/${recordID}` : path)
}

async function build() {
  failure.value = ''
  outerDocument.value = ''
  frameHeight.value = '100%'
  frameMeta.value = props.sourceMeta || {}
  askToChangeRecords.reset()
  askToRun.reset()
  askToDelete.reset()
  namespaceID.value = ''
  namespaceProjectID.value = '0'
  namespaceNoCdnjs.value = false
  moduleIDs.value = {}
  moduleNames.value = {}
  version.value = bridgeVersion(props.source)

  await resolveDeclared(frameMeta.value)

  // A new page reads its modules afresh.
  ctx.modules = null
  outerDocument.value = buildOuterDocument({
    source: props.source,
    bridgeScript: BRIDGE_SCRIPT,
    hostScript: hostScriptSource({ origin: window.location.origin }),
    cspInner: cspInner(frameMeta.value.origins, {
      cdnjs: !frameMeta.value.noCdnjs && !namespaceNoCdnjs.value,
    }),
    theme: themeInfo(),
  })
}

// @Human switching between light and dark is sent on as a 'theme' event.
let themeWatch = null

onMounted(() => {
  window.addEventListener('message', onMessage)
  themeWatch = new MutationObserver(() => notify('theme', themeInfo()))
  themeWatch.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
})

watch(() => [props.source, props.sourceMeta], build, { immediate: true })

onBeforeUnmount(() => {
  themeWatch?.disconnect()
  window.removeEventListener('message', onMessage)
  for (const chatbot of chatbots.values()) chatbot.destroy()
  chatbots.clear()
})
</script>
