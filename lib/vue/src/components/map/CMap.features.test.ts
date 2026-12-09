import { describe, it, expect, afterEach, beforeAll, afterAll, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import L, { type Map as LeafletMap } from 'leaflet'
import CMap from './CMap.vue'

const DHAKA: [number, number] = [23.8103, 90.4125]

let wrapper: VueWrapper | null = null

// Leaflet sizes the map from its container, which jsdom never lays out.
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

const realGeolocation = Object.getOwnPropertyDescriptor(navigator, 'geolocation')
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  if (realGeolocation) Object.defineProperty(navigator, 'geolocation', realGeolocation)
  else delete (navigator as unknown as { geolocation?: unknown }).geolocation
  vi.useRealTimers()
})

async function mountMap(props: Record<string, unknown> = {}) {
  wrapper = mount(CMap, { props: { center: DHAKA, zoom: 12, ...props }, attachTo: document.body })
  const map = wrapper.emitted('ready')?.[0]?.[0] as LeafletMap
  await flushPromises()
  return map
}

/** Stand-in for the browser's geolocation: answers with `outcome` when asked. */
function fakeGeolocation(outcome: { coords?: object; error?: { code: number } } | null) {
  const getCurrentPosition = vi.fn((ok: (p: object) => void, fail: (e: object) => void) => {
    if (!outcome) return
    if (outcome.coords) ok({ coords: outcome.coords })
    else fail(outcome.error!)
  })
  Object.defineProperty(navigator, 'geolocation', {
    configurable: true,
    value: { getCurrentPosition },
  })
  return getCurrentPosition
}

const locate = async () => {
  await wrapper!.find('.c-map-locate').trigger('click')
  await flushPromises()
}

const message = () => wrapper!.find('.c-map-location-message')

