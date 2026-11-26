import { describe, expect, it } from 'vitest'
import {
  actionKind,
  addStep,
  blankRule,
  duplicateOf,
  eventGroups,
  eventLabel,
  eventMatches,
  eventTitles,
  logLine,
  resourceHue,
  resourceIcon,
  evidenceFromApi,
  firingFromApi,
  offsetWords,
  moveStep,
  PATTERN_GROUPS,
  PATTERN_KEYS,
  PATTERNS,
  pickEvent,
  pickTarget,
  ruleFromApi,
  ruleMatches,
  rulePayload,
  ruleSnapshot,
  goneSteps,
  ruleLive,
  rulesWatching,
  stepsForPattern,
  targetKind,
  takesField,
  takesRecord,
} from './monitoringRules'

const raw = {
  projectMonitoringRuleID: '81',
  name: 'Edits after a block',
  status: 'active',
  pattern: 'strict-seq',
  riskScenarioID: '31',
  ownerID: '0',
  meta: {
    icon: 'pi pi-shield',
    color: 'teal',
    windowN: 2,
    windowUnit: 'hours',
    steps: [
      {
        event: 'system:project-runtime-enforcement.trigger',
        target: 'corteza::system:project-runtime-enforcement/71',
      },
      {
        event: 'compose:record.update',
        target: 'corteza::compose:module/7',
        field: 'status',
        recordID: '9',
        scope: 'claims edited',
      },
    ],
    notes: 'Someone works around the blacklist.',
  },
  fires: 4,
  updatedAt: '2026-10-21T10:00:00Z',
}

describe('monitoring rule records', () => {
  it('reads a row and writes it back as it was', () => {
    const r = ruleFromApi(raw)
    expect(r).toMatchObject({ id: '81', riskScenarioID: '31', ownerID: '', windowN: 2, fires: 4 })
    expect(rulePayload(r)).toEqual({
      name: 'Edits after a block',
      status: 'active',
      pattern: 'strict-seq',
      riskScenarioID: '31',
      ownerID: '0',
      windowN: 2,
      windowUnit: 'hours',
      count: 0,
      steps: [
        {
          event: 'system:project-runtime-enforcement.trigger',
          target: 'corteza::system:project-runtime-enforcement/71',
          field: '',
          recordID: '',
          scope: '',
        },
        {
          event: 'compose:record.update',
          target: 'corteza::compose:module/7',
          field: 'status',
          recordID: '9',
          scope: 'claims edited',
        },
      ],
      notes: 'Someone works around the blacklist.',
      actions: [],
      icon: 'pi pi-shield',
      color: 'teal',
    })
  })

  it('opens clean: a row read back snapshots like the payload it came from', () => {
    expect(ruleSnapshot(ruleFromApi(raw))).toBe(ruleSnapshot(ruleFromApi(raw)))
  })

  it('leaves out what the pattern does not use', () => {
    const single = { ...ruleFromApi(raw), pattern: 'single', count: 5 }
    expect(rulePayload(single)).toMatchObject({ windowN: 0, windowUnit: '', count: 0 })
  })

  it('duplicates as a draft that has never fired, with its own steps', () => {
    const r = ruleFromApi(raw)
    const copy = duplicateOf(r, 'Edits after a block (copy)')
    expect(copy).toMatchObject({ id: '', status: 'draft', fires: 0, pattern: 'strict-seq' })
    copy.steps[0].scope = 'x'
    expect(r.steps[0].scope).toBe('')
  })

  it('starts as a draft of one event in a period', () => {
    expect(blankRule()).toMatchObject({
      status: 'draft',
      pattern: 'single-window',
      steps: [{ event: 'compose:record.update' }],
    })
  })
})

describe('pattern groups', () => {
  it('holds every pattern once, split by whether it takes a period', () => {
    expect(PATTERN_GROUPS.flatMap(g => g.patterns).sort()).toEqual([...PATTERN_KEYS].sort())
    expect(PATTERN_GROUPS.find(g => g.key === 'instant').patterns).toEqual(['single'])
    expect(
      PATTERN_GROUPS.find(g => g.key === 'windowed').patterns.every(p => PATTERNS[p].window),
    ).toBe(true)
  })
})

