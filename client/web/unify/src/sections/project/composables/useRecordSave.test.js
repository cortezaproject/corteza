import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import { createMemoryHistory, createRouter, RouterView } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useRecordSave } from './useRecordSave'

const require = vi.fn()
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

// A pane holding one item with a title, saved by `write`.
const setup = async (write, initial = { id: '1', title: 'A' }) => {
  let api
  const Pane = defineComponent({
    setup() {
      const draft = ref({ ...initial })
      api = { draft, ...useRecordSave({ draft, snapshot: d => d.title || null, write }) }
      api.reset()
      return () => h('div')
    },
  })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/p', component: Pane },
      { path: '/q', component: { render: () => h('div') } },
    ],
  })
  await router.push('/p?record=1')
  const w = mount(RouterView, { global: { plugins: [router] } })
  await flushPromises()
  return { w, router, api: () => api }
}

describe('useRecordSave', () => {
  beforeEach(() => require.mockReset())

  it('writes only on Save, and only a change', async () => {
    const write = vi.fn(async d => ({ ...d }))
    const { api } = await setup(write)
    expect(api().dirty.value).toBe(false)
    expect(await api().save()).toBe(true)
    expect(write).not.toHaveBeenCalled()

    api().draft.value.title = 'B'
    await flushPromises()
    expect(write).not.toHaveBeenCalled()
    expect(api().dirty.value).toBe(true)

    expect(await api().save()).toBe(true)
    expect(write).toHaveBeenCalledTimes(1)
    expect(api().dirty.value).toBe(false)
    expect(api().status.value).toBe('saved')
  })

  it('keeps the change and reports an error when the write fails', async () => {
    const { api } = await setup(vi.fn().mockRejectedValue(new Error('no')))
    api().draft.value.title = 'B'
    expect(await api().save()).toBe(false)
    expect(api().status.value).toBe('error')
    expect(api().dirty.value).toBe(true)
    expect(api().draft.value.title).toBe('B')
  })

  it('leaves without asking when nothing changed', async () => {
    const { router } = await setup(vi.fn())
    await router.push('/q')
    expect(require).not.toHaveBeenCalled()
    expect(router.currentRoute.value.path).toBe('/q')
  })

  it('asks before leaving with a change, and stays unless discarded', async () => {
    const { router, api } = await setup(vi.fn())
    api().draft.value.title = 'B'

    require.mockImplementationOnce(o => o.reject())
    await router.push('/q')
    expect(require).toHaveBeenCalledTimes(1)
    expect(router.currentRoute.value.path).toBe('/p')

    require.mockImplementationOnce(o => o.accept())
    await router.push('/q')
    expect(router.currentRoute.value.path).toBe('/q')
  })

  it('asks before another item takes the pane, not for the same one', async () => {
    const { router, api } = await setup(vi.fn())
    api().draft.value.title = 'B'
    await router.push('/p?record=1&tab=x')
    expect(require).not.toHaveBeenCalled()
    require.mockImplementationOnce(o => o.reject())
    await router.push('/p?record=2')
    expect(require).toHaveBeenCalledTimes(1)
    expect(router.currentRoute.value.query.record).toBe('1')
  })
})
