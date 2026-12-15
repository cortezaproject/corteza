import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

// Listing every field (Create Record's Values): one row per field of the
// module, in its order, labelled and starred when required, with no field
// picker, delete or Add field value; an empty row writes nothing. Without it
// the rows are added one by one, as Update and Clone Record show them.

const orders = {
  moduleID: '200',
  fields: [
    { name: 'orderCode', label: 'Order Code', kind: 'String', isRequired: true },
    { name: 'status', label: 'Status', kind: 'Select' },
    { name: 'items', label: 'Items', kind: 'Record', isMulti: true },
    { name: 'notes', label: '', kind: 'String' },
  ],
}

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@planetcrust/human-js/src/compose/types/module', () => ({ systemFields: [] }))

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputDelete: { name: 'CInputDelete', template: '<button class="row-delete" />' },
    CInputSelect: { name: 'CInputSelect', template: '<div class="field-select" />' },
  },
  useModuleStore: () => ({ findByID: vi.fn(async () => orders) }),
}))

vi.mock('@planetcrust/human-vue/src/components/field', () => ({
  CFieldEditor: {
    name: 'CFieldEditor',
    props: {
      field: { type: Object, default: () => ({}) },
      namespace: { type: Object, default: () => ({}) },
      modelValue: { type: [String, Array], default: '' },
      disabled: { type: Boolean, default: false },
      addLabel: { type: String, default: '' },
    },
    template: '<div class="field-editor" />',
  },
}))

import CInputFieldValueMap from './CInputFieldValueMap.vue'

let wrapper

async function mountMap(props = {}) {
  wrapper = mount(CInputFieldValueMap, {
    props: { namespaceID: '100', moduleID: '200', modelValue: {}, listFields: true, ...props },
    global: {
      stubs: {
        Button: { template: '<button class="add-row" />' },
        CReferenceChip: { props: ['label'], template: '<div class="ref-chip">{{ label }}</div>' },
      },
    },
  })
  await flushPromises()
  return wrapper
}

const labels = () => wrapper.findAll('.field-list-label').map(l => l.text())
const editors = () => wrapper.findAllComponents({ name: 'CFieldEditor' })
const lastEmitted = () => wrapper.emitted('update:modelValue')?.at(-1)?.[0]

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('CInputFieldValueMap — every field listed', () => {
  it('lists a row per field in the module order, the required ones starred', async () => {
    await mountMap()
    expect(labels()).toEqual(['Order Code *', 'Status', 'Items', 'notes'])
    expect(editors().map(e => e.props('field').name)).toEqual([
      'orderCode',
      'status',
      'items',
      'notes',
    ])
    expect(wrapper.find('.field-select').exists()).toBe(false)
    expect(wrapper.find('.row-delete').exists()).toBe(false)
  })

  it('opens without writing anything', async () => {
    await mountMap({ modelValue: { orderCode: { value: 'A-1' } } })
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('shows saved values and references on their own rows', async () => {
    await mountMap({
      modelValue: {
        status: { value: 'new' },
        notes: { value: '', scope: 'step_2', source: 'record.values.notes' },
      },
    })
    expect(
      editors()
        .find(e => e.props('field').name === 'status')
        .props('modelValue'),
    ).toBe('new')
    expect(wrapper.find('.ref-chip').text()).toBe('record.values.notes')
    expect(labels()).toEqual(['Order Code *', 'Status', 'Items', 'notes'])
  })

  it('writes only the rows that hold a value', async () => {
    await mountMap({ modelValue: { status: { value: 'new' } } })
    editors()[0].vm.$emit('update:modelValue', 'A-1001')
    expect(lastEmitted()).toEqual({ orderCode: { value: 'A-1001' }, status: { value: 'new' } })

    editors()[1].vm.$emit('update:modelValue', '')
    editors()[2].vm.$emit('update:modelValue', ['', ''])
    expect(lastEmitted()).toEqual({ orderCode: { value: 'A-1001' } })
  })

  it('keeps a set field the module no longer has, after the module fields', async () => {
    await mountMap({ modelValue: { legacy: { value: 'x' } } })
    expect(labels()).toEqual(['Order Code *', 'Status', 'Items', 'notes', 'legacy'])
  })

  it('asks for a module before listing anything', async () => {
    await mountMap({ moduleID: null })
    expect(wrapper.find('.field-list-hint').exists()).toBe(true)
    expect(editors()).toHaveLength(0)
  })

  it('without it, shows only the rows added, each with its field picker', async () => {
    await mountMap({ listFields: false, modelValue: { status: { value: 'new' } } })
    expect(wrapper.find('.field-list').exists()).toBe(false)
    expect(wrapper.findAll('.field-select')).toHaveLength(1)
    expect(editors()).toHaveLength(1)
  })
})
