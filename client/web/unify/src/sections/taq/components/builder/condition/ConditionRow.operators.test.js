import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'

// A condition row offers the operators that fit the checked value's type:
// text gets contains and is one of, numbers and dates keep the order
// operators (dates read before and after), a multi-value field gets contains
// and the empty checks, and a value of unknown type gets every operator. A
// saved operator the type does not offer stays, last. "Is one of" takes
// several values, saved as a list.

const orders = {
  moduleID: '200',
  fields: [
    { name: 'notes', label: 'Notes', kind: 'String', options: {} },
    { name: 'total', label: 'Total', kind: 'Number', options: {} },
    { name: 'orderDate', label: 'Order date', kind: 'DateTime', options: {} },
    { name: 'status', label: 'Status', kind: 'Select', options: {} },
    { name: 'items', label: 'Items', kind: 'Record', isMulti: true, options: {} },
    { name: 'paid', label: 'Paid', kind: 'Bool', options: {} },
  ],
}

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputSelect: {
      name: 'CInputSelect',
      props: { options: { type: Array, default: () => [] }, modelValue: String },
      template: '<div />',
    },
    CInputTags: {
      name: 'CInputTags',
      props: { modelValue: { type: Array, default: () => [] } },
      template: '<div class="tags" />',
    },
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
    },
    template: '<div />',
  },
}))

vi.mock('../form/CReferenceChip.vue', () => ({
  default: { name: 'CReferenceChip', template: '<div />' },
}))

import ConditionRow from './ConditionRow.vue'

const upstream = [
  {
    handle: 'trigger_1',
    properties: [
      { sourceName: 'record', types: ['ComposeRecord'], namespaceID: '100', moduleID: '200' },
      { sourceName: 'tags', types: ['Array'] },
    ],
  },
]

let wrapper

function nodeOf(
  symbol,
  op = 'eq',
  value = { '@type': 'String', '@value': '' },
  scope = 'trigger_1',
) {
  const args = [{ symbol, meta: scope ? { scope } : {} }]
  if (value) args.push({ value })
  return { ref: op, args }
}

async function mountRow(node) {
  wrapper = mount(ConditionRow, {
    props: { node, edgeId: 'e1', rowIndex: 0 },
    global: {
      provide: { 'taq-upstream-results': ref(upstream), $ComposeAPI: {} },
      stubs: { Button: true, InputText: true },
      mocks: { $t: k => k },
    },
  })
  await flushPromises()
  await flushPromises()
  return wrapper
}

const ops = () =>
  wrapper
    .findComponent({ name: 'CInputSelect' })
    .props('options')
    .map(o => o.value)
const labels = () =>
  wrapper
    .findComponent({ name: 'CInputSelect' })
    .props('options')
    .map(o => o.label)
const lastUpdate = () => wrapper.emitted('update')?.at(-1)?.[0]

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('condition row — operators by type', () => {
  it('offers text operators for a text field', async () => {
    await mountRow(nodeOf('record.values.notes'))
    expect(ops()).toEqual([
      'eq',
      'ne',
      'contains',
      'notContains',
      'in',
      'notIn',
      'isNull',
      'isNotNull',
    ])
  })

  it('offers the order operators for a number', async () => {
    await mountRow(nodeOf('record.values.total'))
    expect(ops()).toEqual([
      'eq',
      'ne',
      'lt',
      'lte',
      'gt',
      'gte',
      'in',
      'notIn',
      'isNull',
      'isNotNull',
    ])
  })

  it('names the order operators before and after for a date', async () => {
    await mountRow(nodeOf('record.values.orderDate'))
    expect(ops()).toEqual(['eq', 'ne', 'lt', 'lte', 'gt', 'gte', 'isNull', 'isNotNull'])
    expect(labels()).toContain('builder.condition.operators.date.lt')
    expect(labels()).toContain('builder.condition.operators.date.gte')
  })

  it('offers is and is not for a yes/no field', async () => {
    await mountRow(nodeOf('record.values.paid'))
    expect(ops()).toEqual(['eq', 'ne', 'isNull', 'isNotNull'])
  })

  it('offers contains and the empty checks for a multi-value field or a list', async () => {
    await mountRow(nodeOf('record.values.items', 'contains'))
    expect(ops()).toEqual(['contains', 'notContains', 'isNull', 'isNotNull'])
    wrapper.unmount()
    await mountRow(nodeOf('tags', 'contains'))
    expect(ops()).toEqual(['contains', 'notContains', 'isNull', 'isNotNull'])
  })

  it('offers every operator for a value of unknown type', async () => {
    await mountRow(nodeOf('whatever', 'eq', undefined, ''))
    expect(ops()).toHaveLength(12)
  })

  it('keeps a saved operator the type does not offer, last', async () => {
    await mountRow(nodeOf('record.values.notes', 'lt'))
    expect(ops().at(-1)).toBe('lt')
    expect(wrapper.emitted('update')).toBeUndefined()
  })
})

