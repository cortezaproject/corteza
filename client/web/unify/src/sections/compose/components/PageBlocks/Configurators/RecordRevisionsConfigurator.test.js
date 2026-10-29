import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import { compose } from '@planetcrust/human-js'

// The displayed fields can name the record's system fields too, as Corteza's
// field picker offered them.

const MODULE = {
  moduleID: '100001',
  fields: [{ name: 'title', label: 'Title', kind: 'String' }],
  systemFields: () => [
    { name: 'ownedBy', label: 'Owned by', kind: 'User' },
    { name: 'updatedAt', label: 'Updated at', kind: 'DateTime' },
  ],
}

vi.mock('@planetcrust/human-vue', () => ({
  components: { CInputSelect: { name: 'CInputSelect', template: '<div />' } },
  useModuleStore: () => ({ getByID: id => (id === '100001' ? MODULE : undefined) }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import RecordRevisionsConfigurator from './RecordRevisionsConfigurator.vue'

function mountConfigurator(options = {}) {
  const blockDraft = ref(compose.PageBlockMaker({ kind: 'RecordRevisions', options }))
  return mount(RecordRevisionsConfigurator, {
    props: { namespace: { namespaceID: 'N1' }, page: { pageID: 'P1', moduleID: '100001' } },
    global: {
      provide: { blockDraft },
      mocks: { $t: k => k },
      stubs: {
        CFormSection: { template: '<div><slot /></div>' },
        CFormGroup: { template: '<div><slot /></div>' },
        Checkbox: true,
        CInputSelect: true,
        CFieldPicker: {
          name: 'CFieldPicker',
          props: ['allFields', 'modelValue'],
          template: '<div />',
        },
      },
    },
  })
}

describe('record revisions configurator', () => {
  it('offers system fields beside the module fields', () => {
    const w = mountConfigurator()
    const fields = w.findComponent({ name: 'CFieldPicker' }).props('allFields')

    expect(fields.map(f => f.name)).toEqual(['title', 'ownedBy', 'updatedAt'])
    expect(fields.find(f => f.name === 'ownedBy')).toMatchObject({
      isSystem: true,
      label: 'field.system.ownedBy',
    })
  })
})
