import { resourceKind } from '@planetcrust/human-vue'
import { sectionsOf, STAGE_KEYS } from '../../config/projectRoles'
import {
  DEFAULT_REGIME,
  DEFAULT_SETTINGS,
  EVIDENCE,
  gateChecks,
  LAPSES,
  orderGateKeys,
  QUORUMS,
  REGIMES,
  regimeOf,
  REQUIRED_GATE,
  sectionOfGate,
  stageOfGate,
  SUGGESTED_SECTION_GATES,
} from '../../config/gates'

// Flow 1.2, Approval Gates: a regime picks a gate set, the gates are switched
// on or off by stage and, opened under it, by section; the settings say who
// signs and how, and the last step reads what the set leaves open against the
// project's roles. Applying saves the gate set on the draft.

const BASE = 'project.console.gates.companion'
const GATES = 'project.console.gates'

const SETTING_KEYS = ['signatory', 'quorum', 'requester', 'evidence', 'lapse']
const ASSIGNABLE = [
  'project-owner',
  'builder',
  'governance-owner',
  'executive-authority',
  'data-protection-officer',
]

const settingsOf = view => ({ ...DEFAULT_SETTINGS, ...(view?.settings || {}) })

// The draft as it opens: the version's gate set and settings, and the roles
// to check them against.
export const seedDraft = (view, roles, previous = {}) => {
  const live = settingsOf(view)
  const keys = previous.keys || orderGateKeys(live.keys)
  return {
    regime: previous.regime || regimeOf(keys) || DEFAULT_REGIME,
    keys,
    // The stages whose sections show on the gates step: those with one gated.
    open: previous.open || [...new Set(keys.filter(sectionOfGate).map(stageOfGate))],
    ...Object.fromEntries(SETTING_KEYS.map(k => [k, previous[k] ?? live[k] ?? ''])),
    roles: roles || [],
    live,
  }
}

// The gate set the draft holds, comply always in it.
export const draftKeys = draft => orderGateKeys(draft.keys)

export const draftSettings = draft => ({
  keys: draftKeys(draft),
  ...Object.fromEntries(SETTING_KEYS.map(k => [k, draft[k] || ''])),
})

// --- edits ---------------------------------------------------------------------

export const pickRegime = key => {
  const regime = REGIMES.find(r => r.key === key)
  return regime ? { regime: key, keys: orderGateKeys(regime.keys) } : {}
}

export const toggleGate = (draft, key) => {
  if (key === REQUIRED_GATE) return {}
  const keys = draftKeys(draft)
  return {
    keys: orderGateKeys(keys.includes(key) ? keys.filter(k => k !== key) : [...keys, key]),
  }
}

// Shows or hides the sections of `stage` on the gates step.
export const toggleOpen = (draft, stage) => {
  const open = draft.open || []
  return { open: open.includes(stage) ? open.filter(s => s !== stage) : [...open, stage] }
}

// Whether applying would change the version's gates.
export const changed = draft => {
  const next = draftSettings(draft)
  const live = { ...settingsOf({ settings: draft.live }), keys: orderGateKeys(draft.live?.keys) }
  return (
    next.keys.join() !== live.keys.join() || SETTING_KEYS.some(k => next[k] !== (live[k] || ''))
  )
}

// --- steps ---------------------------------------------------------------------

export const STEPS = ['regime', 'gates', 'settings', 'checks']

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

const regimeCards = (t, draft) =>
  REGIMES.map(r => ({
    key: r.key,
    label: t(`${GATES}.regimes.${r.key}.label`),
    note: t(`${GATES}.regimes.${r.key}.note`),
    tag:
      r.key === DEFAULT_REGIME
        ? t(`${BASE}.tags.suggested`)
        : t(`${BASE}.tags.gates`, { count: r.keys.length }, r.keys.length),
    tone: r.key === DEFAULT_REGIME ? 'suggested' : 'neutral',
    on: draft.regime === r.key,
  }))

