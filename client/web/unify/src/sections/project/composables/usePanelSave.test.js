import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import { createMemoryHistory, createRouter, RouterView } from 'vue-router'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { usePanelSave } from './usePanelSave'

const require = vi.fn()
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

// Answering the discard confirm by what a button means, not where it sits.
const press = (o, testId) => (o.acceptProps?.['data-test-id'] === testId ? o.accept() : o.reject())
const stay = o => press(o, 'leave-keep')
const discard = o => press(o, 'leave-discard')

// A pane holding one item with a title, saved by `write`.
const setup = async (write, initial = { id: '1', title: 'A' }) => {
  let api
  const Pane = defineComponent({
    setup() {
      const draft = ref({ ...initial })
      api = { draft, ...usePanelSave({ draft, snapshot: d => d.title || null, write }) }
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
  await router.push('/p?panel=1')
  const w = mount(RouterView, { global: { plugins: [router] } })
  await flushPromises()
  return { w, router, api: () => api }
}

describe('usePanelSave', () => {
  beforeEach(() => require.mockReset())

  it('says saved for a part stored on its own, never over unsaved changes', async () => {
    const { api } = await setup(vi.fn())
    api().markSaved()
    expect(api().status.value).toBe('saved')
    expect(api().savedAt.value).toBeInstanceOf(Date)

    api().reset()
    api().draft.value.title = 'B'
    api().markSaved()
    expect(api().status.value).toBe('idle')
    expect(api().dirty.value).toBe(true)
  })

  it('opens clean when the right to edit arrives after the item', async () => {
    let api
    const editable = ref(false)
    const Pane = defineComponent({
      setup() {
        const draft = ref({ id: '1', title: 'A' })
        api = { draft, ...usePanelSave({ draft, editable, snapshot: d => d.title || null }) }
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

  it('turns a stale refusal into a conflict the pane can resolve', async () => {
    const stale = () => Object.assign(new Error('changed by someone else'), { type: 'staleData' })
    const write = vi
      .fn()
      .mockRejectedValueOnce(stale())
      .mockImplementation(async d => ({ ...d }))
    let reloaded = 0
    let api
    const Pane = defineComponent({
      setup() {
        const draft = ref({ id: '1', title: 'A' })
        api = {
          draft,
          ...usePanelSave({
            draft,
            snapshot: d => d.title || null,
            write,
            reload: async () => {
              reloaded += 1
              draft.value = { id: '1', title: 'Theirs' }
              api.reset()
            },
          }),
        }
        api.reset()
        return () => h('div')
      },
    })
    mount(Pane)

    api.draft.value.title = 'B'
    expect(await api.save()).toBe(false)
    expect(api.conflict.value).toEqual({})
    expect(api.status.value).toBe('idle')
    expect(api.dirty.value).toBe(true)

    // Keep editing only closes the dialog.
    api.keepEditing()
    expect(api.conflict.value).toBeNull()

    // Overwrite: the same write, asked to drop the stamp.
    api.draft.value.title = 'C'
    expect(await api.save()).toBe(true)
    write.mockRejectedValueOnce(stale())
    api.draft.value.title = 'D'
    expect(await api.save()).toBe(false)
    expect(await api.overwrite()).toBe(true)
    expect(write).toHaveBeenLastCalledWith(expect.objectContaining({ title: 'D' }), {
      overwrite: true,
    })
    expect(api.conflict.value).toBeNull()
    expect(api.dirty.value).toBe(false)

    // Reload: the pane's loader, then the conflict is gone.
    write.mockRejectedValueOnce(stale())
    api.draft.value.title = 'E'
    expect(await api.save()).toBe(false)
    await api.reload()
    expect(reloaded).toBe(1)
    expect(api.conflict.value).toBeNull()
    expect(api.draft.value.title).toBe('Theirs')
    expect(api.dirty.value).toBe(false)

    // Any other failure is still an error.
    write.mockRejectedValueOnce(new Error('no'))
    api.draft.value.title = 'F'
    expect(await api.save()).toBe(false)
    expect(api.status.value).toBe('error')
    expect(api.conflict.value).toBeNull()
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
      expect(o.acceptProps['data-test-id']).toBe('leave-keep')
      expect(o.rejectProps['data-test-id']).toBe('leave-discard')
      expect(o.defaultFocus).toBe('accept')
      o.onHide()
    })
    await router.push('/q')
    expect(router.currentRoute.value.path).toBe('/p')
  })

  it('asks before another item takes the pane, not for the same one', async () => {
    const { router, api } = await setup(vi.fn())
    api().draft.value.title = 'B'
    await router.push('/p?panel=1&tab=x')
    expect(require).not.toHaveBeenCalled()
    require.mockImplementationOnce(stay)
    await router.push('/p?panel=2')
    expect(require).toHaveBeenCalledTimes(1)
    expect(router.currentRoute.value.query.panel).toBe('1')
  })
})
