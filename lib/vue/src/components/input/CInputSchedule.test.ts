import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import CInputSchedule from './CInputSchedule.vue'
import CSegmented from './CSegmented.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { general: { schedule: { reading: '{words}, server time.' } } } },
})

const mountSchedule = async (modelValue: unknown) => {
  const w = mount(CInputSchedule, { props: { modelValue }, global: { plugins: [i18n] } })
  await vi.dynamicImportSettled()
  await flushPromises()
  return w
}

const emitted = (w: VueWrapper) => (w.emitted('update:modelValue') || []).map(e => e[0])
const mode = (w: VueWrapper) => w.findComponent(CSegmented).props('modelValue')
const has = (w: VueWrapper, id: string) => w.find(`[data-test-id="schedule-${id}"]`).exists()
const reading = (w: VueWrapper) => w.get('[data-test-id="schedule-reading"]').text()

describe('CInputSchedule', () => {
  it('opens a weekday schedule in the builder, its days pressed, and emits nothing', async () => {
    const w = await mountSchedule('30 7 * * 1-5')
    expect(mode(w)).toBe('weekly')
    expect(w.get('[data-test-id="schedule-day-1"]').attributes('aria-pressed')).toBe('true')
    expect(w.get('[data-test-id="schedule-day-6"]').attributes('aria-pressed')).toBe('false')
    expect((w.get('[data-test-id="schedule-time"]').element as HTMLInputElement).value).toBe(
      '07:30',
    )
    expect(emitted(w)).toEqual([])
  })

  it('reads the expression in words, in server time', async () => {
    const w = await mountSchedule('30 7 * * 1-5')
    expect(reading(w)).toContain('07:30')
    expect(reading(w)).toContain('Monday through Friday')
  })

  it('opens an expression the builder cannot show as the expression itself', async () => {
    const w = await mountSchedule('0 0 1 1 *')
    expect(mode(w)).toBeNull()
    expect(has(w, 'expression')).toBe(true)
    expect(has(w, 'toggle')).toBe(false)
    expect(reading(w)).toContain('January')
  })

  it('writes the cron for what is picked', async () => {
    const w = await mountSchedule('30 7 * * 1-5')
    await w.get('[data-test-id="schedule-day-6"]').trigger('click')
    w.findComponent(CSegmented).vm.$emit('update:modelValue', 'minutes')
    expect(emitted(w)).toEqual(['30 7 * * 1-6', '*/15 * * * *'])
  })

  it('keeps the last day of the week pressed', async () => {
    const w = await mountSchedule('0 9 * * 1')
    await w.get('[data-test-id="schedule-day-1"]').trigger('click')
    expect(emitted(w)).toEqual([])
  })

  it('switches to the expression and back without changing the value', async () => {
    const w = await mountSchedule('0 6 15 * *')
    await w.get('[data-test-id="schedule-toggle"]').trigger('click')
    expect(has(w, 'expression')).toBe(true)
    await w.get('[data-test-id="schedule-toggle"]').trigger('click')
    expect(mode(w)).toBe('monthly')
    expect(emitted(w)).toEqual([])
  })

  it('reads the expression out of the option a form host hands over', async () => {
    for (const given of [{ label: 'Weekdays', value: '30 7 * * 1-5' }, ['30 7 * * 1-5']]) {
      const w = await mountSchedule(given)
      expect(mode(w)).toBe('weekly')
      expect(reading(w)).toContain('Monday through Friday')
      expect(emitted(w)).toEqual([])
    }
  })

  it('says when a typed expression is not one the server reads', async () => {
    const w = await mountSchedule('0 0 1 1 *')
    await w.setProps({ modelValue: '0 0 1' })
    expect(reading(w)).toBe('general.schedule.invalid')
  })
})
