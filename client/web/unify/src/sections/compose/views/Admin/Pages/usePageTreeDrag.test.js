import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { computed, defineComponent, provide, ref } from 'vue'
import PageTreeBranch from './PageTreeBranch.vue'
import PageTreeDragLayer from './PageTreeDragLayer.vue'
import { DRAG_THRESHOLD, HIDDEN_PARENT, usePageTreeDrag } from './usePageTreeDrag'

// The drag both page trees share, driven through real pointer events over
// rows laid out by hand (jsdom lays out nothing): when a press becomes a
// carry, what a release saves, and what happens when the save fails.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

const node = (key, children = [], selfID = '0') => ({
  key,
  label: `Page ${key}`,
  data: { pageID: key, selfID, visible: true },
  children,
})

// Rows 40px tall, 10px apart, in document order; each level 30px in
const layout = {}
const rect = (top, left, height = 40, width = 200) => ({
  top,
  bottom: top + height,
  left,
  right: left + width,
  width,
  height,
  x: left,
  y: top,
})

let realRect
beforeEach(() => {
  realRect = Element.prototype.getBoundingClientRect
  Element.prototype.getBoundingClientRect = function () {
    const at = this.dataset?.key && layout[this.dataset.key]
    return at ? rect(at.top, at.left, at.height) : rect(0, 0, 400, 600)
  }
})
afterEach(() => {
  Element.prototype.getBoundingClientRect = realRect
  wrapper?.unmount()
  document.body.classList.remove('c-dragging')
})

const Host = defineComponent({
  components: { PageTreeBranch, PageTreeDragLayer },
  props: {
    nodes: Array,
    hidden: { type: Array, default: () => [] },
    persist: Function,
    reload: Function,
  },
  setup(props) {
    const nodes = computed(() => props.nodes)
    const d = usePageTreeDrag({ nodes, persist: props.persist, reload: props.reload })
    provide('pageTree', {
      canDrag: ref(true),
      carriedKey: d.carriedKey,
      targetKey: d.targetKey,
      onGripDown: d.onGripDown,
      onSelect: () => {},
      actionItems: () => [],
      showActionsMenu: () => {},
      recordPageLabel: () => '',
    })
    return { ...d, HIDDEN_PARENT }
  },
  // The hidden section as the list view lays it out: below the tree, there
  // while something is hidden or carried
  template: `<div ref="treeEl" class="relative">
    <PageTreeBranch :nodes="nodes" parent-id="0" :depth="0" root />
    <div v-if="hidden.length || drag" ref="hiddenEl" data-key="zone">
      <PageTreeBranch v-if="hidden.length" :nodes="hidden" :parent-id="HIDDEN_PARENT" :depth="0" flat />
    </div>
    <PageTreeDragLayer :drag="drag" />
  </div>`,
})

let wrapper, persist, reload, toastHandler, toastErrorHandler

function mountTree(nodes, hidden = []) {
  persist = vi.fn().mockResolvedValue()
  reload = vi.fn().mockResolvedValue()
  toastHandler = vi.fn()
  toastErrorHandler = vi.fn(() => toastHandler)
  wrapper = mount(Host, {
    props: { nodes, hidden, persist: (...a) => persist(...a), reload: () => reload() },
    global: {
      stubs: { Teleport: true, Tag: true, Button: true },
      directives: { tooltip: {} },
      mocks: { $t: k => k },
      provide: { $toast: { toastErrorHandler } },
    },
    attachTo: document.body,
  })
  return wrapper
}

const grip = key => wrapper.find(`[data-key="${key}"] .page-grip`).element
const event = (type, x, y, extra = {}) => {
  const e = new MouseEvent(type, { bubbles: true, clientX: x, clientY: y, button: 0 })
  Object.entries(extra).forEach(([k, v]) => Object.defineProperty(e, k, { value: v }))
  return e
}
const down = (key, x, y, extra) => grip(key).dispatchEvent(event('pointerdown', x, y, extra))
const move = (x, y) => document.dispatchEvent(event('pointermove', x, y))
const up = (x, y) => document.dispatchEvent(event('pointerup', x, y))
const carried = () => wrapper.vm.$.setupState.carriedKey