// One row per stage, its sections under it when opened: a section gate says
// whether its stage's gate covers it too, and the sections whose risk is
// concentrated are tagged as suggested.
export const gateRows = (t, words, draft) => {
  const keys = draftKeys(draft)
  const open = draft.open || []
  return STAGE_KEYS.map(stage => {
    const required = stage === REQUIRED_GATE
    const stageOn = keys.includes(stage)
    const name = words.stageName(stage)
    const sections = sectionsOf(stage).map(section => `${stage}.${section}`)
    const gated = sections.filter(k => keys.includes(k)).length
    return {
      key: stage,
      label: required ? name : t(`${BASE}.gates.whole`, { stage: name }),
      note: `${t(`${GATES}.catalogue.${stage}.blurb`)} ${t(`${GATES}.catalogue.${stage}.basis`)}`,
      tag: required
        ? t(`${BASE}.tags.required`)
        : gated
          ? t(`${BASE}.gates.sectionsGated`, { count: gated }, gated)
          : '',
      tagTone: required ? 'required' : 'neutral',
      on: stageOn,
      locked: required,
      ...(required
        ? {}
        : {
            open: open.includes(stage),
            openLabel: t(`${BASE}.gates.${open.includes(stage) ? 'close' : 'open'}`, {
              stage: name,
            }),
            subs: sections.map(key => {
              const on = keys.includes(key)
              const suggested = SUGGESTED_SECTION_GATES.includes(key)
              return {
                key,
                label: words.sectionName(sectionOfGate(key)),
                note: stageOn
                  ? t(`${BASE}.gates.${on ? 'alsoGated' : 'covered'}`, { stage: name })
                  : suggested
                    ? t(`${GATES}.catalogue.${key}.blurb`)
                    : t(`${BASE}.gates.uncovered`, { stage: name }),
                tag: suggested ? t(`${BASE}.tags.suggested`) : '',
                tagTone: 'suggested',
                on,
              }
            }),
          }),
    }
  })
}

const gatesNote = (t, words, draft) => {
  const keys = draftKeys(draft)
  const gatedIn = stage => keys.some(k => stageOfGate(k) === stage)
  if (!gatedIn('context') || !gatedIn('govern'))
    return t(`${BASE}.gates.riskUngated`, {
      context: words.stageName('context'),
      govern: words.stageName('govern'),
    })
  const stages = keys.filter(k => !sectionOfGate(k)).length
  const sections = keys.length - stages
  return t(`${BASE}.gates.split`, {
    stages: t(`${BASE}.gates.count`, { count: stages }, stages),
    sections: t(`${BASE}.gates.sectionCount`, { count: sections }, sections),
  })
}

const option = (value, label) => ({ value, label })

const settingFields = (t, words, draft) => {
  const roleOptions = ASSIGNABLE.map(r => option(r, words.roleName(r)))
  const field = (key, options) => ({
    key,
    type: 'select',
    label: t(`${GATES}.settings.${key}.label`),
    hint: t(`${GATES}.settings.${key}.hint`),
    value: draft[key] || '',
    options,
  })
  return [
    field('signatory', [option('', t(`${GATES}.settings.signatory.perCategory`)), ...roleOptions]),
    field(
      'quorum',
      QUORUMS.map(q => option(q, t(`${GATES}.settings.quorum.${q}`))),
    ),
    field('requester', [option('', t(`${GATES}.settings.requester.any`)), ...roleOptions]),
    field(
      'evidence',
      EVIDENCE.map(e => option(e, t(`${GATES}.settings.evidence.${e}`))),
    ),
    field(
      'lapse',
      LAPSES.map(l => option(l, t(`${GATES}.settings.lapse.${l}`))),
    ),
  ]
}

