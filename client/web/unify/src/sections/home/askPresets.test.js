import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'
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
    expect(got).toContain('automationFailed')
    expect(keys(askPresets({ can: can(['system/project.create']) }))).not.toContain(
      'automationFailed',
    )
    expect(keys(askPresets({ can: can(['system/chatbot.create']) }))).toContain('chatbot')
    expect(keys(askPresets({ can: can(['system/user.create']) }))).toContain('addColleague')
  })

  it("asks about the person's own requests only of someone who can open the Service Desk", () => {
    expect(keys(askPresets({ can: can([]), canOpenApp: url => url === 'desk' }))).toContain(
      'myWork',
    )
    expect(keys(askPresets({ can: can([]) }))).not.toContain('myWork')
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
    expect(hueOf('automationFailed')).toBe(CONCERN_HUES.automation)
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

// Every suggestion is answered with tools the assistant has: each preset and
// live suggestion names its tools, and each is in the generated tool reference.
// Every one has its text too.
describe('what the assistant is asked', () => {
  const root = join(dirname(fileURLToPath(import.meta.url)), '../../../../../..')
  const reference = readFileSync(join(root, 'docs/reference/mcp-tools.gen.md'), 'utf8')
  const tools = new Set([...reference.matchAll(/\{#([a-z_]+)\}/g)].map(m => m[1]))
  const texts = yaml.load(readFileSync(join(root, 'locale/en/human-webapp/home.yaml'), 'utf8')).ask
    .suggestions
  const live = liveSuggestions({
    requests: [
      { request: { ref: 'INC-1' }, clock: { state: 'breached' } },
      { request: { ref: 'INC-2' }, clock: { state: 'near' } },
    ],
    approvals: 1,
  })

  it('reads the tool reference', () => {
    expect(tools.size).toBeGreaterThan(100)
  })

  for (const p of [...ASK_PRESETS, ...live]) {
    it(`answers ${p.key} with tools the assistant has`, () => {
      expect(p.tools?.length, p.key).toBeGreaterThan(0)
      for (const tool of p.tools) expect(tools.has(tool), `${p.key}: ${tool}`).toBe(true)
    })

    it(`words ${p.key}`, () => {
      expect(texts[p.key], p.key).toBeTruthy()
    })
  }

  it('words no suggestion that is not offered', () => {
    const offered = new Set([...ASK_PRESETS, ...live].map(p => p.key))
    expect(Object.keys(texts).filter(k => !offered.has(k))).toEqual([])
  })
})
