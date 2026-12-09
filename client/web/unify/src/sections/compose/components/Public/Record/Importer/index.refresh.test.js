import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { ref } from 'vue'

// The record list behind the importer refreshes whenever an import put rows
// in, including one that ends on the error report because other rows failed.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))

const DropZone = vi.hoisted(() => ({
  name: 'CFileDropZone',
  emits: ['select'],
  template: '<div />',
}))

vi.mock('vue-router', () => ({ useRouter: () => ({ resolve: () => ({ href: '#' }) }) }))

vi.mock('@planetcrust/human-vue', () => ({
  components: {
    CFileDropZone: DropZone,
    CInputSelect: { template: '<div />' },
    CNotice: { template: '<div><slot /></div>' },
  },
  usePageStore: () => ({ set: [] }),
  useFileUpload: () => ({
    uploading: ref(false),
    uploadError: ref(null),
    uploadFileRaw: async () => ({ sessionID: '1', fields: { name: 'name' } }),
    reset: () => {},
  }),
}))

import Importer from './index.vue'

const slots = { template: '<div><slot /><slot name="footer" /></div>' }

async function importWith(progress) {
  const wrapper = mount(Importer, {
    props: {
      namespace: { namespaceID: '1', slug: 'ns' },
      module: { moduleID: '2', name: 'Item', fields: [{ name: 'name', kind: 'String' }] },
    },
    global: {
      mocks: { $t: k => k },
      provide: {
        $ComposeAPI: {
          baseURL: '',
          recordImportInitEndpoint: () => '/import',
          recordImportRun: async () => ({}),
          recordImportProgress: async () => ({
            progress: {
              startedAt: '2026-11-04T10:00:00Z',
              finishedAt: '2026-11-04T10:00:01Z',
              ...progress,
            },
          }),
        },
      },
      stubs: {
        CDialog: slots,
        CFormSection: slots,
        CFormGroup: slots,
        DataTable: slots,
        Column: slots,
        Checkbox: true,
        ProgressBar: true,
        ProgressSpinner: true,
        Button: {
          props: ['label', 'disabled'],
          emits: ['click'],
          template: '<button :disabled="disabled" @click="$emit(\'click\')">{{ label }}</button>',
        },
      },
    },
  })

  wrapper.findComponent(DropZone).vm.$emit('select', [new File(['name\na\n'], 'items.csv')])
  await flushPromises()

  const run = wrapper.findAll('button').filter(b => b.text() === 'general.label.import')
  await run[run.length - 1].trigger('click')
  await flushPromises()

  return wrapper
}

describe('record importer list refresh', () => {
  it('refreshes the list when some rows went in and others failed', async () => {
    const wrapper = await importWith({ completed: 3, failed: 2 })
    expect(wrapper.text()).toContain('block.recordList.import.report.startedAt')
    expect(wrapper.emitted('import-successful')).toHaveLength(1)
  })

  it('refreshes the list when every row went in', async () => {
    const wrapper = await importWith({ completed: 3, failed: 0 })
    expect(wrapper.emitted('import-successful')).toHaveLength(1)
  })

  it('leaves the list alone when no row went in', async () => {
    const wrapper = await importWith({ completed: 0, failed: 2 })
    expect(wrapper.text()).toContain('block.recordList.import.report.startedAt')
    expect(wrapper.emitted('import-successful')).toBeUndefined()
  })
})

describe('record importer report', () => {
  const failLog = extra => ({
    errors: { 'empty field name': 2 },
    rows: [
      { entry: 1, errors: ['empty field name'] },
      { entry: 2, errors: ['empty field name'] },
    ],
    ...extra,
  })

  it('says the download is cut short when the failed rows are', async () => {
    const wrapper = await importWith({
      completed: 0,
      failed: 2,
      failLog: failLog({ rowsTruncated: true }),
    })
    expect(wrapper.text()).toContain('block.recordList.import.report.failedRowsTruncated')
  })

  it('says nothing about the download when only the error list was capped', async () => {
    const wrapper = await importWith({
      completed: 0,
      failed: 2,
      failLog: failLog({ recordsTruncated: true, rowsTruncated: false }),
    })
    expect(wrapper.text()).toContain('block.recordList.import.report.startedAt')
    expect(wrapper.text()).not.toContain('block.recordList.import.report.failedRowsTruncated')
  })
})
