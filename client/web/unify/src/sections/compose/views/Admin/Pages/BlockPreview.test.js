import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { inject, nextTick, reactive } from 'vue'

// The preview card draws the block being configured from its unsaved settings,
// after a pause in the changes, and on a record page offers view or edit.
// Clicks reach the block, which knows it is in the preview; a link does not
// replace the page. It can be hidden.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (k, p) => (p ? `${k}:${JSON.stringify(p)}` : k) }),
}))

vi.mock('@planetcrust/human-js', () => ({
  compose: { PageBlockMaker: b => ({ ...b, made: true }) },
}))

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CPill: { template: '<span class="pill"><slot /></span>' },
    CSegmented: {
      props: ['modelValue', 'options'],
      emits: ['update:modelValue'],
      template:
        '<div class="segmented"><button v-for="o in options" :key="o.value" :data-value="o.value" @click="$emit(\'update:modelValue\', o.value)">{{ o.label }}</button></div>',
    },
  },
}))

vi.mock('@/components/ErrorBoundary.vue', () => ({
  default: { template: '<div class="boundary"><slot /></div>' },
}))

let mounts = 0
let blockClicks = 0
const Drawn = {
  props: ['block'],
  setup() {
    mounts++
    return {
      mode: inject('blockPreviewMode', null),
      preview: inject('blockPreview', false),
      hit: () => blockClicks++,
    }
  },
  template:
    '<div class="drawn" :data-title="block.title" :data-made="block.made" :data-mode="mode ? mode : \'none\'" :data-preview="preview"><a class="row" href="/records/1" @click="hit">Row</a><a class="away" href="/help" target="_blank" @click="hit">Help</a><button class="sort" @click="hit">Sort</button><form class="form" @submit="hit"></form><div class="scroller" style="overflow-y: auto"></div></div>',
}

vi.mock('@/sections/compose/components/PageBlocks/registry', () => ({
  resolveBlock: kind => (kind === 'Chart' ? Drawn : null),
}))

vi.mock('@/sections/compose/components/PageBlocks/Blocks/UnsupportedBlock.vue', () => ({
  default: { props: ['kind'], template: '<div class="unsupported">{{ kind }}</div>' },
}))

import BlockPreview from './BlockPreview.vue'

let draft

beforeEach(() => {
  vi.useFakeTimers()
  mounts = 0
  blockClicks = 0
  draft = reactive({ kind: 'Chart', title: 'Pipeline', options: {}, xywh: [0, 0, 24, 20] })
})

afterEach(() => vi.useRealTimers())

function mountCard(props = {}) {
  return mount(BlockPreview, {
    props: { block: draft, page: { pageID: 'P1' }, ...props },
    global: {
      mocks: { $t: k => k },
      directives: { tooltip: {} },
      stubs: {
        Button: {
          inheritAttrs: false,
          template: '<button v-bind="$attrs" @click="$attrs.onClick"></button>',
        },
      },
    },
  })
}

