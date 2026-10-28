import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'

const uploadError = ref('')
const uploadFileRaw = vi.fn()

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CInputColorPicker: { name: 'CInputColorPicker', template: '<div />' },
    CSegmented: { name: 'CSegmented', template: '<div />' },
    CFileDropZone: {
      name: 'CFileDropZone',
      props: ['disabled', 'error'],
      emits: ['select'],
      template: '<div />',
    },
  },
  useFileUpload: () => ({ uploading: ref(false), uploadError, uploadFileRaw }),
}))

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

import FileConfigurator from './FileConfigurator.vue'

const stub = name => ({ name, template: '<div><slot /></div>' })

function mountConfigurator(page, options = {}) {
  uploadError.value = ''
  return mount(FileConfigurator, {
    props: { namespace: { namespaceID: 'N1' }, page },
    global: {
      provide: { blockDraft: ref({ options }), $ComposeAPI: {} },
      mocks: { $t: k => k },
      stubs: {
        CFormSection: stub('CFormSection'),
        CFormGroup: stub('CFormGroup'),
        Checkbox: true,
        InputText: true,
        Button: true,
      },
    },
  })
}

const dropZone = w => w.findComponent({ name: 'CFileDropZone' })

describe('FileConfigurator upload', () => {
  it('says the page has to be saved before files can be uploaded to it', async () => {
    const w = mountConfigurator({ pageID: '0' })

    expect(dropZone(w).props('disabled')).toBe(true)
    expect(w.get('[data-test-id="file-upload-unsaved"]').text()).toBe(
      'block.file.uploadUnsavedPage',
    )

    await dropZone(w).vm.$emit('select', [new File(['x'], 'a.txt')])
    expect(uploadError.value).toBe('block.file.uploadUnsavedPage')
    expect(uploadFileRaw).not.toHaveBeenCalled()
  })

  it('takes files on a saved page', () => {
    const w = mountConfigurator({ pageID: 'P1' })

    expect(dropZone(w).props('disabled')).toBe(false)
    expect(w.find('[data-test-id="file-upload-unsaved"]').exists()).toBe(false)
  })
})
