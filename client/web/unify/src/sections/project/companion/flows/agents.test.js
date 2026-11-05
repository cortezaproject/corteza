import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it, vi } from 'vitest'
import { runSteps } from '../shell'
import flow, {
  agentPayload,
  applySteps,
  buildStep,
  finalIdentity,
  handleProblem,
  knowledgeBasePayload,
  pickPreset,
  pickProvider,
  promptTemplate,
  rebaseDraft,
  redraft,
  resolve,
  RESPONSE_LIMITS,
  resultNote,
  seedDraft,
  TEMPERATURES,
  toggleGuard,
  toggleTopic,
} from './agents'

// The English bundle, so assertions read what a person reads.
const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..', '..')
const locale = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
const t = (key, params = {}, count) => {
  const raw = key
    .split('.')
    .slice(1)
    .reduce((node, k) => node?.[k], locale)
  if (typeof raw !== 'string') throw new Error(`missing ${key}`)
  let text = raw
  if (raw.includes(' | ')) {
    const forms = raw.split(' | ')
    const n = count ?? params.count
    text = forms.length === 3 ? forms[Math.min(n, 2)] : forms[n === 1 ? 0 : 1]
  }
  return text
    .replace(/\{'@'\}/g, '@')
    .replace(/\{(\w+)\}/g, (_, k) => String(params[k] ?? (k === 'n' ? count : '')))
}

const live = (extra = {}) => ({
  namespaceID: '900',
  agents: [],
  providers: [
    {
      llmProviderID: '50',
      status: 'active',
      meta: { short: 'Mistral' },
      config: { model: '' },
    },
  ],
  modules: [
    { moduleID: '101', name: 'Student' },
    { moduleID: '102', name: 'Counselor' },
  ],
  taqs: [{ automationID: '700', meta: { short: 'Nightly sweep' } }],
  workflows: [{ workflowID: '800', meta: { name: 'Escalate case' } }],
  ...extra,
})

const draftOf = (changes = {}, extra = {}) => ({ ...seedDraft(live(extra)), ...changes })

describe('seeding', () => {
  it('opens on the first preset, the only provider picked, nothing ticked', () => {
    const d = seedDraft(live())
    expect(d.preset).toBe('answer')
    expect(d.providerID).toBe('50')
    expect(d.model).toBe('')
    expect(d.topics).toEqual([])
    expect(d.providers).toEqual([{ id: '50', name: 'Mistral', model: '' }])
    expect(d.taqs).toEqual([{ id: '700', name: 'Nightly sweep' }])
    expect(d.workflows).toEqual([{ id: '800', name: 'Escalate case' }])
  })

  it('picks no provider when there are several, and keeps an earlier pick that still exists', () => {
    const two = {
      providers: [
        { llmProviderID: '50', status: 'active', meta: { short: 'Mistral' } },
        { llmProviderID: '51', status: 'active', handle: 'ollama', config: { model: 'llama3' } },
      ],
    }
    expect(seedDraft(live(two)).providerID).toBe('')
    const kept = seedDraft(live(two), { providerID: '51', model: 'qwen' })
    expect([kept.providerID, kept.model]).toEqual(['51', 'qwen'])
  })

  it('drops ticked modules, a TAQ and a workflow that no longer exist', () => {
    const d = seedDraft(live({ taqs: [], workflows: [] }), {
      topics: ['101', '999'],
      taq: '700',
      workflow: '800',
    })
    expect(d.topics).toEqual(['101'])
    expect(d.taq).toBeUndefined()
    expect(d.workflow).toBeUndefined()
  })

  it('forgets a knowledge base an agent already links, keeps one that is not linked', () => {
    const linked = live({
      agents: [{ agentID: '1', handle: 'a', behavior: { knowledgeBases: ['555'] } }],
    })
    expect(seedDraft(linked, { kbID: '555' }).kbID).toBe('')
    expect(seedDraft(live(), { kbID: '555' }).kbID).toBe('555')
  })

  it('has no namespace when the version has none', () => {
    expect(seedDraft(live({ namespaceID: '0' })).namespaceID).toBe('')
  })
})