describe('BlockPreview', () => {
  it('draws the draft through the block registry', async () => {
    const w = mountCard()
    await flushPromises()

    const drawn = w.find('.drawn')
    expect(drawn.attributes('data-title')).toBe('Pipeline')
    expect(drawn.attributes('data-made')).toBe('true')
  })

  it('redraws from the draft after a pause in the changes', async () => {
    const w = mountCard()
    await flushPromises()
    expect(mounts).toBe(1)

    draft.title = 'Pipe'
    await nextTick()
    draft.title = 'Pipeline by stage'
    await nextTick()
    expect(w.find('.drawn').attributes('data-title')).toBe('Pipeline')

    vi.advanceTimersByTime(300)
    await nextTick()
    expect(w.find('.drawn').attributes('data-title')).toBe('Pipeline by stage')
    // drawn again from scratch, so a block that loads on mount loads again
    expect(mounts).toBe(2)
  })

  it('marks unsaved changes only once the draft differs from how it opened', async () => {
    const w = mountCard()
    await flushPromises()
    expect(w.find('.pill').exists()).toBe(false)

    draft.options.liveFilterEnabled = true
    await nextTick()
    expect(w.find('.pill').exists()).toBe(true)
  })

  it('marks a new block as unsaved from the start', async () => {
    const w = mountCard({ isNew: true })
    await flushPromises()
    expect(w.find('.pill').exists()).toBe(true)
  })

  it('offers view and edit on a record page and hands the choice to the block', async () => {
    const w = mountCard({ page: { pageID: 'P1', isRecordPage: true } })
    await flushPromises()
    expect(w.find('.drawn').attributes('data-mode')).toBe('view')

    await w.find('.segmented button[data-value="edit"]').trigger('click')
    expect(w.find('.drawn').attributes('data-mode')).toBe('edit')
    expect(mounts).toBe(2)
  })

  it('offers no switch on a page without a record', async () => {
    const w = mountCard()
    await flushPromises()
    expect(w.find('.segmented').exists()).toBe(false)
  })

  it('tells the block it is in the preview', async () => {
    const w = mountCard()
    await flushPromises()
    expect(w.find('.drawn').attributes('data-preview')).toBe('true')
  })

  // Vue drops an event stamped before its handler was attached, and the fake
  // clock stamps handlers ahead of the event's real time.
  async function mountLive() {
    vi.useRealTimers()
    const w = mountCard()
    await flushPromises()
    return w
  }

  const clickOn = (w, selector) => {
    const click = new MouseEvent('click', { bubbles: true, cancelable: true })
    w.find(selector).element.dispatchEvent(click)
    return click
  }

  it('lets clicks reach the block', async () => {
    const w = await mountLive()
    const click = clickOn(w, 'button.sort')
    expect(blockClicks).toBe(1)
    expect(click.defaultPrevented).toBe(false)
  })

  it('runs the handler of a link without letting it replace the page', async () => {
    const w = await mountLive()
    const click = clickOn(w, 'a.row')
    expect(blockClicks).toBe(1)
    expect(click.defaultPrevented).toBe(true)
  })

  it('leaves a link to a new tab alone', async () => {
    const w = await mountLive()
    expect(clickOn(w, 'a.away').defaultPrevented).toBe(false)
  })

  it('runs the handler of a form without the browser submitting it', async () => {
    const w = await mountLive()
    const submit = new Event('submit', { bubbles: true, cancelable: true })
    w.find('form.form').element.dispatchEvent(submit)
    expect(blockClicks).toBe(1)
    expect(submit.defaultPrevented).toBe(true)
  })

  it('asks to be hidden from its header', async () => {
    const w = mountCard()
    await flushPromises()
    await w.find('[data-test-id="block-preview-hide"]').trigger('click')
    expect(w.emitted('hide')).toHaveLength(1)
  })

  function overflowBy(w, scrollHeight, clientHeight) {
    const el = w.find('.scroller').element
    Object.defineProperty(el, 'scrollHeight', { configurable: true, value: scrollHeight })
    Object.defineProperty(el, 'clientHeight', { configurable: true, value: clientHeight })
  }
  const heightOf = w =>
    parseInt(
      w
        .find('.block-content')
        .attributes('style')
        .match(/height: (\d+)px/)[1],
    )

  it('keeps its page height when the content fits', async () => {
    const w = mountCard()
    await flushPromises()
    overflowBy(w, 200, 200)
    vi.advanceTimersByTime(150)
    await nextTick()
    expect(heightOf(w)).toBe(200)
  })

  it('grows by what its content needs beyond the page height', async () => {
    const w = mountCard()
    await flushPromises()
    overflowBy(w, 500, 200)
    vi.advanceTimersByTime(150)
    await nextTick()
    expect(heightOf(w)).toBe(500)
  })

  it('grows no taller than the card allows', async () => {
    const w = mountCard()
    await flushPromises()
    overflowBy(w, 5000, 200)
    vi.advanceTimersByTime(150)
    await nextTick()
    expect(heightOf(w)).toBeLessThan(window.innerHeight * 0.9)
    expect(heightOf(w)).toBeGreaterThan(200)
  })

  it('has no footer', async () => {
    const w = mountCard()
    await flushPromises()
    expect(w.find('footer').exists()).toBe(false)
  })

  it('names a kind it cannot draw', async () => {
    draft.kind = 'Mystery'
    const w = mountCard()
    await flushPromises()
    expect(w.find('.unsupported').text()).toBe('Mystery')
  })
})
