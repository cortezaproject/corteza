import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import PrimeRadioButton from 'primevue/radiobutton'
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
const RadioButton = {
  props: ['modelValue', 'value'],
  emits: ['update:modelValue'],
  template:
    '<input type="radio" :checked="modelValue === value" @change="$emit(\'update:modelValue\', value)" />',
}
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
    props: { filters, filter, testId: 'reg' },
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

// The list idiom: create actions left; Filter then search right, search
// last; set filters as chips below with Reset, on a row that
// exists only while a filter is set.
describe('RegisterToolbar', () => {
  it('puts the actions left and Filter and search on the right', () => {
    const wrapper = mountBar({ kind: '', severity: [] })
    expect(
      wrapper.find('[data-test-id="reg-toolbar-actions"] [data-test-id="reg-new"]').exists(),
    ).toBe(true)
    const tools = wrapper.get('[data-test-id="reg-toolbar-tools"]')
    const ids = tools.findAll('[data-test-id]').map(n => n.attributes('data-test-id'))
    expect(ids).toEqual(['reg-filter', 'reg-search'])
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

  it('shows no chips row while nothing is filtered', () => {
    const wrapper = mountBar({ kind: '', severity: [] })
    expect(wrapper.find('[data-test-id="reg-chips"]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="reg-reset"]').exists()).toBe(false)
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

  it('shows a radio spec as its options then All, and picks one', async () => {
    const wrapper = mount(RegisterToolbar, {
      props: {
        filters: [
          {
            key: 'scope',
            label: 'Scope',
            radio: true,
            all: 'All projects',
            allCount: 3,
            options: [{ value: 'mine', label: 'My projects', count: 2 }],
          },
        ],
        filter: { scope: 'mine' },
        testId: 'reg',
      },
      global: {
        mocks: { $t: k => k },
        stubs: {
          Button,
          Chip,
          CInputSearch,
          Popover: passthrough,
          CFormGroup: passthrough,
          IconSelect: true,
          RadioButton,
        },
      },
    })

    const group = wrapper.get('[data-test-id="reg-filter-scope"]')
    expect(group.findAll('label').map(l => l.text())).toEqual(['My projects2', 'All projects3'])
    expect(wrapper.get('[data-test-id="reg-filter-scope-mine"] input').element.checked).toBe(true)
    expect(wrapper.find('icon-select-stub').exists()).toBe(false)

    await wrapper.get('[data-test-id="reg-filter-scope-all"] input').trigger('change')
    expect(wrapper.emitted('update:filter').at(-1)[0]).toEqual({ scope: '' })
  })

  it('opens a radio spec with All checked when nothing is set', () => {
    const wrapper = mount(RegisterToolbar, {
      props: {
        filters: [
          {
            key: 'scope',
            label: 'Scope',
            radio: true,
            all: 'All projects',
            options: [{ value: 'mine', label: 'My projects' }],
          },
        ],
        filter: { scope: '' },
        testId: 'reg',
      },
      global: {
        plugins: [[PrimeVue, { unstyled: true }]],
        mocks: { $t: k => k },
        stubs: {
          Button,
          Chip,
          CInputSearch,
          Popover: passthrough,
          CFormGroup: passthrough,
          IconSelect: true,
          RadioButton: PrimeRadioButton,
        },
      },
    })

    expect(wrapper.get('[data-test-id="reg-filter-scope-all"] input').element.checked).toBe(true)
    expect(wrapper.get('[data-test-id="reg-filter-scope-mine"] input').element.checked).toBe(false)
  })
})
