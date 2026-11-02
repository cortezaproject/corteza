import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import ChainTree from './ChainTree.vue'

const at = (id, parent) => ({
  actionID: id,
  parentActionID: parent,
  severity: 5,
  resource: 'system:auth',
  action: `event ${id}`,
  timestamp: new Date(Date.UTC(2026, 10, 2, 12, 0, 0, Number(id))).toISOString(),
})

const mountTree = props =>
  mount(ChainTree, {
    props: {
      focusID: '2',
      load: async () => ({ entries: [at('1', '0'), at('2', '1')], traced: true }),
      label: e => e.action,
      ...props,
    },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'en', missingWarn: false })],
      // the app registers PrimeVue's Button globally, as `Button`
      components: { Button: { template: '<b data-pc-name="button"><slot /></b>' } },
    },
  })

describe('ChainTree', () => {
  it('names a pickable event in a plain button, never the app-wide Button', async () => {
    const w = mountTree({ selectable: true })
    await flushPromises()

    const labels = w.findAll('[data-test-id="chain-entry"] button')
    expect(labels).toHaveLength(2)
    expect(labels[0].text()).toContain('event 1')
    expect(w.find('[data-pc-name="button"]').exists()).toBe(false)

    await labels[0].trigger('click')
    expect(w.emitted('select')?.[0]?.[0].actionID).toBe('1')
  })

  it('names an event as text when nothing can be picked', async () => {
    const w = mountTree({ selectable: false })
    await flushPromises()

    expect(w.findAll('[data-test-id="chain-entry"] button')).toHaveLength(0)
    expect(w.find('[data-pc-name="button"]').exists()).toBe(false)
    expect(w.findAll('[data-test-id="chain-entry"]')[1].text()).toContain('event 2')
  })
})
