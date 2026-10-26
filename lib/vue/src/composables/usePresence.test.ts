import { describe, expect, it, vi } from 'vitest'
import { defineComponent, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { usePresence } from './usePresence'
import { usePresenceStore } from '../stores/usePresenceStore'

function mountWith(
  resources: ReturnType<typeof ref<string[]>>,
  editing?: ReturnType<typeof ref<boolean>>,
) {
  const pinia = createPinia()
  const Host = defineComponent({
    setup() {
      usePresence(() => resources.value ?? [], editing ? { editing } : {})
      return () => null
    },
  })
  const w = mount(Host, { global: { plugins: [pinia] } })
  return { w, store: usePresenceStore(pinia) }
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

  it('says the person is editing while the screen says so', async () => {
    const editing = ref(false)
    const { w, store } = mountWith(ref(['r/7']), editing)
    expect(store.activity).toBe('viewing')

    editing.value = true
    await nextTick()
    expect(store.activity).toBe('editing')

    w.unmount()
    expect(store.activity).toBe('viewing')
  })
})
