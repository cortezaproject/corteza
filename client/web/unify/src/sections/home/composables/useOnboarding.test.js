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

  it("saves only the moment it closes, as the person's own setting", async () => {
    const $Auth = { user: { userID: '7', userGroupID: '0', labels: {}, meta: {} } }
    const userUpdate = vi.fn(async () => ({}))
    const userPartialUpdate = vi.fn(async () => ({}))
    const o = withSetup($Auth, {
      userRead: async () => ({ meta: { onboarding: { wizardClosedAt: 'then' } } }),
      userUpdate,
      userPartialUpdate,
    })
    await o.load()
    await o.mark('welcomeDismissedAt')

    expect(userUpdate).not.toHaveBeenCalled()
    const [args, { data }] = userPartialUpdate.mock.calls[0]
    expect(args).toEqual({ userID: '7' })
    expect(data).toEqual([
      { op: 'replace', path: '/meta/onboarding/welcomeDismissedAt', value: expect.any(String) },
    ])
    expect(o.onboarding.value.wizardClosedAt).toBe('then')
    expect(o.onboarding.value.welcomeDismissedAt).toBe(data[0].value)
  })

  it('saves a moment again with the new time', async () => {
    const $Auth = { user: { userID: '7', meta: {} } }
    const userPartialUpdate = vi.fn(async () => ({}))
    const o = withSetup($Auth, {
      userRead: async () => ({ meta: { onboarding: { checklistShownAt: 'then' } } }),
      userPartialUpdate,
    })
    await o.load()
    await o.mark('checklistShownAt')
    const { data } = userPartialUpdate.mock.calls[0][1]
    expect(data[0].path).toBe('/meta/onboarding/checklistShownAt')
    expect(data[0].value).not.toBe('then')
  })

  it('puts the state back when the save fails', async () => {
    const $Auth = { user: { userID: '7', meta: {} } }
    const o = withSetup($Auth, {
      userRead: async () => ({ meta: {} }),
      userPartialUpdate: async () => {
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
