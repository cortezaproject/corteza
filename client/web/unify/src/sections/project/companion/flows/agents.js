import { resourceKind } from '@planetcrust/human-vue'
import { NoID } from '@planetcrust/human-js'
import {
  agentName,
  handleTaken,
  isValidHandle,
  nameTaken,
  slugOf,
  uniqueHandle,
} from '../../config/agents'
import {
  defaultAiProviderID,
  permittedAiProviders,
  pickableProviders,
} from '../../config/aiProviders'
import { listAll } from '@/utils/listAll'

// Flow 3.4, Agents: a purpose preset and a brief, the agent's name and
// handle, its provider, model and ceilings, a system prompt drafted from the
// brief with rules beside it, the modules it knows about, what it may
// reach, and applying creates the agent — after a knowledge base of the
// ticked modules when there are any.

const BASE = 'project.console.companion.agents'

// Rules offered, in order. Each one's label, note and the rule line the
// agent is given live under `${BASE}.guards.<key>`.
export const GUARDS = ['topics', 'unknown', 'decided', 'irreversible', 'personal', 'identify']

// Purpose presets. Each seeds the ceilings, the tool level and the
// rules; its label, note,
// default name, trigger and act live under `${BASE}.presets.<key>`.
export const PRESETS = [
  {
    key: 'answer',
    iterations: 1,
    timeout: '30s',
    tools: 'none',
    guards: ['topics', 'unknown', 'identify'],
  },
  {
    key: 'lookup',
    iterations: 5,
    timeout: '30s',
    tools: 'read',
    guards: ['unknown', 'decided', 'personal'],
  },
  {
    key: 'act',
    iterations: 10,
    timeout: '2m',
    tools: 'write',
    guards: ['decided', 'irreversible', 'personal'],
  },
  {
    key: 'routine',
    iterations: 10,
    timeout: '5m',
    tools: 'writeNoConfirm',
    guards: ['unknown', 'irreversible'],
  },
]

// '' is the model's own default: no temperature is sent.
export const TEMPERATURES = [
  { value: '', key: 'off' },
  { value: 0, key: 'deterministic' },
  { value: 0.2, key: 'precise' },
  { value: 0.7, key: 'balanced' },
  { value: 1, key: 'creative' },
]
export const ITERATIONS = [1, 5, 10, 25]
// The conversation budget's choices: the agent editor's Light, Moderate,
// Generous and Extensive presets.
export const TOKEN_LIMITS = [10000, 50000, 150000, 500000]
// 0 leaves the reply cap to the model.
export const RESPONSE_LIMITS = [0, 250, 500, 1000, 2000]
export const TIMEOUTS = ['15s', '30s', '2m', '5m']
export const WORKS_IN = ['any', 'project', 'projectRead']
export const TOOL_LEVELS = ['none', 'read', 'write', 'writeNoConfirm']

const SOFT_LIMIT_RATIO = 0.8

// The tool grants of each level: the whole data-and-execution group, capped
// by risk; writes ask first unless granted `always`.
export const TOOL_GRANTS = {
  none: [],
  read: [{ group: 'usage', maxRisk: 'read' }],
  write: [{ group: 'usage', maxRisk: 'write' }],
  writeNoConfirm: [{ group: 'usage', maxRisk: 'write', permission: 'always' }],
}

const presetOf = key => PRESETS.find(p => p.key === key) || PRESETS[0]

const hasID = id => !!id && String(id) !== NoID

// --- the draft ------------------------------------------------------------------

// Choices a draft carries from one opening to the next. `undefined` follows
// the preset (or, for name, handle, description and prompt, what they are
// derived from).
const CHOICES = [
  'preset',
  'brief',
  'name',
  'handle',
  'description',
  'status',
  'labels',
  'providerID',
  'model',
  'temperature',
  'iterations',
  'budget',
  'outputTokens',
  'timeout',
  'guards',
  'prompt',
  'revise',
  'topics',
  'worksIn',
  'tools',
  'taq',
  'workflow',
  'kbID',
]

const DEFAULTS = {
  preset: 'answer',
  brief: '',
  status: 'active',
  labels: {},
  providerID: '',
  model: '',
  budget: 500000,
  outputTokens: 0,
  revise: '',
  topics: [],
  worksIn: 'any',
  kbID: '',
}

const providerLabel = p =>
  String(p.meta?.short || p.handle || p.provider || p.llmProviderID || '').trim()

