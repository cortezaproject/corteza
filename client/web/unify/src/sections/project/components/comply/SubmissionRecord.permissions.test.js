import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { useRBACStore } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import SubmissionRecord from './SubmissionRecord.vue'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

const HeaderStub = { name: 'PanelHeader', template: '<div><slot name="grant" /></div>' }
const LockStub = { name: 'CPermissionsButton', props: ['resource', 'title'], template: '<i />' }

let api
let mayGrant
const mountRecord = () =>
  mountWithContext(
    SubmissionRecord,
    { systemAPI: api },
    {
      props: {
        project: { projectID: '11' },
        submissionId: '77',
        obligations: [{ key: 'ropa', name: 'Records of processing' }],
        systemName: () => '',
        versionName: () => '',
        regime: { key: 'gdpr' },
      },
      global: {
        stubs: {
          PanelHeader: HeaderStub,
          PanelBody: true,
          SubmissionReport: true,
          SubmissionDetails: true,
          SubmissionProgress: true,
          SourceDrawer: true,
          CPermissionsButton: LockStub,
        },
        directives: { tooltip: {} },
      },
    },
  )

beforeEach(() => {
  api = createMockSystemAPI()
  api.projectSubmissionRead = vi.fn().mockResolvedValue({
    submissionID: '77',
    obligation: 'ropa',
    status: 'auto',
    canDelete: true,
  })
  createTestPinia({ $SystemAPI: api })
  mayGrant = true
  vi.spyOn(useRBACStore(), 'can').mockImplementation(
    (r, op) => r === 'system/' && op === 'grant' && mayGrant,
  )
})

describe("SubmissionRecord's own permissions", () => {
  it("sets the submission's permissions for whoever may grant", async () => {
    const w = mountRecord()
    await flushPromises()
    expect(w.findComponent(LockStub).props()).toMatchObject({
      resource: 'corteza::system:project-submission/77',
      title: 'Records of processing',
    })
  })

  it('offers it to nobody who may not grant', async () => {
    mayGrant = false
    const w = mountRecord()
    await flushPromises()
    expect(w.findComponent(LockStub).exists()).toBe(false)
  })
})
