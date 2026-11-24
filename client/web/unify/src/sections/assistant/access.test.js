import { describe, expect, it } from 'vitest'
import { assistantOpen } from './access'

const app = (over = {}) => ({ enabled: true, unify: { url: 'assistant/' }, ...over })
const yes = () => true
const no = () => false

describe('assistantOpen', () => {
  it('opens when the application is on and the gate admits it', () => {
    expect(assistantOpen([app()], yes)).toBe(true)
  })

  it('reads the url however its slashes and case are written', () => {
    expect(assistantOpen([app({ unify: { url: '/Assistant' } })], yes)).toBe(true)
  })

  it('stays shut when the application is switched off', () => {
    expect(assistantOpen([app({ enabled: false })], yes)).toBe(false)
  })

  it('stays shut when the gate refuses it', () => {
    expect(assistantOpen([app()], no)).toBe(false)
  })

  it('stays shut when the application is deleted or missing', () => {
    expect(assistantOpen([app({ deletedAt: '2026-11-09T00:00:00Z' })], yes)).toBe(false)
    expect(assistantOpen([{ enabled: true, unify: { url: 'chatbot/' } }], yes)).toBe(false)
    expect(assistantOpen(undefined, yes)).toBe(false)
  })

  it('stays shut while the assistant is switched off for the instance', () => {
    expect(assistantOpen([app()], yes, true)).toBe(false)
    expect(assistantOpen([app()], yes, false)).toBe(true)
  })

  it('ignores whether it is listed: listing is the menu only', () => {
    expect(assistantOpen([app({ unify: { url: 'assistant/', listed: false } })], yes)).toBe(true)
  })
})
