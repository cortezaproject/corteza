import { describe, expect, it } from 'vitest'
import flow, {
  buildStep,
  changed,
  checkRows,
  draftSettings,
  gateRows,
  pickRegime,
  seedDraft,
  toggleGate,
} from './gates'

const t = (key, params) => (params ? `${key}${JSON.stringify(params)}` : key)
const words = {
  roleName: r => `<${r}>`,
  stageName: s => s,
  sectionName: s => s,
  gateName: k => k,
}

const view = settings => ({
  settings: {
    keys: ['setup', 'comply'],
    quorum: 'all',
    evidence: 'required',
    lapse: 'change',
    ...settings,
  },
})

describe('gates flow', () => {
  it('opens on the version gate set and its regime', () => {
    const draft = seedDraft(view(), [])
    expect(draft.keys).toEqual(['setup', 'comply'])
    expect(draft.regime).toBe('category')
    expect(changed(draft)).toBe(false)
  })

  it('a regime replaces the gates; comply cannot be switched off', () => {
    let draft = seedDraft(view(), [])
    draft = { ...draft, ...pickRegime('publication') }
    expect(draft.keys).toEqual(['comply'])
    expect(toggleGate(draft, 'comply')).toEqual({})
    draft = { ...draft, ...toggleGate(draft, 'build') }
    expect(draft.keys).toEqual(['build', 'comply'])
    expect(changed(draft)).toBe(true)
  })

  it('lists every stage, comply locked on', () => {
    const draft = seedDraft(view({ keys: ['build'] }), [])
    const rows = gateRows(t, words, draft)
    expect(rows.map(r => r.key)).toEqual([
      'setup',
      'context',
      'build',
      'govern',
      'manage',
      'comply',
    ])
    expect(rows.find(r => r.key === 'build')).toMatchObject({ on: true })
    expect(rows.find(r => r.key === 'setup')).toMatchObject({ on: false })
    expect(rows.find(r => r.key === 'comply')).toMatchObject({ on: true, locked: true })
  })

  it('saves the settings it holds, and undoes to the ones it found', async () => {
    let draft = seedDraft(view(), [])
    draft = { ...draft, quorum: 'one', requester: 'governance-owner' }
    const calls = []
    const consoleStore = { updateGates: (_, s) => calls.push(s) }
    const [step] = flow.applySteps(draft, { project: {}, consoleStore, t })
    await step.run()
    await step.undo()
    expect(calls[0]).toEqual(draftSettings(draft))
    expect(calls[0]).toMatchObject({
      quorum: 'one',
      requester: 'governance-owner',
      keys: ['setup', 'comply'],
    })
    expect(calls[1]).toMatchObject({ quorum: 'all', requester: '', keys: ['setup', 'comply'] })
    expect(flow.applySteps(seedDraft(view(), []), { project: {}, consoleStore, t })).toEqual([])
  })

  it('checks what the set leaves open', () => {
    const draft = seedDraft(view(), [])
    const rows = checkRows(t, words, draft)
    expect(rows.map(r => r.key)).toEqual(['segregation', 'held', 'grant', 'conformity'])
    expect(rows.find(r => r.key === 'held').ok).toBe(false)
  })

  it('builds each step as a kind the shell knows', () => {
    const draft = seedDraft(view(), [])
    const kinds = [1, 2, 3, 4].map(n => buildStep(n, { draft, set: () => {}, t, words }).kind)
    expect(kinds).toEqual(['cards', 'switches', 'fields', 'checks'])
  })
})