describe('steps', () => {
  const two = ruleFromApi(raw).steps

  it('keeps one step for a single event and two for a sequence', () => {
    expect(stepsForPattern(two, 'single')).toHaveLength(1)
    expect(stepsForPattern(two.slice(0, 1), 'any-seq')).toHaveLength(2)
    expect(stepsForPattern(two.slice(0, 1), 'count')).toHaveLength(1)
    expect(stepsForPattern([], 'single')).toHaveLength(1)
  })

  it('adds a step on the last event and moves one within bounds', () => {
    expect(addStep(two)[2].event).toBe('compose:record.update')
    expect(moveStep(two, 1, -1)[0].event).toBe('compose:record.update')
    expect(moveStep(two, 1, 1)).toBe(two)
  })

  it('keeps a target only for an event of the same kind', () => {
    expect(targetKind('compose:record.lookup')).toBe('corteza::compose:module')
    expect(targetKind('system:user.create')).toBe('')
    expect(pickEvent(two[1], 'compose:record.delete').target).toBe('corteza::compose:module/7')
    expect(pickEvent(two[1], ' system:project-runtime-enforcement.trigger'.trim()).target).toBe('')
  })

  it('narrows a record step to a field it writes or one record, on a module only', () => {
    const mod = 'corteza::compose:module/7'
    const step = {
      event: 'compose:record.update',
      target: mod,
      field: 'status',
      recordID: '3',
      scope: '',
    }
    expect(takesField(step) && takesRecord(step)).toBe(true)
    expect(takesField({ ...step, target: '' })).toBe(false)

    const viewed = pickEvent(step, 'compose:record.lookup')
    expect([viewed.field, viewed.recordID]).toEqual(['', '3'])
    const created = pickEvent(step, 'compose:record.create')
    expect([created.field, created.recordID]).toEqual(['status', ''])
    const other = pickTarget(step, 'corteza::compose:module/8')
    expect([other.field, other.recordID]).toEqual(['', '3'])
    expect(pickTarget(step, '')).toMatchObject({ field: '', recordID: '' })
  })
})

describe('event catalogue', () => {
  const catalogue = [
    {
      event: 'compose:record.update',
      component: 'compose',
      resource: 'compose:record',
      title: 'Update Record',
      category: 'Record Actions',
      log: 'updated {{record}}',
      severity: 'notice',
    },
    {
      event: 'compose:record.create',
      component: 'compose',
      resource: 'compose:record',
      title: 'Create Record',
      category: 'Record Actions',
      log: 'created {{record}}',
    },
    {
      event: 'compose:attachment.create',
      component: 'compose',
      resource: 'compose:attachment',
      title: 'Upload Attachment',
      category: 'Attachment Actions',
    },
    {
      event: 'system:attachment.create',
      component: 'system',
      resource: 'system:attachment',
      title: 'Upload Attachment',
      category: 'Attachment Actions',
    },
  ]

  it('names an event by its title, else spells it from its key', () => {
    const titles = eventTitles(catalogue)
    expect(eventLabel('compose:record.update', titles)).toBe('Update Record')
    expect(eventLabel('compose:record.searchSensitive', titles)).toBe('Search sensitive · Record')
    expect(eventLabel('compose:record.update')).toBe('Update · Record')
  })

  it('groups by category, telling apart a title two components share', () => {
    const groups = eventGroups(catalogue)
    expect(groups.map(g => g.label)).toEqual([
      'Compose — Attachment Actions',
      'Record Actions',
      'System — Attachment Actions',
    ])
    expect(groups[1].items.map(i => [i.value, i.label])).toEqual([
      ['compose:record.create', 'Create Record'],
      ['compose:record.update', 'Update Record'],
    ])
  })

  it('searches by title, key, log message and category', () => {
    const [, records] = eventGroups(catalogue)
    const update = records.items[1]
    for (const q of ['update rec', 'record.update', 'updated {{', 'record actions']) {
      expect(eventMatches(update, q)).toBe(true)
    }
    expect(eventMatches(update, 'attachment')).toBe(false)
  })

  it('gives each category its resource icon and each event its kind of action', () => {
    const groups = eventGroups(catalogue)
    expect(groups.map(g => g.icon)).toEqual(['pi pi-paperclip', 'pi pi-table', 'pi pi-paperclip'])
    expect(groups.map(g => g.hue)).toEqual(['gray', 'indigo', 'gray'])
    expect(groups[1].items.map(i => i.kind)).toEqual(['create', 'update'])
  })

  it('names one icon for a resource whichever component logs it', () => {
    expect(resourceIcon('compose:access_control')).toBe('pi pi-lock')
    expect(resourceIcon('automation:access_control')).toBe('pi pi-lock')
    expect(resourceIcon('system:chatbot-session')).toBe('pi pi-history')
    expect(resourceIcon('automation:unheard-of')).toBe('pi pi-sync')
    expect(resourceIcon('')).toBe('pi pi-list')
    expect(resourceIcon('system:agent')).toBe('pi pi-sparkles')
    expect(resourceIcon('compose:ng-automation')).toBe('pi pi-bolt')
    expect(resourceHue('compose:record')).toBe('indigo')
    expect(resourceHue('compose:access_control')).toBe('fuchsia')
  })

  it('sorts actions into kinds', () => {
    const kinds = ['create', 'update', 'delete', 'undelete', 'lookup', 'searchSensitive']
    expect(kinds.map(actionKind)).toEqual(['create', 'update', 'delete', 'restore', 'read', 'read'])
    for (const a of ['getExecutions', 'findByIDs', 'listRoles', 'describe']) {
      expect(actionKind(a)).toBe('read')
    }
    for (const a of ['memberAdd', 'publish', 'toolCall', 'patch', '']) {
      expect(actionKind(a)).toBe('other')
    }
  })

  it('marks the placeholders of a log message', () => {
    expect(logLine('{{outcome}} a reply of {{agent}}')).toBe('‹outcome› a reply of ‹agent›')
  })
})