// 101, 102 and 103 at the top level
function flat() {
  Object.assign(layout, {
    101: { top: 0, left: 0 },
    102: { top: 50, left: 0 },
    103: { top: 100, left: 0 },
  })
  return mountTree([node('101'), node('102'), node('103')])
}

// The same three, and 104 hidden in the section 100px below them
function withHidden() {
  Object.assign(layout, {
    101: { top: 0, left: 0 },
    102: { top: 50, left: 0 },
    103: { top: 100, left: 0 },
    zone: { top: 200, left: 0, height: 100 },
    104: { top: 220, left: 0 },
  })
  const hidden = node('104')
  hidden.data.visible = false
  return mountTree([node('101'), node('102'), node('103')], [hidden])
}

describe('usePageTreeDrag', () => {
  it(`carries a page only once the pointer has travelled ${DRAG_THRESHOLD}px from its grip`, async () => {
    flat()
    down('103', 10, 110)
    move(13, 113) // 4.2px
    await flushPromises()
    expect(carried()).toBe(null)
    expect(document.body.classList.contains('c-dragging')).toBe(false)

    move(10, 110 + DRAG_THRESHOLD)
    await flushPromises()
    expect(carried()).toBe('103')
    expect(document.body.classList.contains('c-dragging')).toBe(true)
    expect(wrapper.find('[data-test-id=page-carry]').exists()).toBe(true)
  })

  it('ignores a press with any mouse button but the first', async () => {
    flat()
    down('103', 10, 110, { pointerType: 'mouse', button: 2 })
    move(10, 160)
    await flushPromises()
    expect(carried()).toBe(null)
  })

  it('drops onto a row’s middle band as that row’s first sub-page, saved then reloaded', async () => {
    flat()
    down('103', 10, 110)
    move(10, 20)
    await flushPromises()
    expect(wrapper.vm.$.setupState.targetKey).toBe('101')
    expect(wrapper.find('[data-test-id=page-drop-line]').exists()).toBe(true)

    up(10, 20)
    await flushPromises()
    expect(persist).toHaveBeenCalledTimes(1)
    const [moved, plan] = persist.mock.calls[0]
    expect(moved.key).toBe('103')
    expect(plan).toEqual({ parentKey: '101', pageIDs: ['103'], index: 0 })
    expect(reload).toHaveBeenCalledTimes(1)
    expect(carried()).toBe(null)
  })

  it('drops above the first row as the first top-level page', async () => {
    flat()
    down('103', 10, 110)
    move(10, -5)
    await flushPromises()
    up(10, -5)
    await flushPromises()
    expect(persist.mock.calls[0][1]).toEqual({
      parentKey: '0',
      pageIDs: ['103', '101', '102'],
      index: 0,
    })
  })

  it('takes the depth from the card’s left edge between rows', async () => {
    flat()
    // after 102, one indent in: under 102
    down('103', 10, 110)
    move(10 + 30, 95)
    await flushPromises()
    up(10 + 30, 95)
    await flushPromises()
    expect(persist.mock.calls[0][1]).toEqual({ parentKey: '102', pageIDs: ['103'], index: 0 })
  })

  it('saves nothing and reloads nothing for a drop where the page already is', async () => {
    flat()
    down('103', 10, 110)
    move(10, 95)
    await flushPromises()
    up(10, 95)
    await flushPromises()
    expect(persist).not.toHaveBeenCalled()
    expect(reload).not.toHaveBeenCalled()
  })

  it('reloads the tree and says so when the save fails', async () => {
    flat()
    const err = new Error('denied')
    persist = vi.fn().mockRejectedValue(err)
    vi.spyOn(console, 'error').mockImplementation(() => {})
    down('103', 10, 110)
    move(10, -5)
    await flushPromises()
    up(10, -5)
    await flushPromises()
    expect(toastErrorHandler).toHaveBeenCalledWith('page.pageMoveFailed')
    expect(toastHandler).toHaveBeenCalledWith(err)
    expect(reload).toHaveBeenCalledTimes(1)
    expect(carried()).toBe(null)
  })

  it('lets go on Escape and on unmount, saving nothing', async () => {
    flat()
    down('103', 10, 110)
    move(10, 20)
    await flushPromises()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(carried()).toBe(null)
    up(10, 20)
    await flushPromises()
    expect(persist).not.toHaveBeenCalled()

    down('103', 10, 110)
    move(10, 20)
    await flushPromises()
    expect(document.body.classList.contains('c-dragging')).toBe(true)
    wrapper.unmount()
    wrapper = null
    expect(document.body.classList.contains('c-dragging')).toBe(false)
  })

  it('carries a page’s whole subtree: its rows are no place to land', async () => {
    Object.assign(layout, {
      101: { top: 0, left: 0 },
      102: { top: 50, left: 30 },
      103: { top: 100, left: 0 },
    })
    mountTree([node('101', [node('102', [], '101')]), node('103')])
    down('101', 10, 10)
    // over 102's middle band, which travels with 101
    move(10, 70)
    await flushPromises()
    expect(wrapper.vm.$.setupState.targetKey).toBe(null)
  })

  it('hides a page let go over the hidden section, whose rows are no place to land', async () => {
    withHidden()
    const state = wrapper.vm.$.setupState
    down('103', 10, 110)
    // over 104's middle band, inside the section
    move(10, 240)
    await flushPromises()
    expect(state.hideTarget).toBe(true)
    expect(state.targetKey).toBe(null)
    expect(wrapper.find('[data-test-id=page-drop-line]').exists()).toBe(false)

    up(10, 240)
    await flushPromises()
    expect(persist).toHaveBeenCalledTimes(1)
    const [moved, plan] = persist.mock.calls[0]
    expect(moved.key).toBe('103')
    expect(plan).toEqual({ hide: true })
    expect(reload).toHaveBeenCalledTimes(1)
    expect(carried()).toBe(null)
  })

  it('shows a hidden page let go in the tree, as the sub-page it landed as', async () => {
    withHidden()
    down('104', 10, 230)
    move(10, 20)
    await flushPromises()
    expect(wrapper.vm.$.setupState.targetKey).toBe('101')
    expect(wrapper.vm.$.setupState.hideTarget).toBe(false)

    up(10, 20)
    await flushPromises()
    const [moved, plan] = persist.mock.calls[0]
    expect(moved.key).toBe('104')
    expect(plan).toEqual({ parentKey: '101', pageIDs: ['104'], index: 0, show: true })
  })

  it('shows a hidden page let go over an empty tree at the top level, with no line drawn', async () => {
    Object.assign(layout, {
      zone: { top: 200, left: 0, height: 100 },
      104: { top: 220, left: 0 },
    })
    const hidden = node('104')
    hidden.data.visible = false
    mountTree([], [hidden])

    down('104', 10, 230)
    move(10, 60)
    await flushPromises()
    expect(wrapper.vm.$.setupState.rootTarget).toBe(true)
    expect(wrapper.find('[data-test-id=page-drop-line]').exists()).toBe(false)

    up(10, 60)
    await flushPromises()
    expect(persist).toHaveBeenCalledWith(hidden, {
      parentKey: '0',
      pageIDs: ['104'],
      index: 0,
      show: true,
    })
    expect(reload).toHaveBeenCalledTimes(1)
  })

  it('saves nothing for a hidden page let go back in the hidden section', async () => {
    withHidden()
    down('104', 10, 230)
    move(10, 280)
    await flushPromises()
    expect(wrapper.vm.$.setupState.hideTarget).toBe(true)
    up(10, 280)
    await flushPromises()
    expect(persist).not.toHaveBeenCalled()
    expect(reload).not.toHaveBeenCalled()
    expect(carried()).toBe(null)
  })
})
