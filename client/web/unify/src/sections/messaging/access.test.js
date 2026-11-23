import { describe, expect, it, vi } from 'vitest'
import { forgetOnSignOut, messagingOpen } from './access'

const app = (over = {}) => ({ enabled: true, unify: { url: 'messaging/' }, ...over })
const yes = () => true
const no = () => false

describe('messagingOpen', () => {
  it('opens when the application is on and the gate admits it', () => {
    expect(messagingOpen([app()], yes, false)).toBe(true)
  })

  it('reads the url however its slashes and case are written', () => {
    expect(messagingOpen([app({ unify: { url: '/Messaging' } })], yes, false)).toBe(true)
  })

  it('stays shut when messaging is switched off for the instance', () => {
    expect(messagingOpen([app()], yes, true)).toBe(false)
  })

  it('stays shut when the application is switched off', () => {
    expect(messagingOpen([app({ enabled: false })], yes, false)).toBe(false)
  })

  it('stays shut when the person may not read messages', () => {
    expect(messagingOpen([app()], yes, false, false)).toBe(false)
  })

  it('stays shut when the gate refuses it', () => {
    expect(messagingOpen([app()], no, false)).toBe(false)
  })

  it('stays shut when the application is deleted or missing', () => {
    expect(messagingOpen([app({ deletedAt: '2026-11-16T00:00:00Z' })], yes, false)).toBe(false)
    expect(messagingOpen([{ enabled: true, unify: { url: 'assistant/' } }], yes, false)).toBe(false)
    expect(messagingOpen(undefined, yes, false)).toBe(false)
  })

  it('ignores whether it is listed: listing is the menu only', () => {
    expect(messagingOpen([app({ unify: { url: 'messaging/', listed: false } })], yes, false)).toBe(
      true,
    )
  })
})

describe('forgetOnSignOut', () => {
  it('resets the conversations when the person signs out, until it is stopped', () => {
    const listeners = []
    const auth = {
      onLogout: fn => {
        listeners.push(fn)
        return () => listeners.splice(listeners.indexOf(fn), 1)
      },
    }
    const chat = { reset: vi.fn() }

    const off = forgetOnSignOut(auth, chat)
    listeners.forEach(fn => fn())
    expect(chat.reset).toHaveBeenCalledTimes(1)

    off()
    expect(listeners).toHaveLength(0)
  })

  it('does nothing without a sign-in to listen to', () => {
    expect(() => forgetOnSignOut(null, { reset: vi.fn() })()).not.toThrow()
  })
})
