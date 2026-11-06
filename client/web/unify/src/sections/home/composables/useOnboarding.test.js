import { describe, it, expect, vi } from 'vitest'
import { createApp } from 'vue'
import { useOnboarding } from './useOnboarding'

function withSetup($Auth, $SystemAPI) {
  let result
  const app = createApp({
    setup() {
      result = useOnboarding()
      return () => null
    },
  })
  app.provide('$Auth', $Auth)
  app.provide('$SystemAPI', $SystemAPI)
  app.mount(document.createElement('div'))
  return result
}

describe('useOnboarding', () => {
  it('reads what the person closed from their user record, not the session', async () => {
    const $Auth = { user: { userID: '7', meta: { theme: 'dark' } } }
    const userRead = vi.fn(async () => ({ meta: { onboarding: { wizardClosedAt: 'then' } } }))
    const o = withSetup($Auth, { userRead })

    expect(o.loaded.value).toBe(false)
    await o.load()

    expect(userRead).toHaveBeenCalledWith({ userID: '7' })
    expect(o.loaded.value).toBe(true)
    expect(o.onboarding.value).toEqual({ wizardClosedAt: 'then' })
  })

  it('saves a new moment next to the stored ones', async () => {
    const $Auth = { user: { userID: '7', meta: {} } }
    const userUpdate = vi.fn(async () => ({}))
    const o = withSetup($Auth, {
      userRead: async () => ({ meta: { onboarding: { wizardClosedAt: 'then' } } }),
      userUpdate,
    })
    await o.load()
    await o.mark('welcomeDismissedAt')

    const sent = userUpdate.mock.calls[0][0].meta.onboarding
    expect(sent.wizardClosedAt).toBe('then')
    expect(typeof sent.welcomeDismissedAt).toBe('string')
  })

  it('saves a moment again with the new time', async () => {
    const $Auth = { user: { userID: '7', meta: {} } }
    const userUpdate = vi.fn(async () => ({}))
    const o = withSetup($Auth, {
      userRead: async () => ({ meta: { onboarding: { checklistShownAt: 'then' } } }),
      userUpdate,
    })
    await o.load()
    await o.mark('checklistShownAt')
    expect(userUpdate.mock.calls[0][0].meta.onboarding.checklistShownAt).not.toBe('then')
  })

  it('puts the state back when the save fails', async () => {
    const $Auth = { user: { userID: '7', meta: {} } }
    const o = withSetup($Auth, {
      userRead: async () => ({ meta: {} }),
      userUpdate: async () => {
        throw new Error('nope')
      },
    })
    await o.load()
    await expect(o.mark('welcomeDismissedAt')).rejects.toThrow('nope')
    expect(o.onboarding.value).toEqual({})
  })

  it('counts as loaded with nothing closed when the record cannot be read', async () => {
    const o = withSetup(
      { user: { userID: '7' } },
      {
        userRead: async () => {
          throw new Error('denied')
        },
      },
    )
    await o.load()
    expect(o.loaded.value).toBe(true)
    expect(o.onboarding.value).toEqual({})
  })
})
