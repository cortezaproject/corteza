import { describe, it, expect, beforeAll, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import PrimeVue from 'primevue/config'
import Select from 'primevue/select'
import InputNumber from 'primevue/inputnumber'
import TokenLimitInput from './TokenLimitInput.vue'
import { CONTEXT_WINDOW_PRESETS, OUTPUT_TOKEN_PRESETS } from '../tokenLimits'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k: string, p?: any) => (p ? `${k}:${JSON.stringify(p)}` : k),
  }),
}))

beforeAll(() => {
  // PrimeVue overlays bind a matchMedia listener on mount; jsdom has none.
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

function mountInput(modelValue: number, presets = CONTEXT_WINDOW_PRESETS) {
  return mount(TokenLimitInput, {
    props: { modelValue, presets, inputId: 'limit' },
    global: {
      plugins: [PrimeVue],
      components: { Select, InputNumber },
      mocks: { $t: (k: string) => k },
    },
  })
}

function select(w: ReturnType<typeof mountInput>) {
  return w.findComponent(Select)
}

describe('TokenLimitInput', () => {
  it('shows 0 as Unlimited, not as a number', () => {
    const w = mountInput(0)
    expect(select(w).props('modelValue')).toBe('unlimited')
    expect(w.findComponent(InputNumber).exists()).toBe(false)
  })

  it('opens a stored preset value on that preset', () => {
    expect(select(mountInput(50000)).props('modelValue')).toBe('moderate')
  })

  it('opens a value that matches no preset as Custom, with the number shown', () => {
    const w = mountInput(12345)
    expect(select(w).props('modelValue')).toBe('custom')
    expect(w.findComponent(InputNumber).props('modelValue')).toBe(12345)
  })

  it('emits nothing on mount, so the editor opens clean', () => {
    expect(mountInput(12345).emitted('update:modelValue')).toBeUndefined()
  })

  it('writes the preset value when a preset is picked', async () => {
    const w = mountInput(10000)
    select(w).vm.$emit('update:modelValue', 'unlimited')
    await nextTick()
    expect(w.emitted('update:modelValue')).toEqual([[0]])
  })

  it('keeps the number and opens the input when Custom is picked', async () => {
    const w = mountInput(50000)
    select(w).vm.$emit('update:modelValue', 'custom')
    await nextTick()
    expect(w.emitted('update:modelValue')).toBeUndefined()
    expect(select(w).props('modelValue')).toBe('custom')
    expect(w.findComponent(InputNumber).props('modelValue')).toBe(50000)
  })

  it('labels presets with their value and Unlimited without one', () => {
    const options = select(mountInput(0)).props('options') as any[]
    expect(options.map(o => o.key)).toEqual([
      'unlimited',
      'light',
      'moderate',
      'generous',
      'extensive',
      'custom',
    ])
    expect(options[0].label).toBe('agent.editor.tokenPresets.unlimited.label')
    expect(options[2].label).toContain((50000).toLocaleString())
  })

  it('offers Provider default, not Unlimited, for the per-reply cap', () => {
    const options = select(mountInput(500, OUTPUT_TOKEN_PRESETS)).props('options') as any[]
    expect(options.map(o => o.key)).toEqual([
      'providerDefault',
      'short',
      'standard',
      'long',
      'custom',
    ])
    expect(options[0].label).toBe('agent.editor.tokenPresets.providerDefault.label')
    expect(select(mountInput(0, OUTPUT_TOKEN_PRESETS)).props('modelValue')).toBe('providerDefault')
  })
})
