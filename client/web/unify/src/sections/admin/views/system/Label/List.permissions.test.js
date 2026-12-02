import {
  createMockSystemAPI,
  createTestPinia,
  mountWithContext,
} from '@planetcrust/human-test-utils'
import { PermissionsKey } from '@planetcrust/human-vue'
import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import List from './List.vue'

vi.mock('primevue/useconfirm', () => ({ useConfirm: () => ({ require: vi.fn() }) }))

// The resource list as a probe: it hands back the row menu it was given.
const ListStub = { name: 'CResourceList', props: ['actionItems'], template: '<div />' }

const mountList = open => {
  const api = createMockSystemAPI()
  api.labelDefinitionList = vi.fn().mockResolvedValue({ set: [], filter: {} })
  api.labelList = vi.fn().mockResolvedValue({ set: [] })
  createTestPinia({ $SystemAPI: api })
  return mountWithContext(
    List,
    { systemAPI: api, additionalProvides: { [PermissionsKey]: { open } } },
    {
      global: {
        stubs: {
          CResourceList: ListStub,
          Teleport: true,
          CViewContainer: { template: '<div><slot /></div>' },
        },
      },
    },
  )
}

const label = extra => ({
  labelDefinitionID: '5',
  name: 'Legal',
  canUpdate: true,
  canDelete: true,
  ...extra,
})

describe('Admin › Labels row menu', () => {
  it("opens a label's own permissions for whoever may grant, between Edit and Delete", async () => {
    const open = vi.fn()
    const w = mountList(open)
    await flushPromises()

    const items = w.findComponent(ListStub).props('actionItems')(label({ canGrant: true }))
    expect(items.map(i => i.icon)).toEqual(['pi pi-pencil', 'pi pi-lock', 'pi pi-trash'])
    items[1].command()
    expect(open).toHaveBeenCalledWith(
      expect.objectContaining({ resource: 'corteza::system:label-definition/5', title: 'Legal' }),
    )
  })

  it('offers no Permissions to someone who may not grant', async () => {
    const w = mountList(vi.fn())
    await flushPromises()
    const items = w.findComponent(ListStub).props('actionItems')(label({ canGrant: false }))
    expect(items.map(i => i.icon)).toEqual(['pi pi-pencil', 'pi pi-trash'])
  })
})
