import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it, vi } from 'vitest'
import { runSteps } from '../shell'
import flow, {
  addName,
  buildStep,
  changed,
  continuityCards,
  entriesOf,
  infrastructureCards,
  poolOf,
  reviewRows,
  seedDraft,
  standingOf,
  toggleBackupAt,
  toggleProduction,
} from './infraProviders'

// The English bundle, so a key missing from it fails.
const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..', '..')
const locale = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
const t = (key, params = {}) => {
  const raw = key
    .split('.')
    .slice(1)
    .reduce((node, k) => node?.[k], locale)
  if (typeof raw !== 'string') throw new Error(`missing ${key}`)
  return `${key}${Object.keys(params).length ? JSON.stringify(params) : ''}`
}

const stored = () => ({
  entries: [
    {
      id: 'a',
      name: 'Hetzner — Helsinki',
      production: true,
      selfHosted: true,
      failover: 'Falkenstein',
    },
    { id: 'b', name: 'OVHcloud — Roubaix' },
  ],
  backup: true,
  backupAt: ['b'],
})

const apply = (draft, patch) => Object.assign(draft, patch)

describe('infraProviders flow', () => {
  it('opens on the declaration, by name, with the suggestions after it', () => {
    const draft = seedDraft(stored())
    expect(draft.production).toEqual(['Hetzner — Helsinki'])
    expect(draft.backupAt).toEqual(['OVHcloud — Roubaix'])
    expect(changed(draft)).toBe(false)
    const pool = poolOf(draft)
    expect(pool.slice(0, 2).map(p => p.origin)).toEqual(['declared', 'declared'])
    expect(pool.find(p => p.name === 'AWS').origin).toBe('suggestion')
    expect(pool.some(p => p.name === 'Hetzner')).toBe(false)

    const cards = infrastructureCards(t, draft)
    expect(cards[0]).toMatchObject({
      on: true,
      tag: t('project.console.infraProviders.companion.tags.declared'),
    })
    expect(cards.find(c => c.key === 'AWS')).toMatchObject({ on: false, tag: '' })
  })

  it('a typed name already there is ticked, any other is added and ticked', () => {
    const draft = seedDraft(stored())
    apply(draft, addName(draft, 'ovhcloud — roubaix'))
    expect(draft.added).toEqual([])
    expect(draft.production).toContain('OVHcloud — Roubaix')

    apply(draft, addName(draft, ' Scaleway — Paris '))
    expect(draft.added).toEqual(['Scaleway — Paris'])
    expect(entriesOf(draft).at(-1)).toEqual({
      id: '',
      name: 'Scaleway — Paris',
      production: true,
      selfHosted: false,
      failover: '',
    })
  })

  it('declares a suggestion only once it runs production or holds backups', () => {
    const draft = seedDraft(stored())
    expect(entriesOf(draft).map(e => e.name)).toEqual(['Hetzner — Helsinki', 'OVHcloud — Roubaix'])
    apply(draft, toggleBackupAt(draft, 'AWS'))
    expect(entriesOf(draft).at(-1)).toEqual({
      id: '',
      name: 'AWS',
      production: false,
      selfHosted: false,
      failover: '',
    })
    apply(draft, toggleBackupAt(draft, 'AWS'))
    apply(draft, toggleProduction(draft, 'OVHcloud — Roubaix'))
    expect(entriesOf(draft).map(e => e.name)).toEqual(['Hetzner — Helsinki', 'OVHcloud — Roubaix'])
  })

  it('says where the backups stand, and reviews it', () => {
    const draft = seedDraft(stored())
    expect(standingOf(draft).key).toBe('offProduction')
    apply(draft, toggleProduction(draft, 'OVHcloud — Roubaix'))
    expect(standingOf(draft).key).toBe('allProduction')
    expect(continuityCards(t, draft).find(c => c.key === 'OVHcloud — Roubaix')).toMatchObject({
      on: true,
      tag: t('project.console.infraProviders.runsProductionTag'),
    })
    expect(reviewRows(t, draft)[1]).toMatchObject({ key: 'backups', warn: true })

    apply(draft, toggleBackupAt(draft, 'OVHcloud — Roubaix'))
    expect(reviewRows(t, draft)[1].value).toBe(
      'project.console.infraProviders.companion.review.noBackup',
    )
  })

  it('saves once when the backups sit on declared environments', async () => {
    const draft = seedDraft(stored())
    apply(draft, toggleProduction(draft, 'OVHcloud — Roubaix'))
    const systemAPI = { projectSetInfrastructure: vi.fn(async x => x) }
    const ctx = { project: { projectID: '11' }, systemAPI, t }

    const steps = flow.applySteps(draft, ctx)
    expect(steps).toHaveLength(1)
    expect((await runSteps(steps)).ok).toBe(true)
    expect(systemAPI.projectSetInfrastructure).toHaveBeenCalledWith({
      projectID: '11',
      entries: [
        {
          id: 'a',
          name: 'Hetzner — Helsinki',
          production: true,
          selfHosted: true,
          failover: 'Falkenstein',
        },
        { id: 'b', name: 'OVHcloud — Roubaix', production: true, selfHosted: false, failover: '' },
      ],
      backup: true,
      backupAt: ['b'],
    })
    expect(flow.applySteps(seedDraft(stored()), ctx)).toEqual([])
  })

  it('names a backup location added here once the first save gave it an ID', async () => {
    const draft = seedDraft(stored())
    apply(draft, toggleBackupAt(draft, 'OVHcloud — Roubaix'))
    apply(draft, toggleBackupAt(draft, 'AWS'))
    const systemAPI = {
      projectSetInfrastructure: vi.fn(async x => ({
        ...x,
        entries: x.entries.map(e => ({ ...e, id: e.id || 'n1' })),
      })),
    }
    const steps = flow.applySteps(draft, { project: { projectID: '11' }, systemAPI, t })
    expect(steps).toHaveLength(2)
    expect((await runSteps(steps)).ok).toBe(true)
    const calls = systemAPI.projectSetInfrastructure.mock.calls.map(c => c[0])
    expect(calls[0].backupAt).toEqual([])
    expect(calls[1]).toMatchObject({ backup: true, backupAt: ['n1'] })
    expect(calls[1].entries.at(-1)).toEqual({
      id: 'n1',
      name: 'AWS',
      production: false,
      selfHosted: false,
      failover: '',
    })
  })

  it('puts the declaration back when the second save fails', async () => {
    const draft = seedDraft(stored())
    apply(draft, toggleBackupAt(draft, 'AWS'))
    let n = 0
    const systemAPI = {
      projectSetInfrastructure: vi.fn(async x => {
        n += 1
        if (n === 2) throw new Error('refused')
        return { ...x, entries: x.entries.map(e => ({ ...e, id: e.id || 'n1' })) }
      }),
    }
    const result = await runSteps(
      flow.applySteps(draft, { project: { projectID: '11' }, systemAPI, t }),
    )
    expect(result.ok).toBe(false)
    expect(systemAPI.projectSetInfrastructure.mock.calls[2][0]).toMatchObject({
      entries: stored().entries.map(e => ({
        ...e,
        production: !!e.production,
        selfHosted: !!e.selfHosted,
        failover: e.failover || '',
      })),
      backupAt: ['b'],
    })
  })

  it('seeds from the project and builds each step as a kind the shell knows', async () => {
    const systemAPI = { projectGetInfrastructure: vi.fn().mockResolvedValue(stored()) }
    const draft = await flow.seed({ project: { projectID: '11' }, systemAPI })
    expect(systemAPI.projectGetInfrastructure).toHaveBeenCalledWith({ projectID: '11' })
    const built = [1, 2, 3].map(n => buildStep(n, { draft, set: () => {}, t }))
    expect(built.map(b => b.kind)).toEqual(['cards', 'cards', 'review'])
    expect(built[0].props.add.label).toBe(t('project.console.infraProviders.add'))
    expect(flow.steps.map(s => t(s.label))).toHaveLength(3)
    expect(t(flow.applyLabel) && t(flow.result)).toBeTruthy()
  })
})
