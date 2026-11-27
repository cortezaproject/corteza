import { HUES, isHue, resourceKind } from '@planetcrust/human-vue'
import { NoID } from '@planetcrust/human-js'
import { handleTaken, isValidHandle, uniqueHandle } from '../../config/agents'
import { chatbotName, chatbotNameTaken, chatbotSlug } from '../../config/chatbots'
import { listAll } from '@/utils/listAll'

// Flow 3.5, Chatbots: a purpose preset and a brief, the chatbot's name,
// handle and widget, the journey with what each message says and each form
// asks, the agent its conversation steps run and who it runs as, the
// handoff, the widget's look, and applying creates the chatbot.

const BASE = 'project.console.companion.chatbots'

// Step types as the journey offers them, and as @Human stores them.
export const STEP_TYPES = ['static_message', 'form', 'conversation']
export const FIELD_TYPES = ['text', 'email', 'number', 'textarea']

// Purpose presets. Each seeds the journey, the handoff and the session TTL;
// its label, note and default name live under `${BASE}.presets.<key>`, its
// step names under `${BASE}.stepNames`.
export const PRESETS = [
  {
    key: 'answer',
    steps: [['conversation', 'conversation']],
    handoff: true,
    ttl: '2h',
  },
  {
    key: 'qualify',
    steps: [
      ['welcome', 'static_message'],
      ['details', 'form'],
      ['conversation', 'conversation'],
    ],
    handoff: true,
    ttl: '2h',
  },
  {
    key: 'collect',
    steps: [
      ['details', 'form'],
      ['conversation', 'conversation'],
    ],
    handoff: true,
    ttl: '8h',
  },
  {
    key: 'announce',
    steps: [
      ['announcement', 'static_message'],
      ['confirm', 'form'],
    ],
    handoff: false,
    ttl: '24h',
  },
]

export const TTLS = ['1h', '2h', '8h', '24h']
export const ORIGIN_MODES = ['none', 'these', 'any']
export const PALETTES = ['ink', 'inverse', 'contrast']
export const HEADING_SIZES = [14, 16, 18]
export const TEXT_SIZES = [13, 14, 16]
export const POSITIONS = ['bottom-right', 'bottom-left']
const POSITION_KEYS = { 'bottom-right': 'bottomRight', 'bottom-left': 'bottomLeft' }
export const SHAPES = ['circle', 'square']
export const LAUNCHER_SIZES = [48, 56, 64]

// @Human's own chatbot colour, for a project without a colour of its own.
export const DEFAULT_INK = '#09344E'

// How long a Message step stays before the journey moves on.
export const AUTO_ADVANCE_MS = 500

// A TAQ as a chatbot hook names it.
export const AUTOMATION_PREFIX = 'corteza::automation:ng-automation/'

const presetOf = key => PRESETS.find(p => p.key === key) || PRESETS[0]

const hasID = id => !!id && String(id) !== NoID

const folded = text =>
  String(text || '')
    .trim()
    .toLowerCase()

// --- the project's ink and the palettes ------------------------------------------

// The project's colour as a hex: its hue's stroke, else @Human's default.
export const projectInk = project => {
  const color = project?.meta?.color
  return isHue(color) ? HUES[color].stroke : DEFAULT_INK
}

const channels = hex => {
  const h = String(hex || '').replace('#', '')
  const full =
    h.length === 3
      ? h
          .split('')
          .map(c => c + c)
          .join('')
      : h
  return [0, 2, 4].map(i => parseInt(full.slice(i, i + 2), 16) || 0)
}

// `a` moved towards `b` by `weight` (0–1), as a hex.
export const mixHex = (a, b, weight) => {
  const [x, y] = [channels(a), channels(b)]
  return `#${x
    .map((c, i) =>
      Math.round(c + (y[i] - c) * weight)
        .toString(16)
        .padStart(2, '0'),
    )
    .join('')}`
}

// The widget's colours for a palette, given the project's ink.
export const paletteColors = (palette, ink) => {
  if (palette === 'inverse') {
    const deep = mixHex(ink, '#000000', 0.3)
    return {
      header: deep,
      headerText: '#ffffff',
      background: ink,
      text: '#ffffff',
      userBubble: deep,
      agentBubble: mixHex(ink, '#ffffff', 0.15),
      primary: '#ffffff',
      primaryText: ink,
    }
  }
  if (palette === 'contrast') {
    return {
      header: '#000000',
      headerText: '#ffffff',
      background: '#ffffff',
      text: '#000000',
      userBubble: '#000000',
      agentBubble: '#e5e7eb',
      primary: '#000000',
      primaryText: '#ffffff',
    }
  }
  return {
    header: ink,
    headerText: '#ffffff',
    background: '#ffffff',
    text: '#111827',
    userBubble: ink,
    agentBubble: '#f4f4f5',
    primary: ink,
    primaryText: '#ffffff',
  }
}

// --- origins ---------------------------------------------------------------------

