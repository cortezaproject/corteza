import { describe, it, expect, vi } from 'vitest'
import { defineComponent, h, reactive } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

import Appearance from './Index.vue'
import { useSectionBaseline } from './sectionBaseline'

// A section as the page sees it: loaded, with the settings it writes.
const section = (name, values) => {
  const state = reactive({ loaded: true, dirty: false, saved: vi.fn() })
  return {
    state,
    component: defineComponent({
      name,
      setup(_, { expose }) {
        expose({
          get loaded() {
            return state.loaded
          },
          get dirty() {
            return state.dirty
          },
          values: () => values,
          saved: state.saved,
        })
        return () => h('section')
      },
    }),
  }
}

async function render({ settingsUpdate = vi.fn().mockResolvedValue({}) } = {}) {
  const theme = section('ThemeSection', [{ name: 'ui.studio.themes', value: [] }])
  const signIn = section('SignInSection', [{ name: 'auth.ui.styles', value: '' }])
  const topBar = section('TopBarSection', [{ name: 'ui.topbar', value: { hideProfile: true } }])
  const records = section('RecordsSection', [
    { name: 'compose.ui.sidebar', value: {} },
    { name: 'compose.ui.record-toolbar', value: {} },
  ])
  const mapSearch = section('MapSearchSection', [{ name: 'ui.location', value: { p: 'esri' } }])
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', component: { render: () => null } }],
  })
  await router.push('/')
  const toast = { toastSuccess: vi.fn(), toastErrorHandler: vi.fn(() => vi.fn()) }
  const w = mount(Appearance, {
    global: {
      plugins: [router],
      mocks: { $t: k => k },
      provide: { $toast: toast, $SystemAPI: { settingsUpdate } },
      stubs: {
        teleport: true,
        ThemeSection: theme.component,
        SignInSection: signIn.component,
        TopBarSection: topBar.component,
        RecordsSection: records.component,
        MapSearchSection: mapSearch.component,
        CEditorActions: { template: '<div><slot /></div>' },
        Button: {
          props: ['disabled'],
          emits: ['click'],
          template: '<button :disabled="disabled" @click="$emit(\'click\')" />',
        },
      },
    },
  })
  await flushPromises()
  return { w, settingsUpdate, toast, sections: [theme, signIn, topBar, records, mapSearch] }
}

describe('Appearance', () => {
  it('saves every section in one call', async () => {
    const { w, settingsUpdate, sections } = await render()
    sections[0].state.dirty = true
    await flushPromises()
    await w.find('[data-test-id="appearance-save"]').trigger('click')
    await flushPromises()
    expect(settingsUpdate).toHaveBeenCalledTimes(1)
    expect(settingsUpdate.mock.calls[0][0].values.map(v => v.name)).toEqual([
      'ui.studio.themes',
      'auth.ui.styles',
      'ui.topbar',
      'compose.ui.sidebar',
      'compose.ui.record-toolbar',
      'ui.location',
    ])
    for (const s of sections) expect(s.state.saved).toHaveBeenCalledTimes(1)
  })

  it('marks nothing saved when the call fails', async () => {
    const { w, sections, toast } = await render({
      settingsUpdate: vi.fn().mockRejectedValue(new Error('no')),
    })
    sections[0].state.dirty = true
    await flushPromises()
    await w.find('[data-test-id="appearance-save"]').trigger('click')
    await flushPromises()
    for (const s of sections) expect(s.state.saved).not.toHaveBeenCalled()
    expect(toast.toastErrorHandler).toHaveBeenCalled()
  })

  it('cannot save until every section has loaded', async () => {
    const { w, sections } = await render()
    sections[1].state.loaded = false
    await flushPromises()
    expect(w.find('[data-test-id="appearance-save"]').attributes('disabled')).toBeDefined()
  })
})

describe('a section baseline', () => {
  it('reads changed after an edit and clean again once saved', () => {
    const state = reactive({ a: 1 })
    const { dirty, saved, settle } = useSectionBaseline(() => [{ name: 'x', value: { ...state } }])
    expect(dirty.value).toBe(false)
    settle()
    state.a = 2
    expect(dirty.value).toBe(true)
    saved()
    expect(dirty.value).toBe(false)
  })
})
