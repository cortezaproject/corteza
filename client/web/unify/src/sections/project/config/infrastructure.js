// What a project declares about its infrastructure (`projectGetInfrastructure`):
// the entries it runs on or keeps backups on, each `production` or not,
// self-hosted or managed and with the failover target it declares, whether
// backup and restore are available, and the entries the backups sit on.

// Names offered while typing a new entry. A suggestion is only a name; what an
// entry is declared to be is up to the project.
export const INFRA_SUGGESTIONS = [
  'AWS',
  'Microsoft Azure',
  'Google Cloud',
  'OVHcloud',
  'Hetzner',
  'Scaleway',
  'DigitalOcean',
  'IONOS',
  'On-premise',
]

export const emptyInfrastructure = () => ({ entries: [], backup: false, backupAt: [] })

export const normalizeInfrastructure = raw => ({
  entries: (raw?.entries || []).map(e => ({
    id: String(e.id || ''),
    name: String(e.name || ''),
    production: !!e.production,
    selfHosted: !!e.selfHosted,
    failover: String(e.failover || ''),
  })),
  backup: !!raw?.backup,
  backupAt: (raw?.backupAt || []).map(String),
})

const nameKey = name =>
  String(name || '')
    .trim()
    .toLowerCase()

// Whether `name` can be added: not blank and not already an entry.
export const canAddEntry = (infra, name) =>
  !!nameKey(name) && !(infra?.entries || []).some(e => nameKey(e.name) === nameKey(name))

// `infra` with a new entry named `name`, running production.
export const addEntry = (infra, name) => ({
  ...infra,
  entries: [
    ...infra.entries,
    { id: '', name: String(name).trim(), production: true, selfHosted: false, failover: '' },
  ],
})

// `infra` without entry `id`, nor its backup location.
export const removeEntry = (infra, id) => ({
  ...infra,
  entries: infra.entries.filter(e => e.id !== id),
  backupAt: infra.backupAt.filter(x => x !== id),
})

export const setProduction = (infra, id, production) => ({
  ...infra,
  entries: infra.entries.map(e => (e.id === id ? { ...e, production } : e)),
})

const setEntry = (infra, id, patch) => ({
  ...infra,
  entries: infra.entries.map(e => (e.id === id ? { ...e, ...patch } : e)),
})

export const setSelfHosted = (infra, id, selfHosted) => setEntry(infra, id, { selfHosted })

export const setFailover = (infra, id, failover) =>
  setEntry(infra, id, { failover: String(failover || '').trim() })

// Whether entry `e` runs production with no failover target declared.
export const lacksFailover = e => e.production && !e.failover.trim()

export const toggleBackupAt = (infra, id, on) => ({
  ...infra,
  backupAt: on ? [...new Set([...infra.backupAt, id])] : infra.backupAt.filter(x => x !== id),
})

// What the backup locations add up to: none chosen, all of them also running
// production, or at least one off production.
export const backupStanding = infra => {
  const at = infra.entries.filter(e => infra.backupAt.includes(e.id))
  if (!at.length) return { key: 'none', names: '' }
  const names = at.map(e => e.name).join(', ')
  return { key: at.some(e => !e.production) ? 'offProduction' : 'allProduction', names }
}

export const productionCount = infra => infra.entries.filter(e => e.production).length

// The suggestions not entered yet.
export const untakenSuggestions = infra => INFRA_SUGGESTIONS.filter(s => canAddEntry(infra, s))