// A typed site as the origin the widget is checked against — scheme, host and
// a non-default port — or null when it is not one. A bare domain (one with a
// dot and no scheme) is read as https.
export const parseOrigin = text => {
  const typed = String(text || '').trim()
  const bare =
    !/^[a-z][a-z0-9+.-]*:\/\//i.test(typed) && /^[^/:\s]+\.[^/:\s]+(:\d+)?\/?$/.test(typed)
  const raw = bare ? `https://${typed}` : typed
  if (!/^https?:\/\//i.test(raw)) return null
  let url
  try {
    url = new URL(raw)
  } catch {
    return null
  }
  if (!url.hostname || url.username || url.password) return null
  if ((url.pathname && url.pathname !== '/') || url.search || url.hash) return null
  return url.origin
}

// Typed sites with each valid one written as its origin, once.
export const normaliseOrigins = list => {
  const out = []
  for (const entry of list || []) {
    const value = parseOrigin(entry) || String(entry || '').trim()
    if (value && !out.some(o => folded(o) === folded(value))) out.push(value)
  }
  return out
}

// What the chatbot's allowed origins are, and the typed sites that are not
// origins.
export const originsOf = (mode, list = []) => {
  if (mode === 'any') return { allowed: ['*'], invalid: [] }
  if (mode !== 'these') return { allowed: [], invalid: [] }
  const entries = normaliseOrigins(list)
  return {
    allowed: entries.filter(e => parseOrigin(e)),
    invalid: entries.filter(e => !parseOrigin(e)),
  }
}

// --- the journey -----------------------------------------------------------------

// The type a step named `name` most likely is.
export const guessType = name =>
  /confirm|detail|form|referen/i.test(name)
    ? 'form'
    : /conversation|chat|talk/i.test(name)
      ? 'conversation'
      : 'static_message'

const nextKey = (items, prefix) => {
  const used = items.map(i => Number(String(i.key || '').replace(prefix, '')) || 0)
  return `${prefix}${Math.max(0, ...used) + 1}`
}

// A form field's name, made from its label once: lower case, underscores,
// starting with a letter, and unique within the form.
export const fieldName = (label, fields = []) => {
  const s = folded(label)
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^_+|_+$/g, '')
  const base = !s ? 'field' : /^[a-z]/.test(s) ? s : `field_${s}`
  const taken = new Set(fields.map(f => f.name))
  let name = base
  for (let n = 2; taken.has(name); n++) name = `${base}_${n}`
  return name
}

const stepOf = (key, name, type, submitLabel) => ({
  key,
  name,
  type,
  message: '',
  fields: [],
  submitLabel,
})

// The steps a preset opens with.
export const presetSteps = (t, presetKey) =>
  presetOf(presetKey).steps.map(([nameKey, type], i) =>
    stepOf(
      `s${i + 1}`,
      t(`${BASE}.stepNames.${nameKey}`),
      type,
      t(`${BASE}.journey.submitDefault`),
    ),
  )

const stepsOf = (draft, t) => draft.steps || presetSteps(t, draft.preset)

const editSteps = (draft, t, fn) => ({ steps: fn(stepsOf(draft, t).map(s => ({ ...s }))) })

export const renameStep = (draft, t, i, name) =>
  editSteps(draft, t, steps => steps.map((s, j) => (j === i ? { ...s, name } : s)))

export const retypeStep = (draft, t, i, type) =>
  editSteps(draft, t, steps =>
    steps.map((s, j) => (j === i && STEP_TYPES.includes(type) ? { ...s, type } : s)),
  )

export const removeStep = (draft, t, i) =>
  editSteps(draft, t, steps => steps.filter((_, j) => j !== i))

export const addStep = (draft, t, name) =>
  editSteps(draft, t, steps => [
    ...steps,
    stepOf(nextKey(steps, 's'), name, guessType(name), t(`${BASE}.journey.submitDefault`)),
  ])

export const setMessage = (draft, t, i, message) =>
  editSteps(draft, t, steps => steps.map((s, j) => (j === i ? { ...s, message } : s)))

export const setSubmitLabel = (draft, t, i, submitLabel) =>
  editSteps(draft, t, steps => steps.map((s, j) => (j === i ? { ...s, submitLabel } : s)))

export const addField = (draft, t, i, label) =>
  editSteps(draft, t, steps =>
    steps.map((s, j) =>
      j === i
        ? {
            ...s,
            fields: [
              ...s.fields,
              {
                key: nextKey(s.fields, 'f'),
                name: fieldName(label, s.fields),
                label,
                type: 'text',
                required: false,
              },
            ],
          }
        : s,
    ),
  )

export const patchField = (draft, t, i, k, patch) =>
  editSteps(draft, t, steps =>
    steps.map((s, j) =>
      j === i ? { ...s, fields: s.fields.map((f, n) => (n === k ? { ...f, ...patch } : f)) } : s,
    ),
  )

export const removeField = (draft, t, i, k) =>
  editSteps(draft, t, steps =>
    steps.map((s, j) => (j === i ? { ...s, fields: s.fields.filter((_, n) => n !== k) } : s)),
  )

// What keeps a step from being created: `name`, `message`, `fields` or
// `fieldLabel`; empty when nothing does.
export const stepProblem = step => {
  if (!String(step.name || '').trim()) return 'name'
  if (step.type === 'static_message' && !String(step.message || '').trim()) return 'message'
  if (step.type === 'form' && !step.fields.length) return 'fields'
  if (step.type === 'form' && step.fields.some(f => !String(f.label || '').trim()))
    return 'fieldLabel'
  return ''
}

// The journey's first problem as { problem, n } (n counts from 1), `empty`
// for no steps, or null.
export const journeyProblem = steps => {
  if (!steps.length) return { problem: 'empty', n: 0 }
  const i = steps.findIndex(s => stepProblem(s))
  return i < 0 ? null : { problem: stepProblem(steps[i]), n: i + 1 }
}

