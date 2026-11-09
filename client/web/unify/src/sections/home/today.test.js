import { describe, expect, it } from 'vitest'
import {
  dayLine,
  doneToday,
  labelLanes,
  lineSpan,
  queue,
  sentence,
  sinceLabel,
  waitsOnOthers,
} from './today'
import { workRequests } from './yourWork'

// Monday 9 November 2026, 08:52 local time.
const NOW = new Date(2026, 10, 9, 8, 52).getTime()
const H = 36e5
const at = hours => new Date(NOW + hours * H).toISOString()

// A raw request whose resolution clock of 8 h ends `left` hours from now.
const raw = (ref, { status = 'assigned', priority = 'medium', left, paused } = {}) => ({
  requestID: ref,
  ref,
  type: 'incident',
  status,
  priority,
  ...(left === undefined
    ? {}
    : {
        meta: { slaPolicy: 'standard', respondMins: 0, resolveMins: 480 },
        respondBy: '',
        resolveBy: at(left),
        respondedAt: at(-24),
        ...(paused ? { pausedAt: at(-1) } : {}),
      }),
})
const rows = list => workRequests(list, { now: NOW })

const approval = (id, hoursAgo, requestedBy = '7') => ({
  id,
  versionID: 'v',
  projectID: 'p',
  state: 'open',
  requestedBy,
  requestedAt: at(-hoursAgo),
})
const reminder = (id, hours, extra = {}) => ({
  reminderID: id,
  remindAt: at(hours),
  payload: { title: id },
  ...extra,
})

describe('queue', () => {
  it('orders late, approvals, near, due today, then the rest by priority', () => {
    const { items } = queue({
      rows: rows([
        raw('rest-high', { priority: 'high' }),
        raw('due-today', { left: 8 }),
        raw('near', { left: 1 }),
        raw('late-short', { left: -2 }),
        raw('late-long', { left: -48 }),
        raw('rest-low', { priority: 'low' }),
        raw('tomorrow', { left: 30 }),
      ]),
      approvals: [approval('newer', 2), approval('older', 60)],
      reminders: [reminder('rem-11', 2.1)],
      now: NOW,
    })
    const name = i =>
      i.kind === 'request'
        ? i.row.request.ref
        : i.kind === 'approval'
          ? i.approval.id
          : i.reminder.reminderID
    expect(items.map(name)).toEqual([
      'late-long',
      'late-short',
      'older',
      'newer',
      'near',
      'rem-11',
      'due-today',
      'rest-high',
      'tomorrow',
      'rest-low',
    ])
  })

  it('sets requests waiting on someone else aside', () => {
    const { items, waiting } = queue({
      rows: rows([
        raw('customer', { status: 'waiting_customer', left: -5 }),
        raw('paused', { left: 3, paused: true }),
        raw('mine'),
      ]),
      now: NOW,
    })
    expect(items.map(i => i.row.request.ref)).toEqual(['mine'])
    expect(waiting.map(i => i.row.request.ref)).toEqual(['customer', 'paused'])
    expect(waitsOnOthers(waiting[0].row)).toBe(true)
  })

  it('puts what was put off after the rest, keeping its tier and order', () => {
    const { items } = queue({
      rows: rows([raw('late', { left: -2 }), raw('later-late', { left: -9 }), raw('rest')]),
      reminders: [reminder('later-rem', 1)],
      later: ['rlater-late', 'mlater-rem'],
      now: NOW,
    })
    const name = i => (i.kind === 'request' ? i.row.request.ref : i.reminder.reminderID)
    expect(items.map(name)).toEqual(['late', 'rest', 'later-late', 'later-rem'])
    expect(items.find(i => name(i) === 'later-late')).toMatchObject({ tier: 0, later: true })
  })
})

describe('dayLine', () => {
  // Late work at its deadline (the line's start when that was earlier), what
  // has a time today, and what was done today, left to right with its state.
  it('puts late, due and done work on the line', () => {
    const { items } = queue({
      rows: rows([
        raw('older', { left: -12 }),
        raw('late', { left: -3 }),
        raw('due', { left: 8 }),
        raw('tomorrow', { left: 30 }),
      ]),
      reminders: [reminder('rem', 2.13)],
      now: NOW,
    })
    const done = [
      { kind: 'resolved', key: 'r9', at: NOW - 0.5 * H, request: { requestID: '9', ref: 'R-9' } },
    ]
    const line = dayLine({ items, done, now: NOW })
    expect(line.pins.map(p => [p.key, p.state])).toEqual([
      ['rolder', 'late'],
      ['rlate', 'late'],
      ['done-r9', 'done'],
      ['mrem', 'due'],
      ['rdue', 'due'],
    ])
    // From half an hour before the 5:52 deadline to half an hour after the
    // 16:52 one, on the half hour.
    expect([line.start, line.end]).toEqual([5, 17.5])
    expect(line.pins[0].share).toBe(0)
    expect(line.pins[1].share).toBeCloseTo(52 / 60 / 12.5, 3)
    expect(line.pins[2].item).toMatchObject({ kind: 'request', row: { request: { ref: 'R-9' } } })
    expect(line.now).toBeCloseTo((3 + 52 / 60) / 12.5, 3)
    expect(line.pins.every(p => p.share >= 0 && p.share <= 1)).toBe(true)
  })
})

