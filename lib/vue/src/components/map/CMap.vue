<template>
  <div ref="rootRef" class="c-map relative">
    <!-- Geo Search -->
    <div v-if="!hideGeoSearch" class="geo-search-container">
      <InputText
        v-model="geoSearchQuery"
        :placeholder="$t('field.kind.geometry.geosearchInputPlaceholder')"
        class="w-full"
        autocomplete="off"
        name="c-map-geosearch"
        spellcheck="false"
        @input="onGeoSearch"
      />
      <div v-if="geoSearchResults.length" class="geo-search-results">
        <div
          v-for="(result, idx) in geoSearchResults"
          :key="idx"
          class="geo-search-result"
          @click="placeGeoSearchResult(result)"
        >
          {{ result.label }}
        </div>
      </div>
    </div>

    <!-- Leaflet renders into this element. Layers, events and controls are all
         driven imperatively below: leaflet owns the viewport, props only ever
         nudge it, and every emit is de-duplicated so a parent that writes back
         what we emitted cannot start a pan/emit loop. -->
    <div ref="mapEl" class="c-map-canvas w-full h-full" />

    <!-- Floating map controls (zoom + current location) -->
    <div class="map-controls">
      <div class="map-controls-group">
        <Button
          v-tooltip.left="$t('field.kind.geometry.tooltip.zoomIn')"
          icon="pi pi-plus"
          severity="secondary"
          size="small"
          :disabled="!canZoomIn"
          aria-label="Zoom in"
          @click="onZoomIn"
        />
        <Button
          v-tooltip.left="$t('field.kind.geometry.tooltip.zoomOut')"
          icon="pi pi-minus"
          severity="secondary"
          size="small"
          :disabled="!canZoomOut"
          aria-label="Zoom out"
          @click="onZoomOut"
        />
      </div>

      <Button
        v-if="!hideCurrentLocationButton"
        v-tooltip.left="$t('field.kind.geometry.tooltip.goToCurrentLocation')"
        icon="pi pi-map-marker"
        severity="secondary"
        size="small"
        aria-label="Go to current location"
        @click="goToCurrentLocation"
      />
    </div>
  </div>
</template>

<script setup>
import { computed, ref, shallowRef, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import 'leaflet/dist/leaflet.css'
import L from 'leaflet'
import 'leaflet.markercluster'
import 'leaflet.markercluster/dist/MarkerCluster.css'
import { useGeoSearchProvider } from './geosearch'
import { parseBounds, parseLatLng, sameBounds, sameLatLng } from './geo'

const { t: $t } = useI18n()

const props = defineProps({
  center: { type: Array, default: () => [30, 30] },
  zoom: { type: Number, default: 3 },
  markers: { type: Array, default: () => [] },
  polygons: { type: Array, default: () => [] },
  hideGeoSearch: { type: Boolean, default: false },
  hideCurrentLocationButton: { type: Boolean, default: false },
  minZoom: { type: Number, default: 0 },
  maxZoom: { type: Number, default: 0 },
  maxBounds: { type: Array, default: null },
  // Markers that would collide merge into a circle with their count; markers
  // on the exact same spot show as one pin with a count that fans out on click.
  cluster: { type: Boolean, default: false },
})

const emit = defineEmits([
  'ready',
  'map-click',
  'marker-click',
  'location-found',
  'update:center',
  'update:zoom',
  'update:bounds',
])

const rootRef = ref(null)
const mapEl = ref(null)
// shallowRef: leaflet keeps identity-sensitive internal references, so the map
// must never be wrapped in a deep reactive proxy.
const leafletMap = shallowRef(null)

// Persistent layer that holds whatever markers/polygons CMap is responsible for
let renderLayer = null
let resizeObserver = null

// Last view we told the parent about. Also seeded before a prop-driven move, so
// the moveend that move causes is recognised as our own doing.
let lastCenter = null
let lastZoom = null
let lastBounds = null
// What we last handed to setMaxBounds — re-applying an unchanged box would
// re-pan the view for nothing.
let appliedMaxBounds = null

const currentZoom = ref(0)
// Read off the map rather than guessed from props: with no maxZoom set, the
// ceiling comes from the tile layer.
const zoomFloor = ref(0)
const zoomCeil = ref(18)

// Geo search state
const geoSearchQuery = ref('')
const geoSearchResults = ref([])
let searchTimeout = null
const provider = useGeoSearchProvider()

const effectiveCenter = computed(() => parseLatLng(props.center) || [30, 30])
const effectiveZoom = computed(() => props.zoom || 3)
const effectiveMaxBounds = computed(() => parseBounds(props.maxBounds))

const canZoomIn = computed(() => currentZoom.value < zoomCeil.value)
const canZoomOut = computed(() => currentZoom.value > zoomFloor.value)

const validMarkers = computed(() =>
  (props.markers || []).filter(m => parseLatLng(m?.value) !== null),
)

const validPolygons = computed(() =>
  (props.polygons || [])
    .filter(p => Array.isArray(p?.latLngs))
    .map(p => ({ ...p, latLngs: p.latLngs.filter(pt => parseLatLng(pt) !== null) }))
    .filter(p => p.latLngs.length >= 3),
)

function initMap() {
  if (!mapEl.value || leafletMap.value) return

  const map = L.map(mapEl.value, {
    center: effectiveCenter.value,
    zoom: effectiveZoom.value,
    // Our own themed buttons stand in for leaflet's default control, which
    // ignores the active theme.
    zoomControl: false,
    minZoom: props.minZoom || undefined,
    maxZoom: props.maxZoom || undefined,
    maxBounds: effectiveMaxBounds.value || undefined,
  })

  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    attribution: "&copy; <a target='_blank' href='http://osm.org/copyright'>OpenStreetMap</a>",
  }).addTo(map)

  renderLayer = L.layerGroup().addTo(map)

  map.on('click', handleMapClick)
  map.on('moveend zoomend', handleViewChange)

  leafletMap.value = map
  appliedMaxBounds = effectiveMaxBounds.value
  applyZoomFloor(map)
  snapshotView()
  renderAll()
  // The viewport is a function of the container size, so only the map knows it.
  // Reporting it up front means a consumer that captures bounds has them before
  // the first gesture rather than only after one.
  emit('update:bounds', lastBounds)
  emit('ready', map)
}