export const checkRows = (t, words, draft) => {
  const settings = draftSettings(draft)
  const { overlap, unheld, noGrant, conformity } = gateChecks(settings, draft.roles)
  const names = list => list.map(words.roleName).join(', ')
  const C = `${BASE}.checks`
  return [
    {
      key: 'segregation',
      label: t(`${C}.segregation.label`),
      value: overlap.length
        ? t(`${C}.segregation.bad`, { roles: names(overlap) })
        : t(`${C}.segregation.ok`),
      note: t(`${C}.segregation.note`),
      ok: !overlap.length,
    },
    {
      key: 'held',
      label: t(`${C}.held.label`),
      value: unheld.length ? t(`${C}.held.bad`, { roles: names(unheld) }) : t(`${C}.held.ok`),
      note: t(`${C}.held.note`),
      ok: !unheld.length,
    },
    {
      key: 'grant',
      label: t(`${C}.grant.label`),
      value: noGrant.length
        ? noGrant
            .slice(0, 3)
            .map(g =>
              t(`${C}.grant.on`, { role: words.roleName(g.role), area: words.gateName(g.key) }),
            )
            .join(' · ')
        : t(`${C}.grant.ok`),
      note: t(`${C}.grant.note`),
      ok: !noGrant.length,
    },
    {
      key: 'conformity',
      label: t(`${C}.conformity.label`),
      value: t(`${C}.conformity.value`, { roles: names(conformity) }),
      note: t(`${C}.conformity.note`),
      ok: true,
    },
  ]
}

// Whether the gates switched on are the regime's own preset, rather than a
// set saved or changed by hand.
const fromRegime = draft => {
  const preset = REGIMES.find(r => r.key === draft.regime)
  return !!preset && orderGateKeys(preset.keys).join() === draftKeys(draft).join()
}

// One step as the shell renders it.
export const buildStep = (n, { draft, set, t, words }) => {
  const step = STEPS[n - 1] || 'checks'
  const text = key => t(`${BASE}.steps.${step}.${key}`)
  const base = { title: text('title'), blurb: text('blurb'), why: why(t, step), gate: false }

  if (step === 'regime')
    return {
      ...base,
      kind: 'cards',
      props: { cards: regimeCards(t, draft) },
      on: { toggle: key => set(pickRegime(key)) },
    }

  if (step === 'gates')
    return {
      ...base,
      blurb: fromRegime(draft)
        ? t(`${BASE}.steps.gates.blurb`, { regime: t(`${GATES}.regimes.${draft.regime}.label`) })
        : t(`${BASE}.steps.gates.blurbOwn`),
      kind: 'switches',
      props: { switches: gateRows(t, words, draft), note: gatesNote(t, words, draft) },
      on: {
        toggle: key => set(toggleGate(draft, key)),
        open: stage => set(toggleOpen(draft, stage)),
      },
    }

  if (step === 'settings')
    return {
      ...base,
      kind: 'fields',
      props: { fields: settingFields(t, words, draft) },
      on: { change: (key, value) => set({ [key]: value ?? '' }) },
    }

  return {
    ...base,
    kind: 'checks',
    props: { rows: checkRows(t, words, draft) },
    on: {},
  }
}

export default {
  key: '1.2',
  stage: 'setup',
  section: 'gates',
  icon: resourceKind('console:gate').icon,
  hue: resourceKind('console:gate').hue,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: `${BASE}.result`,

  available: ({ editable }) => !!editable,

  async seed({ project, consoleStore }, previous) {
    const [view, roles] = await Promise.all([
      consoleStore.loadGates(project),
      consoleStore.loadRoles(project),
    ])
    return seedDraft(view, roles, previous)
  },

  build: buildStep,

  rebase(draft, { project, consoleStore }) {
    const fresh = seedDraft(consoleStore.gatesFor(project), consoleStore.rolesFor(project), draft)
    return { ...draft, live: fresh.live, roles: fresh.roles }
  },

  // One step: save the gate set, and put the old one back to undo it.
  applySteps(draft, { project, consoleStore, t }) {
    if (!changed(draft)) return []
    const previous = { ...settingsOf({ settings: draft.live }) }
    return [
      {
        label: t(`${BASE}.apply.save`, { count: draftKeys(draft).length }, draftKeys(draft).length),
        run: () => consoleStore.updateGates(project, draftSettings(draft)),
        undo: () => consoleStore.updateGates(project, previous),
      },
    ]
  },
}
