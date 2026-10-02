import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import {
  automationFacts,
  excerptKey,
  moduleLabel,
  runAsID,
  sortAutomations,
  startSummary,
  triggerSummary,
} from './automations'

const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..')
const locale = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
const A = locale.console.automations

// A summary in English, the way the register words it: the verb on its own,
// the plural picked by count.
const say = ({ key, params = {} }) => {
  const p = { ...params }
  if (p.verb) p.verb = A.verbs[p.verb]
  let text = key.split('.').reduce((node, k) => node?.[k], A.triggers)
  if (key === 'several') text = text.split(' | ')[Math.min(p.count, 2)]
  return text.replace(/\{(\w+)\}/g, (_, k) => p[k])
}

const students = { moduleID: '41', handle: 'students', name: 'Students' }
const modules = [students, { moduleID: '42', handle: 'courses' }]

const recordTrigger = (eventType, module) => ({
  resourceType: 'compose:record',
  eventType,
  constraints: [
    { name: 'namespace', op: '=', values: [{ '@type': 'ID', '@value': '9' }] },
    ...(module ? [{ name: 'module', op: '=', values: [module] }] : []),
  ],
})
const manual = { resourceType: 'compose:record', eventType: 'onManual', constraints: [] }
const interval = { resourceType: 'system', eventType: 'onInterval', constraints: [] }

describe('trigger summary', () => {
  it('names the module a record trigger watches, by ID or by handle', () => {
    const byID = recordTrigger('afterCreate', { '@type': 'ID', '@value': '41' })
    expect(triggerSummary(byID, modules)).toEqual({
      key: 'record.after',
      params: { verb: 'Create', module: 'Students' },
    })
    expect(say(triggerSummary(byID, modules))).toBe('on a record created in Students')
    const byHandle = recordTrigger('beforeUpdate', { '@type': 'Handle', '@value': 'courses' })
    expect(say(triggerSummary(byHandle, modules))).toBe('before a record is updated in courses')
  })

  it('names a module it cannot find by the reference it holds', () => {
    const gone = recordTrigger('afterDelete', { '@type': 'ID', '@value': '77' })
    expect(say(triggerSummary(gone, modules))).toBe('on a record deleted in 77')
    expect(moduleLabel('77', [])).toBe('77')
  })

  it('says any module when a record trigger names none', () => {
    expect(say(triggerSummary(recordTrigger('afterUndelete'), modules))).toBe(
      'on a record restored in any module',
    )
  })

  it.each([
    [manual, 'run by hand (button or agent)'],
    [interval, 'on a schedule'],
    [{ resourceType: 'system', eventType: 'onTimestamp' }, 'at a set date and time'],
    [
      { resourceType: 'automation:trigger:agentic', eventType: 'onAgentic' },
      'when an agent calls it',
    ],
    [
      { resourceType: 'corteza::system:chatbot', eventType: 'onBeforeStep' },
      'before a chatbot step runs',
    ],
    [{ resourceType: 'system:user', eventType: 'afterSuspend' }, 'on a user account suspended'],
    [
      { resourceType: 'corteza::system:connection-webhook/5', eventType: 'pushed' },
      "when a connection's webhook receives pushed",
    ],
    [{ resourceType: 'mystery', eventType: 'onPing' }, 'on the onPing event'],
  ])('words %o', (trigger, words) => {
    expect(say(triggerSummary(trigger, modules))).toBe(words)
  })

  it('has English for every key it can return', () => {
    expect(Object.keys(A.verbs).sort()).toEqual([
      'Create',
      'Delete',
      'Suspend',
      'Undelete',
      'Unsuspend',
      'Update',
    ])
    for (const when of ['before', 'after']) {
      for (const kind of ['record', 'anyRecord', 'user']) {
        expect(A.triggers[kind][when], `${kind}.${when}`).toContain('{verb}')
      }
    }
  })
})

describe('start summary', () => {
  it('is the one trigger, a count for several, or none', () => {
    const one = { triggers: [recordTrigger('afterCreate', { '@value': '41' })] }
    expect(say(startSummary(one, modules))).toBe('on a record created in Students')
    const two = { triggers: [manual, interval] }
    expect(startSummary(two)).toEqual({ key: 'several', params: { count: 2 } })
    expect(say(startSummary(two))).toBe('2 triggers')
    expect(say(startSummary({ triggers: [] }))).toBe('no trigger yet')
    expect(say(startSummary({}))).toBe('no trigger yet')
  })

  it('leaves deleted triggers out', () => {
    const taq = { triggers: [manual, { ...interval, deletedAt: '2026-10-01T00:00:00Z' }] }
    expect(say(startSummary(taq))).toBe('run by hand (button or agent)')
  })
})

describe('excerpt and runs-as', () => {
  it('says unattended only when something other than a button or agent starts it', () => {
    expect(excerptKey({ triggers: [interval] })).toBe('unattended')
    expect(excerptKey({ triggers: [manual, interval] })).toBe('unattended')
    expect(excerptKey({ triggers: [manual] })).toBe('manual')
    expect(excerptKey({ triggers: [] })).toBe('none')
    expect(A.excerpt.unattended).toMatch(/^Runs unattended when its trigger fires\./)
  })

  it('runs as its runAs user, else whoever starts it', () => {
    expect(runAsID({ runAs: '508' })).toBe('508')
    expect(runAsID({ runAs: '0' })).toBe('')
    expect(runAsID({})).toBe('')
    expect(A.runsAs.replace('{name}', 'Kai')).toBe("Runs as Kai · borrows that account's access")
    expect(A.runsAsStarter).toBe('Runs as the person or event that starts it')
  })
})

describe('card facts', () => {
  it('state the name, description, state, start, excerpt and runs-as', () => {
    const taq = {
      automationID: '3',
      handle: 'welcome',
      meta: { short: 'Welcome a student', description: ' Sends the welcome mail ' },
      enabled: false,
      runAs: '508',
      triggers: [recordTrigger('afterCreate', { '@type': 'ID', '@value': '41' })],
    }
    expect(automationFacts(taq, modules)).toEqual({
      name: 'Welcome a student',
      description: 'Sends the welcome mail',
      enabled: false,
      start: { key: 'record.after', params: { verb: 'Create', module: 'Students' } },
      excerpt: 'unattended',
      runAs: '508',
    })
  })

  it('fall back to the handle, and read a TAQ with no enabled flag as enabled', () => {
    const facts = automationFacts({ handle: 'by_hand', triggers: [manual] })
    expect(facts.name).toBe('by_hand')
    expect(facts.description).toBe('')
    expect(facts.enabled).toBe(true)
    expect(facts.excerpt).toBe('manual')
    expect(facts.runAs).toBe('')
  })
})

it('sorts in creation order', () => {
  const ids = sortAutomations([
    { automationID: '12' },
    { automationID: '9' },
    { automationID: '10' },
  ]).map(a => a.automationID)
  expect(ids).toEqual(['9', '10', '12'])
})
