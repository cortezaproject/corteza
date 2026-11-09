import { describe, expect, it } from 'vitest'
import { dayLine, doneToday, projectOf, queue, sentence, sinceLabel, waitsOnOthers } from './today'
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
  it('puts what has a time today on the line and counts late work before it', () => {
    const { items } = queue({
      rows: rows([
        raw('late', { left: -3 }),
        raw('due', { left: 8 }),
        raw('tomorrow', { left: 30 }),
      ]),
      reminders: [reminder('rem', 2.13)],
      now: NOW,
    })
    const line = dayLine({ items, now: NOW })
    expect(line.late).toBe(1)
    expect(line.pins.map(p => p.key)).toEqual(['mrem', 'rdue'])
    expect(line.now).toBeCloseTo(52 / 600, 3)
    expect(line.pins.every(p => p.share >= 0 && p.share <= 1)).toBe(true)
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

describe('projectOf', () => {
  const projects = { 9100: { name: 'Recruiting Portal', icon: 'pi pi-box', hue: 'teal' } }

  it('names a request and an approval by their chain root', () => {
    expect(projectOf({ kind: 'request', row: { request: { projectID: '9100' } } }, projects)).toBe(
      projects[9100],
    )
    expect(projectOf({ kind: 'approval', approval: { projectID: 9100 } }, projects)).toBe(
      projects[9100],
    )
  })

  it('names nothing for a reminder or a project not among them', () => {
    expect(projectOf({ kind: 'reminder', reminder: {} }, projects)).toBeNull()
    expect(
      projectOf({ kind: 'request', row: { request: { projectID: '1' } } }, projects),
    ).toBeNull()
    expect(projectOf({ kind: 'request', row: { request: { projectID: '9100' } } })).toBeNull()
  })
})
