import { describe, expect, it } from 'vitest'
import { activeClock, bySla, durationParts, isHot, slaClock, slaClocks, slaFromApi } from './sla'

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
