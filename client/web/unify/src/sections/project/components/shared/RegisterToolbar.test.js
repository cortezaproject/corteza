import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import RegisterToolbar from './RegisterToolbar.vue'

const Button = {
  props: ['label'],
  emits: ['click'],
  template: '<button v-bind="$attrs" @click="$emit(\'click\', $event)">{{ label }}</button>',
}
const Chip = {
  emits: ['remove'],
  template: '<div v-bind="$attrs"><slot /><i class="remove" @click="$emit(\'remove\')" /></div>',
}
const CInputSearch = { template: '<input v-bind="$attrs" />' }
const passthrough = { template: '<div><slot /></div>' }

const filters = [
  {
    key: 'kind',
    label: 'Format',
    all: 'All formats',
    options: [
      { value: 'text', label: 'Text' },
      { value: 'pdf', label: 'PDF' },
    ],
  },
  {
    key: 'severity',
    label: 'Rating',
    all: 'All',
    multiple: true,
    options: [{ value: 'harm-high', label: 'High' }],
  },
]

const mountBar = filter =>
  mount(RegisterToolbar, {
    props: { filters, filter, shown: '1 of 3 shown', testId: 'reg' },
    slots: { actions: '<button data-test-id="reg-new">New</button>' },
    global: {
      mocks: { $t: k => k },
      stubs: {
        Button,
        Chip,
        CInputSearch,
        Popover: passthrough,
        CFormGroup: passthrough,
        IconSelect: true,
        MultiSelect: true,
      },
    },
  })

// The list idiom: create actions left; the shown count, Filter then search
// right, search last; set filters as chips below with Reset, on a row that
// exists only while a filter is set.
describe('RegisterToolbar', () => {
  it('puts the actions left and the count, Filter and search on the right', () => {
    const wrapper = mountBar({ kind: '', severity: [] })
    expect(
      wrapper.find('[data-test-id="reg-toolbar-actions"] [data-test-id="reg-new"]').exists(),
    ).toBe(true)
    const tools = wrapper.get('[data-test-id="reg-toolbar-tools"]')
    const ids = tools.findAll('[data-test-id]').map(n => n.attributes('data-test-id'))
    expect(ids).toEqual(['reg-shown', 'reg-filter', 'reg-search'])
  })

  // Below sm the actions and the tools each take the full row, so neither
  // crushes the create button or the search.
  it('gives the actions and the tools a row each below sm', () => {
    const wrapper = mountBar({ kind: '', severity: [] })
    for (const id of ['reg-toolbar-actions', 'reg-toolbar-tools']) {
      expect(wrapper.get(`[data-test-id="${id}"]`).classes()).toEqual(
        expect.arrayContaining(['w-full', 'sm:w-auto']),
      )
    }
  })

  it('shows no chips row while nothing is filtered, but still the count', () => {
    const wrapper = mountBar({ kind: '', severity: [] })
    expect(wrapper.find('[data-test-id="reg-chips"]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="reg-reset"]').exists()).toBe(false)
    expect(wrapper.get('[data-test-id="reg-shown"]').text()).toBe('1 of 3 shown')
  })

  it('chips each set filter; removing one clears it, Reset clears all', async () => {
    const wrapper = mountBar({ kind: 'pdf', severity: ['harm-high'] })
    expect(wrapper.get('[data-test-id="reg-chip-kind"]').text()).toBe('FormatPDF')
    expect(wrapper.get('[data-test-id="reg-chip-severity"]').text()).toBe('RatingHigh')

    await wrapper.get('[data-test-id="reg-chip-kind"] .remove').trigger('click')
    expect(wrapper.emitted('update:filter').at(-1)[0]).toEqual({
      kind: '',
      severity: ['harm-high'],
    })

    await wrapper.get('[data-test-id="reg-reset"]').trigger('click')
    expect(wrapper.emitted('update:filter').at(-1)[0]).toEqual({ kind: '', severity: [] })
  })
})