describe('presets', () => {
  it('seed the ceilings, tools, rules and name', () => {
    const r = resolve(draftOf(), t)
    expect([r.name, r.handle, r.iterations, r.temperature, r.timeout, r.tools]).toEqual([
      'Question Agent',
      'question_agent',
      1,
      null,
      '30s',
      'none',
    ])
    expect(r.guards).toEqual(['topics', 'unknown', 'identify'])
    expect(r.taq).toBe(null)
    expect(r.description).toBe('Answer from what it knows.')
  })

  it('never grant a TAQ on their own', () => {
    const taqs = [{ id: '700', name: 'Nightly sweep' }]
    const r = resolve(draftOf(pickPreset('routine'), { taqs }), t)
    expect([r.name, r.iterations, r.temperature, r.timeout, r.tools]).toEqual([
      'Routine Agent',
      10,
      null,
      '5m',
      'writeNoConfirm',
    ])
    expect(r.taq).toBe(null)
    expect(resolve(draftOf(pickPreset('act'), { taqs }), t).taq).toBe(null)
  })

  it('picking one resets what it seeds, and keeps the rest', () => {
    const edited = draftOf({
      name: 'Mine',
      iterations: 25,
      guards: [],
      tools: 'read',
      prompt: 'custom',
      brief: 'Kept',
      model: 'm',
    })
    const next = { ...edited, ...pickPreset('lookup') }
    const r = resolve(next, t)
    expect([r.name, r.iterations, r.tools, r.brief, r.model]).toEqual([
      'Lookup Agent',
      5,
      'read',
      'Kept',
      'm',
    ])
    expect(r.guards).toEqual(['unknown', 'decided', 'personal'])
    expect(r.promptText).toContain('- Kept')
    expect(pickPreset('nonsense').preset).toBe('answer')
  })
})

describe('identity', () => {
  it('derives the handle from the name, numbered past other agents', () => {
    const d = draftOf({ name: 'Helper' }, { agents: [{ agentID: '1', handle: 'helper' }] })
    expect(resolve(d, t).handle).toBe('helper_2')
    expect(handleProblem(resolve(d, t), d.agents)).toBe('')
  })

  it('validates a typed handle', () => {
    const agents = [{ handle: 'taken' }]
    const problem = handle => handleProblem(resolve(draftOf({ handle }), t), agents)
    expect(problem('')).toBe('required')
    expect(problem('1abc')).toBe('invalid')
    expect(problem('ab-')).toBe('invalid')
    expect(problem('TAKEN')).toBe('taken')
    expect(problem('fine-one')).toBe('')
  })

  it('gates on a missing name or a bad handle', () => {
    const set = vi.fn()
    expect(buildStep(2, { draft: draftOf(), set, t }).gate).toBe(false)
    const noName = buildStep(2, { draft: draftOf({ name: '  ' }), set, t })
    expect([noName.gate, noName.gateNote]).toEqual([true, 'Give the agent a name.'])
    const bad = buildStep(2, { draft: draftOf({ handle: 'x' }), set, t })
    expect(bad.gate).toBe(true)
    expect(bad.props.fields.find(f => f.key === 'handle').error).toMatch(/^A handle starts/)
  })

  it('picks catalogue labels for the project, and reads an older list of keys as a set', () => {
    const d = draftOf({}, { projectID: '9' })
    const field = buildStep(2, { draft: d, set: vi.fn(), t }).props.fields.find(
      f => f.key === 'labels',
    )
    expect([field.type, field.value, field.projectID]).toEqual(['labels', {}, '9'])
    expect(resolve(draftOf({ labels: ['support', ' '] }), t).labels).toEqual({ support: '' })
  })

  it('appends " 2" to a name that is taken, and moves a derived handle with it', () => {
    const agents = [{ handle: 'question_agent', meta: { short: 'Question Agent' } }]
    const r = resolve(draftOf({}, { agents }), t)
    expect(finalIdentity(r, agents)).toEqual({
      name: 'Question Agent 2',
      handle: 'question_agent_2',
    })
    const typed = resolve(draftOf({ handle: 'qa' }, { agents }), t)
    expect(finalIdentity(typed, agents)).toEqual({ name: 'Question Agent 2', handle: 'qa' })
  })
})

