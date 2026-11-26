import { computed, inject } from 'vue'
import type { ComputedRef } from 'vue'

/** Anything that answers a place query the way leaflet-geosearch providers do. */
export interface GeoSearchProvider {
  search(_options: { query: string }): Promise<Array<{ x: number; y: number; label: string }>>
}

export interface GeoSearchSetting {
  geoSearchProvider?: string
  geoSearchApiKey?: string
}

const MAPBOX_SEARCH_URL = 'https://api.mapbox.com/geocoding/v5/mapbox.places/'

type GeoSearchModule = typeof import('leaflet-geosearch')

const providers: Record<string, (_m: GeoSearchModule, _apiKey: string) => GeoSearchProvider> = {
  openstreetmap: m => new m.OpenStreetMapProvider(),
  opencage: (m, key) => new m.OpenCageProvider({ params: { key } }),
  esri: m => new m.EsriProvider(),
  geoapify: (m, apiKey) => new m.GeoapifyProvider({ params: { apiKey } }),
  geocodeearth: (m, key) => new m.GeocodeEarthProvider({ params: { api_key: key } }),
  google: (m, apiKey) => new m.GoogleProvider({ apiKey }),
  locationiq: (m, key) => new m.LocationIQProvider({ params: { key } }),
  mapbox: (m, key) =>
    new m.MapBoxProvider({ searchUrl: MAPBOX_SEARCH_URL, params: { access_token: key } }),
}

/** The leaflet-geosearch provider named by the `ui.location` setting; OpenStreetMap when it names none we know. */
export async function loadGeoSearchProvider(
  setting?: GeoSearchSetting | null,
): Promise<GeoSearchProvider> {
  const name = (setting?.geoSearchProvider || '').toLowerCase()
  const make = providers[name] || providers.openstreetmap
  return make(await import('leaflet-geosearch'), setting?.geoSearchApiKey || '')
}

/**
 * The provider named by the `ui.location` setting, built on its first search:
 * leaflet-geosearch, and the leaflet it imports, load only when a place is looked up.
 */
export function geoSearchProvider(setting?: GeoSearchSetting | null): GeoSearchProvider {
  let made: Promise<GeoSearchProvider> | undefined
  return {
    search: options => (made ??= loadGeoSearchProvider(setting)).then(p => p.search(options)),
  }
}

/** The configured place-search provider, following `ui.location` as settings reload. */
export function useGeoSearchProvider(): ComputedRef<GeoSearchProvider> {
  const settings = inject<{ get(_key: string, _fallback?: unknown): any } | null>('$Settings', null)
  return computed(() => geoSearchProvider(settings?.get('ui.location', null)))
}