describe('condition row — is one of', () => {
  it('turns the value into a list when the operator becomes is one of', async () => {
    await mountRow(nodeOf('record.values.notes'))
    wrapper.findComponent({ name: 'CInputSelect' }).vm.$emit('update:modelValue', 'in')
    expect(lastUpdate().ref).toBe('in')
    expect(lastUpdate().args[1].value).toEqual({ '@type': 'Array', '@value': [] })
  })

  it('saves chips as a list, numbers as numbers', async () => {
    await mountRow(nodeOf('record.values.total', 'in', { '@type': 'Array', '@value': [] }))
    wrapper.findComponent({ name: 'CInputTags' }).vm.$emit('update:modelValue', ['7', '42.5'])
    expect(lastUpdate().args[1].value).toEqual({
      '@type': 'Array',
      '@value': [7, 42.5],
    })
  })

  it('shows the saved list back as chips', async () => {
    await mountRow(
      nodeOf('record.values.notes', 'in', {
        '@type': 'Array',
        '@value': [
          { '@type': 'String', '@value': 'urgent' },
          { '@type': 'String', '@value': 'rush' },
        ],
      }),
    )
    expect(wrapper.findComponent({ name: 'CInputTags' }).props('modelValue')).toEqual([
      'urgent',
      'rush',
    ])
  })

  it("uses a select field's own editor, taking several values", async () => {
    await mountRow(nodeOf('record.values.status', 'in', { '@type': 'Array', '@value': [] }))
    expect(wrapper.findComponent({ name: 'CInputTags' }).exists()).toBe(false)
    expect(wrapper.findComponent({ name: 'CFieldEditor' }).props('field').isMulti).toBe(true)
  })

  it('starts one empty value again when the operator leaves is one of', async () => {
    await mountRow(
      nodeOf('record.values.notes', 'in', {
        '@type': 'Array',
        '@value': [{ '@type': 'String', '@value': 'urgent' }],
      }),
    )
    wrapper.findComponent({ name: 'CInputSelect' }).vm.$emit('update:modelValue', 'contains')
    expect(lastUpdate().args[1].value).toEqual({ '@type': 'String', '@value': '' })
  })

  it('keeps a typed value when moving between operators of one value', async () => {
    await mountRow(nodeOf('record.values.notes', 'eq', { '@type': 'String', '@value': 'door' }))
    wrapper.findComponent({ name: 'CInputSelect' }).vm.$emit('update:modelValue', 'contains')
    expect(lastUpdate().args[1].value).toEqual({ '@type': 'String', '@value': 'door' })
  })
})

describe('condition row — a new variable', () => {
  it('moves to an operator the picked variable offers, keeping the value', async () => {
    await mountRow(nodeOf('record.values.notes', 'eq', { '@type': 'String', '@value': 'x' }))
    wrapper.vm.applyReference('variable', 'trigger_1', 'record.values.items')
    await wrapper.setProps({ node: lastUpdate() })
    await flushPromises()
    await flushPromises()
    expect(lastUpdate().ref).toBe('contains')
    expect(lastUpdate().args[1].value).toEqual({ '@type': 'String', '@value': 'x' })
  })
})