const escapeHtml = text =>
  String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')

// A message's plain text as the rich text a Message step holds: a paragraph
// per blank-line-separated block, line breaks kept.
export const messageHtml = text =>
  String(text || '')
    .trim()
    .split(/\n\s*\n/)
    .map(p => p.trim())
    .filter(Boolean)
    .map(p => `<p>${escapeHtml(p).replace(/\n/g, '<br>')}</p>`)
    .join('')

// --- the draft -------------------------------------------------------------------

// Choices a draft carries from one opening to the next. `undefined` follows
// the preset (or, for name, handle, title and agent, what they are derived
// from); runs-as has no default and stays empty until someone is picked.
const CHOICES = [
  'preset',
  'brief',
  'name',
  'handle',
  'enabled',
  'ttl',
  'origins',
  'originList',
  'steps',
  'agentID',
  'runAs',
  'runAsName',
  'placeholder',
  'before',
  'after',
  'handoff',
  'onRequested',
  'onAccepted',
  'title',
  'palette',
  'heading',
  'textSize',
  'position',
  'shape',
  'size',
  'startOpen',
]

const DEFAULTS = {
  preset: 'answer',
  brief: '',
  enabled: true,
  origins: 'none',
  originList: [],
  placeholder: '',
  palette: 'ink',
  heading: 16,
  textSize: 14,
  position: 'bottom-right',
  shape: 'circle',
  size: 56,
  startOpen: false,
}

const TAQ_CHOICES = ['before', 'after', 'onRequested', 'onAccepted']

// Handles of the platform roles a runs-as account should never hold, besides
// the bypass roles.
export const ADMIN_ROLE_HANDLES = ['super-admin', 'admin']

// Whether a role makes its members administrators of the whole instance.
export const isAdminRole = role =>
  !hasID(role?.projectID) && (!!role?.isBypass || ADMIN_ROLE_HANDLES.includes(role?.handle))

// The live data a draft is offered from, as the flow reads it. `admins` are
// the IDs of the people holding an administrator role.
export const liveOf = ({
  chatbots = [],
  agents = [],
  taqs = [],
  admins = [],
  ink = DEFAULT_INK,
}) => ({
  chatbots: chatbots.map(c => ({
    chatbotID: String(c.chatbotID),
    handle: c.handle || '',
    name: chatbotName(c),
  })),
  agents: agents.map(a => ({
    id: String(a.agentID),
    name: String(a.meta?.short || a.handle || a.agentID).trim(),
  })),
  taqs: taqs.map(a => ({
    id: String(a.automationID),
    name: String(a.meta?.short || a.handle || a.automationID),
  })),
  admins: [...new Set(admins.map(String))],
  ink,
})

// The draft as it opens: earlier choices kept where the live data still
// allows them; an agent or a TAQ that is gone forgotten.
export const seedDraft = (live, previous = {}) => {
  const data = liveOf(live)
  const kept = Object.fromEntries(CHOICES.filter(k => k in previous).map(k => [k, previous[k]]))
  const draft = { ...DEFAULTS, ...kept, ...data }
  if (draft.agentID && !data.agents.some(a => a.id === draft.agentID)) draft.agentID = undefined
  for (const k of TAQ_CHOICES)
    if (draft[k] && !data.taqs.some(a => a.id === draft[k])) draft[k] = undefined
  return draft
}

// --- reading the draft ------------------------------------------------------------

// Every value the steps, the review and the apply read, resolved once.
export const resolve = (draft, t) => {
  const preset = presetOf(draft.preset)
  const defaultName = t(`${BASE}.presets.${preset.key}.name`)
  const rawName = draft.name !== undefined ? String(draft.name) : defaultName
  const name = rawName.trim()
  const handleExplicit = draft.handle !== undefined
  const handle = handleExplicit
    ? String(draft.handle).trim()
    : uniqueHandle(chatbotSlug(name), draft.chatbots || [])
  const origins = ORIGIN_MODES.includes(draft.origins) ? draft.origins : 'none'
  const originList = normaliseOrigins(draft.originList)
  const { allowed, invalid } = originsOf(origins, originList)
  const steps = stepsOf(draft, t)
  const agents = draft.agents || []
  const taqs = draft.taqs || []
  const taq = id => (id ? taqs.find(a => a.id === id) || null : null)
  const agent =
    draft.agentID !== undefined
      ? agents.find(a => a.id === draft.agentID) || null
      : agents[0] || null
  const runAs = String(draft.runAs || '')
  const runAsName = String(draft.runAsName || runAs)
  const title = draft.title !== undefined ? String(draft.title).trim() : ''
  return {
    preset: preset.key,
    brief: String(draft.brief || ''),
    name,
    rawName,
    defaultName,
    handle,
    handleExplicit,
    enabled: draft.enabled !== false,
    ttl: TTLS.includes(draft.ttl) ? draft.ttl : preset.ttl,
    origins,
    originList,
    allowedOrigins: allowed,
    invalidOrigins: invalid,
    steps,
    hasConversation: steps.some(s => s.type === 'conversation'),
    agent,
    runAs,
    runAsName,
    runAsAdmin: !!runAs && (draft.admins || []).includes(runAs),
    placeholder: String(draft.placeholder || '').trim(),
    before: taq(draft.before),
    after: taq(draft.after),
    handoff: draft.handoff !== undefined ? !!draft.handoff : preset.handoff,
    onRequested: taq(draft.onRequested),
    onAccepted: taq(draft.onAccepted),
    title: title || name,
    titleFollows: draft.title === undefined,
    palette: PALETTES.includes(draft.palette) ? draft.palette : 'ink',
    ink: draft.ink || DEFAULT_INK,
    heading: draft.heading || DEFAULTS.heading,
    textSize: draft.textSize || DEFAULTS.textSize,
    position: POSITIONS.includes(draft.position) ? draft.position : DEFAULTS.position,
    shape: SHAPES.includes(draft.shape) ? draft.shape : DEFAULTS.shape,
    size: draft.size || DEFAULTS.size,
    startOpen: !!draft.startOpen,
  }
}