describe('execution', () => {
  it('gates until a provider and a model are chosen', () => {
    const set = vi.fn()
    const step = d => buildStep(3, { draft: d, set, t })
    expect(step(draftOf()).gateNote).toBe('Choose the model this agent runs.')
    expect(step(draftOf({ providerID: '' })).gateNote).toBe(
      'Choose the LLM provider this agent runs on.',
    )
    expect(step(draftOf({ model: 'mistral-medium' })).gate).toBe(false)
  })

  it('takes a picked provider’s default model', () => {
    const d = draftOf(
      {},
      {
        providers: [
          { llmProviderID: '50', status: 'active' },
          { llmProviderID: '51', status: 'active', config: { model: 'llama3' } },
        ],
      },
    )
    expect(pickProvider(d, '51')).toEqual({ providerID: '51', model: 'llama3' })
    expect(pickProvider(d, '50')).toEqual({ providerID: '50', model: '' })
  })

  it('says so when the project permits no provider', () => {
    const step = buildStep(3, { draft: draftOf({}, { providers: [] }), set: vi.fn(), t })
    expect(step.props.notes[0]).toMatch(/^This project permits no LLM provider/)
  })
})

describe('the system prompt', () => {
  it('is drafted from the name, the trigger and the brief, with no limits block', () => {
    expect(promptTemplate(t, { name: 'Case Agent', preset: 'act', brief: '' })).toBe(
      [
        'You are ‘Case Agent’, an agent inside this project.',
        '',
        'TRIGGER:',
        '- When a case needs an action taken on it',
        '',
        'BEHAVIOUR:',
        '- Prepare the action, state it in full, and carry it out only once a person confirms',
      ].join('\n'),
    )
    const r = resolve(draftOf({ brief: 'Answer about grades' }), t)
    expect(r.promptText).toContain('- Answer about grades')
    expect(r.promptText).not.toMatch(/LIMITS/)
  })

  it('keeps an edit until it is redrafted, which folds the revision into the brief', () => {
    const d = draftOf({ prompt: 'My own prompt', brief: 'Help', revise: 'be brief' })
    expect(resolve(d, t).promptText).toBe('My own prompt')
    const next = { ...d, ...redraft(d) }
    expect(next.brief).toBe('Help be brief')
    expect(next.revise).toBe('')
    expect(resolve(next, t).promptText).toContain('- Help be brief')
  })

  it('toggles rules from the preset’s set', () => {
    const d = draftOf()
    const off = { ...d, ...toggleGuard(d, 'unknown') }
    expect(resolve(off, t).guards).toEqual(['topics', 'identify'])
    const on = { ...off, ...toggleGuard(off, 'personal') }
    expect(resolve(on, t).guards).toEqual(['topics', 'personal', 'identify'])
  })

  it('reads its word and rule count, and gates on an empty prompt', () => {
    const step = buildStep(4, { draft: draftOf(), set: vi.fn(), t })
    expect(step.kind).toBe('draft')
    expect(step.props.meta).toMatch(/^\d+ words · 3 rules$/)
    expect(step.props.suggestions.filter(s => s.on).map(s => s.key)).toEqual([
      'topics',
      'unknown',
      'identify',
    ])
    expect(buildStep(4, { draft: draftOf({ prompt: ' ' }), set: vi.fn(), t }).gate).toBe(true)
  })
})

