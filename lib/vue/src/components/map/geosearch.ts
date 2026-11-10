import { computed, inject } from 'vue'
import type { ComputedRef } from 'vue'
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

/** Anything that answers a place query the way leaflet-geosearch providers do. */
export interface GeoSearchProvider {
  search(_options: { query: string }): Promise<Array<{ x: number; y: number; label: string }>>
}

export interface GeoSearchSetting {
  geoSearchProvider?: string
  geoSearchApiKey?: string
}

const MAPBOX_SEARCH_URL = 'https://api.mapbox.com/geocoding/v5/mapbox.places/'

const providers: Record<string, (_apiKey: string) => GeoSearchProvider> = {
  openstreetmap: () => new OpenStreetMapProvider(),
  opencage: key => new OpenCageProvider({ params: { key } }),
  esri: () => new EsriProvider(),
  geoapify: apiKey => new GeoapifyProvider({ params: { apiKey } }),
  geocodeearth: key => new GeocodeEarthProvider({ params: { api_key: key } }),
  google: apiKey => new GoogleProvider({ apiKey }),
  locationiq: key => new LocationIQProvider({ params: { key } }),
  mapbox: key =>
    new MapBoxProvider({ searchUrl: MAPBOX_SEARCH_URL, params: { access_token: key } }),
}

/** The provider named by the `ui.location` setting; OpenStreetMap when it names none we know. */
export function geoSearchProvider(setting?: GeoSearchSetting | null): GeoSearchProvider {
  const name = (setting?.geoSearchProvider || '').toLowerCase()
  const make = providers[name] || providers.openstreetmap
  return make(setting?.geoSearchApiKey || '')
}

/** The configured place-search provider, following `ui.location` as settings reload. */
export function useGeoSearchProvider(): ComputedRef<GeoSearchProvider> {
  const settings = inject<{ get(_key: string, _fallback?: unknown): any } | null>('$Settings', null)
  return computed(() => geoSearchProvider(settings?.get('ui.location', null)))
}
