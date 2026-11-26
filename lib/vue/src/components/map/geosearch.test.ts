import { describe, it, expect, vi } from 'vitest'
import {
  EsriProvider,
  GeoapifyProvider,
  GeocodeEarthProvider,
  GoogleProvider,
  LocationIQProvider,
  MapBoxProvider,
  OpenCageProvider,
  OpenStreetMapProvider,
} from 'leaflet-geosearch'
import { geoSearchProvider, loadGeoSearchProvider } from './geosearch'

describe('loadGeoSearchProvider', () => {
  it.each([
    ['openstreetmap', OpenStreetMapProvider],
    ['opencage', OpenCageProvider],
    ['esri', EsriProvider],
    ['geoapify', GeoapifyProvider],
    ['geocodeearth', GeocodeEarthProvider],
    ['google', GoogleProvider],
    ['locationiq', LocationIQProvider],
    ['mapbox', MapBoxProvider],
  ])('builds %s', async (name, cls) => {
    expect(
      await loadGeoSearchProvider({ geoSearchProvider: name, geoSearchApiKey: 'k' }),
    ).toBeInstanceOf(cls)
  })

  it.each([
    [undefined],
    [null],
    [{}],
    [{ geoSearchProvider: '' }],
    [{ geoSearchProvider: 'pelias' }],
  ])('falls back to OpenStreetMap for %j', async setting => {
    expect(await loadGeoSearchProvider(setting as any)).toBeInstanceOf(OpenStreetMapProvider)
  })

  it.each([
    ['opencage', 'key=K'],
    ['geoapify', 'apiKey=K'],
    ['geocodeearth', 'api_key=K'],
    ['locationiq', 'key=K'],
    ['mapbox', 'access_token=K'],
  ])('puts the %s key on the request', async (name, param) => {
    const p = (await loadGeoSearchProvider({
      geoSearchProvider: name,
      geoSearchApiKey: 'K',
    })) as any
    expect(p.endpoint({ query: 'Ljubljana' })).toContain(param)
  })

  it('searches Mapbox through its v5 geocoding API', async () => {
    const p = (await loadGeoSearchProvider({
      geoSearchProvider: 'mapbox',
      geoSearchApiKey: 'K',
    })) as any
    expect(p.endpoint({ query: 'Ljubljana' })).toMatch(
      /^https:\/\/api\.mapbox\.com\/geocoding\/v5\/mapbox\.places\/Ljubljana\.json\?/,
    )
  })
})

describe('geoSearchProvider', () => {
  it('searches through the provider the setting names, built once', async () => {
    const search = vi
      .spyOn(OpenCageProvider.prototype, 'search')
      .mockResolvedValue([{ x: 14.5, y: 46.05, label: 'Ljubljana' }] as any)
    const p = geoSearchProvider({ geoSearchProvider: 'opencage', geoSearchApiKey: 'K' })

    expect(await p.search({ query: 'Ljubljana' })).toEqual([
      { x: 14.5, y: 46.05, label: 'Ljubljana' },
    ])
    await p.search({ query: 'Maribor' })
    expect(search).toHaveBeenCalledTimes(2)
    expect(search.mock.instances[0]).toBe(search.mock.instances[1])
    search.mockRestore()
  })
})
