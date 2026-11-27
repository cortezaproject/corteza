import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { defineComponent, h, nextTick, ref } from 'vue'

import ErrorBoundary, { stopsDrawing } from './ErrorBoundary.vue'

const reportError = vi.hoisted(() => vi.fn())
vi.mock('@/plugins/errorReporting', () => ({ reportError }))

const broken = ref(true)
const drawn = ref(0)

// Draws only while `broken` is off, and counts each time it is set up.
const Content = defineComponent({
  setup() {
    drawn.value++
    return () => {
      if (broken.value) throw new TypeError('cannot draw')
      return h('p', { 'data-test-id': 'content' }, 'drawn')
    }
  },
})

// Draws, and throws from a click.
const Clickable = defineComponent({
  render: () =>
    h('button', {
      'data-test-id': 'content',
      onClick: () => {
        throw new Error('click failed')
      },
    }),
})

const errorHandler = vi.fn()

// Mounted, and past the redraw that swaps failed content for the message.
async function boundary(props = {}, content = Content) {
  const w = mount(ErrorBoundary, {
    props,
    slots: { default: () => h(content) },
    global: { mocks: { $t: key => key }, config: { errorHandler } },
  })
  await nextTick()
  return w
}

const message = w => w.find('[data-test-id="error-boundary"]')

describe('ErrorBoundary', () => {
  beforeEach(() => {
    broken.value = true
    drawn.value = 0
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.spyOn(console, 'warn').mockImplementation(() => {})
  })

  afterEach(() => {
    vi.restoreAllMocks()
    reportError.mockClear()
    errorHandler.mockClear()
  })

  it('draws its content when nothing fails', async () => {
    broken.value = false
    const w = await boundary()
    expect(w.find('[data-test-id="content"]').exists()).toBe(true)
    expect(message(w).exists()).toBe(false)
  })

  it('says a screen could not be shown, and offers to try again or reload', async () => {
    const w = await boundary()
    expect(message(w).text()).toContain('general.drawFailed.screen.title')
    expect(message(w).text()).toContain('general.drawFailed.screen.detail')
    expect(w.find('[data-test-id="error-boundary-retry"]').exists()).toBe(true)
    expect(w.find('[data-test-id="error-boundary-reload"]').exists()).toBe(true)
  })

  it('reports the error and keeps it from the handlers above', async () => {
    await boundary()
    expect(reportError).toHaveBeenCalledTimes(1)
    expect(reportError.mock.calls[0][0].message).toBe('cannot draw')
    expect(errorHandler).not.toHaveBeenCalled()
  })

  it('says a block could not be shown, with no reload', async () => {
    const w = await boundary({ scope: 'block' })
    expect(message(w).text()).toContain('general.drawFailed.block.title')
    expect(w.find('[data-test-id="error-boundary-reload"]').exists()).toBe(false)
  })

  it('names a framed block, unless its title is an expression', async () => {
    const w = await boundary({ scope: 'block', framed: true, title: 'Tickets by week' })
    expect(w.find('[data-test-id="error-boundary-title"]').text()).toBe('Tickets by week')
    await w.setProps({ title: 'Tickets of ${record.values.Name}' })
    expect(w.find('[data-test-id="error-boundary-title"]').exists()).toBe(false)
  })

  it('draws the content afresh on Try again', async () => {
    const w = await boundary()
    broken.value = false
    await w.find('[data-test-id="error-boundary-retry"]').trigger('click')
    expect(w.find('[data-test-id="content"]').exists()).toBe(true)
    expect(drawn.value).toBe(2)
  })

  it('shows the message again when Try again fails too', async () => {
    const w = await boundary()
    await w.find('[data-test-id="error-boundary-retry"]').trigger('click')
    expect(message(w).exists()).toBe(true)
    expect(reportError).toHaveBeenCalledTimes(2)
  })

  it('draws the content again when resetOn changes', async () => {
    const w = await boundary({ resetOn: '/a' })
    broken.value = false
    await w.setProps({ resetOn: '/b' })
    await nextTick()
    expect(w.find('[data-test-id="content"]').exists()).toBe(true)
  })

  it('leaves content that is drawn alone when a click in it throws', async () => {
    const w = await boundary({}, Clickable)
    await w.find('[data-test-id="content"]').trigger('click')
    expect(message(w).exists()).toBe(false)
    expect(reportError).not.toHaveBeenCalled()
    expect(errorHandler).toHaveBeenCalledTimes(1)
  })
})

describe('stopsDrawing', () => {
  it.each(['setup function', 'render function'])('is true for a dev build\'s "%s"', info => {
    expect(stopsDrawing(info)).toBe(true)
  })

  it.each([0, 1])("is true for a production build's link to error %i", code => {
    expect(stopsDrawing(`https://vuejs.org/error-reference/#runtime-${code}`)).toBe(true)
  })

  it.each([
    'native event handler',
    'watcher callback',
    'mounted hook',
    'https://vuejs.org/error-reference/#runtime-5',
    'https://vuejs.org/error-reference/#runtime-10',
    'https://vuejs.org/error-reference/#runtime-m',
    undefined,
  ])('is false for %s', info => {
    expect(stopsDrawing(info)).toBe(false)
  })
})
