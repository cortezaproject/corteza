import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

const store = vi.hoisted(() => ({ set: null, resolveUsers: null }))

vi.mock('@planetcrust/human-vue', async () => {
  const { reactive } = await import('vue')
  store.set = reactive([])
  store.resolveUsers = vi.fn(async ids => {
    for (const id of ids)
      store.set.push({ userID: id, name: `User ${id}`, meta: { avatarID: '0' } })
  })
  return {
    components: { CAvatar: { name: 'CAvatar', props: ['name', 'src'], template: '<i />' } },
    userAvatarSrc: () => '',
    userAvatarColors: () => ({}),
    useUserStore: () => ({
      findByID: id => store.set.find(u => u.userID === id),
      resolveUsers: store.resolveUsers,
    }),
  }
})

import UserBadge from './UserBadge.vue'

const mountBadge = props =>
  mount(UserBadge, { props, global: { provide: { $SystemAPI: { baseURL: '' } } } })

describe('UserBadge', () => {
  it('looks the user up and shows their name', async () => {
    const w = mountBadge({ userID: '7' })
    await flushPromises()
    expect(store.resolveUsers).toHaveBeenCalledWith(['7'])
    expect(w.find('[data-test-id="user-badge"]').text()).toBe('User 7')
  })

  it('shows the fallback, and looks nothing up, when there is no user', async () => {
    store.resolveUsers.mockClear()
    const w = mountBadge({ userID: '0', fallback: 'Whoever triggers it' })
    await flushPromises()
    expect(store.resolveUsers).not.toHaveBeenCalled()
    expect(w.find('[data-test-id="user-badge-fallback"]').text()).toBe('Whoever triggers it')
  })
})
