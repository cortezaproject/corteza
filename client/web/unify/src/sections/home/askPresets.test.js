import { describe, it, expect } from 'vitest'
import { RESOURCE_KINDS } from '@planetcrust/human-vue'
import { ASK_PRESETS, askPresets, pickSuggestions } from './askPresets'

const keys = list => list.map(p => p.key)
const can = granted => (resource, op) => granted.includes(`${resource}${op}`)

describe('askPresets', () => {
  it('offers everyone only the presets that need no permission and no open step', () => {
    expect(keys(askPresets({ can: can([]) }))).toEqual([
      'whatCanIDo',
      'attention',
      'changedThisWeek',
    ])
  })

  it('adds building and automating presets with their permissions', () => {
    const got = keys(
      askPresets({ can: can(['system/project.create', 'automation/workflow.create']) }),
    )
    expect(got).toContain('newProject')
    expect(got).toContain('weeklySummary')
    expect(keys(askPresets({ can: can(['system/project.create']) }))).not.toContain('weeklySummary')
  })

  it('suggests a setup step only while it is still open for the person', () => {
    expect(keys(askPresets({ can: can([]), openSteps: ['email'] }))).toContain('setupEmail')
    expect(keys(askPresets({ can: can([]), openSteps: ['email'] }))).not.toContain('signupWho')
  })
})

describe('ASK_PRESETS', () => {
  it('names a resource kind with an icon for every preset', () => {
    for (const p of ASK_PRESETS) expect(RESOURCE_KINDS[p.kind]?.icon, p.key).toBeTruthy()
  })
})

describe('pickSuggestions', () => {
  it('takes the first three by rank and keeps them for the same rank', () => {
    const rank = key =>
      ['dataModel', 'attention', 'setupEmail', 'whatCanIDo'].indexOf(key) + 1 || 99
    expect(keys(pickSuggestions(ASK_PRESETS, rank))).toEqual([
      'dataModel',
      'attention',
      'setupEmail',
    ])
    expect(pickSuggestions(ASK_PRESETS.slice(0, 2), rank)).toHaveLength(2)
  })
})
