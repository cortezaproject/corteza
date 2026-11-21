import { describe, expect, it } from 'vitest'
import {
  approvalRoute,
  dueReminders,
  itemRoute,
  messageLine,
  isUrgent,
  requestRoute,
  waitingApprovals,
  workRequests,
} from './yourWork'

const NOW = new Date('2026-11-06T12:00:00Z').getTime()
const MIN = 60 * 1000
const at = mins => new Date(NOW + mins * MIN).toISOString()

// A request with a resolution clock of `target` minutes that ends `left`
// minutes from now.
const req = (
  ref,
  { status = 'in_progress', priority = 'medium', left, target = 480, paused } = {},
) => ({
  requestID: ref,
  ref,
  type: 'incident',
  status,
  priority,
  ...(left === undefined
    ? {}
    : {
        meta: { slaPolicy: 'standard', respondMins: 0, resolveMins: target },
        respondBy: '',
        resolveBy: at(left),
        respondedAt: at(-600),
        ...(paused ? { pausedAt: at(-10) } : {}),
      }),
})

describe('workRequests', () => {
  it('puts breached first, then near breach, then by priority, paused last', () => {
    const rows = workRequests(
      [
        req('ok-low', { priority: 'low', left: 400 }),
        req('paused', { priority: 'critical', left: 30, paused: true }),
        req('near', { priority: 'low', left: 60 }),
        req('none-high', { priority: 'high' }),
        req('breached', { priority: 'low', left: -5 }),
      ],
      { now: NOW },
    )
    expect(rows.map(r => r.request.ref)).toEqual([
      'breached',
      'near',
      'none-high',
      'ok-low',
      'paused',
    ])
    expect(rows.filter(isUrgent).map(r => r.request.ref)).toEqual(['breached', 'near'])
  })

  it('leaves resolved and closed requests out', () => {
    const rows = workRequests(
      [req('a', { status: 'resolved' }), req('b', { status: 'closed' }), req('c')],
      {
        now: NOW,
      },
    )
    expect(rows.map(r => r.request.ref)).toEqual(['c'])
  })
})

describe('waitingApprovals', () => {
  const me = '42'
  const roles = { p1: [{ role: 'governance-owner', userIDs: ['42'] }] }
  const item = (id, extra) => ({
    id,
    projectID: 'p1',
    state: 'open',
    requestedBy: '7',
    signatories: ['governance-owner', 'executive-authority'],
    signatures: [],
    ...extra,
  })

  it('keeps only open requests a role the person holds has not signed', () => {
    const items = [
      item('waits'),
      item('signed', { signatures: [{ role: 'governance-owner', by: '9' }] }),
      item('mine', { requestedBy: '42' }),
      item('closed', { state: 'signed' }),
      item('other-project', { projectID: 'p2' }),
    ]
    expect(waitingApprovals(items, me, roles).map(i => i.id)).toEqual(['waits'])
  })
})

describe('dueReminders', () => {
  const now = new Date(2026, 10, 6, 12, 0)
  it('keeps the ones due by the end of today and not dismissed, soonest first', () => {
    const list = [
      { reminderID: 'tonight', remindAt: new Date(2026, 10, 6, 22, 0) },
      { reminderID: 'overdue', remindAt: new Date(2026, 10, 5, 9, 0) },
      { reminderID: 'tomorrow', remindAt: new Date(2026, 10, 7, 9, 0) },
      { reminderID: 'dismissed', remindAt: new Date(2026, 10, 6, 9, 0), dismissedAt: now },
      { reminderID: 'unscheduled' },
    ]
    expect(dueReminders(list, now).map(r => r.reminderID)).toEqual(['overdue', 'tonight'])
  })
})

describe('routes', () => {
  it('opens a request in its type section and an approval in approvals', () => {
    expect(requestRoute({ requestID: '5', type: 'feature_request' })).toEqual({
      name: 'desk',
      params: { section: 'features' },
      query: { panel: '5' },
    })
    expect(approvalRoute({ id: '8', versionID: '3' }).query.panel).toBe('3-8')
  })
})

describe('itemRoute', () => {
  it('opens each kind where it lives, and a reminder without a link nowhere', () => {
    expect(
      itemRoute({ kind: 'request', row: { request: { requestID: '5', type: 'incident' } } }).params,
    ).toEqual({
      section: 'incidents',
    })
    expect(itemRoute({ kind: 'approval', approval: { id: '8', versionID: '3' } }).params).toEqual({
      section: 'approvals',
    })
    expect(itemRoute({ kind: 'reminder', reminder: { payload: { title: 'x' } } })).toBe(null)
    expect(
      itemRoute({
        kind: 'reminder',
        reminder: { payload: { link: { params: { recordID: '1' } } } },
      }).name,
    ).toBe('page.record')
  })
})

describe('messageLine', () => {
  it('reads a discussion message, mention included, as the words it shows', () => {
    const body =
      '<p><span class="mention" data-type="mention" data-id="5" data-label="tina">@tina</span> the export fails nightly</p><p>retry it</p>'
    expect(messageLine(body)).toBe('@tina the export fails nightly')
  })

  it('keeps a plain note as it was typed', () => {
    expect(messageLine('Check the import log first.')).toBe('Check the import log first.')
  })

  it('is empty for an empty message', () => {
    expect(messageLine('')).toBe('')
  })
})