// Why the handle cannot be used: `required`, `invalid` or `taken`; empty
// when it can.
export const handleProblem = (r, chatbots = []) => {
  if (!r.handle) return 'required'
  if (!isValidHandle(r.handle)) return 'invalid'
  if (r.handleExplicit && handleTaken(r.handle, chatbots)) return 'taken'
  return ''
}

// Why the allowed origins cannot be used: `empty` or `invalid`; empty when
// they can.
export const originsProblem = r => {
  if (r.origins !== 'these') return ''
  if (r.invalidOrigins.length) return 'invalid'
  if (!r.allowedOrigins.length) return 'empty'
  return ''
}

// What keeps the conversation steps from being created: `noAgents`, `agent`
// or `runAs`; empty when nothing does, or when there are none.
export const conversationProblem = (r, agents = []) => {
  if (!r.hasConversation) return ''
  if (!agents.length) return 'noAgents'
  if (!r.agent) return 'agent'
  if (!r.runAs) return 'runAs'
  return ''
}

// The name and handle the chatbot is created with: a name a chatbot of the
// project already has gets " 2" (or the next free number), and a handle
// that follows the name follows it there.
export const finalIdentity = (r, chatbots = []) => {
  let name = r.name
  for (let n = 2; chatbotNameTaken(name, chatbots); n++) name = `${r.name} ${n}`
  const handle = r.handleExplicit ? r.handle : uniqueHandle(chatbotSlug(name), chatbots)
  return { name, handle }
}

const hook = taq => ({ automation: taq ? `${AUTOMATION_PREFIX}${taq.id}` : '', async: false })

const noHooks = () => ({ before: hook(null), after: hook(null) })

// One journey step as the chatbot stores it; ids run step_1, step_2… in order.
export const scenarioOf = (r, step, i) => {
  const base = { id: `step_${i + 1}`, name: String(step.name).trim(), type: step.type }
  if (step.type === 'static_message')
    return {
      ...base,
      config: { message: messageHtml(step.message), autoAdvanceMs: AUTO_ADVANCE_MS },
      automation: noHooks(),
    }
  if (step.type === 'form')
    return {
      ...base,
      config: {
        fields: step.fields.map(f => ({
          name: f.name,
          label: String(f.label).trim(),
          type: FIELD_TYPES.includes(f.type) ? f.type : 'text',
          required: !!f.required,
        })),
        submitLabel: String(step.submitLabel || '').trim(),
      },
      automation: noHooks(),
    }
  return {
    ...base,
    agentID: r.agent ? r.agent.id : '',
    runAs: r.runAs,
    config: { placeholder: r.placeholder },
    automation: { before: hook(r.before), after: hook(r.after) },
  }
}

const px = n => `${n}px`

// The chatbot as it is created.
export const chatbotPayload = (r, { projectID, name, handle }) => ({
  projectID: String(projectID),
  name,
  handle,
  enabled: r.enabled,
  sessionTTL: r.ttl,
  allowedOrigins: [...r.allowedOrigins],
  handoff: {
    enabled: r.handoff,
    automation: {
      onRequested: hook(r.handoff ? r.onRequested : null),
      onAccepted: hook(r.handoff ? r.onAccepted : null),
    },
  },
  styling: {
    fontSizes: { heading: px(r.heading), base: px(r.textSize), small: '12px' },
    colors: paletteColors(r.palette, r.ink),
    launcher: {
      iconVisible: true,
      label: r.titleFollows ? name : r.title,
      size: px(r.size),
      shape: r.shape,
      position: r.position,
      startOpen: r.startOpen,
    },
  },
  scenarios: r.steps.map((s, i) => scenarioOf(r, s, i)),
})

// What applying will leave in the banner.
export const resultNote = (t, draft) => {
  const r = resolve(draft, t)
  const { name } = finalIdentity(r, draft.chatbots || [])
  const n = r.steps.length
  return [
    t(`${BASE}.result.created`, { name }),
    t(`${BASE}.result.steps`, { count: n }, n),
    t(`${BASE}.result.${r.enabled ? 'enabled' : 'disabled'}`),
    t(`${BASE}.result.${r.handoff ? 'handoff' : 'noHandoff'}`),
  ].join(' · ')
}

// --- edits -----------------------------------------------------------------------

// A preset picked: everything it seeds goes back to following it.
export const pickPreset = key => ({
  preset: presetOf(key).key,
  name: undefined,
  steps: undefined,
  ttl: undefined,
  handoff: undefined,
})

