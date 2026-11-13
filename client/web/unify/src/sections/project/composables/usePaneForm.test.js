import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h, nextTick, ref } from 'vue'
import { createMemoryHistory, createRouter, RouterView } from 'vue-router'
import { describe, expect, it, vi } from 'vitest'
import { STALE_DATA } from '@planetcrust/human-vue'
import { stampOf, usePaneForm } from './usePaneForm'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

const toForm = item => ({ name: item?.name || '' })
const snapshot = f => f.name.trim()

// A pane over the stored item in `stored`, saved by `write`.
const setup = async ({ write, reload, initial = { id: '1', name: 'A' }, onCreated } = {}) => {
  const stored = ref(initial)
  let api
  const Pane = defineComponent({
    setup() {
      api = usePaneForm({
        item: () => stored.value,
        toForm,
        snapshot,
        write: write || (async f => (stored.value = { id: stored.value?.id || '9', ...f })),
        reload,
        onCreated,
      })
      return () => h('div')
    },
  })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/p', component: Pane }],
  })
  await router.push('/p')
  mount(RouterView, { global: { plugins: [router] } })
  await flushPromises()
  return { stored, api: () => api }
}

describe('usePaneForm', () => {
  it('opens clean on the stored item, and an edit makes it dirty', async () => {
    const { api } = await setup()
    expect(api().form.name).toBe('A')
    expect(api().dirty.value).toBe(false)
    api().form.name = 'B'
    expect(api().dirty.value).toBe(true)
  })

  it('a failed save is an error to retry, and the retry saves', async () => {
    let fail = true
    const { stored, api } = await setup({
      write: async f => {
        if (fail) throw new Error('down')
        return (stored.value = { id: '1', ...f })
      },
    })
    api().form.name = 'B'
    expect(await api().save()).toBe(false)
    expect(api().saving.status.value).toBe('error')
    expect(api().saving.error.value.message).toBe('down')
    expect(api().dirty.value).toBe(true)
    fail = false
    expect(await api().save()).toBe(true)
    expect(api().saving.status.value).toBe('saved')
    expect(api().dirty.value).toBe(false)
  })

  it('the form follows what the server stored', async () => {
    const { stored, api } = await setup({
      write: async f => (stored.value = { id: '1', name: f.name.toUpperCase() }),
    })
    api().form.name = 'b'
    await api().save()
    expect(api().form.name).toBe('B')
    expect(api().dirty.value).toBe(false)
  })

  it('a new item is written unchanged, and stays on its form once stored', async () => {
    const onCreated = vi.fn()
    const { stored, api } = await setup({ initial: null, onCreated })
    expect(await api().save()).toBe(true)
    expect(onCreated).toHaveBeenCalledWith({ id: '9', name: '' })
    await nextTick()
    expect(stored.value.id).toBe('9')
    expect(api().saving.status.value).toBe('saved')
  })

  it('another item opening fills the form and forgets the status', async () => {
    const { stored, api } = await setup({ write: async () => Promise.reject(new Error('x')) })
    api().form.name = 'B'
    await api().save()
    stored.value = { id: '2', name: 'Other' }
    await nextTick()
    expect(api().form.name).toBe('Other')
    expect(api().saving.status.value).toBe('idle')
    expect(api().dirty.value).toBe(false)
  })

  it('a stale save opens the conflict, and Reload puts the stored item in the form', async () => {
    const { stored, api } = await setup({
      write: async () => Promise.reject({ type: STALE_DATA }),
      reload: async () => (stored.value = { id: '1', name: 'Theirs' }),
    })
    api().form.name = 'Mine'
    expect(await api().save()).toBe(false)
    expect(api().saving.conflict.value).toBeTruthy()
    await api().saving.reload()
    expect(api().saving.conflict.value).toBe(null)
    expect(api().form.name).toBe('Theirs')
    expect(api().dirty.value).toBe(false)
  })

  it('Overwrite writes without the stamp', async () => {
    const seen = []
    const { stored, api } = await setup({
      write: async (f, opts) => {
        seen.push(stampOf(stored.value, opts))
        if (!opts?.overwrite) throw { type: STALE_DATA }
        return (stored.value = { id: '1', ...f, updatedAt: 't2' })
      },
      initial: { id: '1', name: 'A', createdAt: 't0' },
    })
    api().form.name = 'B'
    await api().save()
    expect(await api().saving.overwrite()).toBe(true)
    expect(seen).toEqual(['t0', null])
  })
})