describe('rulesWatching', () => {
  it('counts active rules on the enforcement or on any enforcement', () => {
    const named = ruleFromApi(raw)
    const any = {
      ...named,
      id: '82',
      steps: [{ event: 'system:project-runtime-enforcement.trigger', target: '', scope: '' }],
    }
    const other = {
      ...named,
      id: '83',
      steps: [
        {
          event: 'system:project-runtime-enforcement.trigger',
          target: 'corteza::system:project-runtime-enforcement/72',
          scope: '',
        },
      ],
    }
    const paused = { ...any, id: '84', status: 'paused' }
    const draft = { ...named, id: '85', status: 'draft' }
    expect(rulesWatching([named, any, other, paused, draft], '71').map(r => r.id)).toEqual([
      '81',
      '82',
    ])
  })
})

describe('goneSteps', () => {
  const rule = {
    ...ruleFromApi(raw),
    steps: [
      { event: 'compose:record.update', target: 'corteza::compose:module/7', scope: '' },
      { event: 'compose:record.update', target: '', scope: '' },
      {
        event: 'system:project-runtime-enforcement.trigger',
        target: 'corteza::system:project-runtime-enforcement/71',
        scope: '',
      },
    ],
  }

  it('numbers the steps whose target the version no longer holds', () => {
    expect(goneSteps(rule, new Set(['7', '71']))).toEqual([])
    expect(goneSteps(rule, new Set(['71']))).toEqual([1])
    expect(goneSteps(rule, new Set())).toEqual([1, 3])
    expect(goneSteps(rule, null)).toEqual([], 'nothing is gone while the version is unknown')
  })

  it('takes a rule as live only when active with every target held', () => {
    expect(ruleLive(rule, new Set(['7', '71']))).toBe(true)
    expect(ruleLive(rule, new Set(['71']))).toBe(false)
    expect(ruleLive({ ...rule, status: 'paused' }, new Set(['7', '71']))).toBe(false)
    expect(rulesWatching([rule], '71', new Set(['71']))).toEqual([])
    expect(rulesWatching([rule], '71', new Set(['7', '71'])).map(r => r.id)).toEqual(['81'])
  })
})

describe('ruleMatches', () => {
  const r = ruleFromApi(raw)
  it('filters by scenario, pattern, the scenario’s AI system and text', () => {
    const sys = id => (id === '31' ? ['5', '7'] : [])
    expect(
      ruleMatches(r, { riskScenarioID: '31', pattern: 'strict-seq', aiSystemID: '5' }, '', sys),
    ).toBe(true)
    expect(ruleMatches(r, { aiSystemID: '7' }, '', sys)).toBe(true)
    expect(ruleMatches(r, { aiSystemID: '6' }, '', sys)).toBe(false)
    expect(ruleMatches(r, { pattern: 'count' })).toBe(false)
    expect(ruleMatches(r, {}, 'claims', sys, 'claims edited')).toBe(true)
    expect(ruleMatches(r, {}, 'passport', sys, 'claims edited')).toBe(false)
  })
})

