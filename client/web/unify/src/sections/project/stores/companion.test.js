import { createMockSystemAPI, createTestPinia } from '@planetcrust/human-test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ROLE_KEYS } from '../config/projectRoles'
import { useConsoleStore } from './console'
import { useCompanionStore } from './companion'

const row = (role, userIDs = []) => ({
  role,
  implicit: role === 'organisation-owner',
  userIDs,
  capabilities: { setup: ['read'] },
  defaults: { setup: ['read'] },
})

const t = key => key
const words = { roleName: r => r, userName: id => id }
const project = { projectID: '11', rootProjectID: '10' }

describe('companion store', () => {
  let api, companion, consoleStore

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    api.projectListRoles = vi.fn().mockResolvedValue({ set: ROLE_KEYS.map(r => row(r)) })
    api.projectListMembers = vi.fn().mockResolvedValue({ set: [] })
    api.userList = vi.fn().mockResolvedValue({ set: [] })
    api.userRead = vi.fn().mockResolvedValue(null)
    api.projectAddMember = vi.fn().mockResolvedValue({})
    companion = useCompanionStore()
    consoleStore = useConsoleStore()
  })

  const open = () => companion.open('1.1', '10', { project, consoleStore })
  const ctx = () => ({ project, consoleStore, t, words })

  it('opens on step 1, clears the banner, and keeps the draft when closed', async () => {
    companion.$patch({ banner: { key: '1.1', root: '10', message: 'x' } })
    expect(companion.bannerFor('10', '1.1').message).toBe('x')
    await open()
    expect(companion.active).toEqual({ key: '1.1', root: '10' })
    expect(companion.step).toBe(1)
    expect(companion.bannerFor('10', '1.1')).toBeNull()

    companion.patch({ duties: [] })
    companion.goStep(3)
    companion.close()
    expect(companion.active).toBeNull()
    expect(companion.draftFor('10', '1.1').duties).toEqual([])

    await open()
    expect(companion.step).toBe(1)
    expect(companion.draft.duties).toEqual([])
  })

  it('re-reads people from the project each time it opens', async () => {
    await open()
    companion.patch({ holders: { ...companion.draft.holders, builder: ['99'] } })
    companion.close()
    api.projectListRoles.mockResolvedValue({
      set: ROLE_KEYS.map(r => row(r, r === 'builder' ? ['5'] : [])),
    })
    await open()
    expect(companion.draft.holders.builder).toEqual(['5'])
  })

  it('closes the Why panel and clears the hint on every step change', async () => {
    await open()
    companion.toggleWhy()
    companion.setHint('x')
    companion.goStep(2)
    expect(companion.whyOpen).toBe(false)
    expect(companion.hint).toBe('')
  })

  it('keeps the depth per flow', async () => {
    await open()
    expect(companion.depth).toBe('plain')
    companion.setDepth('technical')
    companion.close()
    await open()
    expect(companion.depth).toBe('technical')
  })

  it('closes on a full apply and leaves the banner', async () => {
    await open()
    companion.patch({ holders: { ...companion.draft.holders, builder: ['8'] } })
    companion.goStep(5)
    const result = await companion.apply(ctx(), 'Applied to this project.')
    expect(result.ok).toBe(true)
    expect(api.projectAddMember).toHaveBeenCalledWith({
      projectID: '10',
      userID: '8',
      role: 'builder',
    })
    expect(companion.active).toBeNull()
    expect(companion.step).toBe(1)
    expect(companion.bannerFor('10', '1.1').message).toBe('Applied to this project.')
  })

  it('stays open on a failure, with the draft rebased on what went through', async () => {
    await open()
    companion.patch({
      holders: { ...companion.draft.holders, 'project-owner': ['8'], builder: ['9'] },
    })
    api.projectAddMember = vi.fn(async ({ userID }) => {
      if (userID === '9') throw new Error('refused')
      api.projectListRoles.mockResolvedValue({
        set: ROLE_KEYS.map(r => row(r, r === 'project-owner' ? ['8'] : [])),
      })
    })
    companion.goStep(5)
    const result = await companion.apply(ctx(), 'done')
    expect(result.ok).toBe(false)
    expect(result.applied.map(s => s.label)).toEqual(['project.console.companion.roles.apply.add'])
    expect(companion.active).not.toBeNull()
    expect(companion.step).toBe(5)
    expect(companion.bannerFor('10', '1.1')).toBeNull()
    expect(companion.draft.holders.builder).toEqual(['9'])
    expect(companion.draft.live.holders['project-owner']).toEqual(['8'])
  })
})

// A namespace with one list page, held in memory as the compose API would.
const composeFake = () => {
  const page = {
    pageID: '201',
    namespaceID: '900',
    title: 'Student',
    selfID: '0',
    moduleID: '0',
    visible: true,
    blocks: [{ blockID: '1', kind: 'RecordList', title: 'All', options: { moduleID: '101' } }],
  }
  const layout = {
    pageLayoutID: '301',
    namespaceID: '900',
    pageID: '201',
    handle: 'primary',
    blocks: [{ blockID: '1', xywh: [0, 0, 48, 30] }],
  }
  let next = 10
  return {
    pageList: vi.fn(async () => ({ set: [page] })),
    pageLayoutListNamespace: vi.fn(async () => ({ set: [layout] })),
    moduleList: vi.fn(async () => ({ set: [{ moduleID: '101', name: 'Student' }] })),
    pageRead: vi.fn(async () => JSON.parse(JSON.stringify(page))),
    pageLayoutList: vi.fn(async () => ({ set: [JSON.parse(JSON.stringify(layout))] })),
    pageUpdate: vi.fn(async p => {
      page.blocks = p.blocks.map(b => (b.blockID === '0' ? { ...b, blockID: String(next++) } : b))
      return JSON.parse(JSON.stringify(page))
    }),
    pageLayoutUpdate: vi.fn(async l => {
      layout.blocks = l.blocks
      return l
    }),
  }
}

