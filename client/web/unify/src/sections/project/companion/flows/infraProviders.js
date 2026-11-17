import { resourceKind } from '@planetcrust/human-vue'
import { INFRA_SUGGESTIONS, normalizeInfrastructure } from '../../config/infrastructure'

// Flow 1.6, Infrastructure Providers: the environments this project runs on
// in production, then the ones its backups are held on. The draft names
// environments by name; applying saves the declaration, then the backup
// locations among environments it added, which only have an ID once saved.

const BASE = 'project.console.infraProviders.companion'
const SECTION = 'project.console.infraProviders'

const nameKey = name =>
  String(name || '')
    .trim()
    .toLowerCase()

const has = (names, name) => names.some(n => nameKey(n) === nameKey(name))

const without = (names, name) => names.filter(n => nameKey(n) !== nameKey(name))

// The draft as it opens: the declaration as saved, with the environments
// running production and holding backups by name, or as an earlier draft
// left them.
export const seedDraft = (raw, previous = {}) => {
  const live = normalizeInfrastructure(raw)
  const nameOfID = id => live.entries.find(e => e.id === id)?.name
  return {
    live,
    added: previous.added || [],
    production: previous.production || live.entries.filter(e => e.production).map(e => e.name),
    backupAt: previous.backupAt || live.backupAt.map(nameOfID).filter(Boolean),
  }
}

// Every environment the draft can choose from: the declared ones, those
// added here, then the suggestions no name among them starts with. `origin`
// is `declared`, `added` or `suggestion`.
export const poolOf = draft => {
  const declared = draft.live.entries.map(e => ({ id: e.id, name: e.name, origin: 'declared' }))
  const added = draft.added.map(name => ({ id: '', name, origin: 'added' }))
  const taken = [...declared, ...added].map(p => p.name)
  const suggested = INFRA_SUGGESTIONS.filter(
    s => !taken.some(n => nameKey(n).startsWith(nameKey(s))),
  ).map(name => ({
    id: '',
    name,
    origin: 'suggestion',
  }))
  return [...declared, ...added, ...suggested]
}

export const toggleProduction = (draft, name) => ({
  production: has(draft.production, name)
    ? without(draft.production, name)
    : [...draft.production, name],
})

export const toggleBackupAt = (draft, name) => ({
  backupAt: has(draft.backupAt, name) ? without(draft.backupAt, name) : [...draft.backupAt, name],
})

// A name typed in: an environment already in the pool is ticked, any other
// is added and ticked.
export const addName = (draft, text) => {
  const name = String(text || '').trim()
  if (!name) return {}
  const known = poolOf(draft).find(p => nameKey(p.name) === nameKey(name))
  const named = known ? known.name : name
  return {
    added: known ? draft.added : [...draft.added, name],
    production: has(draft.production, named) ? draft.production : [...draft.production, named],
  }
}

// What applying declares: every declared environment, keeping how it is
// hosted and its failover, and any other the draft runs production on or
// holds backups on.
export const entriesOf = draft =>
  poolOf(draft)
    .filter(
      p => p.origin === 'declared' || has(draft.production, p.name) || has(draft.backupAt, p.name),
    )
    .map(p => {
      const live = draft.live.entries.find(e => p.id && e.id === p.id)
      return {
        id: p.id,
        name: p.name,
        production: has(draft.production, p.name),
        selfHosted: !!live?.selfHosted,
        failover: live?.failover || '',
      }
    })

// The backup locations in pool order.
export const backupNamesOf = draft =>
  entriesOf(draft)
    .filter(e => has(draft.backupAt, e.name))
    .map(e => e.name)

export const changed = draft => {
  const shape = (entries, backup, at) =>
    JSON.stringify({
      entries: entries.map(e => [nameKey(e.name), !!e.production]),
      backup,
      at: at.map(nameKey).sort(),
    })
  const { live } = draft
  const liveAt = live.backupAt.map(id => live.entries.find(e => e.id === id)?.name).filter(Boolean)
  const at = backupNamesOf(draft)
  return shape(entriesOf(draft), at.length > 0, at) !== shape(live.entries, live.backup, liveAt)
}

// --- steps ---------------------------------------------------------------------

export const STEPS = ['infrastructure', 'continuity', 'review']

const why = (t, step) => ({
  title: t(`${BASE}.why.${step}.title`),
  plain: [t(`${BASE}.why.${step}.plain`), t(`${BASE}.why.${step}.plainExtra`)],
  technical: [t(`${BASE}.why.${step}.technical`)],
})

export const infrastructureCards = (t, draft) =>
  poolOf(draft).map(p => {
    const on = has(draft.production, p.name)
    const fresh = p.origin === 'added' || (p.origin === 'suggestion' && on)
    let note = t(`${SECTION}.${on ? 'runsProduction' : 'notProduction'}`)
    if (p.origin === 'suggestion') note = on ? t(`${BASE}.newNote`) : t(`${BASE}.suggestionNote`)
    if (p.origin === 'added') note = t(`${BASE}.newNote`)
    return {
      key: p.name,
      label: p.name,
      note,
      tag:
        p.origin === 'declared' ? t(`${BASE}.tags.declared`) : fresh ? t(`${BASE}.tags.new`) : '',
      tone: p.origin === 'declared' ? 'neutral' : 'suggested',
      on,
    }
  })

