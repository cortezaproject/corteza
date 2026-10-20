import { describe, expect, it, vi } from 'vitest'
import { defineComponent, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { usePresence } from './usePresence'
import { usePresenceStore } from '../stores/usePresenceStore'
import { useUserStore } from '../stores/useUserStore'

function mountWith(resources: ReturnType<typeof ref<string[]>>, me = '1') {
  const pinia = createPinia()
  let out: ReturnType<typeof usePresence> | undefined
  const Host = defineComponent({
    setup() {
      out = usePresence(() => resources.value ?? [])
      return () => null
    },
  })
  const w = mount(Host, {
    global: {
      plugins: [pinia],
      provide: {
        $Auth: { user: { userID: me } },
        $SystemAPI: { baseURL: 'http://api', userList: vi.fn().mockResolvedValue({ set: [] }) },
      },
    },
  })
  const store = usePresenceStore(pinia)
  const users = useUserStore(pinia)
  return { w, store, users, out: out! }
}

describe('usePresence', () => {
  it("registers the screen's resources while mounted", async () => {
    const resources = ref<string[]>(['m/1'])
    const { w, store } = mountWith(resources)
    expect(store.resources).toEqual(['m/1'])

    resources.value = ['m/1', 'p/2']
    await nextTick()
    expect(store.resources).toEqual(['m/1', 'p/2'])

    w.unmount()
    expect(store.resources).toEqual([])
  })

  it('reports the others on those resources, never the signed-in user', async () => {
    const resources = ref<string[]>(['m/1', 'p/2'])
    const { store, users, out } = mountWith(resources, '1')
    users.set.push({ userID: '2', name: 'Ana Novak' } as never)
    const resolve = vi.spyOn(users, 'resolveUsers')

    store.handleRealtime({ '@type': 'presence', '@value': { resource: 'm/1', users: ['1', '2'] } })
    store.handleRealtime({
      '@type': 'presence',
      '@value': { resource: 'p/2', users: ['3'], names: { '3': 'Cy Demo' } },
    })
    await nextTick()

    // A cached user by their record, a server-named one by that name.
    expect(out.others.value.map(p => [p.id, p.name])).toEqual([
      ['2', 'Ana Novak'],
      ['3', 'Cy Demo'],
    ])
    expect(out.count.value).toBe(2)
    expect(resolve).toHaveBeenLastCalledWith(['2', '3'])
  })
})
