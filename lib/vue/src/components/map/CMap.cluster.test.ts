import { describe, it, expect, afterEach, beforeAll, afterAll } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import L, { type Map as LeafletMap } from 'leaflet'
import CMap from './CMap.vue'

// Three records on one spot, one ~15 m away, one ~6 km away across the city.
const SPOT: [number, number] = [23.8103, 90.4125]
const NEAR: [number, number] = [23.8104, 90.4126]
const FAR: [number, number] = [23.8223, 90.3654]

const markers = [
  { value: SPOT, title: 'Office 1', color: '#E56B5B' },
  { value: SPOT, title: 'Office 2', color: '#E56B5B' },
  { value: SPOT, title: 'Office 3', color: '#E56B5B' },
  { value: NEAR, title: 'Annex', color: '#E56B5B' },
  { value: FAR, title: 'Mirpur', color: '#E56B5B' },
]

type Cluster = L.Marker & {
  getChildCount(): number
  spiderfy(): void
  zoomToBounds(): void
}
type ClusterGroup = L.FeatureGroup & {
  _spiderfied: Cluster | null
  _featureGroup: L.FeatureGroup
}

let wrapper: VueWrapper | null = null

async function mountMap(props: Record<string, unknown>) {
  wrapper = mount(CMap, {
    props: { center: SPOT, zoom: 12, maxZoom: 18, markers, ...props },
    attachTo: document.body,
  })
  const map = wrapper.emitted('ready')?.[0]?.[0] as LeafletMap
  await flushPromises()
  return map
}

function clusterGroup(map: LeafletMap): ClusterGroup | null {
  let found: ClusterGroup | null = null
  map.eachLayer(layer => {
    if ((layer as unknown as { _featureGroup?: unknown })._featureGroup) {
      found = layer as unknown as ClusterGroup
    }
  })
  return found
}

/** What the map shows: each top-level pin or cluster, with its count and kind. */
function shown(group: ClusterGroup) {
  return group._featureGroup.getLayers().map(layer => {
    const l = layer as Cluster
    const className = l.getElement()?.className || ''
    return {
      count: typeof l.getChildCount === 'function' ? l.getChildCount() : 1,
      kind: className.includes('c-map-cluster')
        ? 'circle'
        : className.includes('c-map-stack')
          ? 'stack'
          : 'pin',
      layer: l,
    }
  })
}

// The cluster group draws only what falls inside the viewport, and jsdom lays
// nothing out, so the map's container is given a size here.
const sizes = { clientWidth: 800, clientHeight: 600 }
const original = Object.fromEntries(
  Object.keys(sizes).map(k => [k, Object.getOwnPropertyDescriptor(HTMLElement.prototype, k)]),
)

beforeAll(() => {
  for (const [k, v] of Object.entries(sizes)) {
    Object.defineProperty(HTMLElement.prototype, k, { configurable: true, get: () => v })
  }
})

afterAll(() => {
  for (const [k, d] of Object.entries(original)) {
    if (d) Object.defineProperty(HTMLElement.prototype, k, d)
  }
})

/** Lets the cluster group finish the animation that swaps clusters on zoom. */
async function settle() {
  await new Promise(resolve => setTimeout(resolve, 400))
  await flushPromises()
}

afterEach(() => {
  wrapper?.unmount()
  wrapper = null
})

describe('CMap clustering', () => {
  it('draws every marker on its own when clustering is off', async () => {
    const map = await mountMap({})
    expect(clusterGroup(map)).toBeNull()

    let pins = 0
    map.eachLayer(layer => {
      if (layer instanceof L.Marker) pins++
    })
    expect(pins).toBe(markers.length)
  })

  it('merges markers that would collide into a circle with their count', async () => {
    const map = await mountMap({ cluster: true })
    const group = clusterGroup(map)!
    expect(group).toBeTruthy()

    const view = shown(group).map(({ count, kind }) => ({ count, kind }))
    expect(view).toEqual(
      expect.arrayContaining([
        { count: 4, kind: 'circle' },
        { count: 1, kind: 'pin' },
      ]),
    )
    expect(view).toHaveLength(2)
  })

  it('splits a circle as the map zooms in, keeping only one exact spot together', async () => {
    const map = await mountMap({ cluster: true })
    map.setView(SPOT, 18, { animate: false })
    await settle()

    const view = shown(clusterGroup(map)!).map(({ count, kind }) => ({ count, kind }))
    expect(view).toEqual(
      expect.arrayContaining([
        { count: 3, kind: 'stack' },
        { count: 1, kind: 'pin' },
      ]),
    )
    expect(view).toHaveLength(2)
  })

  it('shows records on one exact spot as a pin with their count at any zoom', async () => {
    const map = await mountMap({
      cluster: true,
      markers: [
        { value: SPOT, title: 'Office 1' },
        { value: SPOT, title: 'Office 2' },
      ],
    })
    const [only] = shown(clusterGroup(map)!)
    expect(only.kind).toBe('stack')
    expect(only.count).toBe(2)
    expect(only.layer.getElement()?.innerHTML).toContain('>2</text>')
  })

  it('counts a marker within 10 m as the same spot, and one 15 m away as its own', async () => {
    const map = await mountMap({
      cluster: true,
      markers: [
        ...markers,
        { value: [23.81034, 90.41253], title: 'Gate (~5 m)', color: '#E56B5B' },
      ],
    })
    map.setView(SPOT, 18, { animate: false })
    await settle()

    const view = shown(clusterGroup(map)!).map(({ count, kind }) => ({ count, kind }))
    expect(view).toEqual(
      expect.arrayContaining([
        { count: 4, kind: 'stack' },
        { count: 1, kind: 'pin' },
      ]),
    )
    expect(view).toHaveLength(2)
  })

  it('fans out a same-spot pin when it is clicked, without zooming', async () => {
    const map = await mountMap({
      cluster: true,
      markers: [
        { value: SPOT, title: 'Office 1' },
        { value: SPOT, title: 'Office 2' },
      ],
    })
    const group = clusterGroup(map)!
    const [only] = shown(group)
    const zoom = map.getZoom()

    only.layer.fire('click', { originalEvent: new MouseEvent('click') }, true)
    await flushPromises()

    expect(group._spiderfied).toBe(only.layer)
    expect(map.getZoom()).toBe(zoom)
  })

  it('zooms into a circle when it is clicked', async () => {
    const map = await mountMap({ cluster: true })
    const group = clusterGroup(map)!
    const circle = shown(group).find(s => s.kind === 'circle')!
    let zoomed = 0
    circle.layer.zoomToBounds = () => {
      zoomed++
    }

    circle.layer.fire('click', { originalEvent: new MouseEvent('click') }, true)
    await flushPromises()

    expect(zoomed).toBe(1)
    expect(group._spiderfied).toBeNull()
  })
})