// The draft after a failed apply: the handle it tried is remembered, so a
// retry finds a chatbot the server made without answering, rather than
// making a second.
export const rebaseDraft = (draft, t, result) => {
  if (result?.failed?.type !== 'chatbot') return draft
  const { handle } = finalIdentity(resolve(draft, t), draft.chatbots || [])
  return { ...draft, tried: [...new Set([...(draft.tried || []), handle])] }
}

// --- steps -----------------------------------------------------------------------

export const STEPS = [
  'purpose',
  'identity',
  'journey',
  'conversation',
  'handoff',
  'styling',
  'review',
]

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

const stepCount = (t, n) => t(`${BASE}.stepCount`, { count: n }, n)

const select = (t, key, label, value, options, hint) => ({
  key,
  type: 'select',
  label: t(`${BASE}.${label}.label`),
  value,
  options,
  hint,
})

const purposeStep = (t, draft, r, set) => ({
  kind: 'prompt',
  props: {
    value: draft.brief || '',
    label: t(`${BASE}.prompt.label`),
    placeholder: t(`${BASE}.prompt.placeholder`),
    cardsLabel: t(`${BASE}.prompt.presets`),
    cards: PRESETS.map(p => ({
      key: p.key,
      label: t(`${BASE}.presets.${p.key}.label`),
      note: t(`${BASE}.presets.${p.key}.note`),
      tag: stepCount(t, p.steps.length),
      on: p.key === r.preset,
    })),
  },
  on: {
    input: value => set({ brief: value }),
    pick: key => set(pickPreset(key)),
  },
})

const identityStep = (t, draft, r, set) => {
  const problem = handleProblem(r, draft.chatbots)
  const nameMissing = !r.name
  const origins = originsProblem(r)
  const I = `${BASE}.identity`
  const originError =
    origins === 'invalid'
      ? t(`${I}.originList.invalid`, { list: r.invalidOrigins.join(', ') })
      : origins === 'empty'
        ? t(`${I}.originList.empty`)
        : ''
  const fields = [
    {
      key: 'name',
      type: 'text',
      label: t(`${I}.name.label`),
      value: r.rawName,
      placeholder: t(`${I}.name.placeholder`),
      hint: t(`${I}.name.hint`),
      error: nameMissing ? t(`${I}.nameRequired`) : '',
    },
    {
      key: 'handle',
      type: 'text',
      label: t(`${I}.handle.label`),
      value: r.handle,
      placeholder: t(`${I}.handle.placeholder`),
      hint: t(`${I}.handle.hint`),
      error: problem ? t(`${I}.handle.${problem}`) : '',
    },
    select(
      t,
      'enabled',
      'identity.enabled',
      r.enabled,
      [true, false].map(value => ({
        value,
        label: t(`${I}.enabled.${value ? 'on' : 'off'}`),
      })),
      t(`${I}.enabled.hint`),
    ),
    select(
      t,
      'ttl',
      'identity.ttl',
      r.ttl,
      TTLS.map(value => ({ value, label: value })),
      t(`${I}.ttl.hint`),
    ),
    select(
      t,
      'origins',
      'identity.origins',
      r.origins,
      ORIGIN_MODES.map(value => ({ value, label: t(`${I}.origins.${value}`) })),
      t(`${I}.origins.hint`),
    ),
  ]
  if (r.origins === 'these')
    fields.push({
      key: 'originList',
      type: 'tags',
      wide: true,
      label: t(`${I}.originList.label`),
      value: r.originList,
      placeholder: t(`${I}.originList.placeholder`),
      hint: t(`${I}.originList.hint`),
      error: originError,
    })
  return {
    kind: 'fields',
    gate: nameMissing || !!problem || !!origins,
    gateNote: nameMissing
      ? t(`${I}.nameRequired`)
      : problem
        ? t(`${I}.handle.${problem}`)
        : originError,
    props: { fields },
    on: {
      change: (key, value) =>
        set({ [key]: key === 'originList' ? normaliseOrigins(value) : value }),
    },
  }
}

const TYPE_ICONS = {
  static_message: 'pi pi-comment',
  form: 'pi pi-list',
  conversation: 'pi pi-comments',
}

