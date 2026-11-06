import { describe, expect, it } from 'vitest'
import { blankRule, duplicateOf, ruleFromApi, rulePayload, ruleSnapshot } from './monitoringRules'
import {
  actionFromApi,
  actionPayload,
  blankAction,
  duplicateAction,
  parentCandidates,
  parentIndex,
  recipientCount,
} from './ruleActions'

const raw = {
  id: 'a1',
  type: 'incident',
  title: 'Tickets deleted',
  priority: 'high',
  fields: { impact: 'multiple_users' },
  tags: ['ai-behaviour'],
  dueN: 3,
  dueUnit: 'days',
  assigneeID: '12',
  notifyUserIDs: ['12', 13],
  notifyRoles: ['builder'],
  notifyBy: ['app', 'email'],
  message: 'Check who deleted them.',
}

describe('an action', () => {
  it('reads what the server keeps, and a row with nothing set', () => {
    expect(actionFromApi(raw)).toMatchObject({
      ...raw,
      description: '',
      notifyUserIDs: ['12', '13'],
    })
    expect(actionFromApi({ id: 'a2' })).toEqual({
      id: 'a2',
      type: 'incident',
      title: '',
      description: '',
      impact: 'medium',
      urgency: 'medium',
      priority: 'medium',
      fields: {},
      tags: [],
      dueN: null,
      dueUnit: 'days',
      assigneeID: '',
      notifyUserIDs: [],
      notifyRoles: [],
      notifyBy: ['app'],
      message: '',
      everyFiring: false,
      parentActionID: '',
      optional: false,
    })
  })

  it('files a backlog item under another action, required unless optional', () => {
    const blg = actionFromApi({
      id: 'b1',
      type: 'issue_backlog',
      parentActionID: 'a1',
      optional: true,
    })
    expect(actionPayload(blg)).toMatchObject({ parentActionID: 'a1', optional: true })
    expect(blankAction('issue_backlog')).toMatchObject({ parentActionID: '', optional: false })
    expect(
      actionPayload(actionFromApi({ ...raw, parentActionID: 'b1', optional: true })),
    ).toMatchObject({ parentActionID: '', optional: false })

    const actions = [blg, actionFromApi(raw), actionFromApi({ id: 'b2', type: 'issue_backlog' })]
    expect(parentCandidates(actions).map(c => [c.action.id, c.index])).toEqual([['a1', 1]])
    expect(parentIndex(actions, blg)).toBe(1)
    expect(parentIndex(actions, actions[2])).toBe(-1)
    expect(parentIndex(actions, { ...blg, parentActionID: 'b2' })).toBe(-1)
    expect(parentIndex([blg], blg)).toBe(-1)
  })

  it('adds a repeat firing to its open request unless it files on every firing', () => {
    expect(blankAction('task').everyFiring).toBe(false)
    expect(actionPayload(actionFromApi(raw)).everyFiring).toBe(false)
    expect(actionPayload(actionFromApi({ ...raw, everyFiring: true })).everyFiring).toBe(true)
  })

  it('sends what was typed trimmed, and only the fields set', () => {
    const a = {
      ...actionFromApi(raw),
      title: ' Tickets deleted ',
      fields: { urgency: ' ', impact: 'widespread' },
    }
    expect(actionPayload(a)).toMatchObject({
      title: 'Tickets deleted',
      fields: { impact: 'widespread' },
    })
  })

  it('sends tags once each, a unit only with a due date, and channels in order', () => {
    const a = {
      ...actionFromApi(raw),
      tags: [' ai-behaviour', 'ai-behaviour ', ' '],
      notifyBy: ['email', 'app'],
    }
    expect(actionPayload(a)).toMatchObject({
      tags: ['ai-behaviour'],
      dueN: 3,
      dueUnit: 'days',
      notifyBy: ['app', 'email'],
    })
    expect(actionPayload({ ...a, dueN: null })).toMatchObject({ dueN: 0, dueUnit: '' })
  })

  it('starts blank under an ID of its own, and is copied under another', () => {
    const a = blankAction('incident', 'Bulk ticket deletion')
    const b = blankAction('incident')
    expect(a.id).not.toBe(b.id)
    expect(a).toMatchObject({ type: 'incident', title: 'Bulk ticket deletion', priority: 'medium' })

    const copy = duplicateAction(actionFromApi(raw))
    expect(copy.id).not.toBe('a1')
    expect(actionPayload({ ...copy, id: 'a1' })).toEqual(actionPayload(actionFromApi(raw)))
  })

  it('counts the people and roles it tells', () => {
    expect(recipientCount(actionFromApi(raw))).toBe(3)
  })
})

describe('a rule with actions', () => {
  const row = { projectMonitoringRuleID: '7', pattern: 'single', meta: { actions: [raw] } }

  it('reads, saves and compares its actions', () => {
    const r = ruleFromApi(row)
    expect(r.actions).toHaveLength(1)
    expect(rulePayload(r).actions).toEqual([actionPayload(actionFromApi(raw))])
    expect(ruleSnapshot(r)).toBe(ruleSnapshot(ruleFromApi(row)))
    expect(ruleSnapshot({ ...r, actions: [] })).not.toBe(ruleSnapshot(r))
    expect(blankRule().actions).toEqual([])
  })

  it('is copied with copies of its actions', () => {
    const copy = duplicateOf(ruleFromApi(row), 'Copy')
    expect(copy.actions).toHaveLength(1)
    expect(copy.actions[0].id).not.toBe('a1')
    expect(copy.actions[0].title).toBe('Tickets deleted')
  })
})
