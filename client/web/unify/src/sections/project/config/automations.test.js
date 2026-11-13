import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import {
  automationFacts,
  excerptKey,
  moduleLabel,
  newTaqPayload,
  newWorkflowPayload,
  runAsID,
  sortAutomations,
  sortWorkflows,
  startSummary,
  triggerSummary,
  workflowFacts,
  workflowModuleRef,
  workflowStart,
  workflowTriggers,
} from './automations'

const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..')
const locale = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
const A = locale.console.automations
const W = A.workflows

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
      labels: {},
    })
    expect(automationFacts({ ...taq, labels: { gdpr: '' } }, modules).labels).toEqual({ gdpr: '' })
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

describe('workflows', () => {
  // A workflow trigger row: its constraint values are plain strings.
  const wfTrigger = (workflowID, eventType, constraints = [], more = {}) => ({
    triggerID: `${workflowID}${eventType}`,
    workflowID,
    resourceType: 'compose:record',
    eventType,
    enabled: true,
    constraints,
    ...more,
  })
  const c = (name, value) => ({ name, op: '=', values: [value] })
  const welcome = {
    workflowID: '7',
    handle: 'welcome',
    enabled: true,
    runAs: '508',
    meta: { name: 'Welcome a student', description: ' Sends the welcome mail ' },
  }
  const helper = {
    workflowID: '8',
    handle: 'format_name',
    enabled: true,
    runAs: '0',
    meta: { subWorkflow: true },
  }

  it('reads the module a trigger names by handle or by ID, as the matchers do', () => {
    for (const name of ['module', 'module.handle']) {
      expect(workflowModuleRef({ constraints: [c(name, 'courses')] })).toEqual({
        value: 'courses',
        by: 'handle',
      })
    }
    for (const name of ['id', 'module.id', 'moduleID']) {
      expect(workflowModuleRef({ constraints: [c(name, '41')] })).toEqual({ value: '41', by: 'id' })
    }
    expect(workflowModuleRef({ constraints: [c('namespace', 'crm')] })).toEqual({
      value: '',
      by: '',
    })
  })

  it('words a record trigger with the module it names', () => {
    const one = [wfTrigger('7', 'afterCreate', [c('namespace', 'crm'), c('module', 'students')])]
    expect(say(workflowStart(welcome, one, modules))).toBe('on a record created in Students')
    const byID = [wfTrigger('7', 'beforeUpdate', [c('moduleID', '42')])]
    expect(say(workflowStart(welcome, byID, modules))).toBe('before a record is updated in courses')
    const anywhere = [wfTrigger('7', 'afterDelete', [c('namespace', 'crm')])]
    expect(say(workflowStart(welcome, anywhere, modules))).toBe('on a record deleted in any module')
  })

  it('takes an ID constraint as an ID and a handle constraint as a handle', () => {
    const numeric = { moduleID: '43', handle: '41', name: 'Handle 41' }
    const both = [students, numeric]
    const byID = [wfTrigger('7', 'afterCreate', [c('module.id', '41')])]
    expect(say(workflowStart(welcome, byID, both))).toBe('on a record created in Students')
    const byHandle = [wfTrigger('7', 'afterCreate', [c('module.handle', '41')])]
    expect(say(workflowStart(welcome, byHandle, both))).toBe('on a record created in Handle 41')
  })

  it('counts several triggers, and says nothing starts one with none', () => {
    const two = [
      wfTrigger('7', 'onManual'),
      wfTrigger('7', 'onInterval', [], { resourceType: 'system' }),
    ]
    expect(say(workflowStart(welcome, two))).toBe('2 triggers')
    expect(say(workflowStart(welcome, []))).toBe('no trigger yet')
  })

  it('says a sub-workflow with no trigger is called by another workflow', () => {
    expect(say(workflowStart(helper, []))).toBe('when another workflow calls it')
    expect(say(workflowStart(helper, [wfTrigger('8', 'onManual')]))).toBe(
      'run by hand (button or agent)',
    )
  })

  it("picks a workflow's own triggers from the project's rows, without deleted ones", () => {
    const rows = [
      wfTrigger('7', 'onManual'),
      wfTrigger('8', 'onInterval'),
      wfTrigger('7', 'afterCreate', [], { deletedAt: '2026-10-01T00:00:00Z' }),
    ]
    expect(workflowTriggers(welcome, rows).map(t => t.eventType)).toEqual(['onManual'])
  })

  it('state the name, description, state, sub-workflow tag, start, excerpt and runs-as', () => {
    const rows = [
      wfTrigger('7', 'afterCreate', [c('module', 'students')]),
      wfTrigger('9', 'onManual'),
    ]
    expect(workflowFacts(welcome, rows, modules)).toEqual({
      name: 'Welcome a student',
      description: 'Sends the welcome mail',
      enabled: true,
      subWorkflow: false,
      start: { key: 'record.after', params: { verb: 'Create', module: 'Students' } },
      excerpt: 'unattended',
      runAs: '508',
      labels: {},
    })
    expect(workflowFacts({ ...welcome, labels: { tier: '' } }, rows, modules).labels).toEqual({
      tier: '',
    })
    expect(workflowFacts({ ...helper, enabled: false }, rows, modules)).toEqual({
      name: 'format_name',
      description: '',
      enabled: false,
      subWorkflow: true,
      start: { key: 'subWorkflow' },
      excerpt: 'subWorkflow',
      runAs: '',
      labels: {},
    })
    expect(workflowFacts({ workflowID: '9', meta: {} }, rows).excerpt).toBe('manual')
  })

  it('has English for what a workflow card says', () => {
    expect(A.types).toEqual({ taq: 'TAQ', workflow: 'Workflow' })
    expect(Object.keys(W.excerpt).sort()).toEqual(['manual', 'none', 'subWorkflow', 'unattended'])
    expect(A.subWorkflow).toBe('Sub-workflow')
    expect(W.deleteConfirm).toBeUndefined()
    expect(locale.console.subs?.automations).toBeUndefined()
  })

  it('sort in creation order', () => {
    const ids = sortWorkflows([
      { workflowID: '12' },
      { workflowID: '9' },
      { workflowID: '10' },
    ]).map(w => w.workflowID)
    expect(ids).toEqual(['9', '10', '12'])
  })
})