const journeyStep = (t, draft, r, set) => {
  const J = `${BASE}.journey`
  const first = journeyProblem(r.steps)
  const problemText = p => t(`${J}.problems.${p.problem}`, { n: p.n })
  return {
    kind: 'journey',
    gate: !!first,
    gateNote: first ? problemText(first) : '',
    props: {
      note: t(`${J}.note`),
      rows: r.steps.map((s, i) => {
        const p = stepProblem(s)
        return {
          key: s.key,
          tag: t(`${J}.tag`, { n: i + 1 }),
          name: s.name,
          type: s.type,
          message: s.message,
          fields: s.fields,
          submitLabel: s.submitLabel,
          error: p ? problemText({ problem: p, n: i + 1 }) : '',
        }
      }),
      types: STEP_TYPES.map(value => ({
        value,
        label: t(`${J}.types.${value}`),
        icon: TYPE_ICONS[value],
      })),
      fieldTypes: FIELD_TYPES.map(value => ({ value, label: t(`${J}.fieldTypes.${value}`) })),
      add: { placeholder: t(`${J}.addPlaceholder`), label: t(`${J}.add`) },
      labels: {
        name: t(`${J}.name`),
        type: t(`${J}.type`),
        remove: t(`${J}.remove`),
        message: t(`${J}.message.label`),
        messagePlaceholder: t(`${J}.message.placeholder`),
        fields: t(`${J}.fields.label`),
        noFields: t(`${J}.fields.none`),
        fieldLabel: t(`${J}.fields.fieldLabel`),
        fieldType: t(`${J}.fields.fieldType`),
        required: t(`${J}.fields.required`),
        removeField: t(`${J}.fields.remove`),
        addField: t(`${J}.fields.add`),
        addFieldPlaceholder: t(`${J}.fields.addPlaceholder`),
        submit: t(`${J}.submit.label`),
        submitPlaceholder: t(`${J}.submitDefault`),
        conversation: t(`${J}.conversationNote`),
      },
    },
    on: {
      name: (i, value) => set(renameStep(draft, t, i, value)),
      type: (i, value) => set(retypeStep(draft, t, i, value)),
      remove: i => set(removeStep(draft, t, i)),
      add: name => set(addStep(draft, t, name)),
      message: (i, value) => set(setMessage(draft, t, i, value)),
      submit: (i, value) => set(setSubmitLabel(draft, t, i, value)),
      addField: (i, label) => set(addField(draft, t, i, label)),
      field: (i, k, patch) => set(patchField(draft, t, i, k, patch)),
      removeField: (i, k) => set(removeField(draft, t, i, k)),
    },
  }
}

// The TAQ selects' "None"; an empty value would read as no choice at all.
const NO_TAQ = 'none'

const taqOptions = (t, taqs) => [
  { value: NO_TAQ, label: t(`${BASE}.taqs.none`) },
  ...taqs.map(a => ({ value: a.id, label: a.name })),
]

const taqHint = (t, taqs, key) => (taqs.length ? t(key) : t(`${BASE}.taqs.empty`))

const taqChange = (key, value) => ({ [key]: value === NO_TAQ ? '' : value || '' })

// What a runs-as account holding an administrator role exposes, and what to
// pick instead; null when it holds none.
export const runAsWarning = (t, r) =>
  r.hasConversation && r.runAsAdmin
    ? {
        text: t(`${BASE}.conversation.adminWarning.text`, { name: r.runAsName }),
        note: t(`${BASE}.conversation.adminWarning.note`),
      }
    : null

const conversationStep = (t, draft, r, set) => {
  const C = `${BASE}.conversation`
  if (!r.hasConversation)
    return { kind: 'fields', blurb: t(`${C}.noneBlurb`), props: { fields: [] }, on: {} }
  const agents = draft.agents || []
  const taqs = draft.taqs || []
  const problem = conversationProblem(r, agents)
  return {
    kind: 'fields',
    gate: !!problem,
    gateNote: problem ? t(`${C}.problems.${problem}`) : '',
    props: {
      fields: [
        {
          key: 'agentID',
          type: 'select',
          label: t(`${C}.agent.label`),
          value: r.agent ? r.agent.id : '',
          options: agents.map(a => ({ value: a.id, label: a.name })),
          placeholder: agents.length ? t(`${C}.agent.placeholder`) : t(`${C}.agent.none`),
          hint: t(`${C}.agent.hint`),
        },
        {
          key: 'runAs',
          type: 'user',
          label: t(`${C}.runAs.label`),
          value: r.runAs,
          placeholder: t(`${C}.runAs.placeholder`),
          hint: t(`${C}.runAs.hint`),
          error: problem === 'runAs' ? t(`${C}.problems.runAs`) : '',
        },
        {
          key: 'placeholder',
          type: 'text',
          label: t(`${C}.placeholder.label`),
          value: draft.placeholder || '',
          placeholder: t(`${C}.placeholder.placeholder`),
          hint: t(`${C}.placeholder.hint`),
        },
        select(
          t,
          'before',
          'conversation.before',
          r.before ? r.before.id : NO_TAQ,
          taqOptions(t, taqs),
          taqHint(t, taqs, `${C}.before.hint`),
        ),
        select(
          t,
          'after',
          'conversation.after',
          r.after ? r.after.id : NO_TAQ,
          taqOptions(t, taqs),
          taqHint(t, taqs, `${C}.after.hint`),
        ),
      ],
      notes: agents.length ? [] : [t(`${C}.noAgents`)],
      warning: runAsWarning(t, r),
    },
    on: {
      change: (key, value, label) => {
        if (key === 'runAs')
          return set({ runAs: value || '', runAsName: value ? label || value : '' })
        if (key === 'before' || key === 'after') return set(taqChange(key, value))
        set({ [key]: value })
      },
    },
  }
}

const handoffStep = (t, draft, r, set) => {
  const H = `${BASE}.handoff`
  const taqs = draft.taqs || []
  const fields = [
    select(
      t,
      'handoff',
      'handoff.enabled',
      r.handoff,
      [true, false].map(value => ({ value, label: t(`${H}.enabled.${value ? 'on' : 'off'}`) })),
      t(`${H}.enabled.hint`),
    ),
  ]
  if (r.handoff)
    fields.push(
      select(
        t,
        'onRequested',
        'handoff.onRequested',
        r.onRequested ? r.onRequested.id : NO_TAQ,
        taqOptions(t, taqs),
        taqHint(t, taqs, `${H}.onRequested.hint`),
      ),
      select(
        t,
        'onAccepted',
        'handoff.onAccepted',
        r.onAccepted ? r.onAccepted.id : NO_TAQ,
        taqOptions(t, taqs),
        taqHint(t, taqs, `${H}.onAccepted.hint`),
      ),
    )
  return {
    kind: 'fields',
    props: { fields, notes: [t(`${H}.inbox`)] },
    on: {
      change: (key, value) =>
        set(
          key === 'onRequested' || key === 'onAccepted' ? taqChange(key, value) : { [key]: value },
        ),
    },
  }
}

