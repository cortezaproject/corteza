import { describe, it, expect, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { compose } from '@planetcrust/human-js'

vi.mock('./PageBlock.vue', () => ({
  default: { template: '<div><slot /></div>' },
}))

vi.mock('@planetcrust/human-vue', async () => ({
  components: { CMap: { name: 'CMap', props: ['center'], template: '<div />' } },
  mapGeo: await vi.importActual('@planetcrust/human-vue/src/components/map/geo'),
  useModuleStore: () => ({ getByID: () => null }),
  usePageStore: () => ({ set: [] }),
  useRecordStore: () => ({ setNavigationIDs: () => {} }),
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: {} }),
  useRouter: () => ({ push: vi.fn() }),
}))

import GeometryBlock from './GeometryBlock.vue'

function mapCenter(options) {
  const w = mount(GeometryBlock, {
    props: { block: { options }, namespace: { namespaceID: 'N1' } },
    global: {
      stubs: { ProgressSpinner: true },
      provide: { $ComposeAPI: null, $Auth: { user: {} }, $eventBus: null },
    },
  })
  return w.getComponent({ name: 'CMap' }).props('center')
}

describe('GeometryBlock center', () => {
  it('opens on the block default when none is set', async () => {
    await flushPromises()

    expect(mapCenter({})).toEqual([...compose.PageBlockGeometry.defaultCenter])
    expect(mapCenter({ center: [] })).toEqual([...compose.PageBlockGeometry.defaultCenter])
  })

  it('opens on a set center', () => {
    expect(mapCenter({ center: [46.05, 14.5] })).toEqual([46.05, 14.5])
  })
})
