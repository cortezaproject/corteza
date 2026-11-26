import { describe, expect, it, vi } from 'vitest'
import {
  loadSidebarAgents,
  offeredIn,
  placeChoices,
  sidebarAgents,
  startingAgent,
} from './sidebarAgents'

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

describe('places', () => {
  const shipped = agent('1', { everyone: true }, { handle: 'human_assistant' })
  const guide = agent('2', { everyone: true }, { handle: 'catalogue_guide' })
  const homeOnly = agent('3', { everyone: true, notIn: ['assistant'] }, { handle: 'home_helper' })
  const all = [guide, homeOnly, shipped]
  const ids = (list: any[]) => list.map(a => a.agentID)

  it('offers an agent in every place but those it is left out of', () => {
    expect(offeredIn(guide, 'home')).toBe(true)
    expect(offeredIn(homeOnly, 'home')).toBe(true)
    expect(offeredIn(homeOnly, 'assistant')).toBe(false)
  })

  it('keeps an agent left out of every place out of the list', () => {
    const nowhere = agent('4', { everyone: true, notIn: ['home', 'assistant'] })
    expect(sidebarAgents([nowhere, guide], ana).map(a => a.agentID)).toEqual(['2'])
  })

  it("starts with the instance's agent when it is offered there", () => {
    expect(startingAgent(all, 'home', '3')?.agentID).toBe('3')
  })

  it('starts with the shipped assistant when the chosen agent is not offered there', () => {
    expect(startingAgent(all, 'assistant', '3')?.agentID).toBe('1')
    expect(startingAgent(all, 'assistant')?.agentID).toBe('1')
  })

  it('starts with the first agent offered there when the shipped one is not', () => {
    expect(startingAgent([guide, homeOnly], 'assistant')?.agentID).toBe('2')
    expect(startingAgent([homeOnly], 'assistant')).toBeNull()
  })

  it('lists the starting agent first, then the others offered there', () => {
    expect(ids(placeChoices(all, 'home', { agentID: '3' }))).toEqual(['3', '2', '1'])
    expect(ids(placeChoices(all, 'assistant'))).toEqual(['1', '2'])
  })

  it('lists only the starting agent while nobody may pick', () => {
    expect(ids(placeChoices(all, 'home', { agentID: '2', pickDisabled: true }))).toEqual(['2'])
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

  it('reads once for callers that ask together, and again afterwards', async () => {
    const agentList = vi.fn().mockResolvedValue(agents)
    const roleList = vi.fn().mockResolvedValue({ set: [{ roleID: '7', isBypass: true }] })
    const api = { agentList, roleList }

    const [a, b] = await Promise.all([loadSidebarAgents(api, user), loadSidebarAgents(api, user)])
    expect(a).toEqual(b)
    expect(agentList).toHaveBeenCalledTimes(1)
    expect(roleList).toHaveBeenCalledTimes(1)

    await loadSidebarAgents(api, user)
    expect(agentList).toHaveBeenCalledTimes(2)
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
