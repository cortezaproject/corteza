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
      if (layer instanceof L.Marker && Math.abs(layer.getLatLng().lng) <= 180) pins++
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

  it('keeps the count pin for exact coordinates only; a marker 5 m away joins a circle', async () => {
    const map = await mountMap({
      cluster: true,
      markers: [
        { value: SPOT, title: 'Office 1' },
        { value: SPOT, title: 'Office 2' },
        { value: [23.81034, 90.41253], title: 'Gate (~5 m)' },
      ],
    })
    map.setView(SPOT, 18, { animate: false })
    await settle()

    const view = shown(clusterGroup(map)!).map(({ count, kind }) => ({ count, kind }))
    expect(view).toEqual([{ count: 3, kind: 'circle' }])
  })

  it('merges pins that would overlap at the closest zoom of a block capped low', async () => {
    // ~100 m apart: about 3 px at zoom 12, so the two pins would cover each other.
    const north: [number, number] = [23.8112, 90.4125]
    const map = await mountMap({
      cluster: true,
      maxZoom: 12,
      markers: [
        { value: SPOT, title: 'South' },
        { value: north, title: 'North' },
      ],
    })
    map.setView(SPOT, 12, { animate: false })
    await settle()

    const group = clusterGroup(map)!
    const view = shown(group)
    expect(view.map(({ count, kind }) => ({ count, kind }))).toEqual([{ count: 2, kind: 'circle' }])

    const [circle] = view
    circle.layer.fire('mouseover', { originalEvent: new MouseEvent('mouseover') }, true)
    expect(String((circle.layer.getTooltip()?.getContent() as Node)?.textContent)).toBe(
      'field.kind.geometry.tooltip.closeTogether',
    )

    circle.layer.fire('click', { originalEvent: new MouseEvent('click') }, true)
    await flushPromises()
    expect(group._spiderfied).toBe(circle.layer)
    expect(map.getZoom()).toBe(12)
  })

  it('says a circle zooms in while the map can still zoom', async () => {
    const map = await mountMap({ cluster: true })
    const circle = shown(clusterGroup(map)!).find(s => s.kind === 'circle')!
    circle.layer.fire('mouseover', { originalEvent: new MouseEvent('mouseover') }, true)
    expect(String((circle.layer.getTooltip()?.getContent() as Node)?.textContent)).toBe(
      'field.kind.geometry.tooltip.cluster',
    )
  })

  it('colours a lone pin with no colour like the clusters it joins', async () => {
    const map = await mountMap({
      cluster: true,
      markers: [{ value: SPOT }, { value: SPOT }, { value: FAR }],
    })
    const kinds = shown(clusterGroup(map)!).map(s => ({
      kind: s.kind,
      html: s.layer.getElement()?.innerHTML || '',
    }))
    const lone = kinds.find(k => k.kind === 'pin')!
    const stack = kinds.find(k => k.kind === 'stack')!
    expect(lone.html).toContain('fill="#E56B5B"')
    expect(stack.html).toContain('fill="#E56B5B"')
  })

  it('rebuilds the clustering when the map’s max zoom changes', async () => {
    const map = await mountMap({ cluster: true, maxZoom: 18 })
    await wrapper!.setProps({ maxZoom: 12 })
    await flushPromises()

    const group = clusterGroup(map) as unknown as { _maxZoom: number }
    expect(map.getMaxZoom()).toBe(12)
    expect(group._maxZoom).toBe(12)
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

  it('keeps a fanned-out pin open when the markers are redrawn, as an auto refresh does', async () => {
    const offices = [
      { value: SPOT, title: 'Office 1' },
      { value: SPOT, title: 'Office 2' },
    ]
    const map = await mountMap({ cluster: true, markers: offices })
    const [only] = shown(clusterGroup(map)!)
    only.layer.fire('click', { originalEvent: new MouseEvent('click') }, true)
    await settle()

    await wrapper!.setProps({ markers: offices.map(m => ({ ...m })) })
    await flushPromises()

    const group = clusterGroup(map)!
    expect(group._spiderfied).not.toBeNull()
    expect(group._spiderfied!.getChildCount()).toBe(2)
  })

  it('keeps it open through a refresh that redraws markers, lines and polygons together, twice', async () => {
    const offices = [
      { value: SPOT, title: 'Office 1' },
      { value: SPOT, title: 'Office 2' },
    ]
    const map = await mountMap({ cluster: true, markers: offices, lines: [], polygons: [] })
    const [only] = shown(clusterGroup(map)!)
    only.layer.fire('click', { originalEvent: new MouseEvent('click') }, true)
    await settle()

    const refresh = () =>
      wrapper!.setProps({ markers: offices.map(m => ({ ...m })), lines: [], polygons: [] })
    await refresh()
    await refresh()
    await flushPromises()

    expect(clusterGroup(map)!._spiderfied).not.toBeNull()
  })

  it('leaves the markers closed after a redraw when none was fanned out', async () => {
    const offices = [
      { value: SPOT, title: 'Office 1' },
      { value: SPOT, title: 'Office 2' },
    ]
    const map = await mountMap({ cluster: true, markers: offices })
    await wrapper!.setProps({ markers: offices.map(m => ({ ...m })) })
    await flushPromises()
    expect(clusterGroup(map)!._spiderfied).toBeNull()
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

  /** The circle's fill and count colour, as its icon writes them. */
  function circleColors(layer: Cluster) {
    const style = layer.getElement()?.querySelector('span')?.getAttribute('style') || ''
    return {
      fill: style.match(/--c-map-cluster:([^;]+)/)?.[1],
      text: style.match(/--c-map-cluster-text:([^;]+)/)?.[1],
    }
  }

  it('draws a cluster of mixed feed colours in the neutral grey', async () => {
    const map = await mountMap({
      cluster: true,
      markers: [
        { value: SPOT, title: 'Office', color: '#E56B5B' },
        { value: NEAR, title: 'Visit', color: '#3B82F6' },
        { value: FAR, title: 'Same spot, red', color: '#E56B5B' },
        { value: FAR, title: 'Same spot, blue', color: '#3B82F6' },
      ],
    })
    const view = shown(clusterGroup(map)!)
    const circle = view.find(s => s.kind === 'circle')!
    const stack = view.find(s => s.kind === 'stack')!

    expect(circleColors(circle.layer)).toEqual({ fill: '#3f3f46', text: '#ffffff' })
    expect(stack.layer.getElement()?.innerHTML).toContain('fill="#3f3f46"')
  })

  it('takes the mixed grey and the dark count from the theme', async () => {
    const root = document.documentElement.style
    root.setProperty('--p-surface-700', '#444455')
    root.setProperty('--p-surface-900', '#101010')
    try {
      const map = await mountMap({
        cluster: true,
        markers: [
          { value: SPOT, color: '#FFD700' },
          { value: NEAR, color: '#FFD700' },
          { value: FAR, color: '#E56B5B' },
          { value: FAR, color: '#3B82F6' },
        ],
      })
      const view = shown(clusterGroup(map)!)
      expect(circleColors(view.find(s => s.kind === 'circle')!.layer).text).toBe('#101010')
      expect(view.find(s => s.kind === 'stack')!.layer.getElement()?.innerHTML).toContain(
        'fill="#444455"',
      )
    } finally {
      root.removeProperty('--p-surface-700')
      root.removeProperty('--p-surface-900')
    }
  })

  it.each([
    ['the default red', '#E56B5B', '#ffffff'],
    ['a mid blue', '#3B82F6', '#ffffff'],
    ['yellow', '#FFD700', '#18181b'],
    ['yellow as the colour picker saves it', '#FFD700FF', '#18181b'],
    ['light green, short form', '#9e9', '#18181b'],
    ['navy at 20% opacity, pale over the map', '#1E3A8A33', '#18181b'],
    ['a colour that is not hex', 'rgb(255, 215, 0)', '#ffffff'],
  ])('draws the count on %s in the readable colour', async (_, color, text) => {
    const map = await mountMap({
      cluster: true,
      markers: [
        { value: SPOT, color },
        { value: NEAR, color },
      ],
    })
    const [circle] = shown(clusterGroup(map)!)
    expect(circle.kind).toBe('circle')
    expect(circleColors(circle.layer).text).toBe(text)
  })
})
