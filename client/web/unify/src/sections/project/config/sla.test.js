import { describe, expect, it } from 'vitest'
import {
  advisorSettings,
  channelID,
  channelsWithIDs,
  DEFAULT_CHANNELS,
  intakeChannels,
  activeClock,
  approvalTargets,
  bySla,
  classFor,
  DEFAULT_MATRIX,
  deskChanges,
  durationParts,
  durationToMinutes,
  isHot,
  minutesToDuration,
  priorityFor,
  slaClock,
  slaClocks,
  slaFromApi,
  slaSettings,
} from './sla'

const T0 = Date.parse('2026-11-03T09:00:00Z')
const at = mins => new Date(T0 + mins * 60000).toISOString()

// A P2 standard request raised at T0: respond by 30m, resolve by 8h.
const p2 = (over = {}, sla = {}) => ({
  status: 'assigned',
  resolvedAt: '',
  ...over,
  sla: {
    policy: 'standard',
    respondMins: 30,
    resolveMins: 480,
    respondBy: at(30),
    resolveBy: at(480),
    respondedAt: '',
    pausedAt: '',
    ...sla,
  },
})
const now = mins => T0 + mins * 60000

describe('slaFromApi', () => {
  it('reads the meta targets and the deadlines, or nothing without a policy', () => {
    expect(slaFromApi({ meta: {} })).toBeNull()
    expect(
      slaFromApi({
        meta: { slaPolicy: 'standard', respondMins: 30, resolveMins: 480 },
        respondBy: at(30),
        resolveBy: at(480),
        respondedAt: at(5),
      }),
    ).toEqual({
      policy: 'standard',
      respondMins: 30,
      resolveMins: 480,
      respondBy: at(30),
      resolveBy: at(480),
      respondedAt: at(5),
      pausedAt: '',
    })
  })
})

describe('slaClock', () => {
  it('runs ok, then near at 75% of the target, then breached at the deadline', () => {
    const r = p2()
    expect(slaClock(r, 'resolve', now(355))).toMatchObject({ state: 'ok', minutes: 125 })
    expect(slaClock(r, 'resolve', now(360))).toMatchObject({ state: 'near', minutes: 120 })
    expect(slaClock(r, 'resolve', now(479))).toMatchObject({ state: 'near', minutes: 1 })
    expect(slaClock(r, 'resolve', now(480))).toMatchObject({ state: 'breached', minutes: 0 })
    expect(slaClock(r, 'resolve', now(600))).toMatchObject({
      state: 'breached',
      minutes: 120,
      pct: 1,
    })
  })

  it('is met or late once done: the first response by its time, the resolution by resolvedAt', () => {
    expect(slaClock(p2({}, { respondedAt: at(22) }), 'respond', now(500))).toMatchObject({
      state: 'met',
      minutes: 8,
    })
    expect(slaClock(p2({}, { respondedAt: at(40) }), 'respond', now(500))).toMatchObject({
      state: 'late',
      minutes: 10,
    })
    const resolved = p2({ status: 'resolved', resolvedAt: at(500) })
    expect(slaClock(resolved, 'resolve', now(900))).toMatchObject({ state: 'late', minutes: 20 })
  })

  it('stands still while paused, at the time left when it stopped', () => {
    const r = p2({ status: 'waiting_customer' }, { respondedAt: at(5), pausedAt: at(60) })
    expect(slaClock(r, 'resolve', now(60))).toMatchObject({ state: 'paused', minutes: 420 })
    expect(slaClock(r, 'resolve', now(5000))).toMatchObject({ state: 'paused', minutes: 420 })
  })

  it('has no clock without a deadline', () => {
    expect(slaClock({ status: 'new' }, 'resolve')).toBeNull()
    expect(slaClock(p2({}, { respondBy: '' }), 'respond')).toBeNull()
  })
})

describe('slaClocks and activeClock', () => {
  it('shows a due date alone under a due-date policy', () => {
    const item = p2({}, { policy: 'due_date', respondBy: '', respondMins: 0 })
    expect(slaClocks(item, now(0)).map(c => c.which)).toEqual(['resolve'])
  })

  it('runs the first response until it is given, then the resolution', () => {
    expect(activeClock(p2({ status: 'new' }), now(10)).which).toBe('respond')
    expect(activeClock(p2({}, { respondedAt: at(10) }), now(20)).which).toBe('resolve')
  })
})

describe('durationParts', () => {
  it('keeps the two largest units and drops a zero second one', () => {
    expect(durationParts(45)).toEqual([{ unit: 'm', n: 45 }])
    expect(durationParts(190)).toEqual([
      { unit: 'h', n: 3 },
      { unit: 'm', n: 10 },
    ])
    expect(durationParts(480)).toEqual([{ unit: 'h', n: 8 }])
    expect(durationParts(3120)).toEqual([
      { unit: 'd', n: 2 },
      { unit: 'h', n: 4 },
    ])
  })
})