describe('lineSpan', () => {
  it('runs from half an hour before the first thing to half an hour after the last', () => {
    expect(lineSpan([9.5, 13, 16.2])).toEqual({ start: 9, end: 17 })
  })
  it('follows a night shift and stays within the day', () => {
    expect(lineSpan([0.5, 6, 23.5])).toEqual({ start: 0, end: 24 })
    expect(lineSpan([19, 22.5])).toEqual({ start: 15.5, end: 24 })
  })
  it('spans at least eight hours', () => {
    expect(lineSpan([12])).toEqual({ start: 7.5, end: 15.5 })
  })
})

describe('labelLanes', () => {
  // A long label pushes the next into the second lane until it ends.
  it('puts a label that would overlap into the next free lane, else none', () => {
    const lanes = labelLanes([
      { left: 0, right: 300 },
      { left: 200, right: 260 },
      { left: 250, right: 320 },
      { left: 290, right: 400 },
      { left: 320, right: 380 },
    ])
    expect(lanes).toEqual([0, 1, -1, 1, 0])
  })
})

describe('sentence', () => {
  const build = ({ list = [], approvals = [], reminders = [], ...rest }) =>
    sentence({
      items: queue({ rows: rows(list), approvals, reminders, now: rest.now || NOW }).items,
      now: NOW,
      ...rest,
    })

  it('says what is late, who waits and what is due, in that order', () => {
    const s = build({
      list: [
        raw('INC-0001', { left: -200 }),
        raw('FR-0002', { left: -190 }),
        raw('TSK-0003', { left: 8 }),
      ],
      approvals: [approval('gate', 40, '42')],
      names: { 42: 'Maja Kovač' },
    })
    expect(s.opening).toBe('morning')
    expect(s.parts.map(p => p.key)).toEqual(['late', 'waitingOn', 'dueOne'])
    expect(s.parts[0].count).toBe(2)
    expect(s.parts[1].name).toBe('Maja')
    expect(s.parts[2].label).toBe('TSK-0003')
    expect(s.nothing).toBe(false)
  })

  it('counts approvals and due work when there is more than one', () => {
    const s = build({
      approvals: [approval('a', 1), approval('b', 2)],
      reminders: [reminder('x', 1), reminder('y', 3)],
    })
    expect(s.parts.map(p => [p.key, p.count])).toEqual([
      ['approvals', 2],
      ['dueMany', 2],
    ])
  })

  it('opens with nearly there late in the day when one thing is left', () => {
    const late = new Date(2026, 10, 9, 16, 40).getTime()
    expect(build({ list: [raw('TSK-0003')], now: late }).opening).toBe('nearly')
  })

  it('says you are clear when nothing waits and something was done', () => {
    const s = build({ doneCount: 4 })
    expect(s).toEqual({ opening: 'clear', parts: [], nothing: true })
    expect(build({ doneCount: 0 }).opening).toBe('morning')
  })
})

describe('sinceLabel', () => {
  it('names how far back the unread updates go', () => {
    expect(sinceLabel(null, NOW)).toBe(null)
    expect(sinceLabel(new Date(2026, 10, 9, 7, 0), NOW).key).toBe('morning')
    expect(sinceLabel(new Date(2026, 10, 8, 20, 0), NOW).key).toBe('yesterday')
    expect(sinceLabel(new Date(2026, 10, 6, 17, 40), NOW).key).toBe('weekday')
    expect(sinceLabel(new Date(2026, 9, 20), NOW).key).toBe('date')
  })
})

describe('doneToday', () => {
  it('lists what the person resolved, signed and dismissed today, newest first', () => {
    const got = doneToday({
      userID: '42',
      now: NOW,
      resolved: [
        { requestID: '1', resolvedAt: at(-0.5) },
        { requestID: '2', resolvedAt: at(-30) },
      ],
      approvals: [
        { id: 'g', versionID: 'v', signatures: [{ by: '42', at: at(-0.2) }] },
        { id: 'h', versionID: 'v', signatures: [{ by: '9', at: at(-0.1) }] },
      ],
      reminders: [
        { reminderID: 'r', dismissedAt: at(-0.3), dismissedBy: '42' },
        { reminderID: 's', dismissedAt: at(-0.3), dismissedBy: '9' },
      ],
    })
    expect(got.map(d => d.key)).toEqual(['av-g', 'mr', 'r1'])
  })
})

describe('dayLine dots', () => {
  it('draws a dot that would cover the one before it just right of it', () => {
    const done = [
      { kind: 'dismissed', key: 'm1', at: NOW, reminder: { reminderID: '1' } },
      { kind: 'dismissed', key: 'm2', at: NOW, reminder: { reminderID: '2' } },
    ]
    const [a, b] = dayLine({ done, now: NOW }).pins
    expect(b.pos).toBeCloseTo(a.pos + 0.024, 5)
  })
})
