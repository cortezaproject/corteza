import { describe, expect, it } from 'vitest'
import {
  advance,
  clampStep,
  firstGate,
  isEmptyValue,
  railSteps,
  readableError,
  runSteps,
  setupNeighbours,
  whyText,
} from './shell'

describe('companion shell', () => {
  it('marks steps before the current one done, after it upcoming', () => {
    expect(railSteps(4, 3)).toEqual([
      { n: 1, state: 'done', mark: '✓', locked: false, blockedBy: 0 },
      { n: 2, state: 'done', mark: '✓', locked: false, blockedBy: 0 },
      { n: 3, state: 'current', mark: '3', locked: false, blockedBy: 0 },
      { n: 4, state: 'upcoming', mark: '4', locked: false, blockedBy: 0 },
    ])
  })

  it('locks every step past a gated one, never the steps already reached', () => {
    const rail = railSteps(5, 2, [false, false, true, false, false])
    expect(rail.map(s => s.locked)).toEqual([false, false, false, true, true])
    expect(rail.map(s => s.blockedBy)).toEqual([0, 0, 0, 3, 3])
    expect(railSteps(5, 5, [false, true, false, false, false]).map(s => s.locked)).toEqual([
      false,
      false,
      false,
      false,
      false,
    ])
    expect(railSteps(3, 1, [true, false, false]).map(s => s.blockedBy)).toEqual([0, 1, 1])
  })

  it('names the first gated step before a given one', () => {
    expect(firstGate([false, true, true], 3)).toBe(2)
    expect(firstGate([false, false, true], 3)).toBe(0)
    expect(firstGate([], 4)).toBe(0)
  })

  it('reads a refusal as words, never a database error', () => {
    expect(readableError(new Error('Role is not assignable'))).toBe('Role is not assignable')
    expect(
      readableError({
        message:
          'pq: duplicate key value violates unique constraint "project_members_uniqueProjectUser"',
      }),
    ).toBe('')
    expect(readableError({ message: 'ERROR: x (SQLSTATE 23505)' })).toBe('')
    expect(
      readableError({
        message: 'Request failed with status code 400',
        response: { data: { error: { message: 'Refused by the drive suite' } } },
      }),
    ).toBe('Refused by the drive suite')
    expect(readableError({ message: 'Request failed with status code 502' })).toBe('')
    expect(readableError(null)).toBe('')
  })

  it('keeps the step inside the flow', () => {
    expect(clampStep(0, 5)).toBe(1)
    expect(clampStep(9, 5)).toBe(5)
    expect(clampStep('3', 5)).toBe(3)
  })

  it('moves on, applies from the last step, and holds at a gate', () => {
    expect(advance({ step: 2, total: 5, built: {} })).toEqual({ action: 'next', step: 3 })
    expect(advance({ step: 5, total: 5, built: {} })).toEqual({ action: 'apply' })
    expect(
      advance({ step: 2, total: 5, built: { gate: true, gateNote: 'Name it' }, fallbackGate: 'F' }),
    ).toEqual({ action: 'gate', hint: 'Name it' })
    expect(advance({ step: 5, total: 5, built: { gate: true }, fallbackGate: 'F' })).toEqual({
      action: 'gate',
      hint: 'F',
    })
  })

  it('reads the Why panel at the chosen depth, extra lines after the body', () => {
    const why = { title: 'W', plain: ['P', 'P2'], technical: ['T'] }
    expect(whyText(why, 'plain')).toEqual({ body: 'P', extra: 'P2' })
    expect(whyText(why, 'technical')).toEqual({ body: 'T', extra: '' })
    expect(whyText(undefined, 'plain')).toEqual({ body: '', extra: '' })
  })

  it('greys review values that state nothing', () => {
    expect(isEmptyValue('None', ['None', 'Not stated'])).toBe(true)
    expect(isEmptyValue('Not stated', ['None', 'Not stated'])).toBe(true)
    expect(isEmptyValue('Builder', ['None'])).toBe(false)
    expect(isEmptyValue('', [])).toBe(true)
  })

  it('offers Setup neighbours only once two Setup sections carry a flow', () => {
    const sections = ['members', 'gates', 'auth']
    const one = { a: { key: 'a', stage: 'setup', section: 'members' } }
    expect(setupNeighbours('a', one, sections)).toBeNull()

    const flows = {
      ...one,
      b: { key: 'b', stage: 'setup', section: 'auth' },
      c: { key: 'c', stage: 'build', section: 'gates' },
    }
    expect(setupNeighbours('a', flows, sections)).toEqual({ prev: null, next: flows.b })
    expect(setupNeighbours('b', flows, sections)).toEqual({ prev: flows.a, next: null })
    expect(setupNeighbours('c', flows, sections)).toBeNull()
  })

  it('skips Setup neighbours the person cannot apply', () => {
    const sections = ['members', 'gates', 'aiProviders', 'auth']
    const flows = {
      a: { key: 'a', stage: 'setup', section: 'members' },
      g: { key: 'g', stage: 'setup', section: 'gates' },
      p: { key: 'p', stage: 'setup', section: 'aiProviders' },
      u: { key: 'u', stage: 'setup', section: 'auth' },
    }
    const applicable = f => f.key !== 'g'
    expect(setupNeighbours('p', flows, sections, applicable)).toEqual({
      prev: flows.a,
      next: flows.u,
    })
    expect(setupNeighbours('p', flows, sections, f => f.key === 'p')).toBeNull()
    expect(setupNeighbours('g', flows, sections, applicable)).toEqual({
      prev: flows.a,
      next: flows.p,
    })
  })

  it('stops at the first failing apply step and says what went through', async () => {
    const done = []
    const step = (label, fail) => ({
      label,
      run: async () => {
        if (fail) throw new Error(label)
        done.push(label)
      },
    })
    const result = await runSteps([step('a'), step('b', true), step('c')])
    expect(result.ok).toBe(false)
    expect(result.applied.map(s => s.label)).toEqual(['a'])
    expect(result.failed.label).toBe('b')
    expect(result.error.message).toBe('b')
    expect(done).toEqual(['a'])

    expect(await runSteps([step('x')])).toMatchObject({ ok: true })
  })

  it('undoes what went through, newest first, when a later step fails', async () => {
    const log = []
    const step = (label, { fail = false, undo = true } = {}) => ({
      label,
      run: async () => {
        if (fail) throw new Error(label)
        log.push(`run ${label}`)
        return `${label}!`
      },
      ...(undo ? { undo: async value => log.push(`undo ${label} ${value}`) } : {}),
    })
    const result = await runSteps([step('a'), step('b'), step('c', { fail: true })])
    expect(log).toEqual(['run a', 'run b', 'undo b b!', 'undo a a!'])
    expect(result).toMatchObject({ ok: false, applied: [] })
    expect(result.rolledBack.map(s => s.label)).toEqual(['b', 'a'])

    log.length = 0
    const partial = await runSteps([
      step('a', { undo: false }),
      step('b'),
      step('c', { fail: true }),
    ])
    expect(partial.applied.map(s => s.label)).toEqual(['a'])
    expect(partial.rolledBack.map(s => s.label)).toEqual(['b'])
  })

  it('keeps a step that could not be undone among those that went through', async () => {
    const result = await runSteps([
      {
        label: 'a',
        run: async () => 1,
        undo: async () => {
          throw new Error('no')
        },
      },
      {
        label: 'b',
        run: async () => {
          throw new Error('b')
        },
      },
    ])
    expect(result.applied.map(s => s.label)).toEqual(['a'])
    expect(result.rolledBack).toEqual([])
  })
})
