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
      props: { markers: Array, cluster: Boolean, polygons: Array, lines: Array },
      emits: ['marker-click'],
      template: '<div />',
    },
    CNotice: { name: 'CNotice', props: ['tone'], template: '<div class="notice"><slot /></div>' },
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

describe('GeometryBlock shapes, lines and polygons', () => {
  const at = (recordID, lat, lng) => ({
    recordID,
    moduleID: '301',
    values: [
      { name: 'title', value: `Point ${recordID}` },
      { name: 'location', value: JSON.stringify({ coordinates: [lat, lng] }) },
    ],
  })
  const records = [at('401', 23.7, 90.3), at('402', 23.8, 90.4), at('403', 23.75, 90.45)]

  async function mountMap(feed) {
    recordList.mockReset()
    recordList.mockResolvedValue({ set: records })
    const w = mount(GeometryBlock, {
      props: {
        block: {
          options: {
            feeds: [
              {
                resource: 'compose:record',
                geometryField: 'location',
                titleField: 'title',
                ...feed,
                options: { moduleID: '301', color: '#16a34a', ...(feed.options || {}) },
              },
            ],
          },
        },
        namespace: { namespaceID: '201' },
      },
      global: { stubs: { ProgressSpinner: true }, provide: { $ComposeAPI: { recordList } } },
    })
    await flushPromises()
    return w.findComponent({ name: 'CMap' })
  }

  it("draws each marker in the feed's shape", async () => {
    const map = await mountMap({ markerShape: 'star' })
    expect(map.props('markers').map(m => m.shape)).toEqual(['star', 'star', 'star'])
  })

  it('draws a line through the points in the order of its sort field, dashed when asked', async () => {
    const map = await mountMap({ shape: 'line', sortField: 'title', dashed: true })
    expect(recordList.mock.calls[0][0]).toMatchObject({ sort: 'title' })
    expect(map.props('lines')).toEqual([
      {
        latLngs: [
          [23.7, 90.3],
          [23.8, 90.4],
          [23.75, 90.45],
        ],
        color: '#16a34a',
        dashArray: '8 6',
        title: module.name || module.handle,
      },
    ])
    expect(map.props('polygons')).toEqual([])
  })

  it("labels a line with the feed's label, or the module's name when it has none", async () => {
    const labelled = await mountMap({ shape: 'line', label: 'Morning route' })
    expect(labelled.props('lines')[0].title).toBe('Morning route')
    const unlabelled = await mountMap({ shape: 'line' })
    expect(unlabelled.props('lines')[0].title).toBe(module.name || module.handle)
  })

  it('asks for no order when the points are not connected', async () => {
    await mountMap({ sortField: 'title' })
    expect(recordList.mock.calls[0][0].sort).toBeUndefined()
  })

  it('draws a polygon through the points in the order of its sort field', async () => {
    const map = await mountMap({ shape: 'polygon', sortField: 'title' })
    expect(recordList.mock.calls[0][0]).toMatchObject({ sort: 'title' })
    const [polygon] = map.props('polygons')
    expect(polygon.latLngs).toEqual([
      [23.7, 90.3],
      [23.8, 90.4],
      [23.75, 90.45],
    ])
    expect(polygon).toMatchObject({ color: '#16a34a', fillColor: '#16a34a' })
    expect(polygon.dashArray).toBeUndefined()
    expect(map.props('lines')).toEqual([])
  })

  it("draws a fill colour as it is, its alpha being the fill's opacity", async () => {
    const map = await mountMap({ shape: 'polygon', options: { fillColor: '#2563eb66' } })
    expect(map.props('polygons')[0]).toMatchObject({ fillColor: '#2563eb66', fillOpacity: 1 })
  })

  it('fills faintly with the line colour when the feed sets no fill', async () => {
    const map = await mountMap({ shape: 'polygon' })
    expect(map.props('polygons')[0]).toMatchObject({ fillColor: '#16a34a', fillOpacity: 0.2 })
  })

  it('draws no polygon for a block saved with the old polygon switch', async () => {
    const map = await mountMap({ displayPolygon: true })
    expect(map.props('polygons')).toEqual([])
  })

  it('draws no line or polygon when the points are not connected', async () => {
    const map = await mountMap({})
    expect(map.props('lines')).toEqual([])
    expect(map.props('polygons')).toEqual([])
    expect(map.props('markers')).toHaveLength(3)
  })
})