/** Read the map's view without emitting — used to seed the echo guard. */
function snapshotView() {
  const map = leafletMap.value
  if (!map) return
  const c = map.getCenter()
  lastCenter = [c.lat, c.lng]
  lastZoom = map.getZoom()
  lastBounds = readBounds()
  currentZoom.value = lastZoom
  syncZoomLimits()
}

/**
 * A bounded map has a zoom floor: below the zoom where the box fills the
 * viewport you would be looking outside the area the box exists to enclose.
 * Leaflet does not derive it, and it depends on the container size, so it is
 * recomputed whenever the box, the authored limits or the size change.
 */
function applyZoomFloor(target) {
  const map = target || leafletMap.value
  if (!map) return

  const authored = props.minZoom || undefined
  const bounds = effectiveMaxBounds.value
  const floor = bounds ? map.getBoundsZoom(bounds) : undefined

  if (floor === undefined) {
    map.setMinZoom(authored)
  } else {
    map.setMinZoom(authored === undefined ? floor : Math.max(authored, floor))
  }
  syncZoomLimits()
}

function syncZoomLimits() {
  const map = leafletMap.value
  if (!map) return
  const floor = map.getMinZoom()
  const ceil = map.getMaxZoom()
  zoomFloor.value = Number.isFinite(floor) ? floor : 0
  zoomCeil.value = Number.isFinite(ceil) ? ceil : 18
}

function readBounds() {
  const map = leafletMap.value
  if (!map) return null
  const b = map.getBounds()
  return [
    [b.getSouthWest().lat, b.getSouthWest().lng],
    [b.getNorthEast().lat, b.getNorthEast().lng],
  ]
}

/**
 * The single place the map reports its viewport. Each value is emitted only
 * when it actually differs from the last one the parent was given, so a parent
 * that stores what we emit and hands it straight back settles after one round
 * instead of oscillating.
 */
function handleViewChange() {
  const map = leafletMap.value
  if (!map) return

  const c = map.getCenter()
  const center = [c.lat, c.lng]
  if (!sameLatLng(center, lastCenter)) {
    lastCenter = center
    emit('update:center', center)
  }

  const zoom = map.getZoom()
  if (zoom !== lastZoom) {
    lastZoom = zoom
    currentZoom.value = zoom
    emit('update:zoom', zoom)
  }

  const bounds = readBounds()
  if (!sameBounds(bounds, lastBounds)) {
    lastBounds = bounds
    emit('update:bounds', bounds)
  }
}

function onZoomIn() {
  leafletMap.value?.zoomIn()
}

function onZoomOut() {
  leafletMap.value?.zoomOut()
}

function handleMapClick(e) {
  // If propagation was stopped (e.g. by a marker click), bail out.
  if (e.originalEvent?.defaultPrevented) return
  emit('map-click', e)
}