describe('topics', () => {
  it('is one card per module, counted', () => {
    const d = { ...draftOf(), ...toggleTopic(draftOf(), '102') }
    const step = buildStep(5, { draft: d, set: vi.fn(), t })
    expect(step.props.head.count).toBe('1 of 2')
    expect(step.props.cards.map(c => [c.label, c.on])).toEqual([
      ['Student', false],
      ['Counselor', true],
    ])
    expect(step.props.cards[0].note).toBe('The Student module — its fields and its records.')
    expect(step.props.cards.some(c => /System context/.test(c.label))).toBe(false)
  })
})

describe('access', () => {
  it('clamps tools to read-only in this project, read-only', () => {
    const d = draftOf({ worksIn: 'projectRead', tools: 'writeNoConfirm' })
    const r = resolve(d, t)
    expect([r.toolsChoice, r.tools, r.clamped]).toEqual(['writeNoConfirm', 'read', true])
    const tools = buildStep(6, { draft: d, set: vi.fn(), t }).props.fields.find(
      f => f.key === 'tools',
    )
    expect(tools.value).toBe('read')
    expect(tools.options.filter(o => o.disabled).map(o => o.value)).toEqual([
      'write',
      'writeNoConfirm',
    ])
    expect(tools.hint).toMatch(/^It works in this project read-only/)
  })

  it('offers the project’s workflows to grant, None clearing the pick', () => {
    const set = vi.fn()
    const step = buildStep(6, { draft: draftOf({}), set, t })
    const workflow = step.props.fields.find(f => f.key === 'workflow')
    expect(workflow.options.map(o => [o.value, o.label])).toEqual([
      ['none', 'None'],
      ['800', 'Escalate case'],
    ])
    expect(workflow.value).toBe('none')
    expect(step.props.notes).toBeUndefined()
    step.on.change('workflow', '800')
    step.on.change('workflow', 'none')
    expect(set.mock.calls).toEqual([[{ workflow: '800' }], [{ workflow: '' }]])
    const empty = buildStep(6, { draft: draftOf({}, { workflows: [] }), set, t })
    expect(empty.props.fields.find(f => f.key === 'workflow').hint).toBe(
      'This project has no workflows yet.',
    )
  })

  it('offers only the invoker’s reach without a namespace', () => {
    const d = draftOf({}, { namespaceID: '' })
    const worksIn = buildStep(6, { draft: d, set: vi.fn(), t }).props.fields[0]
    expect(worksIn.options.filter(o => !o.disabled).map(o => o.value)).toEqual(['any'])
  })
})

