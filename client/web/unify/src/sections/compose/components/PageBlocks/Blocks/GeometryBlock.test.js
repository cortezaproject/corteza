import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { compose } from '@planetcrust/human-js'

const { push, pages } = vi.hoisted(() => ({ push: vi.fn(), pages: [] }))

const module = new compose.Module({
  moduleID: '301',
  namespaceID: '201',
  fields: [
    { name: 'title', kind: 'String' },
    { name: 'location', kind: 'Geometry' },
  ],
})

vi.mock('@planetcrust/human-vue', () => ({
  useModuleStore: () => ({ getByID: () => module, findByID: vi.fn() }),
  usePageStore: () => ({ set: pages }),
  mapGeo: { parseBounds: () => null },
  components: {
    // Stands in for the leaflet map: holds the markers it is given and lets a
    // test click one the way a viewer would.
    CMap: {
      name: 'CMap',
      props: ['markers'],
      emits: ['marker-click'],
      template: '<div />',
    },
  },
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push, resolve: () => ({ href: '' }) }),
  useRoute: () => ({ query: {}, params: {} }),
}))

vi.mock('./PageBlock.vue', () => ({ default: { template: '<div><slot /></div>' } }))

import GeometryBlock from './GeometryBlock.vue'

const recordList = vi.fn()

async function clickMarker(options, record) {
  recordList.mockResolvedValueOnce({
    set: [
      {
        recordID: '401',
        moduleID: '301',
        values: [{ name: 'location', value: '{"coordinates":[46,14]}' }],
        ...record,
      },
    ],
  })

  const w = mount(GeometryBlock, {
    props: {
      block: {
        options: {
          feeds: [
            {
              resource: 'compose:record',
              geometryField: 'location',
              options: { moduleID: '301' },
            },
          ],
          ...options,
        },
      },
      namespace: { namespaceID: '201' },
    },
    global: {
      stubs: { ProgressSpinner: true },
      provide: { $ComposeAPI: { recordList } },
    },
  })
  await flushPromises()

  const map = w.findComponent({ name: 'CMap' })
  const [marker] = map.props('markers')
  map.vm.$emit('marker-click', { marker })
}

describe('GeometryBlock opening a record from its marker', () => {
  beforeEach(() => {
    push.mockClear()
    recordList.mockReset()
    pages.splice(0, pages.length, { pageID: '501', moduleID: '301' })
  })

  it('opens the record in view mode by default', async () => {
    await clickMarker({}, { canUpdateRecord: true })
    expect(push).toHaveBeenCalledWith({
      name: 'page.record',
      params: { pageID: '501', recordID: '401' },
    })
  })

  it('opens the record in edit mode when the block asks for it', async () => {
    await clickMarker({ openRecordInEditMode: true }, { canUpdateRecord: true })
    expect(push).toHaveBeenCalledWith({
      name: 'page.record',
      params: { pageID: '501', recordID: '401' },
      query: { edit: '1' },
    })
  })

  it('opens in view mode a record the user may not update', async () => {
    await clickMarker({ openRecordInEditMode: true }, { canUpdateRecord: false })
    expect(push.mock.calls[0][0].query).toBeUndefined()
  })

  it('marks the modal for editing', async () => {
    await clickMarker(
      { openRecordInEditMode: true, displayOption: 'modal' },
      { canUpdateRecord: true },
    )
    expect(push.mock.calls[0][0].query).toEqual({ recordPageID: '501', recordID: '401', edit: '1' })
  })
})
