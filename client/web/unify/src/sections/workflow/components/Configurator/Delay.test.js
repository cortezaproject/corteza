import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import PrimeVue from 'primevue/config'
import { components } from '@planetcrust/human-vue'
import Delay from './Delay.vue'

const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: {} } })

const item = expr => ({
  node: { value: '' },
  config: {
    stepID: '4',
    arguments: [{ target: 'offset', type: 'Duration', expr }],
  },
})

const mountDelay = expr =>
  mount(Delay, {
    props: { item: item(expr) },
    global: { plugins: [i18n, [PrimeVue, { unstyled: true }]] },
  })
const duration = w => w.findComponent(components.CInputDuration)
const expression = w => w.find('[data-test-id="delay-expression"]')

describe('workflow Delay', () => {
  it('shows a quoted duration literal in the duration picker', () => {
    const w = mountDelay('"90s"')
    expect(duration(w).props('modelValue')).toBe('90s')
    expect(expression(w).exists()).toBe(false)
  })

  it('shows any other expression as the expression', () => {
    const w = mountDelay('vars.wait')
    expect(duration(w).exists()).toBe(false)
    expect(expression(w).element.value).toBe('vars.wait')
  })

  it('opens an empty delay in the picker', () => {
    expect(duration(mountDelay('')).exists()).toBe(true)
  })

  it('writes a picked duration back as a quoted literal and names the step', async () => {
    const w = mountDelay('')
    duration(w).vm.$emit('update:modelValue', '5m')
    await nextTick()
    expect(w.props('item').config.arguments[0].expr).toBe('"5m"')
    expect(w.emitted('update-default-value')[0][0].value).toBe(
      'Delay workflow execution for 5 minutes',
    )
  })

  it('switches to the expression and back', async () => {
    const w = mountDelay('"5m"')
    await w.get('[data-test-id="delay-toggle"]').trigger('click')
    expect(expression(w).element.value).toBe('"5m"')
    await w.get('[data-test-id="delay-toggle"]').trigger('click')
    expect(duration(w).props('modelValue')).toBe('5m')
  })
})