describe('the create payload', () => {
  const ready = changes =>
    resolve(
      draftOf({
        model: 'mistral-medium',
        labels: { support: '' },
        ...changes,
      }),
      t,
    )

  it('maps every choice onto the agent', () => {
    const r = ready({
      worksIn: 'project',
      tools: 'write',
      taq: '700',
      workflow: '800',
      topics: ['101'],
    })
    const p = agentPayload(t, r, {
      projectID: 9,
      name: 'Question Agent',
      handle: 'question_agent',
      kbID: '555',
    })
    expect(p).toEqual({
      projectID: '9',
      handle: 'question_agent',
      status: 'active',
      labels: { support: '' },
      meta: { short: 'Question Agent', description: 'Answer from what it knows.' },
      behavior: {
        systemPrompt: r.promptText,
        rules: [
          'Answer only on the topics attached to this agent; decline anything else and say why.',
          'If the answer is not in what you have been given, say so and offer the route to a person.',
          'Say that you are an AI agent the first time you reply in a conversation.',
        ],
        knowledgeBases: ['555'],
      },
      execution: {
        model: { llmProviderID: '50', model: 'mistral-medium', temperature: null },
        limits: {
          maxIterations: 1,
          budget: 500000,
          outputTokens: 0,
          timeout: '30s',
          softLimitRatio: 0.8,
        },
      },
      access: {
        allow: [{ namespaceID: '900', moduleIDs: [] }],
        tools: [
          { group: 'usage', maxRisk: 'write' },
          { name: 'taq_700', description: 'Nightly sweep', permission: 'always' },
          { name: 'workflow_800', description: 'Escalate case', permission: 'always' },
        ],
      },
    })
  })

  it('writes each tool level and scope', () => {
    const access = changes =>
      agentPayload(t, ready(changes), { projectID: 9, name: 'n', handle: 'h', kbID: '' }).access
    expect(access({ tools: 'none' }).tools).toEqual([])
    expect(access({ tools: 'read' }).tools).toEqual([{ group: 'usage', maxRisk: 'read' }])
    expect(access({ tools: 'writeNoConfirm' }).tools).toEqual([
      { group: 'usage', maxRisk: 'write', permission: 'always' },
    ])
    expect(access({ worksIn: 'any', tools: 'read' }).allow).toEqual([])
    expect(access({ worksIn: 'projectRead', tools: 'write' })).toMatchObject({
      allow: [{ namespaceID: '900', moduleIDs: [] }],
      tools: [{ group: 'usage', maxRisk: 'read' }],
    })
    expect(access({ taq: '', workflow: '' }).tools.filter(g => g.name)).toEqual([])
    expect(access({ taq: '' })).not.toHaveProperty('taqs')
    expect(access({ taq: '' })).not.toHaveProperty('workflows')
  })

  it('makes the knowledge base of the ticked modules', () => {
    expect(
      knowledgeBasePayload(t, {
        projectID: 9,
        namespaceID: '900',
        handle: 'question_agent',
        name: 'Question Agent',
        moduleIDs: ['101', '102'],
      }),
    ).toEqual({
      projectID: '9',
      handle: 'question_agent_topics',
      title: 'Question Agent topics',
      context: { namespaces: [{ namespaceID: '900', moduleIDs: ['101', '102'] }] },
    })
  })
})

describe('applying', () => {
  const api = () => ({
    knowledgeBaseList: vi.fn().mockResolvedValue({ set: [] }),
    knowledgeBaseCreate: vi.fn().mockResolvedValue({ knowledgeBaseID: '555', handle: 'x' }),
    knowledgeBaseRead: vi
      .fn()
      .mockResolvedValue({ knowledgeBaseID: '555', handle: 'question_agent_topics' }),
    knowledgeBaseUpdate: vi.fn().mockResolvedValue({ knowledgeBaseID: '555' }),
    agentCreate: vi.fn().mockResolvedValue({ agentID: '1' }),
  })
  const project = { projectID: '9', config: { namespaceID: '900' } }

  it('creates the knowledge base first and links it', async () => {
    const systemAPI = api()
    const d = draftOf({ model: 'm', topics: ['102'] })
    const steps = applySteps(d, { project, systemAPI, t })
    expect(steps.map(s => s.type)).toEqual(['kb', 'agent'])
    const result = await runSteps(steps)
    expect(result.ok).toBe(true)
    expect(systemAPI.knowledgeBaseCreate.mock.calls[0][0]).toMatchObject({
      projectID: '9',
      handle: 'question_agent_topics',
      context: { namespaces: [{ namespaceID: '900', moduleIDs: ['102'] }] },
    })
    expect(systemAPI.agentCreate.mock.calls[0][0].behavior.knowledgeBases).toEqual(['555'])
  })

  it('numbers a knowledge-base handle another one holds', async () => {
    const systemAPI = api()
    systemAPI.knowledgeBaseList.mockImplementation(async ({ handle }) => ({
      set: handle === 'question_agent_topics' ? [{ handle }] : [],
    }))
    await runSteps(applySteps(draftOf({ model: 'm', topics: ['101'] }), { project, systemAPI, t }))
    expect(systemAPI.knowledgeBaseCreate.mock.calls[0][0].handle).toBe('question_agent_topics_2')
  })

  it('makes no knowledge base with no module ticked', async () => {
    const systemAPI = api()
    const steps = applySteps(draftOf({ model: 'm', kbID: '555' }), { project, systemAPI, t })
    expect(steps.map(s => s.type)).toEqual(['agent'])
    await runSteps(steps)
    expect(systemAPI.agentCreate.mock.calls[0][0].behavior.knowledgeBases).toEqual([])
  })

  it('reuses the knowledge base on a retry after the agent failed', async () => {
    const systemAPI = api()
    systemAPI.agentCreate.mockRejectedValueOnce(new Error('refused'))
    const d = draftOf({ model: 'm', topics: ['101'] })
    const first = await runSteps(applySteps(d, { project, systemAPI, t }))
    expect(first.ok).toBe(false)
    expect(first.failed.type).toBe('agent')

    const rebased = flow.rebase(d, {}, first)
    expect(rebased.kbID).toBe('555')
    const second = await runSteps(applySteps(rebased, { project, systemAPI, t }))
    expect(second.ok).toBe(true)
    expect(systemAPI.knowledgeBaseCreate).toHaveBeenCalledTimes(1)
    expect(systemAPI.knowledgeBaseUpdate).toHaveBeenCalledWith(
      expect.objectContaining({ knowledgeBaseID: '555', handle: 'question_agent_topics' }),
    )
    expect(systemAPI.agentCreate.mock.calls[1][0].behavior.knowledgeBases).toEqual(['555'])
  })

  it('leaves a draft alone when no knowledge base went through', () => {
    const d = draftOf()
    expect(rebaseDraft(d, { applied: [] })).toBe(d)
  })
})