describe('companion store — a flow launched from another', () => {
  const nsProject = { projectID: '11', rootProjectID: '10', config: { namespaceID: '900' } }
  let companion, composeAPI, ctx

  beforeEach(async () => {
    createTestPinia({ $SystemAPI: createMockSystemAPI() })
    companion = useCompanionStore()
    composeAPI = composeFake()
    ctx = { project: nsProject, composeAPI, t, pageID: '201' }
    await companion.open('6.2', '10', ctx)
    companion.patch({ picks: ['Content', 'Chart'] })
    companion.goStep(3)
    companion.toggleWhy()
  })

  it('goes back to the caller on its step, its draft as it was, once closed', async () => {
    await companion.launch('6.9', '10', ctx)
    expect(companion.active).toEqual({ key: '6.9', root: '10' })
    expect(companion.step).toBe(1)
    expect(companion.callers).toEqual([{ key: '6.2', root: '10', step: 3 }])
    companion.goStep(4)

    companion.close()
    expect(companion.active).toEqual({ key: '6.2', root: '10' })
    expect(companion.step).toBe(3)
    expect(companion.whyOpen).toBe(false)
    expect(companion.callers).toEqual([])
    expect(companion.draft.picks).toEqual(['Content', 'Chart'])
    expect(companion.draft.added).toEqual([])

    companion.close()
    expect(companion.active).toBeNull()
  })

  it('goes back once applied, the caller resuming with what was added, and no banner', async () => {
    await companion.launch('6.9', '10', ctx)
    companion.patch({ answers: { title: 'Read me', body: 'Hello' } })
    companion.goStep(5)
    const result = await companion.apply(ctx, 'Content added to Student.')
    expect(result.ok).toBe(true)
    expect(composeAPI.pageUpdate).toHaveBeenCalledTimes(1)
    expect(companion.active).toEqual({ key: '6.2', root: '10' })
    expect(companion.step).toBe(3)
    expect(companion.banner).toBeNull()
    expect(companion.draft.picks).toEqual(['Content', 'Chart'])
    expect(companion.draft.added).toEqual([
      { pageID: '201', kind: 'Content', blockIDs: ['10'], titles: ['Read me'] },
    ])
    // Content goes above every other block.
    expect(companion.draft.entries[0].placed.map(b => b.blockID)).toEqual(['10', '1'])
  })

  it('keeps the launched flow open on a failed apply, the caller still waiting', async () => {
    await companion.launch('6.9', '10', ctx)
    composeAPI.pageUpdate.mockRejectedValueOnce(new Error('refused'))
    const result = await companion.apply(ctx, 'x')
    expect(result.ok).toBe(false)
    expect(companion.active).toEqual({ key: '6.9', root: '10' })
    expect(companion.callers).toHaveLength(1)
  })

  it('goes back to each caller in turn when launches nest', async () => {
    await companion.launch('6.9', '10', ctx)
    companion.goStep(2)
    await companion.launch('6.6', '10', {
      ...ctx,
      composeAPI: { ...composeAPI, chartList: vi.fn(async () => ({ set: [] })) },
    })
    expect(companion.callers.map(c => [c.key, c.step])).toEqual([
      ['6.2', 3],
      ['6.9', 2],
    ])
    companion.close()
    expect([companion.active.key, companion.step]).toEqual(['6.9', 2])
    companion.close()
    expect([companion.active.key, companion.step]).toEqual(['6.2', 3])
    companion.close()
    expect(companion.active).toBeNull()
  })

  it('a flow opened on its own forgets the callers', async () => {
    await companion.launch('6.9', '10', ctx)
    await companion.open('6.1', '10', ctx)
    expect(companion.callers).toEqual([])
    companion.close()
    expect(companion.active).toBeNull()
  })

  it('stays on the caller when the launched flow cannot open', async () => {
    composeAPI.pageRead.mockRejectedValueOnce(new Error('gone'))
    await expect(companion.launch('6.9', '10', ctx)).rejects.toThrow('gone')
    expect(companion.active).toEqual({ key: '6.2', root: '10' })
    expect(companion.step).toBe(3)
    expect(companion.callers).toEqual([])
  })

  it('launching with nothing open opens the flow on its own', async () => {
    companion.close()
    await companion.launch('6.9', '10', ctx)
    expect(companion.active).toEqual({ key: '6.9', root: '10' })
    expect(companion.callers).toEqual([])
  })

  it('leaves the banner with what each step resolved to after a full apply', async () => {
    companion.goStep(4)
    const result = await companion.apply(ctx, 'drawn')
    expect(result).toEqual({ ok: true, applied: [] })
    expect(companion.active).toBeNull()
    expect(companion.bannerFor('10', '6.2')).toEqual({
      key: '6.2',
      root: '10',
      message: 'drawn',
      applied: [],
    })
  })
})
