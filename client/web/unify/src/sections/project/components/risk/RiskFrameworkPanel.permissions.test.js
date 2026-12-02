import { createTestPinia, mountWithContext } from '@planetcrust/human-test-utils'
import { useRBACStore } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import RiskFrameworkPanel from './RiskFrameworkPanel.vue'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

// The header as a probe: it draws only what the pane puts in its grant slot.
const HeaderStub = { name: 'PanelHeader', template: '<div><slot name="grant" /></div>' }
const LockStub = { name: 'CPermissionsButton', props: ['resource', 'title'], template: '<i />' }

let mayGrant
const mountPanel = framework =>
  mountWithContext(
    RiskFrameworkPanel,
    {},
    {
      props: { framework, editable: true, write: vi.fn() },
      global: {
        stubs: { PanelHeader: HeaderStub, PanelBody: true, CPermissionsButton: LockStub },
        directives: { tooltip: {} },
      },
    },
  )

beforeEach(() => {
  createTestPinia({})
  mayGrant = true
  vi.spyOn(useRBACStore(), 'can').mockImplementation(
    (r, op) => r === 'system/' && op === 'grant' && mayGrant,
  )
})

describe("RiskFrameworkPanel's own permissions", () => {
  it("sets a saved framework's permissions for whoever may grant", async () => {
    const w = mountPanel({ id: '42', name: 'Hiring fairness' })
    await flushPromises()
    expect(w.findComponent(LockStub).props()).toMatchObject({
      resource: 'corteza::system:project-risk-framework/42',
      title: 'Hiring fairness',
    })
  })

  it('offers it to nobody who may not grant, nor on a framework not yet saved', async () => {
    mayGrant = false
    expect(mountPanel({ id: '42', name: 'Hiring fairness' }).findComponent(LockStub).exists()).toBe(
      false,
    )
    mayGrant = true
    expect(mountPanel(null).findComponent(LockStub).exists()).toBe(false)
  })
})