describe('the banner', () => {
  it('reads like the design', () => {
    expect(resultNote(t, draftOf({ model: 'mistral-medium' }))).toBe(
      'Question Agent created · Mistral mistral-medium · 3 rules · active · no tools.',
    )
    const agents = [{ handle: 'case_agent', meta: { short: 'Case Agent' } }]
    const d = draftOf(
      { ...pickPreset('act'), model: 'm', guards: ['decided'], status: 'inactive' },
      { agents },
    )
    expect(resultNote(t, d)).toBe(
      'Case Agent 2 created · Mistral m · 1 rule · inactive · tools granted.',
    )
    expect(resultNote(t, draftOf({ model: 'm', guards: [] }))).toMatch(/· no rules ·/)
  })
})

describe('review', () => {
  it('has a row per decision, each going back to its step', () => {
    const step = buildStep(7, { draft: draftOf({ model: 'm' }), set: vi.fn(), t })
    expect(step.kind).toBe('review')
    expect(step.props.rows.map(r => [r.key, r.step])).toEqual([
      ['purpose', 1],
      ['identity', 2],
      ['description', 2],
      ['execution', 3],
      ['ceilings', 3],
      ['behaviour', 4],
      ['knowledge', 5],
      ['access', 6],
    ])
    const value = key => step.props.rows.find(r => r.key === key).value
    expect(value('identity')).toBe('Question Agent · question_agent · active')
    const labelled = buildStep(7, {
      draft: draftOf(
        { model: 'm', labels: { support: '', other: '' } },
        { labelDefinitions: [{ key: 'support', name: 'Customer support' }] },
      ),
      set: vi.fn(),
      t,
    })
    expect(labelled.props.rows.find(r => r.key === 'identity').value).toBe(
      'Question Agent · question_agent · active · Customer support · other',
    )
    expect(value('ceilings')).toBe("1 iteration · 500,000 tokens · model's default per reply · 30s")
    expect(value('execution')).toContain("model's default temperature")
    expect(value('access')).toBe(
      'None — answers from what it knows · every native app the invoker can reach · TAQ: None · Workflow: None',
    )
  })
})