// The live data a draft is offered from, as the flow reads it.
export const liveOf = ({
  agents = [],
  providers = [],
  modules = [],
  taqs = [],
  workflows = [],
  namespaceID = '',
  projectID = '',
  labelDefinitions = [],
}) => ({
  namespaceID: hasID(namespaceID) ? String(namespaceID) : '',
  projectID: hasID(projectID) ? String(projectID) : '',
  labelNames: Object.fromEntries(labelDefinitions.map(d => [d.key, d.name || d.key])),
  agents: agents.map(a => ({
    agentID: String(a.agentID),
    handle: a.handle || '',
    meta: { short: agentName(a) },
    knowledgeBases: (a.behavior?.knowledgeBases || []).map(String),
  })),
  providers: providers
    .filter(p => !p.deletedAt && p.status === 'active')
    .map(p => ({
      id: String(p.llmProviderID),
      name: providerLabel(p),
      model: String(p.config?.model || ''),
    }))
    .sort((a, b) => a.name.localeCompare(b.name)),
  modules: modules.map(m => ({ moduleID: String(m.moduleID), name: m.name || m.handle || '' })),
  taqs: taqs.map(a => ({
    id: String(a.automationID),
    name: String(a.meta?.short || a.handle || a.automationID),
  })),
  workflows: workflows.map(w => ({
    id: String(w.workflowID),
    name: String(w.meta?.name || w.handle || w.workflowID),
  })),
})

// The draft as it opens: earlier choices kept where the live data still
// allows them, the project's default provider (else the sole one) picked when
// none is, and a knowledge base an earlier apply already linked to an agent
// forgotten.
export const seedDraft = (
  live,
  previous = {},
  { providersFailed = false, defaultProviderID = '' } = {},
) => {
  const data = liveOf(live)
  const kept = Object.fromEntries(CHOICES.filter(k => k in previous).map(k => [k, previous[k]]))
  const draft = { ...DEFAULTS, ...kept, ...data, providersFailed }

  if (draft.kbID && data.agents.some(a => a.knowledgeBases.includes(String(draft.kbID))))
    draft.kbID = ''

  const provider = data.providers.find(p => p.id === draft.providerID)
  if (!provider) {
    const pick =
      data.providers.find(p => p.id === String(defaultProviderID)) ||
      (data.providers.length === 1 ? data.providers[0] : null)
    draft.providerID = pick?.id || ''
    draft.model = pick?.model || ''
  }

  const moduleIDs = data.modules.map(m => m.moduleID)
  draft.topics = (draft.topics || []).filter(id => moduleIDs.includes(id))
  if (draft.taq && !data.taqs.some(a => a.id === draft.taq)) draft.taq = undefined
  if (draft.workflow && !data.workflows.some(w => w.id === draft.workflow))
    draft.workflow = undefined
  return draft
}

// --- reading the draft ------------------------------------------------------------

const toolRank = level => TOOL_LEVELS.indexOf(level)

export const wordCount = text =>
  String(text || '')
    .split(/\s+/)
    .filter(Boolean).length

// The system prompt drafted from the name, the preset's trigger and the brief
// (or, without one, the preset's act). The rules are not part of it: the
// runtime sends them after it as rules.
export const promptTemplate = (t, { name, preset, brief }) =>
  [
    t(`${BASE}.prompt.template.intro`, { name }),
    '',
    t(`${BASE}.prompt.template.trigger`),
    `- ${t(`${BASE}.presets.${preset}.trigger`)}`,
    '',
    t(`${BASE}.prompt.template.behaviour`),
    `- ${String(brief || '').trim() || t(`${BASE}.presets.${preset}.act`)}`,
  ].join('\n')