export const continuityCards = (t, draft) =>
  poolOf(draft).map(p => ({
    key: p.name,
    label: p.name,
    note: '',
    tag: has(draft.production, p.name) ? t(`${SECTION}.runsProductionTag`) : '',
    tone: 'neutral',
    on: has(draft.backupAt, p.name),
  }))

// Where the backups stand, as Setup › Infrastructure Providers says it.
export const standingOf = draft => {
  const at = backupNamesOf(draft)
  if (!at.length) return { key: 'none', names: '' }
  const names = at.join(', ')
  return { key: at.every(n => has(draft.production, n)) ? 'allProduction' : 'offProduction', names }
}

export const reviewRows = (t, draft) => {
  const R = `${BASE}.review`
  const running = entriesOf(draft)
    .filter(e => e.production)
    .map(e => e.name)
  const standing = standingOf(draft)
  return [
    {
      key: 'infrastructure',
      label: t(`${R}.infrastructure`),
      value: running.length ? running.join(', ') : t(`${R}.none`),
      warn: !running.length,
      step: 1,
    },
    {
      key: 'backups',
      label: t(`${R}.backups`),
      value:
        standing.key === 'none'
          ? t(`${R}.noBackup`)
          : standing.key === 'allProduction'
            ? t(`${R}.allProduction`, { names: standing.names })
            : standing.names,
      warn: standing.key === 'allProduction',
      step: 2,
    },
  ]
}

// One step as the shell renders it.
export const buildStep = (n, { draft, set, t }) => {
  const step = STEPS[n - 1] || 'review'
  const text = key => t(`${BASE}.steps.${step}.${key}`)
  const base = { title: text('title'), blurb: text('blurb'), why: why(t, step), gate: false }

  if (step === 'infrastructure')
    return {
      ...base,
      kind: 'cards',
      props: {
        cards: infrastructureCards(t, draft),
        add: { placeholder: t(`${SECTION}.addPlaceholder`), label: t(`${SECTION}.add`) },
      },
      on: {
        toggle: name => set(toggleProduction(draft, name)),
        add: text => set(addName(draft, text)),
      },
    }

  if (step === 'continuity') {
    const standing = standingOf(draft)
    return {
      ...base,
      kind: 'cards',
      props: {
        cards: continuityCards(t, draft),
        note: t(`${SECTION}.backupNote.${standing.key}`, { names: standing.names }),
      },
      on: { toggle: name => set(toggleBackupAt(draft, name)) },
    }
  }

  return {
    ...base,
    kind: 'review',
    props: {
      rows: reviewRows(t, draft),
      empties: [t(`${BASE}.review.none`), t(`${BASE}.review.noBackup`)],
    },
    on: {},
  }
}

const save = async (systemAPI, project, infra) =>
  normalizeInfrastructure(
    await systemAPI.projectSetInfrastructure({
      projectID: String(project.projectID),
      entries: infra.entries,
      backup: infra.backup,
      backupAt: infra.backupAt,
    }),
  )

const idsOf = (entries, names) => entries.filter(e => e.id && has(names, e.name)).map(e => e.id)

// Saves the declaration with the backup locations that already have an ID;
// when the backups sit on an environment added here, a second save names it
// once the first has given it an ID. Each is undone by what was there before.
export const applySteps = (draft, { project, systemAPI, t }) => {
  if (!changed(draft)) return []
  const entries = entriesOf(draft)
  const at = backupNamesOf(draft)
  const backup = at.length > 0
  const known = idsOf(entries, at)
  let first = null
  const steps = [
    {
      label: t(`${BASE}.apply.save`, { count: entries.length }, entries.length),
      run: async () => {
        first = await save(systemAPI, project, { entries, backup, backupAt: known })
        return first
      },
      undo: () => save(systemAPI, project, draft.live),
    },
  ]
  if (known.length < at.length)
    steps.push({
      label: t(`${BASE}.apply.backupAt`, { names: at.join(', ') }),
      run: () => save(systemAPI, project, { ...first, backupAt: idsOf(first.entries, at) }),
      undo: () => save(systemAPI, project, first),
    })
  return steps
}

export default {
  key: '1.6',
  stage: 'setup',
  section: 'infraProviders',
  icon: resourceKind('console:infra-provider').icon,
  hue: resourceKind('console:infra-provider').hue,
  steps: STEPS.map(key => ({
    label: `${BASE}.steps.${key}.label`,
    subtitle: `${BASE}.steps.${key}.subtitle`,
  })),
  applyLabel: `${BASE}.applyLabel`,
  result: `${BASE}.result`,

  available: ({ editable }) => !!editable,

  async seed({ project, systemAPI }, previous) {
    return seedDraft(
      await systemAPI.projectGetInfrastructure({ projectID: String(project.projectID) }),
      previous,
    )
  },

  build: buildStep,

  applySteps,
}
