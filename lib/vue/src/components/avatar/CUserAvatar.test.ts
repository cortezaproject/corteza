import { describe, expect, it, beforeEach } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import {
  createMockSystemAPI,
  createTestPinia,
  makeUser,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { useUserStore } from '../../stores/useUserStore'
import CUserAvatar from './CUserAvatar.vue'

// The fixture knows no meta; the avatar fields ride beside it.
const withPhoto = (userID: string, name: string) => ({
  ...makeUser({ userID, name }),
  meta: { avatarID: '42', avatarKind: 'avatar', avatarColor: '#fff', avatarBgColor: '#123' },
})

describe('CUserAvatar', () => {
  let api: ReturnType<typeof createMockSystemAPI> & { baseURL: string }

  beforeEach(() => {
    api = { ...createMockSystemAPI(), baseURL: '/api/system' }
    createTestPinia({ $SystemAPI: api })
  })

  const mountAvatar = (props: Record<string, unknown>) =>
    mountWithContext(CUserAvatar, { systemAPI: api }, { props })

  it("shows a given user's uploaded picture, from the system API", async () => {
    const w = mountAvatar({ user: withPhoto('1', 'Ana Bell') })
    await flushPromises()
    expect(w.find('[data-avatar-part="photo"]').attributes('src')).toBe(
      '/api/system/attachment/avatar/42/original/profile-photo-avatar',
    )
    expect(w.attributes('aria-label')).toBe('Ana Bell')
    expect(api.userList).not.toHaveBeenCalled()
  })

  it('looks a user up by ID, shows their initials in their colours and writes their name', async () => {
    useUserStore().storeUsers([
      {
        ...makeUser({ userID: '2', name: 'Kai Tan' }),
        meta: { avatarKind: 'avatar-initials', avatarColor: '#fff', avatarBgColor: '#123' },
      },
    ])
    const w = mountAvatar({ userID: '2', withName: true })
    await flushPromises()
    expect(w.find('[data-user-avatar]').text()).toBe('KT')
    expect(w.find('[data-user-avatar]').attributes('style')).toContain(
      'background-color: rgb(17, 34, 51)',
    )
    expect(w.find('[data-user-avatar-part="name"]').text()).toBe('Kai Tan')
    expect(w.find('[data-avatar-part="photo"]').exists()).toBe(false)
  })

  it('fetches a user it does not know and names them once it does', async () => {
    api.userList.mockResolvedValueOnce({ set: [makeUser({ userID: '3', name: 'Lee Moss' })] })
    const w = mountAvatar({ userID: '3', withName: true })
    await flushPromises()
    expect(api.userList).toHaveBeenCalledWith({ userID: ['3'] })
    expect(w.find('[data-user-avatar-part="name"]').text()).toBe('Lee Moss')
  })

  it('shows the fallback, and looks nothing up, when there is no user', async () => {
    const w = mountAvatar({ userID: '0', withName: true, fallback: 'Whoever triggers it' })
    await flushPromises()
    expect(w.find('[data-user-avatar-part="fallback"]').text()).toBe('Whoever triggers it')
    expect(w.find('[data-user-avatar]').exists()).toBe(false)
    expect(api.userList).not.toHaveBeenCalled()
  })
  it('draws a hidden user as a ? named as given, without looking them up', async () => {
    const w = mountAvatar({
      userID: '525303349674049537',
      name: 'Someone you cannot see',
      hidden: true,
      withName: true,
    })
    await flushPromises()
    expect(w.text()).not.toContain('525303349674049537')
    expect(w.find('[data-user-avatar-part="name"]').text()).toBe('Someone you cannot see')
    expect(w.find('[data-user-avatar]').text()).toBe('?')
    expect(api.userList).not.toHaveBeenCalled()
  })

  it('draws an online or away dot when given a status, and says it', () => {
    const plain = mountAvatar({ user: withPhoto('1', 'Ana Bell') })
    expect(plain.find('[data-avatar-part="status"]').exists()).toBe(false)
    expect(plain.attributes('aria-label')).toBe('Ana Bell')

    for (const status of ['online', 'away']) {
      const w = mountAvatar({ user: withPhoto('1', 'Ana Bell'), status })
      expect(w.find('[data-avatar-part="status"]').attributes('data-status')).toBe(status)
      expect(w.attributes('aria-label')).toBe(`general.status.withName.${status}`)
    }

    const named = mountAvatar({
      user: withPhoto('1', 'Ana Bell'),
      status: 'online',
      withName: true,
    })
    expect(named.find('[data-avatar-part="status"]').attributes('data-status')).toBe('online')
  })
})