describe('new automation payloads', () => {
  it('makes a disabled, empty TAQ with a handle no TAQ holds', () => {
    expect(
      newTaqPayload({
        projectID: 4,
        name: 'Notify owner',
        description: 'On every new order',
        taqs: [{ handle: 'notify_owner' }],
      }),
    ).toEqual({
      projectID: '4',
      handle: 'notify_owner_2',
      enabled: false,
      meta: { short: 'Notify owner', description: 'On every new order' },
    })
  })

  it('makes a disabled, empty workflow owned by its maker, run as its starter', () => {
    expect(
      newWorkflowPayload({ projectID: 4, name: 'Onboard', ownedBy: 7, workflows: [] }),
    ).toEqual({
      projectID: '4',
      handle: 'onboard',
      enabled: false,
      runAs: '0',
      ownedBy: '7',
      meta: { name: 'Onboard', description: '' },
    })
  })

  it('draws a new TAQ with its preset icon by name, and its colour', () => {
    expect(
      newTaqPayload({ projectID: 4, name: 'Notify', icon: 'pi pi-bolt', color: 'orange' }).meta,
    ).toEqual({
      short: 'Notify',
      description: '',
      icon: { type: 'name', value: 'pi pi-bolt' },
      color: 'orange',
    })
  })

  it('draws a new workflow with its icon and colour', () => {
    expect(
      newWorkflowPayload({
        projectID: 4,
        name: 'Onboard',
        icon: 'pi pi-sitemap',
        color: 'teal',
        ownedBy: 7,
      }).meta,
    ).toEqual({ name: 'Onboard', description: '', icon: 'pi pi-sitemap', color: 'teal' })
  })
})