const stylingStep = (t, draft, r, set) => {
  const S = `${BASE}.styling`
  const sizes = values => values.map(value => ({ value, label: t(`${S}.px`, { n: value }) }))
  return {
    kind: 'fields',
    props: {
      fields: [
        {
          key: 'title',
          type: 'text',
          label: t(`${S}.title.label`),
          value: r.titleFollows ? r.name : draft.title,
          placeholder: t(`${S}.title.placeholder`),
          hint: t(`${S}.title.hint`),
        },
        select(
          t,
          'palette',
          'styling.palette',
          r.palette,
          PALETTES.map(value => ({ value, label: t(`${S}.palette.${value}`) })),
          t(`${S}.palette.hint`),
        ),
        select(
          t,
          'heading',
          'styling.heading',
          r.heading,
          sizes(HEADING_SIZES),
          t(`${S}.heading.hint`),
        ),
        select(
          t,
          'textSize',
          'styling.textSize',
          r.textSize,
          sizes(TEXT_SIZES),
          t(`${S}.textSize.hint`),
        ),
        select(
          t,
          'position',
          'styling.position',
          r.position,
          POSITIONS.map(value => ({ value, label: t(`${S}.position.${POSITION_KEYS[value]}`) })),
          t(`${S}.position.hint`),
        ),
        select(
          t,
          'shape',
          'styling.shape',
          r.shape,
          SHAPES.map(value => ({ value, label: t(`${S}.shape.${value}`) })),
          t(`${S}.shape.hint`),
        ),
        select(t, 'size', 'styling.size', r.size, sizes(LAUNCHER_SIZES), t(`${S}.size.hint`)),
        select(
          t,
          'startOpen',
          'styling.startOpen',
          r.startOpen,
          [false, true].map(value => ({
            value,
            label: t(`${S}.startOpen.${value ? 'open' : 'closed'}`),
          })),
          t(`${S}.startOpen.hint`),
        ),
      ],
    },
    on: {
      change: (key, value) => set({ [key]: value }),
    },
  }
}

const stepSummary = (t, s) => {
  const R = `${BASE}.review.values`
  const type = t(`${BASE}.journey.types.${s.type}`)
  let detail = type
  if (s.type === 'static_message') {
    const text = String(s.message || '')
      .trim()
      .replace(/\s+/g, ' ')
    detail = `${type}: “${text.length > 60 ? `${text.slice(0, 59)}…` : text}”`
  } else if (s.type === 'form') {
    const labels = s.fields.map(f => String(f.label).trim()).join(', ')
    detail = t(`${R}.form`, {
      fields: labels || t(`${R}.noFields`),
      submit: String(s.submitLabel || '').trim() || t(`${R}.noSubmit`),
    })
  }
  return `${String(s.name).trim()} (${detail})`
}

export const reviewRows = (t, draft, r) => {
  const { name, handle } = finalIdentity(r, draft.chatbots || [])
  const R = `${BASE}.review`
  const value = key => t(`${R}.values.${key}`)
  const taqName = taq => (taq ? taq.name : value('none'))
  const warning = runAsWarning(t, r)
  const origins =
    r.origins === 'these'
      ? t(`${R}.values.originsThese`, { list: r.allowedOrigins.join(', ') })
      : value(`origins.${r.origins}`)
  return [
    {
      key: 'purpose',
      label: t(`${R}.purpose`),
      value: [t(`${BASE}.presets.${r.preset}.label`), r.brief.trim()].filter(Boolean).join(' · '),
      step: 1,
    },
    {
      key: 'identity',
      label: t(`${R}.identity`),
      value: [name, handle, value(r.enabled ? 'enabled' : 'disabled')].join(' · '),
      step: 2,
    },
    {
      key: 'widget',
      label: t(`${R}.widget`),
      value: [t(`${R}.values.session`, { ttl: r.ttl }), origins].join(' · '),
      step: 2,
    },
    {
      key: 'journey',
      label: t(`${R}.journey`),
      value: r.steps.length
        ? r.steps.map((s, i) => `${i + 1}. ${stepSummary(t, s)}`).join(' → ')
        : value('noSteps'),
      step: 3,
    },
    {
      key: 'conversation',
      label: t(`${R}.conversation`),
      value: r.hasConversation
        ? [
            r.agent ? r.agent.name : value('noAgent'),
            t(`${R}.values.runsAs`, { name: r.runAsName || value('nobody') }),
            r.placeholder ? `“${r.placeholder}”` : value('noPlaceholder'),
            t(`${R}.values.before`, { name: taqName(r.before) }),
            t(`${R}.values.after`, { name: taqName(r.after) }),
          ].join(' · ')
        : value('noConversation'),
      step: 4,
    },
    ...(warning
      ? [
          {
            key: 'runAsAdmin',
            label: t(`${R}.visitorAccess`),
            value: `${warning.text} ${warning.note}`,
            step: 4,
            warn: true,
          },
        ]
      : []),
    {
      key: 'handoff',
      label: t(`${R}.handoff`),
      value: r.handoff
        ? [
            value('handoffOn'),
            t(`${R}.values.requested`, { name: taqName(r.onRequested) }),
            t(`${R}.values.accepted`, { name: taqName(r.onAccepted) }),
          ].join(' · ')
        : value('noHandoff'),
      step: 5,
    },
    {
      key: 'styling',
      label: t(`${R}.styling`),
      value: [
        r.titleFollows ? name : r.title,
        t(`${BASE}.styling.palette.${r.palette}`).toLowerCase(),
        t(`${R}.values.sizes`, { heading: r.heading, text: r.textSize }),
        t(`${R}.values.launcher`, {
          shape: t(`${BASE}.styling.shape.${r.shape}`).toLowerCase(),
          size: r.size,
          position: t(`${BASE}.styling.position.${POSITION_KEYS[r.position]}`).toLowerCase(),
        }),
        value(r.startOpen ? 'startsOpen' : 'startsClosed'),
      ].join(' · '),
      step: 6,
    },
  ]
}

