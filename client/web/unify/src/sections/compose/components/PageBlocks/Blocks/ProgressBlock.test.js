import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

import ProgressBlock from './ProgressBlock.vue'

// The value comes off an aggregate, so an averaged field arrives as
// 42.77777777777778. The relative label has always rounded its percentage; the
// absolute one printed the float in full, straight into a progress bar.

function mountBlock(options, fetched) {
  return mount(ProgressBlock, {
    props: {
      block: {
        options,
        // the class method the block calls for live values
        fetch: () => Promise.resolve(fetched),
      },
      namespace: { namespaceID: 'N1' },
    },
    global: {
      stubs: { ProgressBar: true, ProgressSpinner: true },
      provide: { $ComposeAPI: {}, $Auth: { user: { userID: 'U1' } }, $eventBus: null },
    },
  })
}

const label = w => w.get('span').text()

const staticValue = v => ({ default: v, moduleID: '', filter: '', field: '', operation: '' })

describe('ProgressBlock label', () => {
  it('rounds an absolute value to two decimals', async () => {
    const w = mountBlock({
      value: staticValue(42.77777777777778),
      minValue: staticValue(0),
      maxValue: staticValue(100),
      display: { showValue: true, showRelative: false, showProgress: true },
    })
    await flushPromises()

    expect(label(w)).toBe('42.78 / 100')
  })

  it('leaves a value that needs no rounding alone', async () => {
    const w = mountBlock({
      value: staticValue(42),
      minValue: staticValue(0),
      maxValue: staticValue(60),
      display: { showValue: true, showRelative: false, showProgress: false },
    })
    await flushPromises()

    expect(label(w)).toBe('42')
  })

  it('still rounds the percentage on the relative label', async () => {
    const w = mountBlock({
      value: staticValue(42.77777777777778),
      minValue: staticValue(0),
      maxValue: staticValue(100),
      display: { showValue: true, showRelative: true, showProgress: true },
    })
    await flushPromises()

    expect(label(w)).toBe('43% / 100%')
  })
})

describe('ProgressBlock thresholds', () => {
  // The configurator takes a threshold as a percentage of the range.
  const thresholdBlock = v => ({
    value: staticValue(v),
    minValue: staticValue(0),
    maxValue: staticValue(1000),
    display: {
      showValue: true,
      showRelative: true,
      variant: 'success',
      thresholds: [{ value: 50, variant: 'danger' }],
    },
  })

  it('keeps the default variant below the threshold percentage', async () => {
    const w = mountBlock(thresholdBlock(100))
    await flushPromises()

    expect(w.html()).toContain('--p-button-success-background')
    expect(w.html()).not.toContain('danger')
  })

  it('switches variant once the percentage reaches the threshold', async () => {
    const w = mountBlock(thresholdBlock(600))
    await flushPromises()

    expect(w.html()).toContain('--p-button-danger-background')
  })
})

describe('ProgressBlock inverted range', () => {
  // A max below the min counts down: from 100 to 0, a value of 25 is 75% there
  const relative = (value, min, max) =>
    mountBlock(
      {
        value: staticValue(value),
        minValue: staticValue(min),
        maxValue: staticValue(max),
        display: { showValue: true, showRelative: true, showProgress: false },
      },
      { value, min, max },
    )

  it('measures a value from the min towards a lower max', async () => {
    const w = relative(25, 100, 0)
    await flushPromises()

    expect(label(w)).toBe('75%')
  })

  it('keeps a value past either end inside the bar', async () => {
    const past = relative(-10, 100, 0)
    const before = relative(110, 100, 0)
    await flushPromises()

    expect(label(past)).toBe('100%')
    expect(label(before)).toBe('0%')
  })

  it('keeps a max of zero when the values cannot be fetched', async () => {
    const w = mountBlock({
      value: staticValue(25),
      minValue: staticValue(100),
      maxValue: staticValue(0),
      display: { showValue: true, showRelative: true, showProgress: false },
    })
    await flushPromises()

    expect(label(w)).toBe('75%')
  })

  it('reads a negative range like any other', async () => {
    const w = relative(-50, -100, 0)
    await flushPromises()

    expect(label(w)).toBe('50%')
  })
})

describe('ProgressBlock stripes', () => {
  const bar = display =>
    mountBlock({
      value: staticValue(40),
      minValue: staticValue(0),
      maxValue: staticValue(100),
      display: { showValue: true, ...display },
    })

  it('stripes the bar', async () => {
    const w = bar({ striped: true })
    await flushPromises()

    const classes = w.get('progress-bar-stub').classes()
    expect(classes).toContain('progress-striped')
    expect(classes).not.toContain('progress-animated')
  })

  it('moves the stripes of an animated bar', async () => {
    const w = bar({ animated: true })
    await flushPromises()

    const classes = w.get('progress-bar-stub').classes()
    expect(classes).toEqual(expect.arrayContaining(['progress-striped', 'progress-animated']))
  })

  it('draws a plain bar by default', async () => {
    const w = bar({})
    await flushPromises()

    expect(w.get('progress-bar-stub').classes()).not.toContain('progress-striped')
  })
})