describe('isHot', () => {
  it('is the running clock near its breach or past it, open and not paused', () => {
    const responded = { respondedAt: at(10) }
    expect(isHot(p2({}, responded), now(359))).toBe(false)
    expect(isHot(p2({}, responded), now(360))).toBe(true)
    expect(isHot(p2({}, responded), now(900))).toBe(true)
    expect(isHot(p2({ status: 'new' }), now(23))).toBe(true)
    expect(isHot(p2({}, { ...responded, pausedAt: at(400) }), now(900))).toBe(false)
    expect(isHot(p2({ status: 'resolved', resolvedAt: at(600) }, responded), now(900))).toBe(false)
    expect(isHot({ status: 'new' }, now(0))).toBe(false)
  })
})

describe('bySla', () => {
  it('puts the most overdue first, then the most used, paused next and no clock last', () => {
    const responded = { respondedAt: at(5) }
    const rows = {
      none: { status: 'new' },
      paused: p2({ status: 'waiting_customer' }, { ...responded, pausedAt: at(470) }),
      early: p2({}, { ...responded, resolveBy: at(900) }),
      late: p2({}, { ...responded, resolveBy: at(300) }),
      later: p2({}, { ...responded, resolveBy: at(100) }),
      near: p2({}, { ...responded, resolveBy: at(420) }),
    }
    const order = Object.entries(rows)
      .sort(([, a], [, b]) => bySla(now(400))(a, b))
      .map(([k]) => k)
    expect(order).toEqual(['later', 'late', 'near', 'early', 'paused', 'none'])
  })
})

describe("the desk's service level settings", () => {
  it('fills every unset part with its default', () => {
    const s = slaSettings({ targets: { high: [20, 360], low: [0, 10] }, warnPct: 50 })
    expect(s.targets.high).toEqual([20, 360])
    expect(s.targets.low).toEqual([480, 4800])
    expect(s.warnPct).toBe(50)
    expect(s.pauseCustomer).toBe(true)
    expect(slaSettings({ warnPct: 150 }).warnPct).toBe(75)
  })

  it('warns at the share the desk sets', () => {
    const r = p2({}, { respondedAt: at(10) })
    expect(slaClock(r, 'resolve', now(250)).state).toBe('ok')
    expect(slaClock(r, 'resolve', now(250), 0.5).state).toBe('near')
    expect(isHot(r, now(250), 0.5)).toBe(true)
  })

  it('reads and writes a duration input in minutes', () => {
    expect(minutesToDuration(480)).toBe('8h')
    expect(minutesToDuration(45)).toBe('45m')
    expect(durationToMinutes('8h')).toBe(480)
    expect(durationToMinutes('1.5h')).toBe(90)
    expect(durationToMinutes('2d')).toBe(2880)
    expect(durationToMinutes('')).toBe(0)
  })

  it('lists what a save changes, as the server logs it', () => {
    const next = {
      sla: slaSettings({ targets: { high: [30, 360] }, warnPct: 50, pauseCustomer: false }),
      queues: { first_line: { ownerID: '42', reviewOn: '' } },
    }
    expect(deskChanges({ sla: {}, queues: {} }, next)).toEqual([
      { field: 'sla.targets.high.resolve', old: '480', new: '360' },
      { field: 'sla.warnPct', old: '75', new: '50' },
      { field: 'sla.pauseCustomer', old: 'true', new: 'false' },
      { field: 'queues.first_line.ownerID', old: '', new: '42' },
    ])
    expect(deskChanges({ sla: {}, queues: {} }, { sla: slaSettings({}), queues: {} })).toEqual([])
    expect(
      deskChanges({ sla: {}, queues: {} }, { sla: slaSettings({ escalateTo: '9' }), queues: {} }),
    ).toEqual([{ field: 'sla.escalateTo', old: '', new: '9' }])
  })

  it("lists a change to the triage advisor's settings", () => {
    const off = { sla: {}, queues: {} }
    expect(deskChanges(off, { ...off, advisor: { on: false } })).toEqual([])
    expect(
      deskChanges(off, { ...off, advisor: { on: true, providerID: '7', model: 'small' } }),
    ).toEqual([
      { field: 'advisor.on', old: 'false', new: 'true' },
      { field: 'advisor.providerID', old: '', new: '7' },
      { field: 'advisor.model', old: '', new: 'small' },
    ])
    expect(advisorSettings(undefined)).toEqual({
      on: false,
      privacy: false,
      providerID: '',
      model: '',
    })
    expect(deskChanges(off, { ...off, advisor: { privacy: true } })).toEqual([
      { field: 'advisor.privacy', old: 'false', new: 'true' },
    ])
  })
})

