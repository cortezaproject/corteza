import { describe, expect, it } from 'vitest'
import {
  advance,
  clampStep,
  isEmptyValue,
  railSteps,
  runSteps,
  setupNeighbours,
  whyText,
} from './shell'

describe('co-pilot shell', () => {
  it('marks steps before the current one done, after it upcoming', () => {
    expect(railSteps(4, 3)).toEqual([
      { n: 1, state: 'done', mark: '✓' },
      { n: 2, state: 'done', mark: '✓' },
      { n: 3, state: 'current', mark: '3' },
      { n: 4, state: 'upcoming', mark: '4' },
    ])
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
    expect(setupNeighbours('a', flows, sections)).toEqual({ prev: flows.b, next: flows.b })
    expect(setupNeighbours('c', flows, sections)).toBeNull()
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
})