// Every value the steps, the review and the apply read, resolved once.
export const resolve = (draft, t) => {
  const preset = presetOf(draft.preset)
  const defaultName = t(`${BASE}.presets.${preset.key}.name`)
  const name = draft.name !== undefined ? String(draft.name) : defaultName
  const handleExplicit = draft.handle !== undefined
  const handle = handleExplicit
    ? String(draft.handle).trim()
    : uniqueHandle(slugOf(name), draft.agents || [])
  const brief = String(draft.brief || '')
  const description =
    draft.description !== undefined
      ? String(draft.description)
      : brief.trim() || `${t(`${BASE}.presets.${preset.key}.label`)}.`
  const provider = (draft.providers || []).find(p => p.id === draft.providerID) || null
  const worksIn = WORKS_IN.includes(draft.worksIn) ? draft.worksIn : 'any'
  const toolsChoice = TOOL_LEVELS.includes(draft.tools) ? draft.tools : preset.tools
  const clamped = worksIn === 'projectRead' && toolRank(toolsChoice) > toolRank('read')
  const taqs = draft.taqs || []
  const taq = draft.taq !== undefined ? taqs.find(a => a.id === draft.taq) || null : null
  const workflow = (draft.workflows || []).find(w => w.id === draft.workflow) || null
  const guards = GUARDS.filter(g => (draft.guards || preset.guards).includes(g))
  const promptText =
    draft.prompt !== undefined && draft.prompt !== null
      ? String(draft.prompt)
      : promptTemplate(t, { name: name.trim(), preset: preset.key, brief })
  const modules = draft.modules || []
  return {
    preset: preset.key,
    brief,
    name: name.trim(),
    rawName: name,
    defaultName,
    handle,
    handleExplicit,
    description: description.trim(),
    status: draft.status === 'inactive' ? 'inactive' : 'active',
    labels: labelSetOf(draft.labels),
    providerID: provider ? provider.id : '',
    providerName: provider ? provider.name : '',
    model: String(draft.model || '').trim(),
    temperature:
      draft.temperature === undefined || draft.temperature === '' ? null : draft.temperature,
    iterations: draft.iterations ?? preset.iterations,
    budget: draft.budget ?? DEFAULTS.budget,
    outputTokens: draft.outputTokens ?? DEFAULTS.outputTokens,
    timeout: draft.timeout || preset.timeout,
    guards,
    promptText,
    topics: modules.filter(m => (draft.topics || []).includes(m.moduleID)),
    worksIn,
    toolsChoice,
    tools: clamped ? 'read' : toolsChoice,
    clamped,
    taq,
    workflow,
    namespaceID: draft.namespaceID || '',
  }
}

// The labels a draft carries as the agent's labels object; a list of keys
// (an older draft's) becomes one.
const labelSetOf = labels => {
  if (Array.isArray(labels)) {
    const keys = labels.map(l => String(l).trim()).filter(Boolean)
    return Object.fromEntries(keys.map(k => [k, '']))
  }
  return labels && typeof labels === 'object' ? { ...labels } : {}
}

// Why the handle cannot be used: `required`, `invalid` or `taken`; empty
// when it can.
export const handleProblem = (r, agents = []) => {
  if (!r.handle) return 'required'
  if (!isValidHandle(r.handle)) return 'invalid'
  if (r.handleExplicit && handleTaken(r.handle, agents)) return 'taken'
  return ''
}

// The name and handle the agent is created with: a name an agent of the
// project already has gets " 2" (or the next free number), and a handle
// that follows the name follows it there.
export const finalIdentity = (r, agents = []) => {
  let name = r.name
  for (let n = 2; nameTaken(name, agents); n++) name = `${r.name} ${n}`
  const handle = r.handleExplicit ? r.handle : uniqueHandle(slugOf(name), agents)
  return { name, handle }
}

export const ruleLines = (t, guards) => guards.map(g => t(`${BASE}.guards.${g}.line`))

// The knowledge base of the ticked modules.
export const knowledgeBasePayload = (t, { projectID, namespaceID, handle, name, moduleIDs }) => ({
  projectID: String(projectID),
  handle: `${handle}_topics`,
  title: t(`${BASE}.kb.title`, { name }),
  context: { namespaces: [{ namespaceID: String(namespaceID), moduleIDs: [...moduleIDs] }] },
})

// The agent as it is created.
export const agentPayload = (t, r, { projectID, name, handle, kbID }) => ({
  projectID: String(projectID),
  handle,
  status: r.status,
  labels: { ...r.labels },
  meta: { short: name, description: r.description },
  behavior: {
    systemPrompt: r.promptText,
    rules: ruleLines(t, r.guards),
    knowledgeBases: kbID ? [String(kbID)] : [],
  },
  execution: {
    model: { llmProviderID: r.providerID, model: r.model, temperature: r.temperature },
    limits: {
      maxIterations: r.iterations,
      budget: r.budget,
      outputTokens: r.outputTokens,
      timeout: r.timeout,
      softLimitRatio: SOFT_LIMIT_RATIO,
    },
  },
  access: {
    allow:
      r.worksIn === 'any' || !r.namespaceID ? [] : [{ namespaceID: r.namespaceID, moduleIDs: [] }],
    // The TAQ and the workflow are granted as the tools that run them, by name.
    tools: [
      ...TOOL_GRANTS[r.tools].map(g => ({ ...g })),
      ...(r.taq
        ? [{ name: `taq_${r.taq.id}`, description: r.taq.name, permission: 'always' }]
        : []),
      ...(r.workflow
        ? [
            {
              name: `workflow_${r.workflow.id}`,
              description: r.workflow.name,
              permission: 'always',
            },
          ]
        : []),
    ],
  },
})

