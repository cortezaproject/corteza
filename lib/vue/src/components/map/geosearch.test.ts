import { describe, it, expect } from 'vitest'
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
import { geoSearchProvider } from './geosearch'

describe('geoSearchProvider', () => {
  it.each([
    ['openstreetmap', OpenStreetMapProvider],
    ['opencage', OpenCageProvider],
    ['esri', EsriProvider],
    ['geoapify', GeoapifyProvider],
    ['geocodeearth', GeocodeEarthProvider],
    ['google', GoogleProvider],
    ['locationiq', LocationIQProvider],
    ['mapbox', MapBoxProvider],
  ])('builds %s', (name, cls) => {
    expect(geoSearchProvider({ geoSearchProvider: name, geoSearchApiKey: 'k' })).toBeInstanceOf(cls)
  })

  it.each([
    [undefined],
    [null],
    [{}],
    [{ geoSearchProvider: '' }],
    [{ geoSearchProvider: 'pelias' }],
  ])('falls back to OpenStreetMap for %j', setting => {
    expect(geoSearchProvider(setting as any)).toBeInstanceOf(OpenStreetMapProvider)
  })

  it.each([
    ['opencage', 'key=K'],
    ['geoapify', 'apiKey=K'],
    ['geocodeearth', 'api_key=K'],
    ['locationiq', 'key=K'],
    ['mapbox', 'access_token=K'],
  ])('puts the %s key on the request', (name, param) => {
    const p = geoSearchProvider({ geoSearchProvider: name, geoSearchApiKey: 'K' }) as any
    expect(p.endpoint({ query: 'Ljubljana' })).toContain(param)
  })

  it('searches Mapbox through its v5 geocoding API', () => {
    const p = geoSearchProvider({ geoSearchProvider: 'mapbox', geoSearchApiKey: 'K' }) as any
    expect(p.endpoint({ query: 'Ljubljana' })).toMatch(
      /^https:\/\/api\.mapbox\.com\/geocoding\/v5\/mapbox\.places\/Ljubljana\.json\?/,
    )
  })
})
