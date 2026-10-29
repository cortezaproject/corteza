import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { compose } from '@planetcrust/human-js'

// The dialog edits the fields it is handed; picking more, and dropping one,
// is only offered when the caller allows adding fields.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputSelect: { name: 'CInputSelect', template: '<div />' },
    CFieldEditor: { name: 'CFieldEditor', props: ['field'], template: '<div />' },
  },
}))

import CBulkRecordEditModal from './CBulkRecordEditModal.vue'

const deals = new compose.Module({
  moduleID: '100',
  namespaceID: '900',
  fields: [
    { fieldID: '501', name: 'name', kind: 'String', label: 'Name' },
    { fieldID: '502', name: 'stage', kind: 'String', label: 'Stage' },
  ],
})

function mountModal(props = {}) {
  return mount(CBulkRecordEditModal, {
    props: {
      visible: true,
      module: deals,
      namespace: { namespaceID: '900' },
      target: { recordID: ['1'] },
      selectedFields: ['stage'],
      ...props,
    },
    global: {
      stubs: {
        Dialog: { template: '<div><slot /><slot name="footer" /></div>' },
        CFormGroup: { template: '<div class="group"><slot name="actions" /><slot /></div>' },
        CInputSelect: { name: 'CInputSelect', template: '<div class="field-select" />' },
        Button: { props: ['icon'], template: '<button :data-icon="icon" />' },
        Divider: true,
      },
      mocks: { $t: k => k },
      provide: { $ComposeAPI: {}, $toast: {} },
    },
  })
}

describe('CBulkRecordEditModal allowAddField', () => {
  it('edits only the handed fields by default', () => {
    const w = mountModal()
    expect(w.findAllComponents({ name: 'CFieldEditor' })).toHaveLength(1)
    expect(w.find('.field-select').exists()).toBe(false)
    expect(w.find('[data-icon="pi pi-trash"]').exists()).toBe(false)
  })

  it('offers more fields, and dropping one, when adding is allowed', () => {
    const w = mountModal({ allowAddField: true })
    expect(w.find('.field-select').exists()).toBe(true)
    expect(w.find('[data-icon="pi pi-trash"]').exists()).toBe(true)
  })
})
