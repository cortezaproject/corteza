import { beforeEach, describe, it, expect, vi, afterEach } from 'vitest'
import { defineComponent, ref, type Ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createI18n } from 'vue-i18n'
import { useDraftGuard } from './useDraftGuard'

// The leave dialog, answered by the test: `answer` true discards and leaves.
const leave = vi.hoisted(() => ({ answer: false, require: vi.fn() }))
vi.mock('primevue/useconfirm', () => ({
  useConfirm: () => ({
    require: (o: { accept: () => void; reject: () => void }) => {
      leave.require(o)
      if (leave.answer) o.reject()
      else o.accept()
    },
  }),
}))

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { 'unsaved.confirm': 'Leave without saving?' } },
})

type Draft = { name: string; nested?: { n: number } } | null

// Mounted as a route-view child, the only place onBeforeRouteLeave takes effect.
async function mountGuarded(initial: Draft = { name: 'a', nested: { n: 1 } }) {
  const draft = ref<Draft>(initial)
  const busy = ref(false)
  const extra = ref<string[]>([])
  let guard: ReturnType<typeof useDraftGuard<Draft>> | undefined

  const Guarded = defineComponent({
    setup() {
      guard = useDraftGuard<Draft>({
        draft,
        busy,
        extra: () => [...extra.value],
        messageKey: 'unsaved.confirm',
        tabClose: false,
      })
      return {}
    },
    template: '<div/>',
  })

  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: Guarded, name: 'guarded' },
      { path: '/other', component: { template: '<div/>' }, name: 'other' },
    ],
  })

  const wrapper = mount(defineComponent({ template: '<router-view/>' }), {
    global: { plugins: [router, i18n] },
    attachTo: document.body,
  })

  await router.push('/')
  await flushPromises()

  return {
    router,
    draft: draft as Ref<Draft>,
    busy,
    extra,
    wrapper,
    get guard() {
      return guard!
    },
  }
}

describe('useDraftGuard', () => {
  beforeEach(() => {
    leave.answer = false
    leave.require.mockClear()
  })

  afterEach(() => {
    vi.restoreAllMocks()
    document.body.innerHTML = ''
  })

  it('stays quiet before a baseline is captured', async () => {
    leave.answer = false
    const confirmSpy = leave.require
    const { router, draft } = await mountGuarded()

    // Data still arriving: the draft changes, but nothing has been shown as
    // saved yet, so there is nothing to lose.
    draft.value = { name: 'loaded from the server' }
    await router.push('/other')

    expect(confirmSpy).not.toHaveBeenCalled()
    expect(router.currentRoute.value.path).toBe('/other')
  })

  it('stays quiet when the draft is untouched since capture', async () => {
    leave.answer = false
    const confirmSpy = leave.require
    const { router, guard } = await mountGuarded()

    guard.capture()
    await router.push('/other')

    expect(confirmSpy).not.toHaveBeenCalled()
    expect(router.currentRoute.value.path).toBe('/other')
  })

  it('warns once the draft differs from the baseline', async () => {
    leave.answer = false
    const { router, guard, draft } = await mountGuarded()

    guard.capture()
    draft.value!.name = 'edited'
    await router.push('/other')

    expect(leave.require).toHaveBeenCalledWith(
      expect.objectContaining({ message: 'Leave without saving?' }),
    )
    expect(router.currentRoute.value.path).toBe('/')
  })

  it('adopts a server-side change without dirtying the draft', async () => {
    const { guard, draft } = await mountGuarded()

    guard.capture()
    guard.adopt(d => (d.nested = { n: 9 }))

    expect(draft.value!.nested!.n).toBe(9)
    expect(guard.isDirty()).toBe(false)
  })

  it('keeps unsaved edits unsaved through an adopt', async () => {
    const { guard, draft } = await mountGuarded()

    guard.capture()
    draft.value!.name = 'edited'
    guard.adopt(d => (d.nested = { n: 9 }))

    expect(draft.value!.name).toBe('edited')
    expect(guard.isDirty()).toBe(true)
  })

  it('compares deeply, not by reference', async () => {
    leave.answer = false
    const { router, guard, draft } = await mountGuarded()

    guard.capture()
    draft.value!.nested!.n = 2
    await router.push('/other')

    expect(router.currentRoute.value.path).toBe('/')
  })

  it('holds a snapshot, so mutating the draft cannot rewrite the baseline', async () => {
    leave.answer = true
    const confirmSpy = leave.require
    const { router, guard, draft } = await mountGuarded()

    guard.capture()
    draft.value!.nested!.n = 99
    await router.push('/other')

    // A baseline holding a live reference would compare equal to itself here.
    expect(confirmSpy).toHaveBeenCalled()
  })

  it('warns when state held outside the draft changes', async () => {
    leave.answer = false
    const { router, guard, extra } = await mountGuarded()

    guard.capture()
    extra.value = ['member-1']
    await router.push('/other')

    expect(router.currentRoute.value.path).toBe('/')
  })

  it('stays quiet while busy, however dirty the draft is', async () => {
    leave.answer = false
    const confirmSpy = leave.require
    const { router, guard, draft, busy } = await mountGuarded()

    guard.capture()
    draft.value!.name = 'edited'
    busy.value = true
    await router.push('/other')

    expect(confirmSpy).not.toHaveBeenCalled()
    expect(router.currentRoute.value.path).toBe('/other')
  })

  it('is clean again after re-capturing a saved draft', async () => {
    leave.answer = false
    const confirmSpy = leave.require
    const { router, guard, draft } = await mountGuarded()

    guard.capture()
    draft.value!.name = 'edited'
    guard.capture()
    await router.push('/other')

    expect(confirmSpy).not.toHaveBeenCalled()
    expect(router.currentRoute.value.path).toBe('/other')
  })

  it('goes quiet again after reset', async () => {
    leave.answer = false
    const confirmSpy = leave.require
    const { router, guard, draft } = await mountGuarded()

    guard.capture()
    draft.value!.name = 'edited'
    guard.reset()
    await router.push('/other')

    expect(confirmSpy).not.toHaveBeenCalled()
  })

  it('lets markSaved through one navigation without asking', async () => {
    leave.answer = false
    const confirmSpy = leave.require
    const { router, guard, draft } = await mountGuarded()

    guard.capture()
    draft.value!.name = 'edited'
    guard.markSaved()
    await router.push('/other')

    expect(confirmSpy).not.toHaveBeenCalled()
    expect(router.currentRoute.value.path).toBe('/other')
  })

  it('treats a null draft as nothing to lose', async () => {
    leave.answer = false
    const confirmSpy = leave.require
    const { router, guard, draft } = await mountGuarded()

    guard.capture()
    draft.value = null
    await router.push('/other')

    expect(confirmSpy).not.toHaveBeenCalled()
  })
})