// What applying will leave in the banner.
export const resultNote = (t, draft) => {
  const r = resolve(draft, t)
  const { name } = finalIdentity(r, draft.agents || [])
  const parts = [
    t(`${BASE}.result.created`, { name }),
    [r.providerName, r.model].filter(Boolean).join(' '),
    r.guards.length
      ? t(`${BASE}.result.rules`, { count: r.guards.length }, r.guards.length)
      : t(`${BASE}.result.noRules`),
    t(`${BASE}.result.${r.status}`),
  ]
  const tail = r.tools === 'none' ? t(`${BASE}.result.noTools`) : t(`${BASE}.result.tools`)
  return `${parts.filter(Boolean).join(' · ')} · ${tail}`
}

// --- edits -----------------------------------------------------------------------

// A preset picked: everything it seeds goes back to following it.
export const pickPreset = key => ({
  preset: presetOf(key).key,
  name: undefined,
  guards: undefined,
  iterations: undefined,
  temperature: undefined,
  timeout: undefined,
  tools: undefined,
  taq: undefined,
  workflow: undefined,
  prompt: undefined,
})

export const toggleGuard = (draft, key) => {
  const on = draft.guards || presetOf(draft.preset).guards
  return { guards: on.includes(key) ? on.filter(g => g !== key) : [...on, key] }
}

export const toggleTopic = (draft, moduleID) => {
  const on = draft.topics || []
  return { topics: on.includes(moduleID) ? on.filter(id => id !== moduleID) : [...on, moduleID] }
}

// "Redraft with this": the revision joins the brief and the prompt is drafted
// again from it.
export const redraft = draft => ({
  brief: [draft.brief, draft.revise]
    .map(s => String(s || '').trim())
    .filter(Boolean)
    .join(' '),
  revise: '',
  prompt: undefined,
})

// A provider picked: its default model, if it names one, replaces the model.
export const pickProvider = (draft, id) => ({
  providerID: id || '',
  model: (draft.providers || []).find(p => p.id === id)?.model || '',
})

// The draft after a partial apply: a knowledge base that was created is
// reused by the retry rather than made again.
export const rebaseDraft = (draft, result) => {
  const kb = (result?.applied || []).find(s => s.type === 'kb' && s.value?.knowledgeBaseID)
  return kb ? { ...draft, kbID: String(kb.value.knowledgeBaseID) } : draft
}

// --- steps -----------------------------------------------------------------------

export const STEPS = [
  'purpose',
  'identity',
  'execution',
  'behaviour',
  'knowledge',
  'access',
  'review',
]

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

const NUMBER = new Intl.NumberFormat('en')

export const temperatureLabel = (t, value) => {
  const entry = TEMPERATURES.find(e => e.value === (value ?? ''))
  const n = Number(value || 0).toFixed(1)
  return entry ? t(`${BASE}.execution.temperatures.${entry.key}`, { n }) : n
}

const perReplyLabel = (t, n) =>
  n ? NUMBER.format(n) : t(`${BASE}.execution.responseLimits.modelDefault`)

const options = (values, label) => values.map(value => ({ value, label: label(value) }))

const iterationsLabel = (t, n) => t(`${BASE}.execution.iterationCount`, { count: n }, n)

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
      tag: iterationsLabel(t, p.iterations),
      on: p.key === r.preset,
    })),
  },
  on: {
    input: value => set({ brief: value }),
    pick: key => set(pickPreset(key)),
  },
})