describe('evidence', () => {
  const rule = {
    steps: [
      { event: 'compose:record.lookup', scope: 'a ticket opened' },
      { event: 'compose:record.delete', scope: '' },
    ],
  }
  const at = s => `2026-10-22T11:25:${String(s).padStart(2, '0')}Z`

  it('lists a firing', () => {
    expect(firingFromApi({ firingID: '9', firedAt: at(3), events: 2 })).toEqual({
      id: '9',
      firedAt: at(3),
      events: 2,
    })
  })

  it('groups the matched events by the step each filled, in step order', () => {
    const ev = evidenceFromApi(
      {
        firing: {
          firedAt: at(30),
          events: 3,
          meta: {
            matches: [
              { step: 1, actionID: '2', at: at(10), event: 'compose:record.delete', actorID: '7' },
              { step: 0, actionID: '1', at: at(0), event: 'compose:record.lookup' },
              { step: -1, actionID: '3', at: at(30), event: 'compose:record.update' },
            ],
          },
        },
        around: [{ actionID: '1', at: at(0), event: 'compose:record.lookup', matched: true }],
        minutes: 5,
        actors: { 7: 'Ana' },
      },
      rule,
    )

    expect(ev.groups.map(g => [g.step, g.rows.map(r => r.actionID)])).toEqual([
      [0, ['1']],
      [1, ['2']],
      [-1, ['3']],
    ])
    expect(ev.groups[0].scope).toBe('a ticket opened')
    expect(ev.groups[1].rows[0]).toMatchObject({ offset: -20, actorID: '7' })
    expect(ev.matched).toBe(3)
    expect(ev.around).toHaveLength(1)
    expect(ev.around[0]).toMatchObject({ matched: true, offset: -30 })
    expect(ev.minutes).toBe(5)
    expect(ev.actors).toEqual({ 7: 'Ana' })
  })

  it('leaves out a step nothing filled', () => {
    const ev = evidenceFromApi(
      { firing: { firedAt: at(0), meta: { matches: [{ step: 1, actionID: '2', at: at(0) }] } } },
      rule,
    )
    expect(ev.groups.map(g => g.step)).toEqual([1])
    expect(ev.around).toEqual([])
  })

  it("reads the AI system's related events and runs", () => {
    const ev = evidenceFromApi(
      {
        firing: { firedAt: at(40), meta: { matches: [] } },
        aiSystemID: '40',
        aiSystem: 'Intruder alert',
        related: {
          minutes: 5,
          scope: 'both',
          components: [
            { ref: 'corteza::compose:module/8', kind: 'corteza::compose:module', name: 'Kornel' },
          ],
          system: [
            { actionID: '1', at: at(10), component: 'corteza::compose:module/8', inside: true },
          ],
          runs: [
            {
              traceID: 't1',
              automations: [
                { kind: 'workflow', automationID: '5', name: 'Copy on update', runID: '77' },
              ],
              touches: ['corteza::compose:module/8'],
              outside: 1,
              events: [
                { actionID: '2', at: at(45), component: 'corteza::compose:module/8', inside: true },
                { actionID: '3', at: at(59), inside: false },
              ],
            },
          ],
          truncated: true,
        },
      },
      rule,
    )

    expect(ev.aiSystemID).toBe('40')
    expect(ev.aiSystem).toBe('Intruder alert')
    expect(ev.related.components).toEqual({
      'corteza::compose:module/8': { name: 'Kornel', type: 'corteza::compose:module' },
    })
    expect(ev.related.system[0]).toMatchObject({ actionID: '1', offset: -30, inside: true })
    expect(ev.related.runs[0]).toMatchObject({
      traceID: 't1',
      automations: [{ kind: 'workflow', name: 'Copy on update', runID: '77' }],
      outside: 1,
    })
    expect(ev.related.runs[0].rows.map(r => [r.actionID, r.inside, r.component])).toEqual([
      ['2', true, 'corteza::compose:module/8'],
      ['3', false, ''],
    ])
    expect(ev.related.truncated).toBe(true)
  })

  it('has no related events unless asked, and names no AI system when there is none', () => {
    const ev = evidenceFromApi({ firing: { firedAt: at(0) }, aiSystemID: '0' }, rule)
    expect(ev.related).toBe(null)
    expect(ev.aiSystemID).toBe('')
  })

  it('words how far an event sat from the firing', () => {
    expect(offsetWords(0)).toEqual({ key: 'atTrigger', count: 0 })
    expect(offsetWords(-12)).toEqual({ key: 'beforeSeconds', count: 12 })
    expect(offsetWords(45)).toEqual({ key: 'afterSeconds', count: 45 })
    expect(offsetWords(-150)).toEqual({ key: 'beforeMinutes', count: 3 })
    expect(offsetWords(600)).toEqual({ key: 'afterMinutes', count: 10 })
  })
})
