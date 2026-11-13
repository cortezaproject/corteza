import { describe, expect, it, vi } from 'vitest'
import { loadSidebarAgents, sidebarAgents } from './sidebarAgents'

const agent = (id: string, meta: any, status = 'active') => ({ agentID: id, status, meta })

describe('sidebarAgents', () => {
  it('offers a shipped agent with no roles to everyone, and narrows it when roles are listed', () => {
    const all = [
      agent('assistant', { system: 'human_assistant' }),
      agent('narrowed', { system: 'other', sidebarRoles: ['9'] }),
    ]
    expect(sidebarAgents(all, ['5']).map(a => a.agentID)).toEqual(['assistant'])
    expect(sidebarAgents(all, ['9']).map(a => a.agentID)).toEqual(['assistant', 'narrowed'])
  })

  it('keeps a custom agent with no roles out of the drawer', () => {
    expect(sidebarAgents([agent('custom', {})], ['5'])).toEqual([])
  })

  it('leaves out an agent that is switched off', () => {
    expect(sidebarAgents([agent('off', { system: 'human_assistant' }, 'inactive')], ['5'])).toEqual(
      [],
    )
  })

  it('offers a custom agent to the roles it lists', () => {
    const all = [agent('sales', { sidebarRoles: ['5'] })]
    expect(sidebarAgents(all, ['5'])).toHaveLength(1)
    expect(sidebarAgents(all, ['6'])).toHaveLength(0)
  })

  it('offers a bypass role holder every agent offered to anyone', () => {
    const all = [agent('sales', { sidebarRoles: ['5'] }), agent('custom', {})]
    expect(sidebarAgents(all, ['2'])).toHaveLength(0)
    expect(sidebarAgents(all, ['7'], true).map(a => a.agentID)).toEqual(['sales'])
  })
})

describe('loadSidebarAgents', () => {
  const agents = { set: [agent('sales', { sidebarRoles: ['5'] })] }
  const user = { userID: '42', roles: ['7'] }

  it("asks which of the person's roles bypass, and offers every agent when one does", async () => {
    const roleList = vi.fn().mockResolvedValue({ set: [{ roleID: '7', isBypass: true }] })
    const out = await loadSidebarAgents({ agentList: async () => agents, roleList }, user)
    expect(roleList).toHaveBeenCalledWith({ memberID: '42', limit: 0 })
    expect(out).toHaveLength(1)
  })

  it("offers only the agents for the person's roles when none bypasses", async () => {
    const roleList = async () => ({ set: [{ roleID: '7', isBypass: false }] })
    expect(await loadSidebarAgents({ agentList: async () => agents, roleList }, user)).toHaveLength(
      0,
    )
  })

  it('takes someone who may not list roles as holding no bypass role', async () => {
    const roleList = async () => {
      throw new Error('not allowed to list roles')
    }
    expect(await loadSidebarAgents({ agentList: async () => agents, roleList }, user)).toHaveLength(
      0,
    )
  })
})
