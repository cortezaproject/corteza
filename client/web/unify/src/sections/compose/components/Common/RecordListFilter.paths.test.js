import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { compose } from '@planetcrust/human-js'
import { pathColumn } from '../../lib/record-paths'

// A lookup column is filtered only with what the server resolves on a path:
// '=' and LIKE through a Record reference, '=' on a user's email or handle.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: () => {} }) }))
vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CFieldEditor: { props: ['field'], template: '<div class="editor" />' },
    CInputSelect: {
      props: ['options', 'modelValue', 'optionValue'],
      template: `<div class="select" :data-options="JSON.stringify((options || []).map(o => optionValue ? o[optionValue] : o))" />`,
    },
  },
}))

import RecordListFilter from './RecordListFilter.vue'

const accounts = new compose.Module({
  moduleID: '100',
  fields: [
    { name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true },
    { name: 'industry', kind: 'Select', label: 'Industry', canReadRecordValue: true },
    { name: 'tags', kind: 'String', isMulti: true, canReadRecordValue: true },
  ],
})

const contacts = new compose.Module({
  moduleID: '200',
  fields: [
    { name: 'title', kind: 'String', canReadRecordValue: true, isFilterable: true },
    { name: 'account', kind: 'Record', options: { moduleID: '100' }, canReadRecordValue: true },
    { name: 'owner', kind: 'User', canReadRecordValue: true },
  ],
})

const find = id => ({ 100: accounts, 200: contacts })[id]
const column = name => pathColumn(compose.resolveFieldPath(contacts, name, find), k => k)

// A select as a plain element carrying what it was handed
const SelectStub = {
  props: ['options', 'modelValue', 'optionValue'],
  template: `<div class="select" :data-options="JSON.stringify((options || []).map(o => optionValue ? o[optionValue] : o))" />`,
}

function mountFilter(filter, pathFields) {
  return mount(RecordListFilter, {
    props: {
      module: contacts,
      namespace: { namespaceID: 'N1' },
      modelValue: [{ groupCondition: 'OR', filter }],
      pathFields,
    },
    global: {
      stubs: {
        Button: true,
        Popover: { template: '<div><slot /></div>' },
        Select: SelectStub,
        Divider: true,
        Dialog: true,
        InputText: true,
        CFormGroup: true,
      },
      mocks: { $t: k => k },
    },
  })
}

// The row's [field picker, operator] selects
function rowSelects(w) {
  return w.findAll('.select').map(s => JSON.parse(s.attributes('data-options')))
}

describe('RecordListFilter on lookup columns', () => {
  const paths = ['account.name', 'account.industry', 'account.tags', 'owner.email', 'owner.name']

  it('offers only the filterable paths beside the module fields', () => {
    const w = mountFilter([{ name: 'title', operator: '=', kind: 'String' }], paths.map(column))
    const [fields] = rowSelects(w)
    expect(fields).toContain('account.name')
    expect(fields).toContain('account.industry')
    expect(fields).toContain('owner.email')
    expect(fields).not.toContain('account.tags')
    expect(fields).not.toContain('owner.name')
  })

  it.each([
    ['account.name', 'String', ['=', 'LIKE']],
    ['account.industry', 'Select', ['=']],
    ['owner.email', 'Email', ['=']],
  ])('restricts %s to %j', (name, kind, expected) => {
    const w = mountFilter([{ name, operator: '=', kind }], paths.map(column))
    const [, operators] = rowSelects(w)
    expect(operators).toEqual(expected)
  })

  it('keeps every operator on a module field', () => {
    const w = mountFilter([{ name: 'title', operator: '=', kind: 'String' }], paths.map(column))
    const [, operators] = rowSelects(w)
    expect(operators).toEqual(expect.arrayContaining(['=', '!=', 'LIKE', 'NOT LIKE', 'IS EMPTY']))
  })
})