describe('GeometryBlock feeds that fail to load', () => {
  const feed = (moduleID, geometryField = 'location') => ({
    resource: 'compose:record',
    geometryField,
    titleField: 'title',
    options: { moduleID, color: '#16a34a', prefilter: 'name ===' },
  })

  it('names each feed that could not load and gives the reason, and still draws the others', async () => {
    recordList.mockReset()
    recordList
      .mockRejectedValueOnce(
        new Error("malformed expression, unexpected operator '===' at last node"),
      )
      .mockResolvedValueOnce({
        set: [
          { recordID: '401', values: [{ name: 'location', value: '{"coordinates":[46,14]}' }] },
        ],
      })
    const w = mount(GeometryBlock, {
      props: {
        block: {
          options: { feeds: [feed('301'), { ...feed('301'), options: { moduleID: '301' } }] },
        },
        namespace: { namespaceID: '201' },
      },
      global: {
        stubs: { ProgressSpinner: true },
        provide: { $ComposeAPI: { recordList } },
        mocks: { $t: (k, p) => `${k} ${JSON.stringify(p || {})}` },
      },
    })
    await flushPromises()

    const notices = w.findAll('[data-test-id="geometry-feed-error"]')
    expect(notices).toHaveLength(1)
    const [title, detail] = notices[0].findAll('span').map(s => s.text())
    expect(title).toContain('block.geometry.feedLoadError')
    expect(detail).toContain('block.geometry.feedPrefilterError')
    expect(detail).toContain('"prefilter":"name ==="')
    expect(notices[0].text()).toContain(module.name || module.handle || '')
    expect(notices[0].text()).toContain("unexpected operator '==='")
    expect(w.findComponent({ name: 'CMap' }).props('markers')).toHaveLength(1)
  })

  it("names a missing order field and still draws the feed, in the records' order", async () => {
    recordList.mockReset()
    recordList
      .mockRejectedValueOnce(new Error('unknown attribute "no_such_field"'))
      .mockResolvedValueOnce({
        set: [
          { recordID: '401', values: [{ name: 'location', value: '{"coordinates":[46,14]}' }] },
        ],
      })
    const w = mount(GeometryBlock, {
      props: {
        block: {
          options: {
            feeds: [
              {
                ...feed('301'),
                shape: 'line',
                sortField: 'no_such_field',
                options: { moduleID: '301' },
              },
            ],
          },
        },
        namespace: { namespaceID: '201' },
      },
      global: {
        provide: { $ComposeAPI: { recordList } },
        mocks: { $t: (k, p) => `${k} ${JSON.stringify(p || {})}` },
      },
    })
    await flushPromises()
    const notices = w.findAll('[data-test-id="geometry-feed-error"]')
    expect(notices).toHaveLength(1)
    const [title, detail] = notices[0].findAll('span').map(s => s.text())
    expect(title).toContain('block.geometry.feedSortMissing ')
    expect(detail).toContain('block.geometry.feedSortMissingDetail')
    expect(detail).toContain('"field":"no_such_field"')
    expect(recordList.mock.calls[1][0].sort).toBeUndefined()
    expect(w.findComponent({ name: 'CMap' }).props('markers')).toHaveLength(1)
  })

  it('gives the server reason when a feed with no prefilter fails', async () => {
    recordList.mockReset()
    recordList.mockRejectedValueOnce(new Error('module not found'))
    const w = mount(GeometryBlock, {
      props: {
        block: { options: { feeds: [{ ...feed('301'), options: { moduleID: '301' } }] } },
        namespace: { namespaceID: '201' },
      },
      global: {
        provide: { $ComposeAPI: { recordList } },
        mocks: { $t: (k, p) => `${k} ${JSON.stringify(p || {})}` },
      },
    })
    await flushPromises()
    const text = w.find('[data-test-id="geometry-feed-error"]').text()
    const [title, detail] = w
      .findAll('[data-test-id="geometry-feed-error"] span')
      .map(s => s.text())
    expect(title).toContain('block.geometry.feedLoadError')
    expect(detail).toBe('module not found')
  })

  it('shows no notice when every feed loads', async () => {
    recordList.mockReset()
    recordList.mockResolvedValue({ set: [] })
    const w = mount(GeometryBlock, {
      props: { block: { options: { feeds: [feed('301')] } }, namespace: { namespaceID: '201' } },
      global: { provide: { $ComposeAPI: { recordList } }, mocks: { $t: k => k } },
    })
    await flushPromises()
    expect(w.find('[data-test-id="geometry-feed-error"]').exists()).toBe(false)
  })
})

describe('GeometryBlock location values', () => {
  async function drawn(values) {
    recordList.mockReset()
    recordList.mockResolvedValue({
      set: values.map((value, i) => ({
        recordID: String(500 + i),
        values: [{ name: 'location', value }],
      })),
    })
    const w = mount(GeometryBlock, {
      props: {
        block: {
          options: {
            feeds: [
              {
                resource: 'compose:record',
                geometryField: 'location',
                options: { moduleID: '301', color: '#16a34a' },
              },
            ],
          },
        },
        namespace: { namespaceID: '201' },
      },
      global: { provide: { $ComposeAPI: { recordList } }, mocks: { $t: k => k } },
    })
    await flushPromises()
    return w
      .findComponent({ name: 'CMap' })
      .props('markers')
      .map(m => m.value)
  }

  it('reads numbers written as text and ignores a third, altitude value', async () => {
    expect(
      await drawn([
        '{"coordinates":["23.8","90.4"]}',
        '{"coordinates":[23.8,90.4,5]}',
        '{"coordinates":[23.81,90.41]}',
      ]),
    ).toEqual([
      [23.8, 90.4],
      [23.8, 90.4],
      [23.81, 90.41],
    ])
  })

  it('marks markers clickable only when their module has a record page', async () => {
    const markersWith = async list => {
      pages.splice(0, pages.length, ...list)
      recordList.mockReset()
      recordList.mockResolvedValue({
        set: [
          { recordID: '401', values: [{ name: 'location', value: '{"coordinates":[46,14]}' }] },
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
            },
          },
          namespace: { namespaceID: '201' },
        },
        global: { provide: { $ComposeAPI: { recordList } }, mocks: { $t: k => k } },
      })
      await flushPromises()
      return w.findComponent({ name: 'CMap' }).props('markers')[0].clickable
    }
    expect(await markersWith([{ pageID: '501', moduleID: '301' }])).toBe(true)
    expect(await markersWith([{ pageID: '502', moduleID: '999' }])).toBe(false)
    pages.splice(0, pages.length)
  })

  it('still skips values that are not coordinates', async () => {
    expect(
      await drawn([
        'not-a-geometry',
        '{"coordinates":["north","east"]}',
        '{"coordinates":[1]}',
        '',
      ]),
    ).toEqual([])
  })
})