describe('CMap: show my position', () => {
  it('draws a blue dot with an accuracy circle where the viewer is, and reports it', async () => {
    const map = await mountMap()
    const ask = fakeGeolocation({ coords: { latitude: 23.79, longitude: 90.4, accuracy: 50 } })
    await locate()

    expect(ask).toHaveBeenCalledTimes(1)
    const dots: L.Marker[] = []
    const circles: L.Circle[] = []
    map.eachLayer(l => {
      if (l instanceof L.Marker && (l.options.icon as L.DivIcon)?.options.className === 'c-map-you')
        dots.push(l)
      if (l instanceof L.Circle) circles.push(l)
    })
    expect(dots).toHaveLength(1)
    expect(dots[0].getLatLng()).toMatchObject({ lat: 23.79, lng: 90.4 })
    expect(circles).toHaveLength(1)
    expect(circles[0].getRadius()).toBe(50)
    expect(wrapper!.emitted('location-found')?.[0]?.[0]).toEqual({
      latlng: { lat: 23.79, lng: 90.4 },
    })
    expect(wrapper!.find('.c-map-locate').classes()).toContain('c-map-locate-active')
    expect(message().exists()).toBe(false)
  })

  it('stays inside a locked area and says the viewer is outside it', async () => {
    const map = await mountMap({
      maxBounds: [
        [23.69, 90.33],
        [23.9, 90.5],
      ],
    })
    const flyTo = vi.spyOn(map, 'flyTo')
    fakeGeolocation({ coords: { latitude: 22.35, longitude: 91.78, accuracy: 30 } })
    await locate()

    expect(flyTo).not.toHaveBeenCalled()
    expect(message().text()).toBe('field.kind.geometry.location.outsideArea')
  })

  it('flies to a position inside a locked area as usual', async () => {
    const map = await mountMap({
      maxBounds: [
        [23.69, 90.33],
        [23.9, 90.5],
      ],
    })
    const flyTo = vi.spyOn(map, 'flyTo')
    fakeGeolocation({ coords: { latitude: 23.79, longitude: 90.4, accuracy: 30 } })
    await locate()

    expect(flyTo).toHaveBeenCalledTimes(1)
    expect(message().exists()).toBe(false)
  })

  it('keeps one dot when asked again, at the new position', async () => {
    const map = await mountMap()
    fakeGeolocation({ coords: { latitude: 23.79, longitude: 90.4, accuracy: 20 } })
    await locate()
    fakeGeolocation({ coords: { latitude: 23.81, longitude: 90.41, accuracy: 20 } })
    await locate()

    const dots: L.Marker[] = []
    map.eachLayer(l => {
      if (l instanceof L.Marker && (l.options.icon as L.DivIcon)?.options.className === 'c-map-you')
        dots.push(l)
    })
    expect(dots).toHaveLength(1)
    expect(dots[0].getLatLng()).toMatchObject({ lat: 23.81, lng: 90.41 })
  })

  it('keeps the dot when the markers are redrawn', async () => {
    const map = await mountMap({ markers: [{ value: DHAKA }] })
    fakeGeolocation({ coords: { latitude: 23.79, longitude: 90.4, accuracy: 20 } })
    await locate()
    await wrapper!.setProps({ markers: [{ value: DHAKA }, { value: [23.7, 90.3] }] })
    await flushPromises()

    let dots = 0
    map.eachLayer(l => {
      if (l instanceof L.Marker && (l.options.icon as L.DivIcon)?.options.className === 'c-map-you')
        dots++
    })
    expect(dots).toBe(1)
  })

  it.each([
    [{ error: { code: 1 } }, 'field.kind.geometry.location.denied'],
    [{ error: { code: 2 } }, 'field.kind.geometry.location.unavailable'],
    [{ error: { code: 3 } }, 'field.kind.geometry.location.timeout'],
  ])('says why when the browser answers %j', async (outcome, text) => {
    await mountMap()
    fakeGeolocation(outcome)
    await locate()

    expect(message().text()).toBe(text)
    expect(wrapper!.find('.c-map-locate').classes()).not.toContain('c-map-locate-active')
  })

  it('says the page needs HTTPS when an insecure page is refused', async () => {
    await mountMap()
    const secure = Object.getOwnPropertyDescriptor(window, 'isSecureContext')
    Object.defineProperty(window, 'isSecureContext', { configurable: true, value: false })
    try {
      fakeGeolocation({ error: { code: 1 } })
      await locate()
      expect(message().text()).toBe('field.kind.geometry.location.insecure')
    } finally {
      if (secure) Object.defineProperty(window, 'isSecureContext', secure)
      else delete (window as unknown as { isSecureContext?: boolean }).isSecureContext
    }
  })

  it('says the browser cannot share a location when it has no geolocation', async () => {
    await mountMap()
    Object.defineProperty(navigator, 'geolocation', { configurable: true, value: undefined })
    await locate()
    expect(message().text()).toBe('field.kind.geometry.location.unsupported')
  })

  it('shows the button as working until the browser answers', async () => {
    await mountMap()
    fakeGeolocation(null)
    await locate()
    const button = wrapper!.find('.c-map-locate')
    expect(button.attributes('aria-busy')).toBe('true')
    expect(button.attributes('disabled')).toBeDefined()
    expect(button.find('.pi-spinner').exists()).toBe(true)
  })

  it('takes the message away after a while', async () => {
    vi.useFakeTimers()
    await mountMap()
    fakeGeolocation({ error: { code: 2 } })
    await locate()
    expect(message().exists()).toBe(true)
    vi.advanceTimersByTime(8000)
    await flushPromises()
    expect(message().exists()).toBe(false)
  })
})

describe('CMap: marker shapes', () => {
  const classOf = (map: LeafletMap) => {
    const out: string[] = []
    map.eachLayer(l => {
      if (l instanceof L.Marker)
        out.push(String((l.options.icon as L.DivIcon)?.options.className || ''))
    })
    return out
  }

  it.each(['circle', 'square', 'triangle', 'star'])(
    'draws a %s centred on its point',
    async shape => {
      const map = await mountMap({ markers: [{ value: DHAKA, color: '#16a34a', shape }] })
      const [cls] = classOf(map)
      expect(cls).toContain(`c-map-shape-${shape}`)
      let icon: L.DivIcon | null = null
      map.eachLayer(l => {
        if (l instanceof L.Marker) icon = l.options.icon as L.DivIcon
      })
      expect(icon!.options.iconAnchor).toEqual([11, 11])
      expect(String(icon!.options.html)).toContain('fill="#16a34a"')
    },
  )

  it('draws a pin for no shape or an unknown one', async () => {
    const map = await mountMap({
      markers: [
        { value: DHAKA, color: '#16a34a' },
        { value: [23.7, 90.3], color: '#16a34a', shape: 'hexagon' },
      ],
    })
    expect(classOf(map).every(c => c === 'c-map-pin')).toBe(true)
  })

  it('keeps the shape on a count of markers sharing one spot', async () => {
    const map = await mountMap({
      cluster: true,
      markers: [
        { value: DHAKA, color: '#16a34a', shape: 'star' },
        { value: DHAKA, color: '#16a34a', shape: 'star' },
      ],
    })
    expect(document.querySelector('.c-map-stack')?.className).toContain('c-map-shape-star')
    expect(map).toBeTruthy()
  })
})

