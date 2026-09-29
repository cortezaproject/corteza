import { createMockSystemAPI, createTestPinia } from '@planetcrust/human-test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  landingFor,
  liveVersion,
  operationsVersion,
  toVersion,
  useConsoleStore,
  versionLabel,
  versionState,
  workingVersion,
} from './console'

const row = (id, extra = {}) => ({
  projectID: id,
  status: 'draft',
  meta: { short: `Project ${id}` },
  updatedAt: '2026-09-01T10:00:00Z',
  ...extra,
})

describe('version mapping', () => {
  it('reads a revision status as current, draft or archive', () => {
    expect(versionState('active')).toBe('active')
    expect(versionState('draft')).toBe('draft')
    expect(versionState('deprecated')).toBe('archive')
    expect(versionState('archived')).toBe('archive')
  })

  // The original row is revision 0; people count versions from v1.
  it('labels revisions from v1', () => {
    expect(versionLabel({})).toBe('v1')
    expect(versionLabel({ revision: 2 })).toBe('v3')
    expect(toVersion(row('7', { revision: 1, status: 'active' }))).toEqual({
      id: '7',
      label: 'v2',
      state: 'active',
      revision: 1,
      status: 'active',
    })
  })
})

// Versions come newest first, as versionsFor returns them.
const v = (id, state) => ({ id, label: `v${id}`, state })

describe('landing', () => {
  it('opens Operations on the live version when there is one', () => {
    expect(landingFor([v('3', 'draft'), v('2', 'active'), v('1', 'archive')])).toEqual({
      id: '2',
      stage: 'operations',
    })
    expect(landingFor([v('1', 'active')])).toEqual({ id: '1', stage: 'operations' })
  })

  it('opens Setup on the draft when nothing is live', () => {
    expect(landingFor([v('1', 'draft')])).toEqual({ id: '1', stage: 'setup' })
    expect(landingFor([v('2', 'archive'), v('1', 'draft')])).toEqual({ id: '1', stage: 'setup' })
  })

  it('falls back to the newest version, and to nothing without versions', () => {
    expect(landingFor([v('2', 'archive'), v('1', 'archive')])).toEqual({ id: '2', stage: 'setup' })
    expect(landingFor([])).toBeNull()
  })

  it('opens Operations on the live version, else on the draft', () => {
    expect(operationsVersion([v('3', 'draft'), v('2', 'active')]).id).toBe('2')
    expect(operationsVersion([v('1', 'draft')]).id).toBe('1')
    expect(operationsVersion([v('2', 'archive'), v('1', 'draft')]).id).toBe('1')
    expect(operationsVersion([v('2', 'archive'), v('1', 'archive')]).id).toBe('2')
    expect(operationsVersion([])).toBeNull()
  })

  it('picks the live and the working version', () => {
    const chain = [v('3', 'draft'), v('2', 'active')]
    expect(liveVersion(chain).id).toBe('2')
    expect(workingVersion(chain).id).toBe('3')
    expect(liveVersion([v('1', 'draft')])).toBeNull()
    expect(workingVersion([v('2', 'active'), v('1', 'archive')]).id).toBe('2')
  })
})

describe('useConsoleStore', () => {
  let api

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api, $Auth: { user: { userID: 'U1' } } })
  })

  // Mine is every chain the user is a member of; membership lives on the
  // chain's root, so a revision head is matched through its root.
  it('scopes the landing to chains the user is a member of', async () => {
    api.projectList = vi.fn().mockResolvedValue({
      set: [row('1'), row('2'), row('12', { rootProjectID: '10', revision: 1 })],
    })
    api.projectListMembers = vi.fn(({ projectID }) =>
      Promise.resolve({
        set: projectID === '2' ? [{ userID: 'U2', rolePreset: 'developer' }] : [{ userID: 'U1' }],
      }),
    )
    const store = useConsoleStore()
    await store.load()

    expect(api.projectList).toHaveBeenCalledWith(expect.objectContaining({ headsOnly: true }))
    expect(api.projectListMembers.mock.calls.map(([a]) => a.projectID).sort()).toEqual([
      '1',
      '10',
      '2',
    ])
    expect(store.scopedProjects.map(p => p.projectID)).toEqual(['1', '12'])
    store.setScope('all')
    expect(store.scopedProjects).toHaveLength(3)
    expect(store.scopeCounts).toEqual({ mine: 2, all: 3 })
  })

  it('opens a revision with its chain as versions, newest first', async () => {
    api.projectRead = vi.fn().mockResolvedValue(row('11', { rootProjectID: '10', revision: 1 }))
    api.projectListRevisions = vi.fn().mockResolvedValue({
      set: [
        row('10', { status: 'deprecated' }),
        row('11', { rootProjectID: '10', revision: 1, status: 'active' }),
        row('12', { rootProjectID: '10', revision: 2, status: 'draft' }),
      ],
    })
    const store = useConsoleStore()
    const project = await store.fetchProject('11')

    expect(api.projectListMembers).toHaveBeenCalledWith({ projectID: '10' })
    expect(store.versionsFor(project).map(v => [v.id, v.label, v.state])).toEqual([
      ['12', 'v3', 'draft'],
      ['11', 'v2', 'active'],
      ['10', 'v1', 'archive'],
    ])
  })

  it('creates a draft from a name and description and lists it first', async () => {
    api.projectCreate = vi.fn().mockResolvedValue(row('5', { meta: { short: 'Fleet' } }))
    const store = useConsoleStore()
    const project = await store.create({ name: ' Fleet ', description: ' Routes ' })

    expect(api.projectCreate).toHaveBeenCalledWith({
      status: 'draft',
      meta: { short: 'Fleet', description: 'Routes' },
    })
    expect(project.name).toBe('Fleet')
    expect(store.heads[0].projectID).toBe('5')

    await store.create({ name: 'Depot', icon: 'pi pi-truck', color: 'orange' })
    expect(api.projectCreate).toHaveBeenLastCalledWith({
      status: 'draft',
      meta: { short: 'Depot', description: '', icon: 'pi pi-truck', color: 'orange' },
    })
  })

  // Name and description live in meta; the rest of it rides along untouched.
  it('updates name and description without dropping the rest of meta', async () => {
    api.projectRead = vi.fn().mockResolvedValue(row('5', { meta: { short: 'A', extra: 'kept' } }))
    const store = useConsoleStore()
    await store.fetchProject('5')
    await store.update('5', { name: 'B', description: 'D' })

    expect(api.projectUpdate).toHaveBeenCalledWith(
      expect.objectContaining({
        projectID: '5',
        meta: expect.objectContaining({ short: 'B', description: 'D', extra: 'kept' }),
      }),
    )
  })

  it('counts each Manage category across the chain', async () => {
    api.projectIncidentList = vi.fn().mockResolvedValue({ set: [{}, {}] })
    api.projectTaskList = vi.fn().mockRejectedValue(new Error('nope'))
    const store = useConsoleStore()
    const project = { projectID: '11', rootProjectID: '10' }
    await store.loadManageCounts(project)

    expect(api.projectIncidentList).toHaveBeenCalledWith({ projectID: '10', limit: 500 })
    expect(store.manageCounts(project)).toEqual({ incidents: 2 })
  })
})
