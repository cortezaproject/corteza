import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import CInputKnowledgeBase from './CInputKnowledgeBase.vue'
import { PermissionsKey } from '../../composables/usePermissions'

const mountWith = (topic: Record<string, unknown>, open = vi.fn()) =>
  mount(CInputKnowledgeBase, {
    props: { modelValue: ['7'] },
    global: {
      provide: {
        $SystemAPI: {
          knowledgeBaseListCancellable: () => ({
            response: () =>
              Promise.resolve({ set: [{ knowledgeBaseID: '7', title: 'Returns', ...topic }] }),
            cancel: () => {},
          }),
          knowledgeBaseRead: vi.fn(),
        },
        $ComposeAPI: {},
        [PermissionsKey as symbol]: { open },
      },
      stubs: { CDialog: true, CInputDelete: true },
    },
  })

describe('CInputKnowledgeBase topic permissions', () => {
  it("opens a topic's own permissions for whoever may grant", async () => {
    const open = vi.fn()
    const w = mountWith({ canGrant: true }, open)
    await flushPromises()

    await w.find('[data-test-id="kb-permissions-7"]').trigger('click')
    expect(open).toHaveBeenCalledWith(
      expect.objectContaining({ resource: 'corteza::system:knowledge-base/7', title: 'Returns' }),
    )
  })

  it('offers nothing to someone who may not grant', async () => {
    const w = mountWith({ canGrant: false })
    await flushPromises()
    expect(w.find('[data-test-id="kb-permissions-7"]').exists()).toBe(false)
  })
})
