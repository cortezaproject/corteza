import { createMockSystemAPI, createTestPinia } from '@planetcrust/human-test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ROLE_KEYS } from '../config/projectRoles'
import { useConsoleStore } from './console'
import { useCopilotStore } from './copilot'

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

describe('co-pilot store', () => {
  let api, copilot, consoleStore

  beforeEach(() => {
    api = createMockSystemAPI()
    createTestPinia({ $SystemAPI: api })
    api.projectListRoles = vi.fn().mockResolvedValue({ set: ROLE_KEYS.map(r => row(r)) })
    api.projectListMembers = vi.fn().mockResolvedValue({ set: [] })
    api.userList = vi.fn().mockResolvedValue({ set: [] })
    api.userRead = vi.fn().mockResolvedValue(null)
    api.projectAddMember = vi.fn().mockResolvedValue({})
    copilot = useCopilotStore()
    consoleStore = useConsoleStore()
  })

  const open = () => copilot.open('1.1', '10', { project, consoleStore })
  const ctx = () => ({ project, consoleStore, t, words })

  it('opens on step 1, clears the banner, and keeps the draft when closed', async () => {
    copilot.$patch({ banner: { key: '1.1', root: '10', message: 'x' } })
    expect(copilot.bannerFor('10', '1.1').message).toBe('x')
    await open()
    expect(copilot.active).toEqual({ key: '1.1', root: '10' })
    expect(copilot.step).toBe(1)
    expect(copilot.bannerFor('10', '1.1')).toBeNull()

    copilot.patch({ duties: [] })
    copilot.goStep(3)
    copilot.close()
    expect(copilot.active).toBeNull()
    expect(copilot.draftFor('10', '1.1').duties).toEqual([])

    await open()
    expect(copilot.step).toBe(1)
    expect(copilot.draft.duties).toEqual([])
  })

  it('re-reads people from the project each time it opens', async () => {
    await open()
    copilot.patch({ holders: { ...copilot.draft.holders, builder: ['99'] } })
    copilot.close()
    api.projectListRoles.mockResolvedValue({
      set: ROLE_KEYS.map(r => row(r, r === 'builder' ? ['5'] : [])),
    })
    await open()
    expect(copilot.draft.holders.builder).toEqual(['5'])
  })

  it('closes the Why panel and clears the hint on every step change', async () => {
    await open()
    copilot.toggleWhy()
    copilot.setHint('x')
    copilot.goStep(2)
    expect(copilot.whyOpen).toBe(false)
    expect(copilot.hint).toBe('')
  })

  it('keeps the depth per flow', async () => {
    await open()
    expect(copilot.depth).toBe('plain')
    copilot.setDepth('technical')
    copilot.close()
    await open()
    expect(copilot.depth).toBe('technical')
  })

  it('closes on a full apply and leaves the banner', async () => {
    await open()
    copilot.patch({ holders: { ...copilot.draft.holders, builder: ['8'] } })
    copilot.goStep(5)
    const result = await copilot.apply(ctx(), 'Applied to this project.')
    expect(result.ok).toBe(true)
    expect(api.projectAddMember).toHaveBeenCalledWith({
      projectID: '10',
      userID: '8',
      role: 'builder',
    })
    expect(copilot.active).toBeNull()
    expect(copilot.step).toBe(1)
    expect(copilot.bannerFor('10', '1.1').message).toBe('Applied to this project.')
  })

  it('stays open on a failure, with the draft rebased on what went through', async () => {
    await open()
    copilot.patch({
      holders: { ...copilot.draft.holders, 'project-owner': ['8'], builder: ['9'] },
    })
    api.projectAddMember = vi.fn(async ({ userID }) => {
      if (userID === '9') throw new Error('refused')
      api.projectListRoles.mockResolvedValue({
        set: ROLE_KEYS.map(r => row(r, r === 'project-owner' ? ['8'] : [])),
      })
    })
    copilot.goStep(5)
    const result = await copilot.apply(ctx(), 'done')
    expect(result.ok).toBe(false)
    expect(result.applied.map(s => s.label)).toEqual(['project.console.copilot.roles.apply.add'])
    expect(copilot.active).not.toBeNull()
    expect(copilot.step).toBe(5)
    expect(copilot.bannerFor('10', '1.1')).toBeNull()
    expect(copilot.draft.holders.builder).toEqual(['9'])
    expect(copilot.draft.live.holders['project-owner']).toEqual(['8'])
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

describe('co-pilot store — a flow launched from another', () => {
  const nsProject = { projectID: '11', rootProjectID: '10', config: { namespaceID: '900' } }
  let copilot, composeAPI, ctx

  beforeEach(async () => {
    createTestPinia({ $SystemAPI: createMockSystemAPI() })
    copilot = useCopilotStore()
    composeAPI = composeFake()
    ctx = { project: nsProject, composeAPI, t, pageID: '201' }
    await copilot.open('6.2', '10', ctx)
    copilot.patch({ picks: ['Content', 'Chart'] })
    copilot.goStep(3)
    copilot.toggleWhy()
  })

  it('goes back to the caller on its step, its draft as it was, once closed', async () => {
    await copilot.launch('6.9', '10', ctx)
    expect(copilot.active).toEqual({ key: '6.9', root: '10' })
    expect(copilot.step).toBe(1)
    expect(copilot.callers).toEqual([{ key: '6.2', root: '10', step: 3 }])
    copilot.goStep(4)

    copilot.close()
    expect(copilot.active).toEqual({ key: '6.2', root: '10' })
    expect(copilot.step).toBe(3)
    expect(copilot.whyOpen).toBe(false)
    expect(copilot.callers).toEqual([])
    expect(copilot.draft.picks).toEqual(['Content', 'Chart'])
    expect(copilot.draft.added).toEqual([])

    copilot.close()
    expect(copilot.active).toBeNull()
  })

  it('goes back once applied, the caller resuming with what was added, and no banner', async () => {
    await copilot.launch('6.9', '10', ctx)
    copilot.patch({ answers: { title: 'Read me', body: 'Hello' } })
    copilot.goStep(5)
    const result = await copilot.apply(ctx, 'Content added to Student.')
    expect(result.ok).toBe(true)
    expect(composeAPI.pageUpdate).toHaveBeenCalledTimes(1)
    expect(copilot.active).toEqual({ key: '6.2', root: '10' })
    expect(copilot.step).toBe(3)
    expect(copilot.banner).toBeNull()
    expect(copilot.draft.picks).toEqual(['Content', 'Chart'])
    expect(copilot.draft.added).toEqual([
      { pageID: '201', kind: 'Content', blockIDs: ['10'], titles: ['Read me'] },
    ])
    // Content goes above every other block.
    expect(copilot.draft.entries[0].placed.map(b => b.blockID)).toEqual(['10', '1'])
  })

  it('keeps the launched flow open on a failed apply, the caller still waiting', async () => {
    await copilot.launch('6.9', '10', ctx)
    composeAPI.pageUpdate.mockRejectedValueOnce(new Error('refused'))
    const result = await copilot.apply(ctx, 'x')
    expect(result.ok).toBe(false)
    expect(copilot.active).toEqual({ key: '6.9', root: '10' })
    expect(copilot.callers).toHaveLength(1)
  })

  it('goes back to each caller in turn when launches nest', async () => {
    await copilot.launch('6.9', '10', ctx)
    copilot.goStep(2)
    await copilot.launch('6.6', '10', {
      ...ctx,
      composeAPI: { ...composeAPI, chartList: vi.fn(async () => ({ set: [] })) },
    })
    expect(copilot.callers.map(c => [c.key, c.step])).toEqual([
      ['6.2', 3],
      ['6.9', 2],
    ])
    copilot.close()
    expect([copilot.active.key, copilot.step]).toEqual(['6.9', 2])
    copilot.close()
    expect([copilot.active.key, copilot.step]).toEqual(['6.2', 3])
    copilot.close()
    expect(copilot.active).toBeNull()
  })

  it('a flow opened on its own forgets the callers', async () => {
    await copilot.launch('6.9', '10', ctx)
    await copilot.open('6.1', '10', ctx)
    expect(copilot.callers).toEqual([])
    copilot.close()
    expect(copilot.active).toBeNull()
  })

  it('stays on the caller when the launched flow cannot open', async () => {
    composeAPI.pageRead.mockRejectedValueOnce(new Error('gone'))
    await expect(copilot.launch('6.9', '10', ctx)).rejects.toThrow('gone')
    expect(copilot.active).toEqual({ key: '6.2', root: '10' })
    expect(copilot.step).toBe(3)
    expect(copilot.callers).toEqual([])
  })

  it('launching with nothing open opens the flow on its own', async () => {
    copilot.close()
    await copilot.launch('6.9', '10', ctx)
    expect(copilot.active).toEqual({ key: '6.9', root: '10' })
    expect(copilot.callers).toEqual([])
  })

  it('leaves the banner with what each step resolved to after a full apply', async () => {
    copilot.goStep(4)
    const result = await copilot.apply(ctx, 'drawn')
    expect(result).toEqual({ ok: true, applied: [] })
    expect(copilot.active).toBeNull()
    expect(copilot.bannerFor('10', '6.2')).toEqual({
      key: '6.2',
      root: '10',
      message: 'drawn',
      applied: [],
    })
  })
})
