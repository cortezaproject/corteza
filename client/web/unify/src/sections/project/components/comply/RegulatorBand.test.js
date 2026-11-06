import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'

vi.mock('@planetcrust/human-vue', () => ({
  components: { CPanel: { template: '<div><slot /></div>' } },
}))

// Messages as "key {named}", so a test reads which message and with what.
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k, named = {}) => [k.split('.').slice(-2).join('.'), ...Object.values(named)].join(' '),
    te: () => false,
  }),
}))

const { default: RegulatorBand } = await import('./RegulatorBand.vue')
const { useRegulatorFilter } = await import('../../composables/useRegulatorFilter')

const REGULATORS = [
  { key: 'ICO', name: 'Information Commissioner', remit: 'Personal data', areas: 4, attention: 1 },
  { key: 'EHRC', name: 'Equality Commission', remit: 'Protected characteristics', areas: 2 },
]

const by = (w, id) => w.find(`[data-test-id="${id}"]`)

describe('RegulatorBand', () => {
  it('counts the areas each regulator owns and dots the ones needing a person', () => {
    const w = mount(RegulatorBand, { props: { regulators: REGULATORS } })
    expect(by(w, 'comply-regulator-count-ico').text()).toBe('4')
    expect(by(w, 'comply-regulator-attention-ico').exists()).toBe(true)
    expect(by(w, 'comply-regulator-attention-ehrc').exists()).toBe(false)
    expect(by(w, 'comply-regulator-all').attributes('aria-pressed')).toBe('true')
    expect(by(w, 'comply-regulator-remit').text()).toBe('band.lead')
  })

  it('picks a regulator, then clears it when picked again', async () => {
    const w = mount(RegulatorBand, { props: { regulators: REGULATORS } })
    await by(w, 'comply-regulator-ico').trigger('click')
    expect(w.emitted('update:modelValue').at(-1)).toEqual(['ICO'])

    await w.setProps({ modelValue: 'ICO' })
    expect(by(w, 'comply-regulator-ico').attributes('aria-pressed')).toBe('true')
    expect(by(w, 'comply-regulator-remit').text()).toBe(
      'band.remit Information Commissioner Personal data',
    )
    await by(w, 'comply-regulator-ico').trigger('click')
    expect(w.emitted('update:modelValue').at(-1)).toEqual([''])
  })
})

describe('useRegulatorFilter', () => {
  // A list holding a filter, wired to the page's regulator.
  const List = defineComponent({
    props: { regulator: { type: String, default: '' } },
    emits: ['update:regulator'],
    setup(props, { emit, expose }) {
      const filter = ref({ status: '', regulator: '' })
      useRegulatorFilter(filter, props, emit)
      expose({ filter })
      return () => h('div')
    },
  })

  it('takes the band’s pick and gives back the popover’s', async () => {
    const w = mount(List, { props: { regulator: 'ICO' } })
    expect(w.vm.filter.regulator).toBe('ICO')

    await w.setProps({ regulator: 'EHRC' })
    expect(w.vm.filter.regulator).toBe('EHRC')

    w.vm.filter = { ...w.vm.filter, regulator: '' }
    await nextTick()
    expect(w.emitted('update:regulator').at(-1)).toEqual([''])
  })
})