const identityStep = (t, draft, r, set) => {
  const problem = handleProblem(r, draft.agents)
  const nameMissing = !r.name
  return {
    kind: 'fields',
    gate: nameMissing || !!problem,
    gateNote: nameMissing
      ? t(`${BASE}.identity.nameRequired`)
      : problem
        ? t(`${BASE}.identity.handle.${problem}`)
        : '',
    props: {
      fields: [
        {
          key: 'name',
          type: 'text',
          label: t(`${BASE}.identity.name.label`),
          value: r.rawName,
          placeholder: t(`${BASE}.identity.name.placeholder`),
          hint: t(`${BASE}.identity.name.hint`),
          error: nameMissing ? t(`${BASE}.identity.nameRequired`) : '',
        },
        {
          key: 'handle',
          type: 'text',
          label: t(`${BASE}.identity.handle.label`),
          value: r.handle,
          placeholder: t(`${BASE}.identity.handle.placeholder`),
          hint: t(`${BASE}.identity.handle.hint`),
          error: problem ? t(`${BASE}.identity.handle.${problem}`) : '',
        },
        {
          key: 'status',
          type: 'select',
          label: t(`${BASE}.identity.status.label`),
          value: r.status,
          options: ['active', 'inactive'].map(value => ({
            value,
            label: t(`${BASE}.identity.status.${value}`),
          })),
          hint: t(`${BASE}.identity.status.hint`),
        },
        {
          key: 'description',
          type: 'textarea',
          wide: true,
          label: t(`${BASE}.identity.description.label`),
          value: draft.description !== undefined ? draft.description : r.description,
          placeholder: t(`${BASE}.identity.description.placeholder`),
          hint: t(`${BASE}.identity.description.hint`),
        },
        {
          key: 'labels',
          type: 'labels',
          wide: true,
          label: t(`${BASE}.identity.labels.label`),
          value: r.labels,
          projectID: draft.projectID || null,
          hint: t(`${BASE}.identity.labels.hint`),
        },
      ],
    },
    on: {
      change: (key, value) => set({ [key]: value }),
    },
  }
}

const executionStep = (t, draft, r, set) => {
  const providers = draft.providers || []
  const gate = !r.providerID || !r.model
  return {
    kind: 'fields',
    gate,
    gateNote: !r.providerID
      ? t(`${BASE}.execution.providerRequired`)
      : t(`${BASE}.execution.modelRequired`),
    props: {
      fields: [
        {
          key: 'providerID',
          type: 'select',
          label: t(`${BASE}.execution.provider.label`),
          value: r.providerID,
          options: providers.map(p => ({ value: p.id, label: p.name })),
          placeholder: providers.length
            ? t(`${BASE}.execution.provider.placeholder`)
            : t(`${BASE}.execution.provider.none`),
          hint: t(`${BASE}.execution.provider.hint`),
        },
        {
          key: 'model',
          type: 'model',
          label: t(`${BASE}.execution.model.label`),
          value: r.model,
          providerID: r.providerID,
          placeholder: t(`${BASE}.execution.model.placeholder`),
          hint: t(`${BASE}.execution.model.hint`),
        },
        {
          key: 'temperature',
          type: 'select',
          label: t(`${BASE}.execution.temperature.label`),
          value: r.temperature ?? '',
          options: TEMPERATURES.map(e => ({ value: e.value, label: temperatureLabel(t, e.value) })),
          hint: t(`${BASE}.execution.temperature.hint`),
        },
        {
          key: 'iterations',
          type: 'select',
          label: t(`${BASE}.execution.iterations.label`),
          value: r.iterations,
          options: options(ITERATIONS, n => String(n)),
          hint: t(`${BASE}.execution.iterations.hint`),
        },
        {
          key: 'budget',
          type: 'select',
          label: t(`${BASE}.execution.budget.label`),
          value: r.budget,
          options: options(TOKEN_LIMITS, n => NUMBER.format(n)),
          hint: t(`${BASE}.execution.budget.hint`),
        },
        {
          key: 'outputTokens',
          type: 'select',
          label: t(`${BASE}.execution.outputTokens.label`),
          value: r.outputTokens,
          options: options(RESPONSE_LIMITS, n => perReplyLabel(t, n)),
          hint: t(`${BASE}.execution.outputTokens.hint`),
        },
        {
          key: 'timeout',
          type: 'select',
          label: t(`${BASE}.execution.timeout.label`),
          value: r.timeout,
          options: options(TIMEOUTS, v => v),
          hint: t(`${BASE}.execution.timeout.hint`),
        },
      ],
      notes: draft.providersFailed
        ? [t(`${BASE}.execution.providersFailed`)]
        : providers.length
          ? []
          : [t(`${BASE}.execution.noProviders`)],
    },
    on: {
      change: (key, value) =>
        set(key === 'providerID' ? pickProvider(draft, value) : { [key]: value }),
    },
  }
}

