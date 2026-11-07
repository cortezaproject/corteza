import { describe, it, expect } from 'vitest'
import { CONCERN_HUES, RESOURCE_KINDS, resourceKind } from '@planetcrust/human-vue'
import { ASK_PRESETS, askPresets, liveSuggestions, pickSuggestions, presetHue } from './askPresets'

const keys = list => list.map(p => p.key)
const can = granted => (resource, op) => granted.includes(`${resource}${op}`)

describe('askPresets', () => {
  it('offers everyone only the presets that need no permission, app or open step', () => {
    expect(keys(askPresets({ can: can([]) }))).toEqual(['whatCanIDo', 'attention'])
  })

  it('asks about projects only of someone who can open Projects', () => {
    const got = askPresets({ can: can([]), canOpenApp: url => url === 'project' })
    expect(keys(got)).toContain('changedThisWeek')
  })

  it('adds building and automating presets with their permissions', () => {
    const got = keys(
      askPresets({ can: can(['system/project.create', 'automation/workflow.create']) }),
    )
    expect(got).toContain('newProject')
    expect(got).toContain('weeklySummary')
    expect(keys(askPresets({ can: can(['system/project.create']) }))).not.toContain('weeklySummary')
    expect(keys(askPresets({ can: can(['automation/ng-automation.create']) }))).toContain(
      'notifyOwner',
    )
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

  it("paints a preset in its concern's hue, else its kind's own", () => {
    const hueOf = key =>
      presetHue(
        ASK_PRESETS.find(p => p.key === key),
        {
          concernHues: CONCERN_HUES,
          kindOf: resourceKind,
        },
      )
    expect(hueOf('weeklySummary')).toBe('orange')
    expect(RESOURCE_KINDS['automation:ng-automation'].icon).toBe('pi pi-bolt')
    expect(hueOf('signupWho')).toBe(CONCERN_HUES.access)
    expect(hueOf('newProject')).toBe(RESOURCE_KINDS['system:project'].hue)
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

describe('liveSuggestions', () => {
  const row = (ref, state) => ({ request: { ref }, clock: state ? { state } : null })

  it('names the most urgent request, then approvals, then the breach question', () => {
    const got = liveSuggestions({
      requests: [row('INC-0003', 'breached'), row('INC-0001', 'near'), row('FR-0012', 'ok')],
      approvals: 2,
    })
    expect(keys(got)).toEqual(['summariseRequest', 'waitingApproval', 'aboutToBreach'])
    expect(got[0].params).toEqual({ ref: 'INC-0003' })
  })

  it('suggests nothing when nothing is urgent or waiting', () => {
    expect(
      liveSuggestions({ requests: [row('FR-0012', 'ok'), row('TSK-1', null)], approvals: 0 }),
    ).toEqual([])
  })
})
