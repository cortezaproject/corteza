import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import { createMemoryHistory, createRouter, RouterView } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useRecordSave } from './useRecordSave'

const require = vi.fn()
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

// Answering the discard confirm by what a button means, not where it sits.
const press = (o, testId) => (o.acceptProps?.['data-test-id'] === testId ? o.accept() : o.reject())
const stay = o => press(o, 'record-keep-editing')
const discard = o => press(o, 'record-discard-confirm')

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

  it('opens clean when the right to edit arrives after the item', async () => {
    let api
    const editable = ref(false)
    const Pane = defineComponent({
      setup() {
        const draft = ref({ id: '1', title: 'A' })
        api = { draft, ...useRecordSave({ draft, editable, snapshot: d => d.title || null }) }
        api.reset()
        return () => h('div')
      },
    })
    mount(Pane)
    editable.value = true
    await flushPromises()
    expect(api.dirty.value).toBe(false)

    api.draft.value.title = 'B'
    expect(api.dirty.value).toBe(true)
  })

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

    require.mockImplementationOnce(stay)
    await router.push('/q')
    expect(require).toHaveBeenCalledTimes(1)
    expect(router.currentRoute.value.path).toBe('/p')

    require.mockImplementationOnce(discard)
    await router.push('/q')
    expect(router.currentRoute.value.path).toBe('/q')
  })

  it('makes Keep editing the focused button on the right', async () => {
    const { router, api } = await setup(vi.fn())
    api().draft.value.title = 'B'
    require.mockImplementationOnce(o => {
      expect(o.acceptProps['data-test-id']).toBe('record-keep-editing')
      expect(o.rejectProps['data-test-id']).toBe('record-discard-confirm')
      expect(o.defaultFocus).toBe('accept')
      o.onHide()
    })
    await router.push('/q')
    expect(router.currentRoute.value.path).toBe('/p')
  })

  it('asks before another item takes the pane, not for the same one', async () => {
    const { router, api } = await setup(vi.fn())
    api().draft.value.title = 'B'
    await router.push('/p?record=1&tab=x')
    expect(require).not.toHaveBeenCalled()
    require.mockImplementationOnce(stay)
    await router.push('/p?record=2')
    expect(require).toHaveBeenCalledTimes(1)
    expect(router.currentRoute.value.query.record).toBe('1')
  })
})
