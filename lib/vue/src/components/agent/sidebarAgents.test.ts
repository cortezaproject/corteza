import { describe, expect, it } from 'vitest'
import { sidebarAgents } from './sidebarAgents'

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
})
