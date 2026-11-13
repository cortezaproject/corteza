import { mount } from '@vue/test-utils'
import PrimeVue from 'primevue/config'
import PrimeRadioButton from 'primevue/radiobutton'
import { describe, expect, it } from 'vitest'
import { components } from '@planetcrust/human-vue'
import RegisterToolbar from './RegisterToolbar.vue'

const { CInputChoices } = components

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

const mountBar = (filter, props = {}) =>
  mount(RegisterToolbar, {
    props: { filters, filter, testId: 'reg', ...props },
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

  // A register with nothing to search keeps its create actions in the
  // toolbar, and so in the pane header, without Filter, search or chips.
  it('keeps the actions alone when there is nothing to search', () => {
    const wrapper = mountBar({ kind: 'x', severity: [] }, { searchable: false })
    expect(
      wrapper.find('[data-test-id="reg-toolbar-actions"] [data-test-id="reg-new"]').exists(),
    ).toBe(true)
    expect(wrapper.find('[data-test-id="reg-toolbar-tools"]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="reg-chips"]').exists()).toBe(false)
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

  it('shows a radio spec as All then its options, and picks one', async () => {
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
        components: { CInputChoices },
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
    expect(group.findAll('label').map(l => l.text())).toEqual(['All projects3', 'My projects2'])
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
        components: { CInputChoices },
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

  it('shows a checkbox spec as one box per option and ticks several', async () => {
    const Checkbox = {
      props: ['modelValue', 'value'],
      emits: ['update:modelValue'],
      template:
        '<span><input type="checkbox" :checked="modelValue.includes(value)" @change="$emit(\'update:modelValue\', modelValue.includes(value) ? modelValue.filter(v => v !== value) : [...modelValue, value])" /></span>',
    }
    const wrapper = mount(RegisterToolbar, {
      props: {
        filters: [
          {
            key: 'kind',
            label: 'Action',
            all: 'All actions',
            multiple: true,
            checkbox: true,
            options: [
              { value: 'create', label: 'Create', count: 4 },
              { value: 'delete', label: 'Delete', count: 2 },
            ],
          },
        ],
        filter: { kind: ['create'] },
        testId: 'reg',
      },
      global: {
        mocks: { $t: k => k },
        components: { CInputChoices },
        stubs: {
          Button,
          Chip,
          CInputSearch,
          Popover: passthrough,
          CFormGroup: passthrough,
          IconSelect: true,
          MultiSelect: true,
          Checkbox,
        },
      },
    })

    const group = wrapper.get('[data-test-id="reg-filter-kind"]')
    expect(group.findAll('label').map(l => l.text())).toEqual(['Create4', 'Delete2'])
    expect(wrapper.find('multi-select-stub').exists()).toBe(false)
    expect(wrapper.get('[data-test-id="reg-filter-kind-create"] input').element.checked).toBe(true)

    await wrapper.get('[data-test-id="reg-filter-kind-delete"] input').trigger('change')
    expect(wrapper.emitted('update:filter').at(-1)[0]).toEqual({ kind: ['create', 'delete'] })
    expect(wrapper.get('[data-test-id="reg-chip-kind"]').text()).toContain('Create')
  })

  it("searches a multiple spec's list only when it asks to", () => {
    const specs = filter => [
      { key: 'resource', label: 'Resource', all: 'All', multiple: true, filter, options: [] },
    ]
    const mountWith = filter =>
      mount(RegisterToolbar, {
        props: { filters: specs(filter), filter: { resource: [] }, testId: 'reg' },
        global: {
          mocks: { $t: k => k },
          components: { CInputChoices },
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
    expect(mountWith(true).get('multi-select-stub').attributes('filter')).toBe('true')
    expect(mountWith(undefined).get('multi-select-stub').attributes('filter')).toBe('false')
  })

  it('shows a quick spec as a switch outside the popover, never a chip, kept by Reset', async () => {
    const quickSpec = {
      key: 'status',
      label: 'Status',
      all: 'All statuses',
      quick: true,
      options: [
        { value: 'draft', label: 'Draft', count: 2 },
        { value: 'active', label: 'Active', count: 1 },
      ],
    }
    const wrapper = mountBar(
      { status: 'draft', kind: 'pdf', severity: [] },
      { filters: [quickSpec, ...filters] },
    )
    const panel = wrapper.get('[data-test-id="reg-filter-panel"]')
    expect(panel.find('[data-test-id="reg-filter-status"]').exists()).toBe(false)
    const tools = wrapper.get('[data-test-id="reg-toolbar-tools"]')
    expect(tools.get('[data-test-id="reg-filter-status-all"]').text()).toContain('All statuses')
    expect(tools.get('[data-test-id="reg-filter-status-draft"]').attributes('aria-checked')).toBe(
      'true',
    )
    expect(tools.get('[data-test-id="reg-filter-status-active"]').text()).toBe('Active')
    expect(wrapper.find('[data-test-id="reg-chip-status"]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="reg-chip-kind"]').exists()).toBe(true)

    await tools.get('[data-test-id="reg-filter-status-active"]').trigger('click')
    expect(wrapper.emitted('update:filter').at(-1)[0]).toMatchObject({ status: 'active' })

    await wrapper.get('[data-test-id="reg-reset"]').trigger('click')
    expect(wrapper.emitted('update:filter').at(-1)[0]).toMatchObject({ status: 'draft', kind: '' })
  })

  it('drops the Filter button when every spec is quick', () => {
    const wrapper = mountBar(
      { status: '' },
      { filters: [{ key: 'status', label: 'Status', all: 'All', quick: true, options: [] }] },
    )
    expect(wrapper.find('[data-test-id="reg-filter"]').exists()).toBe(false)
    expect(wrapper.find('[data-test-id="reg-filter-status-all"]').exists()).toBe(true)
  })

  it('shows a quick spec without All as its options alone', () => {
    const wrapper = mountBar(
      { tab: 'open' },
      {
        filters: [
          {
            key: 'tab',
            quick: true,
            options: [
              { value: 'open', label: 'Open' },
              { value: 'resolved', label: 'Resolved' },
            ],
          },
        ],
      },
    )
    expect(wrapper.find('[data-test-id="reg-filter-tab-all"]').exists()).toBe(false)
    expect(wrapper.get('[data-test-id="reg-filter-tab-open"]').attributes('aria-checked')).toBe(
      'true',
    )
  })
})