describe('the impact × urgency table', () => {
  it('gives each impact and urgency a priority, the default table unless the desk set one', () => {
    expect(priorityFor({}, 'high', 'high')).toBe('critical')
    expect(priorityFor({}, 'medium', 'high')).toBe('high')
    expect(priorityFor({}, 'low', 'low')).toBe('low')
    expect(priorityFor({}, 'huge', 'low')).toBe('')
    const steep = {
      matrix: [
        [1, 1, 1],
        [1, 2, 2],
        [2, 3, 4],
      ],
    }
    expect(priorityFor(steep, 'medium', 'medium')).toBe('high')
    expect(slaSettings({ matrix: [[1, 2]] }).matrix).toEqual(DEFAULT_MATRIX)
    expect(
      slaSettings({
        matrix: [
          [0, 2, 3],
          [2, 3, 4],
          [3, 4, 4],
        ],
      }).matrix,
    ).toEqual(DEFAULT_MATRIX)
  })

  it('finds the impact and urgency that give a priority', () => {
    for (const p of ['critical', 'high', 'medium', 'low'])
      expect(priorityFor({}, ...classFor({}, p))).toBe(p)
    const steep = {
      matrix: [
        [1, 1, 2],
        [2, 3, 4],
        [3, 4, 4],
      ],
    }
    expect(classFor(steep, 'high')).toEqual(['high', 'low'])
  })

  it('logs each changed cell', () => {
    const matrix = DEFAULT_MATRIX.map(row => [...row])
    matrix[1][1] = 2
    expect(
      deskChanges({ sla: {}, queues: {} }, { sla: slaSettings({ matrix }), queues: {} }),
    ).toEqual([{ field: 'sla.matrix.medium.medium', old: '3', new: '2' }])
  })
})

describe('approval decision targets', () => {
  it('fills in 3 days and 4 hours, and refuses a value outside the choices', () => {
    expect(approvalTargets()).toEqual({ normalDays: 3, emergencyHours: 4 })
    expect(approvalTargets({ normalDays: 7, emergencyHours: 2 })).toEqual({
      normalDays: 3,
      emergencyHours: 2,
    })
  })

  it('lists a changed target as the server logs it, and the defaults spelled out as none', () => {
    const base = { sla: {}, queues: {} }
    expect(deskChanges(base, { ...base, approvals: { normalDays: 5, emergencyHours: 2 } })).toEqual(
      [
        { field: 'approvals.normalDays', old: '3', new: '5' },
        { field: 'approvals.emergencyHours', old: '4', new: '2' },
      ],
    )
    expect(deskChanges(base, { ...base, approvals: { normalDays: 3, emergencyHours: 4 } })).toEqual(
      [],
    )
  })
})

describe('intake channels', () => {
  it('are the defaults until some are saved', () => {
    expect(intakeChannels({})).toEqual(DEFAULT_CHANNELS)
    expect(intakeChannels({ channels: [{ id: 'fax', name: 'Fax' }] })).toEqual([
      { id: 'fax', name: 'Fax', enabled: false, liveContact: false },
    ])
  })

  it('give a new channel an ID from its name, as the server does', () => {
    expect(channelID('Microsoft Teams')).toBe('microsoft_teams')
    expect(channelID(' -- ')).toBe('channel')
    expect(channelID('Phone', new Set(['phone', 'phone_2']))).toBe('phone_3')
    expect(
      channelsWithIDs([
        { id: 'chat', name: 'Chat' },
        { id: '', name: 'Chat' },
        { id: '', name: '' },
      ]).map(c => c.id),
    ).toEqual(['chat', 'chat_2', ''])
  })

  it('log what a save changes: added, renamed, switched, then removed', () => {
    const next = {
      sla: {},
      queues: {},
      intake: {
        channels: [
          { id: 'phone', name: 'Phone', enabled: true, liveContact: true },
          { id: 'walk_in', name: 'Walk-in', enabled: false, liveContact: true },
          { id: 'email', name: 'Email', enabled: true, liveContact: true },
          { id: '', name: ' Microsoft Teams ', enabled: true, liveContact: false },
        ],
      },
    }
    expect(deskChanges({ sla: {}, queues: {}, intake: {} }, next)).toEqual([
      { field: 'intake.phone.name', old: 'Phone call', new: 'Phone' },
      { field: 'intake.walk_in.enabled', old: 'on', new: 'off' },
      { field: 'intake.email.liveContact', old: 'off', new: 'on' },
      { field: 'intake.microsoft_teams', old: '', new: 'Microsoft Teams' },
      { field: 'intake.chat', old: 'Chat', new: '' },
    ])
    expect(deskChanges({ sla: {}, queues: {} }, { sla: {}, queues: {}, intake: {} })).toEqual([])
  })
})
