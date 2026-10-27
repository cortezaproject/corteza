import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

vi.mock('./Metric/MetricItem.vue', () => ({
  default: { name: 'MetricItem', props: ['metric', 'value'], template: '<div />' },
}))

import MetricBlock from './MetricBlock.vue'

// A max, min or avg over no matching records has no value; the number format
// must not turn that into a 0.

function mountBlock(metric, fetched) {
  return mount(MetricBlock, {
    props: {
      block: {
        blockID: 'B1',
        title: '',
        options: { metrics: [{ moduleID: 'M1', ...metric }] },
        fetch: () => Promise.resolve(fetched),
      },
      namespace: { namespaceID: 'N1' },
    },
    global: {
      stubs: { ProgressSpinner: true, Dialog: true, Button: true },
      provide: { $ComposeAPI: {}, $Auth: { user: {} }, $eventBus: null },
      mocks: { $t: k => k },
    },
  })
}

// The block holds its spinner for 300 ms after the fetch
const settle = async () => {
  await flushPromises()
  await new Promise(r => setTimeout(r, 320))
}

const shown = w => w.getComponent({ name: 'MetricItem' }).props('value').value

describe('MetricBlock over no records', () => {
  it('shows nothing for a formatted metric without a value', async () => {
    const w = mountBlock({ operation: 'avg', numberFormat: '0,0.00' }, [{ value: undefined }])
    await settle()

    expect(shown(w)).toBe(undefined)
  })

  it('still formats a value', async () => {
    const w = mountBlock({ operation: 'avg', numberFormat: '0,0.00' }, [{ value: 1234.5 }])
    await settle()

    expect(shown(w)).toBe('1,234.50')
  })
})
