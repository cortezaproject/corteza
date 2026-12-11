import { describe, expect, it, vi } from 'vitest'
import { saveOwnSettings } from './ownSettings'

describe('saveOwnSettings', () => {
  it('patches each setting under the meta and nothing else', async () => {
    const userPartialUpdate = vi.fn(async () => ({}))
    await saveOwnSettings({ userPartialUpdate }, '7', {
      theme: 'dark',
      homeApplicationID: '0',
      onboarding: { wizardClosedAt: 'then', welcomeDismissedAt: 'then' },
    })

    expect(userPartialUpdate).toHaveBeenCalledWith(
      { userID: '7' },
      {
        data: [
          { op: 'replace', path: '/meta/theme', value: 'dark' },
          { op: 'replace', path: '/meta/homeApplicationID', value: '0' },
          { op: 'replace', path: '/meta/onboarding/wizardClosedAt', value: 'then' },
          { op: 'replace', path: '/meta/onboarding/welcomeDismissedAt', value: 'then' },
        ],
      },
    )
  })
})
