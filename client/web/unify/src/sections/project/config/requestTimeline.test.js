import { describe, expect, it } from 'vitest'
import { changeLabel, timelineLines } from './requestTimeline'

const request = { source: 'email', ruleID: '', firingID: '', versions: ['1', '2', '3'] }
const saved = (...changes) => ({ event: 'updated', changes })
const change = (key, old, nu) => ({
  key,
  ...(old === undefined ? {} : { old: [old] }),
  ...(nu === undefined ? {} : { new: [nu] }),
})
const partsOf = (entries, r = request) =>
  timelineLines({ entries: entries.map((e, i) => ({ actionID: String(i), ...e })) }, r).map(
    l => l.parts,
  )

describe('timelineLines', () => {
  it('words a raise by where it came from, and one a firing filed as the rule', () => {
    const raised = { event: 'created', actorID: '7' }
    expect(partsOf([raised])).toEqual([[{ key: 'raised.email' }]])
    expect(partsOf([raised], { ...request, ruleID: '5' })).toEqual([[{ key: 'raisedFromRule' }]])

    const [line] = timelineLines(
      { entries: [{ actionID: '1', ...raised }] },
      {
        ...request,
        ruleID: '5',
        firingID: '9',
      },
    )
    expect(line).toMatchObject({ byRule: true, parts: [{ key: 'openedByRule' }] })
  })

  it('words each move of the status as the desk says it', () => {
    const moved = (from, to) => partsOf([saved(change('status', from, to))])[0]
    expect(moved('new', 'in_progress')).toEqual([{ key: 'started' }])
    expect(moved('waiting_customer', 'in_progress')).toEqual([{ key: 'resumed' }])
    expect(moved('in_progress', 'waiting_customer')).toEqual([{ key: 'waitingCustomer' }])
    expect(moved('in_progress', 'waiting_third_party')).toEqual([{ key: 'waitingThirdParty' }])
    expect(moved('resolved', 'closed')).toEqual([{ key: 'closed' }])
    expect(moved('closed', 'in_progress')).toEqual([{ key: 'reopened' }])
    expect(moved('resolved', 'new')).toEqual([{ key: 'reopened' }])
    expect(moved('in_progress', 'new')).toEqual([{ key: 'status', status: 'new' }])
    expect(moved('in_progress', 'resolved')).toEqual([{ key: 'resolvedPlain' }])
  })

  it('reads a resolution into the resolve, and leaves the stamp out', () => {
    expect(
      partsOf([
        saved(
          change('status', 'in_progress', 'resolved'),
          change('resolvedAt', undefined, '2026-10-26T10:00:00Z'),
          change('meta.resolution', undefined, 'Rolled back'),
        ),
      ]),
    ).toEqual([[{ key: 'resolved', note: 'Rolled back' }]])
  })

  it('names who was assigned, and an assign that moved the status says only that', () => {
    expect(
      partsOf([saved(change('assigneeID', '0', '42'), change('status', 'new', 'assigned'))]),
    ).toEqual([[{ key: 'assigned', userID: '42' }]])
    expect(partsOf([saved(change('assigneeID', '42', '0'))])).toEqual([[{ key: 'unassigned' }]])
    expect(
      partsOf([saved(change('assigneeID', '0', '42'), change('status', 'new', 'in_progress'))]),
    ).toEqual([[{ key: 'started' }, { key: 'assigned', userID: '42' }]])
  })

  it('names a new priority, and every other field it edited once', () => {
    expect(
      partsOf([
        saved(
          change('priority', 'medium', 'high'),
          change('title', 'a', 'b'),
          change('meta.fields.impact', undefined, 'widespread'),
          change('meta.tags.0', undefined, 'x'),
          change('meta.tags.1', undefined, 'y'),
        ),
      ]),
    ).toEqual([
      [
        { key: 'priority', priority: 'high' },
        { key: 'edited', labels: ['fields.title', 'fields.impact', 'fields.tags'] },
      ],
    ])
  })

  it('names a new impact or urgency and the priority it gave', () => {
    expect(
      partsOf([
        saved(change('meta.impact', 'medium', 'high'), change('priority', 'medium', 'high')),
        saved(change('meta.urgency', 'medium', 'low')),
      ]),
    ).toEqual([
      [
        { key: 'impact', level: 'high' },
        { key: 'now', priority: 'high' },
      ],
      [{ key: 'urgency', level: 'low' }],
    ])
  })

  it('says when a save confirmed it at triage, before what else it changed', () => {
    expect(
      partsOf([
        saved(change('untriaged', 'true', 'false')),
        saved(change('untriaged', 'true', 'false'), change('meta.urgency', 'medium', 'high')),
      ]),
    ).toEqual([[{ key: 'triaged' }], [{ key: 'triaged' }, { key: 'urgency', level: 'high' }]])
  })

  it("words the advisor's recommendation as its own line, and why another priority was picked", () => {
    const advised = saved(
      change('meta.advice.queue', undefined, 'first_line'),
      change('meta.advice.priority', undefined, 'high'),
      change('meta.advice.assigneeID', undefined, '13'),
      change('meta.advice.at', undefined, '2026-11-07T10:00:00Z'),
    )
    const failed = saved(change('meta.advice.error', undefined, 'not_permitted'))
    const again = saved(
      change('meta.advice.error', 'failed', ''),
      change('meta.advice.queue', '', 'problems'),
      change('meta.advice.priority', '', 'low'),
    )
    const reason = saved(change('meta.triageReason', '', 'One region only.'))
    const lines = timelineLines(
      { entries: [advised, failed, again, reason].map((e, i) => ({ actionID: String(i), ...e })) },
      request,
    )
    expect(lines.map(l => l.parts)).toEqual([
      [{ key: 'advised', priority: 'high', queue: 'first_line', userID: '13' }],
      [{ key: 'adviceFailed', error: 'not_permitted' }],
      [{ key: 'advised', priority: 'low', queue: 'problems', userID: '' }],
      [{ key: 'triageReason', note: 'One region only.' }],
    ])
    expect(lines.map(l => !!l.byAdvisor)).toEqual([true, true, true, false])
  })

  it('leaves out a save that changed nothing a line names', () => {
    expect(partsOf([saved(change('resolvedAt', '2026-10-26T10:00:00Z'))])).toEqual([])
    expect(partsOf([{ event: 'deleted' }])).toEqual([])
  })

  it('words a later firing as the rule, with the evidence it opens', () => {
    const [line] = timelineLines(
      {
        entries: [
          {
            actionID: '1',
            event: 'refired',
            at: '2026-10-27T10:00:00Z',
            ruleID: '5',
            ruleVersionID: '3',
            firingID: '11',
            events: 3,
          },
        ],
      },
      { ...request, ruleID: '4', firingID: '9' },
    )
    expect(line).toMatchObject({
      byRule: true,
      parts: [{ key: 'refired', events: 3 }],
      evidence: { ruleID: '5', ruleVersionID: '3', firingID: '11', events: 3 },
    })
    expect(partsOf([{ event: 'refired' }])).toEqual([[{ key: 'refired', events: 0 }]])
  })

  it('words a carry-over from the version tagged before the one it went to', () => {
    expect(partsOf([{ event: 'carriedOver', versionID: '3' }])).toEqual([
      [{ key: 'carriedOver', from: '2', to: '3' }],
    ])
    expect(partsOf([{ event: 'carriedOver', versionID: '9' }])).toEqual([
      [{ key: 'carriedOverTo', to: '9' }],
    ])
  })

  it('words a collaborator or watcher added or taken off, and who did it to themselves', () => {
    const person = (event, actorID, personID, personKind) => ({
      event,
      actorID,
      personID,
      personKind,
    })
    expect(
      partsOf([
        person('personAdded', '7', '8', 'collaborator'),
        person('personAdded', '8', '8', 'watcher'),
        person('personRemoved', '8', '8', 'watcher'),
        person('personRemoved', '7', '9', 'watcher'),
      ]),
    ).toEqual([
      [{ key: 'person', change: 'added', kind: 'collaborator', userID: '8', self: false }],
      [{ key: 'person', change: 'added', kind: 'watcher', userID: '8', self: true }],
      [{ key: 'person', change: 'removed', kind: 'watcher', userID: '8', self: true }],
      [{ key: 'person', change: 'removed', kind: 'watcher', userID: '9', self: false }],
    ])
  })

  it("words a clock's warning and escalation as the service level's, with who it told", () => {
    const lines = timelineLines(
      {
        entries: [
          { actionID: 'b', event: 'slaEscalated', clock: 'resolve', notifiedIDs: ['9'] },
          { actionID: 'a', event: 'slaWarned', clock: 'respond', notifiedIDs: ['7', '8'] },
          { actionID: 'c', event: 'slaEscalated', clock: 'resolve' },
        ],
      },
      request,
    )
    expect(lines.map(l => l.bySla)).toEqual([true, true, true])
    expect(lines.map(l => l.parts)).toEqual([
      [{ key: 'slaEscalated', clock: 'resolve', userIDs: ['9'] }],
      [{ key: 'slaWarned', clock: 'respond', userIDs: ['7', '8'] }],
      [{ key: 'slaEscalated', clock: 'resolve', userIDs: [] }],
    ])
    expect(
      partsOf([{ event: 'slaWarned', clock: 'resolve' }], {
        ...request,
        sla: { policy: 'due_date' },
      }),
    ).toEqual([[{ key: 'slaWarned', clock: 'due', userIDs: [] }]])
  })

  it('keeps the order the server sent, newest first', () => {
    const lines = timelineLines(
      {
        entries: [
          { actionID: 'b', event: 'updated', changes: [change('status', 'resolved', 'closed')] },
          { actionID: 'a', event: 'created', actorID: '7' },
        ],
      },
      request,
    )
    expect(lines.map(l => l.id)).toEqual(['b', 'a'])
    expect(lines[1].actorID).toBe('7')
  })
})

describe('changeLabel', () => {
  it('labels a change by the field the ticket shows it under', () => {
    expect(changeLabel('meta.fields.impact')).toBe('fields.impact')
    expect(changeLabel('meta.resolution')).toBe('timeline.fields.resolution')
    expect(changeLabel('description')).toBe('timeline.fields.description')
    expect(changeLabel('riskScenarioID')).toBe('fields.riskScenario')
    expect(changeLabel('aiSystemID')).toBe('fields.aiSystem')
    expect(changeLabel('dueAt')).toBe('fields.dueAt')
  })
})
