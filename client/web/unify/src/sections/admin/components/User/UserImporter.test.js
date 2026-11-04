import { createMockSystemAPI, mountWithContext } from '@planetcrust/human-test-utils'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

const upload = vi.hoisted(() => ({ raw: vi.fn() }))
vi.mock('@planetcrust/human-vue', async importOriginal => ({
  ...(await importOriginal()),
  useFileUpload: () => ({
    uploading: ref(false),
    uploadError: ref(''),
    uploadFileRaw: upload.raw,
    reset: vi.fn(),
  }),
}))

const { default: UserImporter } = await import('./UserImporter.vue')

const toast = { toastSuccess: vi.fn(), toastErrorHandler: () => () => {} }

const mountImporter = api =>
  mountWithContext(
    UserImporter,
    { systemAPI: api, additionalProvides: { $toast: toast } },
    {
      global: {
        stubs: {
          CDialog: {
            props: ['visible'],
            template: '<div v-if="visible" data-test-id="dialog"><slot /></div>',
          },
          CFileDropZone: {
            emits: ['select'],
            template:
              '<button data-test-id="drop" @click="$emit(\'select\', [{ name: \'u.zip\' }])" />',
          },
        },
      },
    },
  )

describe('UserImporter', () => {
  let api

  beforeEach(() => {
    upload.raw.mockReset()
    toast.toastSuccess.mockReset()
    api = createMockSystemAPI()
    api.baseURL = 'http://api.test/system'
    api.userImportEndpoint = () => '/users/import'
    api.accessTokenFn = () => 'tok'
  })

  it('uploads the dropped zip to the import endpoint, then closes and reports it', async () => {
    upload.raw.mockResolvedValue({})
    const w = mountImporter(api)

    await w.find('[data-test-id="user-import"]').trigger('click')
    await w.find('[data-test-id="drop"]').trigger('click')
    await flushPromises()

    expect(upload.raw).toHaveBeenCalledWith(
      { name: 'u.zip' },
      { url: 'http://api.test/system/users/import', token: 'tok' },
    )
    expect(toast.toastSuccess).toHaveBeenCalled()
    expect(w.emitted('imported')).toHaveLength(1)
    expect(w.find('[data-test-id="dialog"]').exists()).toBe(false)
  })

  it('keeps the dialog open and reports nothing when the upload fails', async () => {
    upload.raw.mockRejectedValue(new Error('file type not allowed'))
    const w = mountImporter(api)

    await w.find('[data-test-id="user-import"]').trigger('click')
    await w.find('[data-test-id="drop"]').trigger('click')
    await flushPromises()

    expect(w.emitted('imported')).toBeUndefined()
    expect(toast.toastSuccess).not.toHaveBeenCalled()
    expect(w.find('[data-test-id="dialog"]').exists()).toBe(true)
  })
})
