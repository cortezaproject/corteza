import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { compose } from '@planetcrust/human-js'

// Each row of a group carries the word that joins it to the one above, down a
// left column: "Where" for the first, then the or/and the query uses.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: () => {} }) }))
vi.mock('@planetcrust/human-vue', () => ({
  components: { CFieldEditor: { props: ['field'], template: '<div class="editor" />' } },
}))

import RecordListFilter from './RecordListFilter.vue'

const orders = new compose.Module({
  moduleID: '300',
  fields: [
    {
      name: 'status',
      kind: 'Select',
      label: 'Status',
      canReadRecordValue: true,
      isFilterable: true,
    },
    { name: 'title', kind: 'String', label: 'Title', canReadRecordValue: true, isFilterable: true },
  ],
})

const row = (name, operator, value) => ({
  name,
  operator,
  value,
  kind: name === 'status' ? 'Select' : 'String',
})

function mountFilter(groups) {
  return mount(RecordListFilter, {
    props: { module: orders, namespace: { namespaceID: 'N1' }, modelValue: groups },
    global: {
      stubs: {
        Button: { props: ['label'], template: '<button class="btn">{{ label }}</button>' },
        Popover: { template: '<div><slot /></div>' },
        Select: true,
        SelectButton: {
          props: ['modelValue'],
          template: '<div class="join">{{ modelValue }}</div>',
        },
        Divider: true,
        Dialog: true,
        InputText: true,
        CFormGroup: true,
      },
      mocks: { $t: k => k },
    },
  })
}

const words = w =>
  w
    .findAll('.filter-connector')
    .map(s => s.text().replace('block.recordList.filter.conditions.', ''))

describe('RecordListFilter layout', () => {
  it('labels the first row Where and joins the rest as the query does', () => {
    const w = mountFilter([
      {
        groupCondition: 'OR',
        filter: [row('status', '=', 'open'), row('title', 'LIKE', 'x'), row('status', '=', 'done')],
      },
    ])
    expect(words(w)).toEqual(['where', 'or', 'and'])
  })

  it('starts every group with Where and joins groups with their own condition', () => {
    const w = mountFilter([
      {
        groupCondition: 'OR',
        filter: [row('status', '!=', 'failed'), row('status', '!=', 'cancelled')],
      },
      { groupCondition: 'AND', filter: [row('title', 'LIKE', 'x')] },
    ])
    expect(words(w)).toEqual(['where', 'and', 'where'])
    expect(w.findAll('.join').map(j => j.text())).toEqual(['AND'])
  })

  it('names what each add button adds', () => {
    const w = mountFilter([{ groupCondition: 'OR', filter: [row('status', '=', 'open')] }])
    const labels = w.findAll('.btn').map(b => b.text())
    expect(labels).toContain('block.recordList.filter.addCondition')
    expect(labels).toContain('block.recordList.filter.addGroup')
  })
})