describe('temperature and reply cap', () => {
  it('send no temperature unless one is chosen', () => {
    expect(resolve(draftOf({ temperature: 0.7 }), t).temperature).toBe(0.7)
    expect(resolve(draftOf({ temperature: 0 }), t).temperature).toBe(0)
    expect(resolve(draftOf({ temperature: '' }), t).temperature).toBe(null)
    expect(resolve(draftOf({ ...pickPreset('act') }), t).temperature).toBe(null)
  })

  it('offer the model default first, for both', () => {
    expect(TEMPERATURES[0]).toEqual({ value: '', key: 'off' })
    expect(RESPONSE_LIMITS[0]).toBe(0)
    expect(resolve(draftOf({ outputTokens: 2000 }), t).outputTokens).toBe(2000)
    expect(resolve(draftOf(), t).outputTokens).toBe(0)
  })
})

describe('the flow', () => {
  it('is 3.4 on Build › Agents, offered on a draft', () => {
    expect([flow.key, flow.stage, flow.section, flow.steps.length]).toEqual([
      '3.4',
      'build',
      'agents',
      7,
    ])
    expect(flow.available({ editable: true })).toBe(true)
    expect(flow.available({ editable: false })).toBe(false)
  })

  it('seeds from the project’s agents, providers, modules and TAQs', async () => {
    const systemAPI = {
      agentList: vi.fn().mockResolvedValue({ set: [] }),
      llmProviderList: vi.fn().mockRejectedValue(new Error('no')),
      projectListAiProviders: vi.fn().mockResolvedValue({ set: [] }),
    }
    const composeAPI = { moduleList: vi.fn().mockResolvedValue({ set: live().modules }) }
    const automationAPI = {
      ngAutomationList: vi.fn().mockResolvedValue({ set: live().taqs }),
      workflowList: vi.fn().mockResolvedValue({ set: live().workflows }),
    }
    const d = await flow.seed(
      {
        project: { projectID: '9', config: { namespaceID: '900' } },
        systemAPI,
        composeAPI,
        automationAPI,
      },
      undefined,
    )
    expect(systemAPI.agentList).toHaveBeenCalledWith({ projectID: '9', limit: 1000 })
    expect(automationAPI.ngAutomationList).toHaveBeenCalledWith({
      projectID: '9',
      disabled: 1,
      limit: 1000,
    })
    expect(automationAPI.workflowList).toHaveBeenCalledWith({
      projectID: '9',
      disabled: 1,
      limit: 1000,
    })
    expect([
      d.providersFailed,
      d.providers,
      d.modules.length,
      d.taqs.length,
      d.workflows.length,
    ]).toEqual([true, [], 2, 1, 1])
  })

  it('offers only the chat providers the project permits, its Project AI picked', async () => {
    const systemAPI = {
      agentList: vi.fn().mockResolvedValue({ set: [] }),
      llmProviderList: vi.fn().mockResolvedValue({
        set: [
          { llmProviderID: '50', status: 'active', meta: { short: 'Mistral' } },
          { llmProviderID: '51', status: 'active', meta: { short: 'Claude' } },
          { llmProviderID: '52', status: 'active', meta: { short: 'Gemini' } },
          { llmProviderID: '53', status: 'active', isGuard: true, meta: { short: 'Llama Guard' } },
        ],
      }),
      projectListAiProviders: vi.fn().mockResolvedValue({
        set: [
          { llmProviderID: '50', permitted: true },
          { llmProviderID: '51', permitted: true, default: true },
          { llmProviderID: '52', permitted: false },
          { llmProviderID: '53', permitted: true },
        ],
      }),
    }
    const d = await flow.seed(
      { project: { projectID: '9', config: {} }, systemAPI, composeAPI: {}, automationAPI: null },
      undefined,
    )
    expect(systemAPI.projectListAiProviders).toHaveBeenCalledWith({ projectID: '9' })
    expect(d.providers.map(p => p.name)).toEqual(['Claude', 'Mistral'])
    expect(d.providerID).toBe('51')
  })
})