const behaviourStep = (t, draft, r, set) => {
  const words = wordCount(r.promptText)
  return {
    kind: 'draft',
    gate: !r.promptText.trim(),
    gateNote: t(`${BASE}.behaviour.promptRequired`),
    props: {
      head: t(`${BASE}.behaviour.head`, { name: r.name || r.defaultName }),
      meta: [
        t(`${BASE}.behaviour.words`, { count: words }, words),
        r.guards.length
          ? t(`${BASE}.behaviour.rules`, { count: r.guards.length }, r.guards.length)
          : t(`${BASE}.behaviour.noRules`),
      ].join(' · '),
      text: r.promptText,
      note: t(`${BASE}.behaviour.note`),
      suggestions: GUARDS.map(key => ({
        key,
        label: t(`${BASE}.guards.${key}.label`),
        note: t(`${BASE}.guards.${key}.note`),
        on: r.guards.includes(key),
      })),
      revise: draft.revise || '',
      labels: {
        text: t(`${BASE}.behaviour.textLabel`),
        suggestions: t(`${BASE}.behaviour.suggestions`),
        add: t(`${BASE}.behaviour.add`),
        remove: t(`${BASE}.behaviour.remove`),
        revise: t(`${BASE}.behaviour.revise`),
        revisePlaceholder: t(`${BASE}.behaviour.revisePlaceholder`),
        redraft: t(`${BASE}.behaviour.redraft`),
      },
    },
    on: {
      text: value => set({ prompt: value }),
      toggle: key => set(toggleGuard(draft, key)),
      revise: value => set({ revise: value }),
      redraft: () => set(redraft(draft)),
    },
  }
}

const knowledgeStep = (t, draft, r, set) => {
  const modules = draft.modules || []
  return {
    kind: 'cards',
    props: {
      head: {
        label: t(`${BASE}.knowledge.head`),
        note: t(`${BASE}.knowledge.headNote`),
        count: t(`${BASE}.knowledge.count`, { n: r.topics.length, total: modules.length }),
      },
      cards: modules.map(m => ({
        key: m.moduleID,
        label: m.name,
        note: t(`${BASE}.knowledge.moduleNote`, { name: m.name }),
        on: r.topics.some(x => x.moduleID === m.moduleID),
        locked: false,
      })),
      note: [
        modules.length ? '' : t(`${BASE}.knowledge.noModules`),
        t(`${BASE}.knowledge.systemContext`),
      ]
        .filter(Boolean)
        .join(' '),
    },
    on: {
      toggle: id => set(toggleTopic(draft, id)),
    },
  }
}

// The TAQ and workflow selects' "None"; an empty value would read as no
// choice at all.
const NO_TAQ = 'none'

const accessStep = (t, draft, r, set) => {
  const taqs = draft.taqs || []
  const workflows = draft.workflows || []
  const noNamespace = !r.namespaceID
  return {
    kind: 'fields',
    props: {
      fields: [
        {
          key: 'worksIn',
          type: 'select',
          label: t(`${BASE}.access.worksIn.label`),
          value: r.worksIn,
          options: WORKS_IN.map(value => ({
            value,
            label: t(`${BASE}.access.worksIn.${value}`),
            disabled: value !== 'any' && noNamespace,
          })),
          hint: noNamespace
            ? t(`${BASE}.access.worksIn.noNamespace`)
            : t(`${BASE}.access.worksIn.hint`),
        },
        {
          key: 'tools',
          type: 'select',
          label: t(`${BASE}.access.tools.label`),
          value: r.tools,
          options: TOOL_LEVELS.map(value => ({
            value,
            label: t(`${BASE}.access.tools.${value}`),
            disabled: r.worksIn === 'projectRead' && toolRank(value) > toolRank('read'),
          })),
          hint: [
            r.worksIn === 'projectRead'
              ? t(`${BASE}.access.tools.clamped`)
              : t(`${BASE}.access.tools.hint`),
            t(`${BASE}.access.tools.confirmation`),
          ].join(' '),
        },
        {
          key: 'taq',
          type: 'select',
          label: t(`${BASE}.access.taqs.label`),
          value: r.taq ? r.taq.id : NO_TAQ,
          options: [
            { value: NO_TAQ, label: t(`${BASE}.access.taqs.none`) },
            ...taqs.map(a => ({ value: a.id, label: a.name })),
          ],
          hint: taqs.length ? t(`${BASE}.access.taqs.hint`) : t(`${BASE}.access.taqs.empty`),
        },
        {
          key: 'workflow',
          type: 'select',
          label: t(`${BASE}.access.workflows.label`),
          value: r.workflow ? r.workflow.id : NO_TAQ,
          options: [
            { value: NO_TAQ, label: t(`${BASE}.access.workflows.none`) },
            ...workflows.map(w => ({ value: w.id, label: w.name })),
          ],
          hint: workflows.length
            ? t(`${BASE}.access.workflows.hint`)
            : t(`${BASE}.access.workflows.empty`),
        },
      ],
    },
    on: {
      change: (key, value) =>
        set({
          [key]:
            key === 'taq' || key === 'workflow' ? (value === NO_TAQ ? '' : value || '') : value,
        }),
    },
  }
}