// One step as the shell renders it. `ctx` carries the draft, `set` to
// change it and `t`.
export const buildStep = (n, { draft, set, t }) => {
  const step = STEPS[n - 1] || 'review'
  const text = key => t(`${BASE}.steps.${step}.${key}`)
  const base = { title: text('title'), blurb: text('blurb'), why: why(t, step), gate: false }
  const r = resolve(draft, t)
  const builders = {
    purpose: purposeStep,
    identity: identityStep,
    journey: journeyStep,
    conversation: conversationStep,
    handoff: handoffStep,
    styling: stylingStep,
  }
  if (builders[step]) return { ...base, ...builders[step](t, draft, r, set) }
  return {
    ...base,
    kind: 'review',
    props: {
      rows: reviewRows(t, draft, r),
      empties: ['noSteps', 'noConversation', 'noHandoff'].map(k => t(`${BASE}.review.values.${k}`)),
    },
    on: {},
  }
}

// A chatbot an earlier attempt made without answering: one holding a handle
// that attempt tried, that the draft did not know of when it opened.
const madeByAttempt = async (systemAPI, projectID, draft) => {
  const known = new Set((draft.chatbots || []).map(c => c.chatbotID))
  for (const handle of draft.tried || []) {
    const { set = [] } = (await systemAPI.chatbotList({ projectID, handle, limit: 5 })) || {}
    const found = (set || []).find(
      c => folded(c.handle) === folded(handle) && !known.has(String(c.chatbotID)),
    )
    if (found) return found
  }
  return null
}

// The IDs of the people holding an administrator role; none when the roles
// or their members cannot be read.
export const adminsOf = async systemAPI => {
  try {
    const { set = [] } = (await listAll(systemAPI, 'roleList', { limit: 1000 })) || {}
    const roles = (set || []).filter(isAdminRole)
    const members = await Promise.all(
      roles.map(r =>
        systemAPI
          .roleMemberList({ roleID: String(r.roleID) })
          .then(ids => (Array.isArray(ids) ? ids.map(String) : []))
          .catch(() => []),
      ),
    )
    return [...new Set(members.flat())]
  } catch {
    return []
  }
}

// Apply steps for the shell to run: the chatbot, created — or, on a retry
// after an attempt that got no answer, the chatbot that attempt made brought
// up to date.
export const applySteps = (draft, { project, systemAPI, t }) => {
  const r = resolve(draft, t)
  const projectID = String(project.projectID)
  const identity = finalIdentity(r, draft.chatbots || [])
  return [
    {
      type: 'chatbot',
      key: 'chatbot',
      label: t(`${BASE}.apply.chatbot`, { name: identity.name }),
      run: async () => {
        const payload = chatbotPayload(r, { projectID, ...identity })
        const earlier = draft.tried?.length
          ? await madeByAttempt(systemAPI, projectID, draft)
          : null
        if (earlier)
          return systemAPI.chatbotUpdate({ ...payload, chatbotID: String(earlier.chatbotID) })
        return systemAPI.chatbotCreate(payload)
      },
    },
  ]
}

export default {
  key: '3.5',
  stage: 'build',
  section: 'chatbots',
  icon: resourceKind('system:chatbot').icon,
  hue: resourceKind('system:chatbot').hue,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: (draft, { t }) => resultNote(t, draft),

  // Offered on a draft version.
  available: ({ editable }) => !!editable,

  async seed({ project, systemAPI, automationAPI }, previous) {
    const projectID = String(project.projectID)
    const [chatbots, agents, taqs, admins] = await Promise.all([
      listAll(systemAPI, 'chatbotList', { projectID, limit: 1000 }).then(r => r?.set || []),
      listAll(systemAPI, 'agentList', { projectID, limit: 1000 }).then(r => r?.set || []),
      automationAPI
        ? listAll(automationAPI, 'ngAutomationList', { projectID, disabled: 1, limit: 1000 })
            .then(r => r?.set || [])
            .catch(() => [])
        : [],
      adminsOf(systemAPI),
    ])
    return seedDraft({ chatbots, agents, taqs, admins, ink: projectInk(project) }, previous)
  },

  build: buildStep,

  rebase: (draft, ctx, result) => rebaseDraft(draft, ctx.t, result),

  applySteps,
}