describe('CMap: lines and polygons', () => {
  const paths = (map: LeafletMap) => {
    const lines: L.Polyline[] = []
    const polygons: L.Polygon[] = []
    // The copy on the real world; the other two are the same shape 360 degrees aside.
    const onRealWorld = (l: { getLatLngs(): unknown }) =>
      ((l.getLatLngs() as unknown[]).flat(2) as L.LatLng[]).every(p => Math.abs(p.lng) <= 180)
    map.eachLayer(l => {
      if (l instanceof L.Polygon) {
        if (onRealWorld(l)) polygons.push(l)
      } else if (l instanceof L.Polyline && onRealWorld(l)) lines.push(l)
    })
    return { lines, polygons }
  }

  it('draws a line through its points in order, dashed when asked', async () => {
    const map = await mountMap({
      lines: [
        {
          latLngs: [
            [23.7, 90.3],
            [23.8, 90.4],
            [23.75, 90.45],
          ],
          color: '#16a34a',
          dashArray: '8 6',
          title: 'Route',
        },
      ],
    })
    const { lines } = paths(map)
    expect(lines).toHaveLength(1)
    expect((lines[0].getLatLngs() as L.LatLng[]).map(p => [p.lat, p.lng])).toEqual([
      [23.7, 90.3],
      [23.8, 90.4],
      [23.75, 90.45],
    ])
    expect(lines[0].options.dashArray).toBe('8 6')
    expect(lines[0].options.color).toBe('#16a34a')
    expect((lines[0].getTooltip()?.getContent() as Node)?.textContent).toBe('Route')
  })

  it('skips a line with fewer than two points', async () => {
    const map = await mountMap({
      lines: [{ latLngs: [[23.7, 90.3]] }, { latLngs: [[23.7, 90.3], 'x'] }],
    })
    expect(paths(map).lines).toHaveLength(0)
  })

  it('fills a polygon with its own colour and opacity', async () => {
    const map = await mountMap({
      polygons: [
        {
          latLngs: [
            [23.7, 90.3],
            [23.8, 90.4],
            [23.75, 90.45],
          ],
          color: '#E56B5B',
          fillColor: '#2563eb',
          fillOpacity: 0.4,
          dashArray: '8 6',
        },
      ],
    })
    const [polygon] = paths(map).polygons
    expect(polygon.options.color).toBe('#E56B5B')
    expect(polygon.options.fillColor).toBe('#2563eb')
    expect(polygon.options.fillOpacity).toBe(0.4)
    expect(polygon.options.dashArray).toBe('8 6')
  })

  it('fills a polygon with its line colour when it has no fill colour', async () => {
    const map = await mountMap({
      polygons: [
        {
          latLngs: [
            [23.7, 90.3],
            [23.8, 90.4],
            [23.75, 90.45],
          ],
          color: '#E56B5B',
        },
      ],
    })
    expect(paths(map).polygons[0].options.fillColor).toBe('#E56B5B')
  })
})

describe('CMap: controls', () => {
  it('names the zoom and location buttons and disables zoom at its limits', async () => {
    await mountMap({ zoom: 18, maxZoom: 18 })
    const zin = wrapper!.find('.c-map-zoom-in')
    expect(zin.attributes('aria-label')).toBe('field.kind.geometry.tooltip.zoomIn')
    expect(zin.attributes('disabled')).toBeDefined()
    expect(wrapper!.find('.c-map-zoom-out').attributes('disabled')).toBeUndefined()
    expect(wrapper!.find('.c-map-locate').attributes('aria-label')).toBe(
      'field.kind.geometry.tooltip.goToCurrentLocation',
    )
  })

  it('leaves the location button out when asked', async () => {
    await mountMap({ hideCurrentLocationButton: true })
    expect(wrapper!.find('.c-map-locate').exists()).toBe(false)
    expect(wrapper!.find('.c-map-zoom-in').exists()).toBe(true)
  })
})