export const reviewRows = (t, draft, r) => {
  const { name, handle } = finalIdentity(r, draft.agents || [])
  const words = wordCount(r.promptText)
  const value = key => t(`${BASE}.review.values.${key}`)
  return [
    {
      key: 'purpose',
      label: t(`${BASE}.review.purpose`),
      value: [t(`${BASE}.presets.${r.preset}.label`), r.brief.trim()].filter(Boolean).join(' · '),
      step: 1,
    },
    {
      key: 'identity',
      label: t(`${BASE}.review.identity`),
      value: [
        name,
        handle,
        t(`${BASE}.review.status.${r.status}`),
        ...Object.keys(r.labels).map(k => draft.labelNames?.[k] || k),
      ].join(' · '),
      step: 2,
    },
    {
      key: 'description',
      label: t(`${BASE}.review.description`),
      value: r.description || value('notStated'),
      step: 2,
    },
    {
      key: 'execution',
      label: t(`${BASE}.review.execution`),
      value: [
        r.providerName || value('noProvider'),
        r.model || value('noModel'),
        r.temperature === null
          ? t(`${BASE}.review.values.temperatureOff`)
          : t(`${BASE}.review.values.temperature`, { n: Number(r.temperature).toFixed(1) }),
      ].join(' · '),
      step: 3,
    },
    {
      key: 'ceilings',
      label: t(`${BASE}.review.ceilings`),
      value: [
        iterationsLabel(t, r.iterations),
        t(`${BASE}.review.values.tokens`, { n: NUMBER.format(r.budget) }, r.budget),
        r.outputTokens
          ? t(`${BASE}.review.values.perReply`, { n: NUMBER.format(r.outputTokens) })
          : t(`${BASE}.review.values.perReplyDefault`),
        r.timeout,
      ].join(' · '),
      step: 3,
    },
    {
      key: 'behaviour',
      label: t(`${BASE}.review.behaviour`),
      value: [
        t(`${BASE}.review.values.prompt`, { n: words }),
        r.guards.length
          ? r.guards.map(g => t(`${BASE}.guards.${g}.label`).toLowerCase()).join(', ')
          : value('noRules'),
      ].join(' · '),
      step: 4,
    },
    {
      key: 'knowledge',
      label: t(`${BASE}.review.knowledge`),
      value: r.topics.length ? r.topics.map(m => m.name).join(', ') : value('noTopics'),
      step: 5,
    },
    {
      key: 'access',
      label: t(`${BASE}.review.access`),
      value: [
        t(`${BASE}.access.tools.${r.tools}`),
        t(`${BASE}.access.worksIn.${r.worksIn}`).toLowerCase(),
        t(`${BASE}.review.values.taq`, { name: r.taq ? r.taq.name : value('none') }),
        t(`${BASE}.review.values.workflow`, {
          name: r.workflow ? r.workflow.name : value('none'),
        }),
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
    execution: executionStep,
    behaviour: behaviourStep,
    knowledge: knowledgeStep,
    access: accessStep,
  }
  if (builders[step]) return { ...base, ...builders[step](t, draft, r, set) }
  return {
    ...base,
    kind: 'review',
    props: {
      rows: reviewRows(t, draft, r),
      empties: ['notStated', 'noProvider', 'noModel', 'noTopics'].map(k =>
        t(`${BASE}.review.values.${k}`),
      ),
    },
    on: {},
  }
}

const namespaceOf = project => {
  const id = String(project?.config?.namespaceID || '')
  return hasID(id) ? id : ''
}

// A knowledge-base handle no other knowledge base in the project holds:
// `base`, `base_2`…
const freeKnowledgeBaseHandle = async (systemAPI, projectID, base) => {
  for (let n = 1; n < 50; n++) {
    const handle = n === 1 ? base : `${base}_${n}`
    const { set = [] } = await systemAPI.knowledgeBaseList({ projectID, handle, limit: 1 })
    if (!(set || []).some(kb => String(kb.handle).toLowerCase() === handle.toLowerCase()))
      return handle
  }
  return `${base}_${Date.now().toString(36)}`
}

// Apply steps for the shell to run in order: the knowledge base of the
// ticked modules (made, or on a retry brought up to date), then the agent.
export const applySteps = (draft, { project, systemAPI, t }) => {
  const r = resolve(draft, t)
  const projectID = String(project.projectID)
  const identity = finalIdentity(r, draft.agents || [])
  let kbID = r.topics.length ? draft.kbID || '' : ''
  const steps = []

  if (r.topics.length && r.namespaceID) {
    steps.push({
      type: 'kb',
      key: 'kb',
      label: t(`${BASE}.apply.kb`, { name: identity.name }),
      run: async () => {
        const payload = knowledgeBasePayload(t, {
          projectID,
          namespaceID: r.namespaceID,
          handle: identity.handle,
          name: identity.name,
          moduleIDs: r.topics.map(m => m.moduleID),
        })
        if (kbID) {
          const current = await systemAPI.knowledgeBaseRead({ knowledgeBaseID: kbID })
          return systemAPI.knowledgeBaseUpdate({
            ...current,
            title: payload.title,
            context: payload.context,
          })
        }
        payload.handle = await freeKnowledgeBaseHandle(systemAPI, projectID, payload.handle)
        const kb = await systemAPI.knowledgeBaseCreate(payload)
        kbID = String(kb.knowledgeBaseID)
        return kb
      },
    })
  }

  steps.push({
    type: 'agent',
    key: 'agent',
    label: t(`${BASE}.apply.agent`, { name: identity.name }),
    run: () => systemAPI.agentCreate(agentPayload(t, r, { projectID, ...identity, kbID })),
  })

  return steps
}

export default {
  key: '3.4',
  stage: 'build',
  section: 'agents',
  icon: resourceKind('system:agent').icon,
  hue: resourceKind('system:agent').hue,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: (draft, { t }) => resultNote(t, draft),

  // Offered on a draft version.
  available: ({ editable }) => !!editable,

  async seed({ project, systemAPI, composeAPI, automationAPI }, previous) {
    const projectID = String(project.projectID)
    const namespaceID = namespaceOf(project)
    let providersFailed = false
    const failed = () => {
      providersFailed = true
      return []
    }
    const [agents, all, permits, modules, taqs, workflows, labelDefinitions] = await Promise.all([
      listAll(systemAPI, 'agentList', { projectID, limit: 1000 }).then(r => r?.set || []),
      systemAPI
        .llmProviderList({ status: 'active' })
        .then(r => (r?.set || []).filter(p => !p.isGuard))
        .catch(failed),
      systemAPI
        .projectListAiProviders({ projectID })
        .then(r => r?.set || [])
        .catch(failed),
      namespaceID
        ? listAll(composeAPI, 'moduleList', { namespaceID, limit: 1000 }).then(r => r?.set || [])
        : [],
      automationAPI
        ? listAll(automationAPI, 'ngAutomationList', { projectID, disabled: 1, limit: 1000 })
            .then(r => r?.set || [])
            .catch(() => [])
        : [],
      automationAPI
        ? listAll(automationAPI, 'workflowList', { projectID, disabled: 1, limit: 1000 })
            .then(r => r?.set || [])
            .catch(() => [])
        : [],
      Promise.resolve()
        .then(() =>
          listAll(systemAPI, 'labelDefinitionList', {
            projectID,
            includeGlobal: true,
            limit: 1000,
          }),
        )
        .then(r => r?.set || [])
        .catch(() => []),
    ])
    const providers = pickableProviders(all, permittedAiProviders(permits))
    return seedDraft(
      { agents, providers, modules, taqs, workflows, namespaceID, projectID, labelDefinitions },
      previous,
      {
        providersFailed,
        defaultProviderID: defaultAiProviderID(permits),
      },
    )
  },

  build: buildStep,

  rebase: (draft, ctx, result) => rebaseDraft(draft, result),

  applySteps,
}
