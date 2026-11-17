import { resourceKind } from '@planetcrust/human-vue'
import {
  aiProviderID,
  defaultAfter,
  defaultAiProviderID,
  sortAiProviders,
} from '../../config/aiProviders'

// Flow 1.5, AI Providers: the providers this project's agents may run on,
// then the one a new agent starts on (the Project AI). Applying saves both
// at once.

const BASE = 'project.console.aiProviders.companion'
const SECTION = 'project.console.aiProviders'

// The draft as it opens: every provider the project can reach, the permits
// and the default as saved, or as an earlier draft left them.
export const seedDraft = (list, previous = {}) => {
  const providers = sortAiProviders(list)
  const live = {
    permits: providers.filter(p => p.permitted).map(aiProviderID),
    defaultID: defaultAiProviderID(providers),
  }
  const known = new Set(providers.map(aiProviderID))
  const permits = (previous.permits || live.permits).filter(id => known.has(id))
  return {
    providers,
    permits,
    defaultID: defaultAfter(permits, previous.defaultID ?? live.defaultID),
    live,
  }
}

// A permitted provider an agent of the version runs on stays permitted.
export const lockedOn = (draft, p) => draft.live.permits.includes(aiProviderID(p)) && p.agents > 0

export const togglePermit = (draft, id) => {
  const p = draft.providers.find(x => aiProviderID(x) === id)
  if (!p || lockedOn(draft, p)) return {}
  const on = draft.permits.includes(id)
  if (!on && p.missing) return {}
  const permits = on ? draft.permits.filter(x => x !== id) : [...draft.permits, id]
  return { permits, defaultID: defaultAfter(permits, draft.defaultID) }
}

// The permitted providers the Project AI can be, in name order.
export const choosable = draft =>
  draft.providers.filter(p => draft.permits.includes(aiProviderID(p)) && !p.missing)

export const changed = draft =>
  [...draft.permits].sort().join() !== [...draft.live.permits].sort().join() ||
  draft.defaultID !== draft.live.defaultID

const nameOf = (t, p) => (p.missing ? t(`${SECTION}.missingName`) : p.name)

const metaOf = p => p.description || ''

const noteOf = (t, draft, p) => {
  if (p.missing) return t(`${SECTION}.missing`)
  if (lockedOn(draft, p)) return t(`${SECTION}.inUse`, { count: p.agents }, p.agents)
  return metaOf(p)
}

// --- steps ---------------------------------------------------------------------

export const STEPS = ['providers', 'projectAi', 'review']

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

export const providerCards = (t, draft) =>
  draft.providers
    .filter(p => !p.missing || draft.permits.includes(aiProviderID(p)))
    .map(p => ({
      key: aiProviderID(p),
      label: nameOf(t, p),
      note: noteOf(t, draft, p),
      tag: aiProviderID(p) === draft.defaultID ? t(`${SECTION}.defaultTag`) : '',
      tone: 'suggested',
      on: draft.permits.includes(aiProviderID(p)),
      locked: lockedOn(draft, p),
    }))

export const projectAiCards = (t, draft) => {
  const list = choosable(draft)
  if (!list.length)
    return [
      { key: 'none', label: t(`${BASE}.noneLabel`), note: t(`${BASE}.noneNote`), locked: true },
    ]
  return list.map(p => ({
    key: aiProviderID(p),
    label: p.name,
    note: metaOf(p),
    tag: aiProviderID(p) === draft.defaultID ? t(`${SECTION}.defaultTag`) : '',
    tone: 'suggested',
    on: aiProviderID(p) === draft.defaultID,
  }))
}

const namesOf = (draft, ids, t) =>
  draft.providers
    .filter(p => ids.includes(aiProviderID(p)))
    .map(p => nameOf(t, p))
    .join(', ')

export const reviewRows = (t, draft) => {
  const R = `${BASE}.review`
  const chosen = draft.providers.find(p => aiProviderID(p) === draft.defaultID)
  return [
    {
      key: 'providers',
      label: t(`${R}.providers`),
      value: draft.permits.length ? namesOf(draft, draft.permits, t) : t(`${R}.none`),
      warn: !draft.permits.length,
      step: 1,
    },
    {
      key: 'projectAi',
      label: t(`${R}.projectAi`),
      value: chosen ? chosen.name : t(`${R}.noProjectAi`),
      step: 2,
    },
  ]
}

// One step as the shell renders it.
export const buildStep = (n, { draft, set, t }) => {
  const step = STEPS[n - 1] || 'review'
  const text = key => t(`${BASE}.steps.${step}.${key}`)
  const base = { title: text('title'), blurb: text('blurb'), why: why(t, step), gate: false }

  if (step === 'providers')
    return {
      ...base,
      kind: 'cards',
      props: { cards: providerCards(t, draft) },
      on: { toggle: id => set(togglePermit(draft, id)) },
    }

  if (step === 'projectAi') {
    const chosen = choosable(draft).find(p => aiProviderID(p) === draft.defaultID)
    return {
      ...base,
      kind: 'cards',
      props: {
        cards: projectAiCards(t, draft),
        note: chosen
          ? t(`${BASE}.projectAiNote`, { name: chosen.name })
          : t(`${BASE}.projectAiNoteNone`),
      },
      on: {
        toggle: id => {
          if (choosable(draft).some(p => aiProviderID(p) === id)) set({ defaultID: id })
        },
      },
    }
  }

  return {
    ...base,
    kind: 'review',
    props: {
      rows: reviewRows(t, draft),
      empties: [t(`${BASE}.review.noProjectAi`)],
    },
    on: {},
  }
}

const save = (systemAPI, project, providers, defaultProvider) =>
  systemAPI.projectSetAiProviders({
    projectID: String(project.projectID),
    providers,
    defaultProvider,
  })

export default {
  key: '1.5',
  stage: 'setup',
  section: 'aiProviders',
  icon: resourceKind('system:llm-provider').icon,
  hue: resourceKind('system:llm-provider').hue,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: `${BASE}.result`,

  available: ({ editable }) => !!editable,

  async seed({ project, systemAPI }, previous) {
    const { set = [] } = await systemAPI.projectListAiProviders({
      projectID: String(project.projectID),
    })
    return seedDraft(set || [], previous)
  },

  build: buildStep,

  // One step: save the permits and the default, and put the old ones back to
  // undo it.
  applySteps(draft, { project, systemAPI, t }) {
    if (!changed(draft)) return []
    const { permits, defaultID } = draft.live
    return [
      {
        label: t(`${BASE}.apply.save`, { count: draft.permits.length }, draft.permits.length),
        run: () => save(systemAPI, project, draft.permits, draft.defaultID),
        undo: () => save(systemAPI, project, permits, defaultID),
      },
    ]
  },
}
