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
  toggleOpen,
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

  it('opens a stage onto its sections, each a gate of its own', () => {
    let draft = seedDraft(view({ keys: ['build', 'build.dataLayer'] }), [])
    expect(draft.regime).toBe('segregated')
    expect(draft.open).toEqual(['build'], 'a stage with a gated section opens on it')

    const build = gateRows(t, words, draft).find(r => r.key === 'build')
    expect(build.open).toBe(true)
    expect(build.tag).toContain('sectionsGated')
    const data = build.subs.find(s => s.key === 'build.dataLayer')
    expect(data).toMatchObject({ on: true, tag: 'project.console.gates.companion.tags.suggested' })
    expect(data.note).toContain('alsoGated')
    expect(build.subs.find(s => s.key === 'build.pages').note).toContain('covered')
    expect(build.subs.find(s => s.key === 'build.pages').tag).toBe('')

    draft = { ...draft, ...toggleGate(draft, 'build') }
    const uncovered = gateRows(t, words, draft).find(r => r.key === 'build')
    expect(uncovered.subs.find(s => s.key === 'build.dataLayer').note).toContain(
      'catalogue.build.dataLayer.blurb',
    )
    expect(uncovered.subs.find(s => s.key === 'build.pages').note).toContain('uncovered')

    draft = { ...draft, ...toggleGate(draft, 'build.agents') }
    expect(draft.keys).toEqual(['build.dataLayer', 'build.agents', 'comply'])

    draft = { ...draft, ...toggleOpen(draft, 'build') }
    expect(gateRows(t, words, draft).find(r => r.key === 'build').open).toBe(false)
    expect(gateRows(t, words, draft).find(r => r.key === 'comply').subs).toBeUndefined()
  })

  it('the segregated regime adds the suggested sections to every stage', () => {
    const draft = { ...seedDraft(view(), []), ...pickRegime('segregated') }
    expect(draft.keys).toEqual([
      'setup',
      'context',
      'context.policies',
      'build',
      'build.dataLayer',
      'build.agents',
      'govern',
      'manage',
      'comply',
    ])
    const note = buildStep(2, { draft, set: () => {}, t, words }).props.note
    expect(note).toContain('gates.split')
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
