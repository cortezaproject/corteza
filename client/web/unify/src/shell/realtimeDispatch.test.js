import { describe, expect, it, vi } from 'vitest'

import { createRealtimeDispatch } from './realtimeDispatch'

// Every destination, each claiming the message types named for it.
function shell(claims = {}) {
  const calls = []
  const store = name => ({
    handleRealtime: vi.fn(msg => {
      calls.push(name)
      return (claims[name] || []).includes(msg['@type'])
    }),
  })
  const deps = {
    eventBus: { emit: vi.fn(() => calls.push('bus')) },
    notifications: store('notifications'),
    presence: store('presence'),
    agentChat: store('agentChat'),
    chat: store('chat'),
    reminders: { handleRealtimeReminder: vi.fn() },
    workflowPrompts: { newPrompt: vi.fn(), clear: vi.fn() },
    toast: { show: vi.fn() },
    systemNotifications: { notify: vi.fn() },
    currentWebapp: () => 'compose',
  }
  return { deps, calls, dispatch: createRealtimeDispatch(deps) }
}

const msg = (type, value = { id: '1' }) => ({ '@type': type, '@value': value })

describe('createRealtimeDispatch', () => {
  it('re-broadcasts every message on the event bus before any store sees it', () => {
    const { deps, calls, dispatch } = shell()
    const m = msg('something.else')
    dispatch(m)
    expect(deps.eventBus.emit).toHaveBeenCalledWith('realtime', m)
    expect(calls).toEqual(['bus', 'notifications', 'presence', 'agentChat', 'chat'])
  })

  it('works without an event bus', () => {
    const { deps } = shell()
    const dispatch = createRealtimeDispatch({ ...deps, eventBus: undefined })
    expect(() => dispatch(msg('reminder'))).not.toThrow()
  })

  it('raises a toast and an OS notification for a new notification, and stops there', () => {
    const { deps, calls, dispatch } = shell({ notifications: ['notification'] })
    dispatch(msg('notification', { id: '9' }))
    expect(deps.toast.show).toHaveBeenCalledWith({ id: '9' })
    expect(deps.systemNotifications.notify).toHaveBeenCalledWith({ id: '9' })
    expect(calls).toEqual(['bus', 'notifications'])
  })

  it('raises nothing for the other messages the notifications store claims', () => {
    const { deps, calls, dispatch } = shell({ notifications: ['notificationRead'] })
    dispatch(msg('notificationRead'))
    expect(deps.toast.show).not.toHaveBeenCalled()
    expect(deps.systemNotifications.notify).not.toHaveBeenCalled()
    expect(calls).toEqual(['bus', 'notifications'])
  })

  it.each([
    ['presence', ['bus', 'notifications', 'presence']],
    ['agentChat', ['bus', 'notifications', 'presence', 'agentChat']],
    ['chat', ['bus', 'notifications', 'presence', 'agentChat', 'chat']],
  ])('stops at the %s store when it claims the message', (name, seen) => {
    const { deps, calls, dispatch } = shell({ [name]: ['reminder'] })
    dispatch(msg('reminder'))
    expect(calls).toEqual(seen)
    expect(deps.reminders.handleRealtimeReminder).not.toHaveBeenCalled()
  })

  it('hands an unclaimed reminder to the reminders store', () => {
    const { deps, dispatch } = shell()
    dispatch(msg('reminder', { reminderID: '4' }))
    expect(deps.reminders.handleRealtimeReminder).toHaveBeenCalledWith({ reminderID: '4' })
  })

  it('opens a workflow prompt for the webapp on show', () => {
    const { deps, dispatch } = shell()
    dispatch(msg('workflowSessionPrompt', { sessionID: '2' }))
    expect(deps.workflowPrompts.newPrompt).toHaveBeenCalledWith({ sessionID: '2' }, 'compose')
  })

  it('clears the prompts of a resumed workflow session', () => {
    const { deps, dispatch } = shell()
    dispatch(msg('workflowSessionResumed', { sessionID: '2' }))
    expect(deps.workflowPrompts.clear).toHaveBeenCalledWith({ sessionID: '2' })
  })

  it('reads the webapp on show at the time of the message', () => {
    const { deps } = shell()
    let webapp = 'compose'
    const dispatch = createRealtimeDispatch({ ...deps, currentWebapp: () => webapp })
    webapp = 'admin'
    dispatch(msg('workflowSessionPrompt'))
    expect(deps.workflowPrompts.newPrompt).toHaveBeenCalledWith({ id: '1' }, 'admin')
  })
})
