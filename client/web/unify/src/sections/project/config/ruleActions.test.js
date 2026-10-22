import { describe, expect, it } from 'vitest'
import { blankRule, duplicateOf, ruleFromApi, rulePayload, ruleSnapshot } from './monitoringRules'
import {
  actionFromApi,
  actionPayload,
  blankAction,
  duplicateAction,
  recipientCount,
} from './ruleActions'

const raw = {
  id: 'a1',
  type: 'incident',
  title: 'Tickets deleted',
  priority: 'high',
  fields: { impact: 'multiple_users' },
  assigneeID: '12',
  notifyUserIDs: ['12', 13],
  notifyRoles: ['builder'],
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
      priority: 'medium',
      fields: {},
      assigneeID: '',
      notifyUserIDs: [],
      notifyRoles: [],
      message: '',
    })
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