describe('CMap: tiles', () => {
  const tileLayer = (map: LeafletMap) => {
    let found: L.TileLayer | null = null
    map.eachLayer(l => {
      if (l instanceof L.TileLayer) found = l
    })
    return found as unknown as L.TileLayer
  }

  it('draws tiles down to zoom 20, enlarging the deepest ones OSM has', async () => {
    const map = await mountMap({ maxZoom: 20 })
    expect(tileLayer(map).options).toMatchObject({ maxNativeZoom: 19, maxZoom: 20 })
    expect(map.getMaxZoom()).toBe(20)
  })
})

describe('CMap: the date line', () => {
  const drawn = (map: LeafletMap) => {
    const lngs: number[] = []
    map.eachLayer(l => {
      if (l instanceof L.Marker) lngs.push(l.getLatLng().lng)
    })
    return lngs.sort((a, b) => a - b)
  }

  it('draws every marker on each of the three copies of the world', async () => {
    const map = await mountMap({
      markers: [{ value: [39.74, -104.99] }, { value: [30.66, 104.07] }],
    })
    expect(drawn(map)).toEqual([-464.99, -255.93, -104.99, 104.07, 255.01, 464.07])
  })

  it('draws points either side of the date line next to each other on some copy', async () => {
    const map = await mountMap({ markers: [{ value: [10, 179.9] }, { value: [10, -179.9] }] })
    expect(drawn(map).some(lng => Math.abs(lng - 180.1) < 1e-6)).toBe(true)
    expect(drawn(map).some(lng => Math.abs(lng - 179.9) < 1e-6)).toBe(true)
  })

  it('keeps a line across the date line in one piece', async () => {
    const map = await mountMap({
      lines: [
        {
          latLngs: [
            [10, 170],
            [12, -175],
          ],
        },
      ],
    })
    const spans: number[] = []
    map.eachLayer(l => {
      if (l instanceof L.Polyline) {
        const [a, b] = (l.getLatLngs() as L.LatLng[]).map(p => p.lng)
        spans.push(b - a)
      }
    })
    expect(spans).toEqual([15, 15, 15])
  })

  it('drops a point past the poles and draws longitude 200 at -160', async () => {
    const map = await mountMap({ markers: [{ value: [95, 90.4] }, { value: [23.8, 200] }] })
    expect(drawn(map)).toEqual([-520, -160, 200])
  })

  it('scrolls no further than the three copies', async () => {
    const map = await mountMap()
    const b = map.options.maxBounds as L.LatLngBounds
    expect([b.getWest(), b.getEast()]).toEqual([-540, 540])
  })
})

describe('CMap: markers that open nothing', () => {
  it('keeps the arrow cursor on a marker marked not clickable', async () => {
    const map = await mountMap({
      markers: [
        { value: DHAKA, color: '#dc2626', clickable: false },
        { value: [23.7, 90.3], color: '#dc2626' },
      ],
    })
    const classes: string[] = []
    map.eachLayer(l => {
      if (l instanceof L.Marker) classes.push(l.getElement()?.className || '')
    })
    // One marker on each of the three copies of the world.
    expect(classes.filter(c => c.includes('c-map-marker-static'))).toHaveLength(3)
    expect(classes).toHaveLength(6)
  })
})

describe('CMap: clicks on a repeated world', () => {
  it('reports a click on another copy of the world as the real place', async () => {
    const map = await mountMap()
    map.fire('click', { latlng: L.latLng(35, -229.21875), originalEvent: new MouseEvent('click') })
    const [event] = wrapper!.emitted('map-click')![0] as [{ latlng: L.LatLng }]
    expect(event.latlng.lat).toBe(35)
    expect(event.latlng.lng).toBeCloseTo(130.78125, 6)
  })
})
