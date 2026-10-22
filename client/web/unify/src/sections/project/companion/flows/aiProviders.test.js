import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it, vi } from 'vitest'
import { runSteps } from '../shell'
import flow, {
  buildStep,
  changed,
  projectAiCards,
  providerCards,
  reviewRows,
  seedDraft,
  togglePermit,
} from './aiProviders'

// The English bundle, so a key missing from it fails.
const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..', '..')
const locale = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
const t = (key, params = {}) => {
  const raw = key
    .split('.')
    .slice(1)
    .reduce((node, k) => node?.[k], locale)
  if (typeof raw !== 'string') throw new Error(`missing ${key}`)
  return `${key}${Object.keys(params).length ? JSON.stringify(params) : ''}`
}

const p = (id, name, extra = {}) => ({
  llmProviderID: id,
  name,
  provider: 'anthropic',
  model: 'm',
  permitted: false,
  default: false,
  agents: 0,
  ...extra,
})

const list = () => [
  p('2', 'Mistral', { permitted: true, agents: 1 }),
  p('1', 'Claude', { permitted: true, default: true }),
  p('3', 'Gemini'),
  p('9', '', { permitted: true, missing: true }),
]

const set = d => patch => Object.assign(d, patch)

describe('aiProviders flow', () => {
  it('opens on the saved permits and default, by name', () => {
    const draft = seedDraft(list())
    expect(draft.providers.map(x => x.name)).toEqual(['', 'Claude', 'Gemini', 'Mistral'])
    expect(draft.permits).toEqual(['9', '1', '2'])
    expect(draft.defaultID).toBe('1')
    expect(changed(draft)).toBe(false)
  })

  it('keeps a provider an agent runs on, and lets a removed one go but not come back', () => {
    const draft = seedDraft(list())
    expect(togglePermit(draft, '2')).toEqual({})
    const cards = providerCards(t, draft)
    expect(cards.find(c => c.key === '2')).toMatchObject({ on: true, locked: true })
    expect(cards.find(c => c.key === '1').tag).toBe('project.console.aiProviders.defaultTag')

    Object.assign(draft, togglePermit(draft, '9'))
    expect(draft.permits).toEqual(['1', '2'])
    expect(togglePermit(draft, '9')).toEqual({})
    expect(providerCards(t, draft).some(c => c.key === '9')).toBe(false)
  })

  it('moves the default off a provider that is no longer permitted', () => {
    const draft = seedDraft(list())
    Object.assign(draft, togglePermit(draft, '9'))
    Object.assign(draft, togglePermit(draft, '1'))
    expect(draft.permits).toEqual(['2'])
    expect(draft.defaultID).toBe('2')
    expect(changed(draft)).toBe(true)
  })

  it('offers only permitted providers still there as the Project AI', () => {
    const draft = seedDraft(list())
    expect(projectAiCards(t, draft).map(c => c.key)).toEqual(['1', '2'])
    expect(projectAiCards(t, draft).map(c => c.note)).toEqual(['', ''])
    const described = seedDraft([p('1', 'Claude', { permitted: true, description: 'EU region' })])
    expect(projectAiCards(t, described)[0].note).toBe('EU region')
    expect(providerCards(t, described)[0].note).toBe('EU region')

    const step = buildStep(2, { draft, set: set(draft), t })
    step.on.toggle('9')
    expect(draft.defaultID).toBe('1')
    step.on.toggle('2')
    expect(draft.defaultID).toBe('2')

    const none = seedDraft([p('3', 'Gemini')])
    expect(projectAiCards(t, none)).toEqual([
      expect.objectContaining({ key: 'none', locked: true }),
    ])
  })

  it('reviews what it will save, warning on no provider', () => {
    const draft = seedDraft([p('3', 'Gemini')])
    const rows = reviewRows(t, draft)
    expect(rows[0]).toMatchObject({ key: 'providers', warn: true })
    expect(rows[1].value).toBe('project.console.aiProviders.companion.review.noProjectAi')
  })

  it('saves permits and default once, and undoes to what it found', async () => {
    const draft = seedDraft(list())
    Object.assign(draft, togglePermit(draft, '3'))
    draft.defaultID = '3'
    const systemAPI = { projectSetAiProviders: vi.fn().mockResolvedValue({ set: [] }) }
    const ctx = { project: { projectID: '11' }, systemAPI, t }

    const steps = flow.applySteps(draft, ctx)
    expect(steps).toHaveLength(1)
    expect((await runSteps(steps)).ok).toBe(true)
    await steps[0].undo()
    expect(systemAPI.projectSetAiProviders.mock.calls.map(c => c[0])).toEqual([
      { projectID: '11', providers: ['9', '1', '2', '3'], defaultProvider: '3' },
      { projectID: '11', providers: ['9', '1', '2'], defaultProvider: '1' },
    ])
    expect(flow.applySteps(seedDraft(list()), ctx)).toEqual([])
  })

  it('seeds from the project and builds each step as a kind the shell knows', async () => {
    const systemAPI = { projectListAiProviders: vi.fn().mockResolvedValue({ set: list() }) }
    const draft = await flow.seed({ project: { projectID: '11' }, systemAPI })
    expect(systemAPI.projectListAiProviders).toHaveBeenCalledWith({ projectID: '11' })
    const built = [1, 2, 3].map(n => buildStep(n, { draft, set: () => {}, t }))
    expect(built.map(b => b.kind)).toEqual(['cards', 'cards', 'review'])
    expect(flow.steps.map(s => t(s.label))).toHaveLength(3)
    expect(t(flow.applyLabel) && t(flow.result)).toBeTruthy()
  })
})