function clearRenderLayer() {
  if (renderLayer) renderLayer.clearLayers()
}

const DEFAULT_PIN_COLOR = '#E56B5B'
// How far apart, in pixels, two markers may sit and still merge. At the map's
// closest zoom only pins that would overlap (a pin's width plus a pixel) merge.
const CLUSTER_RADIUS = 80
const PIN_OVERLAP_RADIUS = 26

function safeColor(color, fallback) {
  return String(color || fallback).replace(/[^#\w(),.%\s-]/g, '')
}

// A cluster holding markers of different colours is drawn in a neutral grey
// that no feed starts with, and a count on a light colour is drawn dark.
const MIXED_COLOR_TOKEN = ['--p-surface-700', '#3f3f46']
const DARK_TEXT_TOKEN = ['--p-surface-900', '#18181b']
// Above this WCAG relative luminance a cluster's count is drawn dark.
const LIGHT_COLOR_LUMINANCE = 0.4

function themeColor([name, fallback]) {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim() || fallback
}

/**
 * WCAG relative luminance of a #rgb, #rgba, #rrggbb or #rrggbbaa colour, any
 * transparency laid over white as the map's tiles are light; null for anything
 * else.
 */
function luminance(color) {
  let hex = String(color || '')
    .trim()
    .replace(/^#/, '')
  if (!/^([0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})$/i.test(hex)) return null
  if (hex.length <= 4) hex = [...hex].map(c => c + c).join('')
  const byte = i => parseInt(hex.slice(i, i + 2), 16) / 255
  const alpha = hex.length === 8 ? byte(6) : 1
  const [r, g, b] = [0, 2, 4].map(i => {
    const v = byte(i) * alpha + (1 - alpha)
    return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

let mixedColor = MIXED_COLOR_TOKEN[1]
let darkText = DARK_TEXT_TOKEN[1]

function countColor(color) {
  return (luminance(color) ?? 0) > LIGHT_COLOR_LUMINANCE ? darkText : '#ffffff'
}

// Build a colored teardrop pin via divIcon. Same silhouette as leaflet's
// default marker, just recolored. Used when a consumer supplies `color`, and
// with a count badge for markers sharing one spot.
function teardropIcon(color, count) {
  const fill = safeColor(color, '#3b82f6')
  const badge = count
    ? `<circle cx="23" cy="3" r="9" fill="#ffffff" stroke="${fill}" stroke-width="2" />
       <text x="23" y="6.5" text-anchor="middle" font-size="${count > 99 ? 8 : 10}" font-weight="600" fill="#1f2328">${Number(count)}</text>`
    : ''
  const width = count ? 34 : 25
  const html = `
    <svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${count ? 47 : 41}" viewBox="0 ${count ? -6 : 0} ${width} ${count ? 47 : 41}">
      <path d="M12.5 0.5 C5.87 0.5 0.5 5.87 0.5 12.5 C0.5 22 12.5 40 12.5 40 C12.5 40 24.5 22 24.5 12.5 C24.5 5.87 19.13 0.5 12.5 0.5 Z"
            fill="${fill}" stroke="#ffffff" stroke-width="1.5" />
      <circle cx="12.5" cy="12.5" r="4" fill="#ffffff" />
      ${badge}
    </svg>`
  return L.divIcon({
    html,
    className: count ? 'c-map-pin c-map-stack' : 'c-map-pin',
    iconSize: [width, count ? 47 : 41],
    iconAnchor: [12, count ? 47 : 41],
    tooltipAnchor: [12, -28],
  })
}

function clusterCircleIcon(color, count) {
  const size = count < 10 ? 34 : count < 100 ? 40 : 46
  const fill = safeColor(color, DEFAULT_PIN_COLOR)
  const html = `<span style="--c-map-cluster:${fill};--c-map-cluster-text:${safeColor(countColor(fill), '#ffffff')}">${Number(count)}</span>`
  return L.divIcon({
    html,
    className: 'c-map-cluster',
    iconSize: [size, size],
  })
}

/** Whether every marker of a cluster sits on the exact same coordinates. */
function isSameSpot(markers) {
  const first = markers[0]?.getLatLng()
  return !!first && markers.every(m => m.getLatLng().equals(first, 0))
}

function clusterIcon(cluster) {
  const children = cluster.getAllChildMarkers()
  const colors = new Set(children.map(m => m.options.pinColor || DEFAULT_PIN_COLOR))
  const color = colors.size === 1 ? [...colors][0] : mixedColor
  const count = cluster.getChildCount()
  return isSameSpot(children) ? teardropIcon(color, count) : clusterCircleIcon(color, count)
}

// The cluster fanned out right now; its count tooltip would sit over its own ring.
let fannedCluster = null

function clusterTooltip(e) {
  const cluster = e.layer
  if (cluster === fannedCluster || cluster.getTooltip()) return
  const count = cluster.getChildCount()
  const map = leafletMap.value
  const atMaxZoom = !!map && map.getZoom() >= map.getMaxZoom()
  const text = isSameSpot(cluster.getAllChildMarkers())
    ? $t('field.kind.geometry.tooltip.sameSpot', { count })
    : atMaxZoom
      ? $t('field.kind.geometry.tooltip.closeTogether', { count })
      : $t('field.kind.geometry.tooltip.cluster', { count })
  cluster.bindTooltip(document.createTextNode(text)).openTooltip()
}

function makeClusterGroup() {
  const map = leafletMap.value
  const maxZoom = map ? map.getMaxZoom() : 18
  mixedColor = themeColor(MIXED_COLOR_TOKEN)
  darkText = themeColor(DARK_TEXT_TOKEN)
  const group = L.markerClusterGroup({
    maxClusterRadius: zoom => (zoom >= maxZoom ? PIN_OVERLAP_RADIUS : CLUSTER_RADIUS),
    showCoverageOnHover: false,
    // The ring is spaced for pins, which stand taller than the plugin's default circles.
    spiderfyDistanceMultiplier: 2,
    iconCreateFunction: clusterIcon,
  })
  group.on('clustermouseover', clusterTooltip)
  group.on('spiderfied', e => {
    fannedCluster = e.cluster
    e.cluster.unbindTooltip()
  })
  group.on('unspiderfied', () => {
    fannedCluster = null
  })
  return group
}

function renderMarkers() {
  if (!renderLayer) return
  const target = props.cluster ? makeClusterGroup() : renderLayer
  const layers = []
  validMarkers.value.forEach((marker, index) => {
    const latLng = marker.value
    // While clustering, a marker with no colour takes the one its clusters
    // fall back to, so a lone pin and its group match.
    const color = marker.color || (props.cluster ? DEFAULT_PIN_COLOR : null)
    const layer = color
      ? L.marker(latLng, { icon: teardropIcon(color), pinColor: color })
      : L.marker(latLng)
    if (marker.title) {
      // A text node: leaflet sets a string tooltip as innerHTML, and titles are record values.
      layer.bindTooltip(document.createTextNode(String(marker.title)))
    }
    layer.on('click', e => {
      // Prevent the click from also triggering map-click underneath.
      L.DomEvent.stopPropagation(e)
      if (e.originalEvent) e.originalEvent.preventDefault()
      emit('marker-click', { index, marker, event: e })
    })
    layers.push(layer)
  })
  if (target === renderLayer) {
    layers.forEach(l => l.addTo(renderLayer))
  } else {
    target.addLayers(layers)
    target.addTo(renderLayer)
  }
}

function renderPolygons() {
  if (!renderLayer) return
  validPolygons.value.forEach(polygon => {
    L.polygon(polygon.latLngs, {
      color: polygon.color || '#E56B5B',
      weight: polygon.weight ?? 3,
      dashArray: polygon.dashArray || undefined,
      fillOpacity: polygon.fillOpacity ?? 0.2,
      interactive: polygon.interactive ?? true,
    }).addTo(renderLayer)
  })
}

function renderAll() {
  clearRenderLayer()
  renderMarkers()
  renderPolygons()
}

watch(validMarkers, renderAll, { deep: true })
watch(validPolygons, renderAll, { deep: true })

function onGeoSearch() {
  if (searchTimeout) clearTimeout(searchTimeout)
  if (!geoSearchQuery.value) {
    geoSearchResults.value = []
    return
  }
  searchTimeout = setTimeout(async () => {
    try {
      const results = await provider.value.search({ query: geoSearchQuery.value })
      geoSearchResults.value = results.map(r => ({
        label: r.label,
        lat: r.y,
        lng: r.x,
      }))
    } catch {
      geoSearchResults.value = []
    }
  }, 300)
}

function placeGeoSearchResult(result) {
  const map = leafletMap.value
  if (!map) return

  geoSearchResults.value = []
  geoSearchQuery.value = result.label
  map.flyTo([result.lat, result.lng], 15, { animate: true })
  // Drop the consumer's marker at the picked location. Goes through the
  // normal map-click path — for CInputLocation this only updates draftCoords
  // (in-dialog), the lat/lng value is still committed only on Save.
  emit('map-click', { latlng: { lat: result.lat, lng: result.lng } })
}

function goToCurrentLocation() {
  if (!navigator.geolocation) return

  navigator.geolocation.getCurrentPosition(
    ({ coords }) => {
      const map = leafletMap.value
      if (map) map.flyTo([coords.latitude, coords.longitude], 15)
      emit('location-found', { latlng: { lat: coords.latitude, lng: coords.longitude } })
    },
    () => {
      // Geolocation error — silent fail
    },
  )
}

function invalidateSize() {
  const map = leafletMap.value
  if (!map) return
  map.invalidateSize()
  // The floor is a function of the viewport, so a resize moves it.
  applyZoomFloor(map)
}

function fitBounds(bounds, options = {}) {
  const map = leafletMap.value
  const box = parseBounds(bounds)
  if (map && box) {
    map.fitBounds(box, options)
  }
}

defineExpose({ invalidateSize, fitBounds })

onMounted(() => {
  initMap()

  if (rootRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => {
      nextTick(() => invalidateSize())
    })
    resizeObserver.observe(rootRef.value)
  }
})

onBeforeUnmount(() => {
  if (searchTimeout) clearTimeout(searchTimeout)
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  const map = leafletMap.value
  if (map) {
    map.off()
    map.remove()
  }
  leafletMap.value = null
  renderLayer = null
})

watch(
  () => props.center,
  center => {
    const map = leafletMap.value
    const target = parseLatLng(center)
    if (!map || !target) return
    const c = map.getCenter()
    // Ignore our own emitted centre coming back through the parent.
    if (sameLatLng([c.lat, c.lng], target)) return
    lastCenter = target
    map.panTo(target)
  },
)

watch(
  () => props.zoom,
  zoom => {
    const map = leafletMap.value
    if (!map || !zoom || zoom === map.getZoom()) return
    lastZoom = zoom
    map.setZoom(zoom)
  },
)

watch(
  () => [props.minZoom, props.maxZoom],
  ([, max]) => {
    const map = leafletMap.value
    if (!map) return
    map.setMaxZoom(max || undefined)
    // The authored floor is only one half of the real one.
    applyZoomFloor(map)
    // The cluster group reads the ceiling once, when it is built.
    if (props.cluster) renderAll()
  },
)

watch(effectiveMaxBounds, bounds => {
  const map = leafletMap.value
  // setMaxBounds re-pans the view into the new box, which is a real move worth
  // reporting — but re-applying an unchanged box would move it for nothing.
  if (!map || sameBounds(bounds, appliedMaxBounds)) return
  appliedMaxBounds = bounds
  map.setMaxBounds(bounds || null)
  applyZoomFloor(map)
})
</script>

<style>
.c-map {
  overflow: hidden;
}

.geo-search-container {
  position: absolute;
  z-index: 1000;
  top: 10px;
  left: 50%;
  transform: translateX(-50%);
  width: 50%;
  max-width: 400px;
}

.geo-search-results {
  background: var(--p-content-background);
  border: 1px solid var(--p-content-border-color);
  border-radius: 0 0 0.375rem 0.375rem;
  max-height: 200px;
  overflow-y: auto;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.geo-search-result {
  padding: 0.5rem 0.75rem;
  font-size: 0.85rem;
  cursor: pointer;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.geo-search-result:hover {
  background: var(--p-content-hover-background);
}

/* Floating overlay containing zoom +/- and current-location buttons. The
   PrimeVue buttons inside use theme tokens so they respect dark mode. */
.map-controls {
  position: absolute;
  top: 10px;
  inset-inline-end: 10px;
  z-index: 1000;
  display: flex;
  flex-direction: column;
  gap: 8px;
  align-items: flex-end;
}

.map-controls-group {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

/* Colored teardrop pin (divIcon). Leaflet adds a transparent box by default; we
   strip it so only the SVG paints. */
.c-map-pin {
  background: transparent;
  border: 0;
}
.c-map-pin svg {
  display: block;
  filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.35));
}
.c-map-stack svg {
  overflow: visible;
}

/* A cluster of markers that would collide: a circle in the pins' colour with a
   halo, the count in the middle. */
.c-map-cluster {
  background: transparent;
  border: 0;
}
.c-map-cluster span {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  border-radius: 50%;
  background: var(--c-map-cluster);
  border: 2px solid #ffffff;
  box-shadow:
    0 0 0 6px color-mix(in srgb, var(--c-map-cluster) 30%, transparent),
    0 1px 3px rgba(0, 0, 0, 0.35);
  color: var(--c-map-cluster-text, #ffffff);
  font-size: 0.85rem;
  font-weight: 600;
}
</style>
