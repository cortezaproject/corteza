import { describe, expect, it } from 'vitest'
import {
  agentFacts,
  agentState,
  grantsTools,
  ruleCount,
  handleTaken,
  isValidHandle,
  missingForInvocation,
  newAgentPayload,
  nextAgentNumber,
  slugOf,
  sortAgents,
  uniqueHandle,
} from './agents'

const MISTRAL = { llmProviderID: '50', status: 'active', config: { model: '' } }
const OLLAMA = { llmProviderID: '51', status: 'active', config: { model: 'llama3' } }

const agent = (extra = {}) => ({
  agentID: '1',
  handle: 'question-agent',
  status: 'active',
  meta: { short: 'Question Agent', description: 'Answers questions' },
  behavior: { rules: [] },
  execution: { model: { llmProviderID: '50', model: 'mistral-medium' } },
  access: { tools: [] },
  ...extra,
})

describe('invocable', () => {
  it('is active, with a provider and a model', () => {
    expect(missingForInvocation(agent(), [MISTRAL])).toEqual([])
  })

  it('names what is missing, in order', () => {
    const bare = agent({
      status: 'inactive',
      execution: { model: { llmProviderID: '0', model: '' } },
    })
    expect(missingForInvocation(bare, [MISTRAL, OLLAMA])).toEqual(['inactive', 'provider', 'model'])
  })

  it('falls back on the only active provider, and on its default model', () => {
    const unnamed = agent({ execution: { model: { llmProviderID: '0', model: '' } } })
    expect(missingForInvocation(unnamed, [MISTRAL])).toEqual(['model'])
    expect(missingForInvocation(unnamed, [OLLAMA])).toEqual([])
    expect(missingForInvocation(unnamed, [])).toEqual(['provider', 'model'])
  })

  it('takes a named provider it cannot see at its word', () => {
    const named = agent({ execution: { model: { llmProviderID: '77', model: 'x' } } })
    expect(missingForInvocation(named, [])).toEqual([])
  })
})

describe('card facts', () => {
  it('counts rules that say something', () => {
    expect(ruleCount(agent({ behavior: { rules: ['a', ' ', '', 'b'] } }))).toBe(2)
    expect(ruleCount({})).toBe(0)
  })

  it('counts a tool grant unless it refuses', () => {
    expect(grantsTools(agent())).toBe(false)
    expect(grantsTools(agent({ access: { tools: [{ name: 'x', permission: 'deny' }] } }))).toBe(
      false,
    )
    expect(grantsTools(agent({ access: { tools: [{ group: 'usage', maxRisk: 'read' }] } }))).toBe(
      true,
    )
  })

  it('reads one agent for a card', () => {
    expect(agentFacts(agent({ behavior: { rules: ['x'] } }), [MISTRAL])).toEqual({
      name: 'Question Agent',
      description: 'Answers questions',
      active: true,
      invocable: true,
      missing: [],
      rules: 1,
      tools: false,
      labels: {},
    })
    expect(agentFacts({ handle: 'h', status: 'inactive' }).name).toBe('h')
  })

  it('carries the labels an agent wears', () => {
    expect(agentFacts(agent({ labels: { gdpr: '', 'human/x': '1' } })).labels).toEqual({
      gdpr: '',
      'human/x': '1',
    })
  })

  it('reads one state: inactive, active, or active but needing what it lacks first', () => {
    expect(agentState(agentFacts(agent(), [MISTRAL]))).toEqual({ key: 'active', needs: '' })
    expect(agentState(agentFacts(agent({ status: 'inactive' }), [MISTRAL]))).toEqual({
      key: 'inactive',
      needs: '',
    })
    const noModel = agent({ execution: { model: { llmProviderID: '0', model: '' } } })
    expect(agentState(agentFacts(noModel, [MISTRAL]))).toEqual({ key: 'needs', needs: 'model' })
    expect(agentState(agentFacts(noModel, []))).toEqual({ key: 'needs', needs: 'provider' })
  })

  it('sorts by creation', () => {
    const list = [{ agentID: '30' }, { agentID: '100' }, { agentID: '4' }]
    expect(sortAgents(list).map(a => a.agentID)).toEqual(['4', '30', '100'])
  })
})

describe('handles', () => {
  it('accepts what the server accepts', () => {
    expect(['ab', 'a-b', 'a.b_c9', 'Agent-1'].every(isValidHandle)).toBe(true)
    expect(['a', '1ab', 'ab-', '-ab', 'a b', ''].some(isValidHandle)).toBe(false)
  })

  it('makes a handle from a name', () => {
    expect(slugOf('Question Agent')).toBe('question_agent')
    expect(slugOf('  Case — Agent!  ')).toBe('case_agent')
    expect(slugOf('42 things')).toBe('agent_42_things')
    expect(slugOf('Q')).toBe('agent_q')
    expect(slugOf('!!')).toBe('agent')
    expect(isValidHandle(slugOf('Agent 7'))).toBe(true)
  })

  it('numbers a handle another agent holds, ignoring case', () => {
    const agents = [{ handle: 'Agent_1' }, { handle: 'agent_1_2' }]
    expect(handleTaken('agent_1', agents)).toBe(true)
    expect(uniqueHandle('agent_1', agents)).toBe('agent_1_3')
    expect(uniqueHandle('agent_2', agents)).toBe('agent_2')
  })
})

describe('New agent', () => {
  it('takes the next free number', () => {
    const nameOf = n => `Agent ${n}`
    expect(nextAgentNumber([], nameOf)).toBe(1)
    expect(
      nextAgentNumber([{ meta: { short: 'Agent 1' } }, { meta: { short: 'agent 3' } }], nameOf),
    ).toBe(2)
  })

  it('creates an inactive agent with no description', () => {
    expect(
      newAgentPayload({ projectID: 9, name: 'Agent 2', agents: [{ handle: 'agent_2' }] }),
    ).toEqual({
      projectID: '9',
      handle: 'agent_2_2',
      status: 'inactive',
      meta: { short: 'Agent 2' },
    })
  })

  it('carries a description when New agent is given one', () => {
    expect(
      newAgentPayload({ projectID: 9, name: 'Triage', description: 'Sorts tickets' }).meta,
    ).toEqual({ short: 'Triage', description: 'Sorts tickets' })
  })

  it('carries the icon and colour New agent is given', () => {
    expect(
      newAgentPayload({ projectID: 9, name: 'Triage', icon: 'pi pi-sparkles', color: 'violet' })
        .meta,
    ).toEqual({ short: 'Triage', icon: 'pi pi-sparkles', color: 'violet' })
  })
})
