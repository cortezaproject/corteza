import { describe, expect, it, vi } from 'vitest'
import { loadSidebarAgents, sidebarAgents } from './sidebarAgents'

const agent = (id: string, offer: any, extra: any = {}) => ({
  agentID: id,
  status: 'active',
  canRunAgent: true,
  meta: { offer },
  ...extra,
})

const ana = { userID: '42', roles: ['5'] }

describe('sidebarAgents', () => {
  it('offers an agent offered to everyone signed in to anyone', () => {
    expect(sidebarAgents([agent('assistant', { everyone: true })], { roles: [] })).toHaveLength(1)
  })

  it('offers an agent to the roles it lists', () => {
    const all = [agent('sales', { roles: ['5'] })]
    expect(sidebarAgents(all, ana)).toHaveLength(1)
    expect(sidebarAgents(all, { userID: '43', roles: ['6'] })).toHaveLength(0)
  })

  it('offers an agent to the people it lists', () => {
    const all = [agent('mine', { users: ['42'] })]
    expect(sidebarAgents(all, ana)).toHaveLength(1)
    expect(sidebarAgents(all, { userID: '43', roles: ['5'] })).toHaveLength(0)
  })

  it('keeps an agent offered to nobody out', () => {
    expect(sidebarAgents([agent('custom', {}), agent('bare', undefined)], ana)).toEqual([])
  })

  it('leaves out an agent the person may not run, whoever it is offered to', () => {
    expect(
      sidebarAgents([agent('locked', { everyone: true }, { canRunAgent: false })], ana),
    ).toEqual([])
  })

  it('leaves out an agent that is switched off', () => {
    expect(sidebarAgents([agent('off', { everyone: true }, { status: 'inactive' })], ana)).toEqual(
      [],
    )
  })

  it('offers a bypass role holder every agent offered to anyone', () => {
    const all = [agent('sales', { roles: ['5'] }), agent('custom', {})]
    expect(sidebarAgents(all, { userID: '1', roles: ['7'] })).toHaveLength(0)
    expect(sidebarAgents(all, { userID: '1', roles: ['7'] }, true).map(a => a.agentID)).toEqual([
      'sales',
    ])
  })
})

describe('loadSidebarAgents', () => {
  const agents = { set: [agent('sales', { roles: ['5'] })] }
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
