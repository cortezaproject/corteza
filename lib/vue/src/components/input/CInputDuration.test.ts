import { describe, expect, it } from 'vitest'
import { mount, type VueWrapper } from '@vue/test-utils'
import CInputDuration from './CInputDuration.vue'
import CInputSelect from './CInputSelect.vue'

const PRESETS = ['30s', '1m', '2m', '5m']

const mountDuration = (props: Record<string, unknown> = {}) =>
  mount(CInputDuration, { props: { presets: PRESETS, emptyLabel: 'No limit', ...props } })

const selects = (w: VueWrapper) => w.findAllComponents(CInputSelect)
const choice = (w: VueWrapper) => selects(w)[0]
const shown = (w: VueWrapper) => choice(w).props('modelValue')
const emitted = (w: VueWrapper) => (w.emitted('update:modelValue') || []).map(e => e[0])

describe('CInputDuration', () => {
  it('offers the empty choice, the presets in words, then Custom', () => {
    const labels = (choice(mountDuration()).props('options') as { label: string }[]).map(
      o => o.label,
    )
    expect(labels).toEqual([
      'No limit',
      '30 seconds',
      '1 minute',
      '2 minutes',
      '5 minutes',
      'general.duration.custom',
    ])
  })

  it('shows a stored value as its preset, the same length written another way too', () => {
    expect(shown(mountDuration({ modelValue: '' }))).toBe('')
    expect(shown(mountDuration({ modelValue: '2m' }))).toBe('2m')
    expect(shown(mountDuration({ modelValue: '60s' }))).toBe('1m')
  })

  it('opens a value no preset matches as Custom, in its largest whole unit', () => {
    for (const [stored, amount, unit] of [
      ['90s', 90, 's'],
      ['1h30m', 90, 'm'],
      ['48h', 2, 'd'],
      ['1h90s', 3690, 's'],
    ] as const) {
      const w = mountDuration({ modelValue: stored })
      expect(shown(w)).toBe('__custom')
      expect(w.findComponent({ name: 'InputNumber' }).props('modelValue')).toBe(amount)
      expect(selects(w)[1].props('modelValue')).toBe(unit)
    }
  })

  it('emits nothing on load, so an editor opens clean', () => {
    for (const v of ['', '2m', '90s', 'abc'])
      expect(emitted(mountDuration({ modelValue: v }))).toEqual([])
  })

  it('emits a picked preset, and empty for the empty choice', async () => {
    const w = mountDuration({ modelValue: '2m' })
    choice(w).vm.$emit('update:modelValue', '5m')
    choice(w).vm.$emit('update:modelValue', '')
    expect(emitted(w)).toEqual(['5m', ''])
  })

  it('writes a custom amount and unit as a Go duration, days as hours', async () => {
    const w = mountDuration({ modelValue: '' })
    choice(w).vm.$emit('update:modelValue', '__custom')
    await w.vm.$nextTick()
    expect(emitted(w)).toEqual([])

    w.findComponent({ name: 'InputNumber' }).vm.$emit('update:modelValue', 90)
    selects(w)[1].vm.$emit('update:modelValue', 's')
    selects(w)[1].vm.$emit('update:modelValue', 'd')
    expect(emitted(w)).toEqual(['90m', '90s', '2160h'])
  })

  it('stays on Custom while its own value comes back, even one a preset matches', async () => {
    const w = mountDuration({ modelValue: '' })
    choice(w).vm.$emit('update:modelValue', '__custom')
    await w.vm.$nextTick()
    w.findComponent({ name: 'InputNumber' }).vm.$emit('update:modelValue', 2)
    await w.setProps({ modelValue: '2m' })
    expect(shown(w)).toBe('__custom')

    await w.setProps({ modelValue: '30s' })
    expect(shown(w)).toBe('30s')
  })

  it('without an empty label, empty shows no choice and offers none', () => {
    const w = mountDuration({ modelValue: '', emptyLabel: undefined })
    expect(shown(w)).toBeNull()
    expect((choice(w).props('options') as { value: string }[])[0].value).toBe('30s')
  })

  it('says when a stored value cannot be read', () => {
    expect(
      mountDuration({ modelValue: '30' }).find('[data-test-id="duration-unreadable"]').exists(),
    ).toBe(true)
    expect(
      mountDuration({ modelValue: '30s' }).find('[data-test-id="duration-unreadable"]').exists(),
    ).toBe(false)
  })
})
