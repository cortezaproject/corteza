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
