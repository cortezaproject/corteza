import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { compose } from '@planetcrust/human-js'

const { push, pages, setNavigationIDs } = vi.hoisted(() => ({
  push: vi.fn(),
  pages: [],
  setNavigationIDs: vi.fn(),
}))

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
  useRecordStore: () => ({ setNavigationIDs }),
  mapGeo: { parseBounds: () => null },
  components: {
    // Stands in for the leaflet map: holds the markers it is given and lets a
    // test click one the way a viewer would.
    CMap: {
      name: 'CMap',
      props: { markers: Array, cluster: Boolean },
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

describe('GeometryBlock previous/next navigation', () => {
  const at = (recordID, title) => ({
    recordID,
    moduleID: '301',
    values: [
      { name: 'title', value: title },
      { name: 'location', value: '{"coordinates":[46,14]}' },
    ],
  })

  async function mountMap(options, records) {
    recordList.mockResolvedValueOnce({ set: records })
    const w = mount(GeometryBlock, {
      props: {
        block: {
          options: {
            feeds: [
              {
                resource: 'compose:record',
                geometryField: 'location',
                titleField: 'title',
                options: { moduleID: '301' },
              },
            ],
            ...options,
          },
        },
        namespace: { namespaceID: '201' },
      },
      global: { stubs: { ProgressSpinner: true }, provide: { $ComposeAPI: { recordList } } },
    })
    await flushPromises()
    return w.findComponent({ name: 'CMap' })
  }

  beforeEach(() => {
    setNavigationIDs.mockClear()
    recordList.mockReset()
    pages.splice(0, pages.length, { pageID: '501', moduleID: '301' })
  })

  it("steps through the map's records by title", async () => {
    const map = await mountMap({}, [at('403', 'Charlie'), at('401', 'Alpha'), at('402', 'Bravo')])
    map.vm.$emit('marker-click', { marker: map.props('markers')[0] })
    expect(setNavigationIDs).toHaveBeenCalledWith(['401', '402', '403'])
  })

  it('clears the navigation when the block switches it off', async () => {
    const map = await mountMap({ enableRecordPageNavigation: false }, [at('401', 'Alpha')])
    map.vm.$emit('marker-click', { marker: map.props('markers')[0] })
    expect(setNavigationIDs).toHaveBeenCalledWith([])
  })
})

describe('GeometryBlock clustering', () => {
  it('asks the map to cluster markers that collide', async () => {
    recordList.mockResolvedValueOnce({ set: [] })
    const w = mount(GeometryBlock, {
      props: { block: { options: { feeds: [] } }, namespace: { namespaceID: '201' } },
      global: { stubs: { ProgressSpinner: true }, provide: { $ComposeAPI: { recordList } } },
    })
    await flushPromises()
    expect(w.findComponent({ name: 'CMap' }).props('cluster')).toBe(true)
  })
})
