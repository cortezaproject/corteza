<template>
  <div ref="rootRef" class="c-map relative">
    <!-- Geo Search -->
    <div v-if="!hideGeoSearch" class="geo-search-container">
      <IconField>
        <InputIcon class="pi pi-search" />
        <InputText
          v-model="geoSearchQuery"
          :placeholder="$t('field.kind.geometry.geosearchInputPlaceholder')"
          :aria-label="$t('field.kind.geometry.geosearchInputPlaceholder')"
          class="w-full"
          autocomplete="off"
          name="c-map-geosearch"
          spellcheck="false"
          @input="onGeoSearch"
        />
      </IconField>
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

    <!-- Map controls, bottom right: the location button above the zoom pair. -->
    <div class="map-controls">
      <button
        v-if="!hideCurrentLocationButton"
        v-tooltip.left="$t('field.kind.geometry.tooltip.goToCurrentLocation')"
        type="button"
        class="c-map-control c-map-locate"
        :class="{ 'c-map-locate-active': locationShown }"
        :disabled="locating"
        :aria-busy="locating"
        :aria-label="$t('field.kind.geometry.tooltip.goToCurrentLocation')"
        @click="goToCurrentLocation"
      >
        <i v-if="locating" class="pi pi-spinner pi-spin c-map-control-spinner" aria-hidden="true" />
        <!-- The "my location" crosshair: a ring with a centre dot and four ticks. -->
        <svg
          v-else
          viewBox="0 0 24 24"
          aria-hidden="true"
          class="c-map-control-icon c-map-locate-icon"
        >
          <path
            fill="currentColor"
            d="M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8zm8.94 3A8.99 8.99 0 0 0 13 3.06V1h-2v2.06A8.99 8.99 0 0 0 3.06 11H1v2h2.06A8.99 8.99 0 0 0 11 20.94V23h2v-2.06A8.99 8.99 0 0 0 20.94 13H23v-2h-2.06zM12 19a7 7 0 1 1 0-14 7 7 0 0 1 0 14z"
          />
        </svg>
      </button>

      <div class="c-map-zoom">
        <button
          v-tooltip.left="$t('field.kind.geometry.tooltip.zoomIn')"
          type="button"
          class="c-map-control c-map-zoom-in"
          :disabled="!canZoomIn"
          :aria-label="$t('field.kind.geometry.tooltip.zoomIn')"
          @click="onZoomIn"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true" class="c-map-control-icon">
            <path
              d="M12 5v14M5 12h14"
              stroke="currentColor"
              stroke-width="3"
              stroke-linecap="round"
              fill="none"
            />
          </svg>
        </button>
        <span class="c-map-zoom-divider" aria-hidden="true" />
        <button
          v-tooltip.left="$t('field.kind.geometry.tooltip.zoomOut')"
          type="button"
          class="c-map-control c-map-zoom-out"
          :disabled="!canZoomOut"
          :aria-label="$t('field.kind.geometry.tooltip.zoomOut')"
          @click="onZoomOut"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true" class="c-map-control-icon">
            <path
              d="M5 12h14"
              stroke="currentColor"
              stroke-width="3"
              stroke-linecap="round"
              fill="none"
            />
          </svg>
        </button>
      </div>
    </div>

    <div v-if="locationError" class="c-map-location-message" role="status">
      {{ locationError }}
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
import { onEarth, parseBounds, parseLatLng, sameBounds, sameLatLng, unwrapLngs } from './geo'

const { t: $t } = useI18n()

const props = defineProps({
  center: { type: Array, default: () => [30, 30] },
  zoom: { type: Number, default: 3 },
  // {value, title?, color?, shape?, clickable?}: shape is pin, circle, square, triangle or
  // star; a marker with clickable false opens nothing and keeps the arrow cursor.
  markers: { type: Array, default: () => [] },
  // {latLngs, color?, fillColor?, fillOpacity?, weight?, dashArray?, title?, interactive?}
  polygons: { type: Array, default: () => [] },
  // {latLngs, color?, weight?, dashArray?, title?}: an open line through its points.
  lines: { type: Array, default: () => [] },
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
// The viewer's own position, kept apart so redrawing the markers leaves it be.
let locationLayer = null
let resizeObserver = null

const locating = ref(false)
const locationShown = ref(false)
const locationError = ref('')
let locationErrorTimer = null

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

// Points off the globe (a latitude past the poles) are dropped; longitudes past
// the date line are read the way round the globe they mean.
const validMarkers = computed(() =>
  (props.markers || [])
    .filter(m => onEarth(m?.value) !== null)
    .map(m => ({ ...m, value: onEarth(m.value) })),
)

const validPolygons = computed(() =>
  (props.polygons || [])
    .filter(p => Array.isArray(p?.latLngs))
    .map(p => ({ ...p, latLngs: p.latLngs.map(onEarth).filter(Boolean) }))
    .filter(p => p.latLngs.length >= 3),
)

const validLines = computed(() =>
  (props.lines || [])
    .filter(l => Array.isArray(l?.latLngs))
    .map(l => ({ ...l, latLngs: l.latLngs.map(onEarth).filter(Boolean) }))
    .filter(l => l.latLngs.length >= 2),
)

// The map repeats the world three times side by side and scrolls no further; every
// marker, line and polygon is drawn on each copy, so any copy in view shows them.
const WORLD_COPIES = [-360, 0, 360]
const THREE_WORLDS = [
  [-90, -540],
  [90, 540],
]

function onCopy(latLngs, offset) {
  return latLngs.map(([lat, lng]) => [lat, lng + offset])
}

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
    maxBounds: effectiveMaxBounds.value || THREE_WORLDS,
  })

  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    attribution: "&copy; <a target='_blank' href='http://osm.org/copyright'>OpenStreetMap</a>",
    // OSM draws tiles down to 19; zoom 20 enlarges those rather than showing grey.
    maxNativeZoom: TILE_NATIVE_MAX_ZOOM,
    maxZoom: TILE_MAX_ZOOM,
  }).addTo(map)

  renderLayer = L.layerGroup().addTo(map)
  // The viewer's dot sits above every marker and below the tooltips.
  map.createPane(LOCATION_PANE).style.zIndex = '640'
  locationLayer = L.layerGroup().addTo(map)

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

// The deepest zoom OSM has tiles for, and the deepest the map block's slider offers.
const TILE_NATIVE_MAX_ZOOM = 19
const TILE_MAX_ZOOM = 20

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

const MARKER_SHAPES = ['pin', 'circle', 'square', 'triangle', 'star']

// The outline of each shape on a 22×22 grid, centred on the point, and where its
// white centre dot sits (a triangle's centre is below the middle).
const SHAPE_OUTLINES = {
  circle: { svg: '<circle cx="11" cy="11" r="9.5" />', dot: [11, 11] },
  square: { svg: '<rect x="2" y="2" width="18" height="18" rx="2.5" />', dot: [11, 11] },
  triangle: { svg: '<path d="M11 1.5 L20.5 19.5 L1.5 19.5 Z" />', dot: [11, 13.5] },
  star: { svg: `<path d="${starPath(11, 11.5, 11, 5.6)}" />`, dot: [11, 11.8] },
}

function starPath(cx, cy, outer, inner) {
  const pts = []
  for (let i = 0; i < 10; i++) {
    const r = i % 2 ? inner : outer
    const a = -Math.PI / 2 + (i * Math.PI) / 5
    pts.push(`${(cx + r * Math.cos(a)).toFixed(2)} ${(cy + r * Math.sin(a)).toFixed(2)}`)
  }
  return `M${pts.join(' L')} Z`
}

function markerShape(shape) {
  return MARKER_SHAPES.includes(shape) ? shape : 'pin'
}

/**
 * A marker drawn as `shape` in `color`, with a count badge for markers sharing
 * one spot. A pin stands on its point; every other shape is centred on it.
 */
function markerIcon(shape, color, count) {
  const kind = markerShape(shape)
  if (kind === 'pin') return teardropIcon(color, count)

  const fill = safeColor(color, DEFAULT_PIN_COLOR)
  const { svg, dot } = SHAPE_OUTLINES[kind]
  const badge = count
    ? `<circle cx="20" cy="2" r="8.5" fill="#ffffff" stroke="${fill}" stroke-width="2" />
       <text x="20" y="5.5" text-anchor="middle" font-size="${count > 99 ? 7.5 : 9.5}" font-weight="600" fill="#1f2328">${Number(count)}</text>`
    : ''
  const html = `
    <svg xmlns="http://www.w3.org/2000/svg" width="22" height="22" viewBox="0 0 22 22">
      <g fill="${fill}" stroke="#ffffff" stroke-width="1.5" stroke-linejoin="round">${svg}</g>
      <circle cx="${dot[0]}" cy="${dot[1]}" r="3" fill="#ffffff" />
      ${badge}
    </svg>`
  return L.divIcon({
    html,
    className: `c-map-pin c-map-shape c-map-shape-${kind}${count ? ' c-map-stack' : ''}`,
    iconSize: [22, 22],
    iconAnchor: [11, 11],
    tooltipAnchor: [10, -4],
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
  if (!isSameSpot(children)) return clusterCircleIcon(color, count)
  // Markers of one shape keep it with their count; mixed shapes fall back to a pin.
  const shapes = new Set(children.map(m => markerShape(m.options.pinShape)))
  return markerIcon(shapes.size === 1 ? [...shapes][0] : 'pin', color, count)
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
  if (!renderLayer) return null
  const target = props.cluster ? makeClusterGroup() : renderLayer
  const layers = []
  validMarkers.value.forEach((marker, index) => {
    const shape = markerShape(marker.shape)
    // While clustering, or drawn as a shape, a marker with no colour takes the
    // one its clusters fall back to, so a lone marker and its group match.
    const color = marker.color || (props.cluster || shape !== 'pin' ? DEFAULT_PIN_COLOR : null)
    for (const offset of WORLD_COPIES) {
      const [latLng] = onCopy([marker.value], offset)
      const layer = color
        ? L.marker(latLng, { icon: markerIcon(shape, color), pinColor: color, pinShape: shape })
        : L.marker(latLng)
      if (marker.title) {
        // A text node: leaflet sets a string tooltip as innerHTML, and titles are record values.
        layer.bindTooltip(document.createTextNode(String(marker.title)))
      }
      if (marker.clickable === false) {
        layer.on('add', () => layer.getElement()?.classList.add('c-map-marker-static'))
      }
      layer.on('click', e => {
        // Prevent the click from also triggering map-click underneath.
        L.DomEvent.stopPropagation(e)
        if (e.originalEvent) e.originalEvent.preventDefault()
        emit('marker-click', { index, marker, event: e })
      })
      layers.push(layer)
    }
  })
  if (target === renderLayer) {
    layers.forEach(l => l.addTo(renderLayer))
    return null
  }
  target.addLayers(layers)
  target.addTo(renderLayer)
  return target
}

// A shape's label shows on hover: a polygon's at its centre, a line's halfway
// along it, which is where leaflet opens a path's tooltip.
function labelShape(layer, title) {
  if (title) layer.bindTooltip(document.createTextNode(String(title)))
  return layer
}

function renderPolygons() {
  if (!renderLayer) return
  validPolygons.value.forEach(polygon => {
    const color = safeColor(polygon.color, DEFAULT_PIN_COLOR)
    const ring = unwrapLngs(polygon.latLngs)
    for (const offset of WORLD_COPIES) {
      labelShape(
        L.polygon(onCopy(ring, offset), {
          color,
          fillColor: polygon.fillColor ? safeColor(polygon.fillColor, color) : color,
          weight: polygon.weight ?? 3,
          dashArray: polygon.dashArray || undefined,
          fillOpacity: polygon.fillOpacity ?? 0.2,
          interactive: polygon.interactive ?? true,
        }),
        polygon.title,
      ).addTo(renderLayer)
    }
  })
}

function renderLines() {
  if (!renderLayer) return
  validLines.value.forEach(line => {
    const path = unwrapLngs(line.latLngs)
    for (const offset of WORLD_COPIES) {
      labelShape(
        L.polyline(onCopy(path, offset), {
          color: safeColor(line.color, DEFAULT_PIN_COLOR),
          weight: line.weight ?? 3,
          dashArray: line.dashArray || undefined,
          interactive: !!line.title,
        }),
        line.title,
      ).addTo(renderLayer)
    }
  })
}

function renderAll() {
  // A fan-out ring open before a redraw (an auto refresh) opens again after it.
  // The cluster's own position: its markers stand on the ring while it is open.
  const fannedAt = fannedCluster ? fannedCluster.getLatLng() : null
  fannedCluster = null
  clearRenderLayer()
  renderPolygons()
  renderLines()
  const group = renderMarkers()
  if (fannedAt && group) refan(group, fannedAt)
}

// Fans out again the cluster now drawn at `latLng`, if there is one.
function refan(group, latLng) {
  for (const marker of group.getLayers()) {
    const parent = group.getVisibleParent(marker)
    if (parent && parent !== marker && parent.getLatLng().equals(latLng)) {
      parent.spiderfy()
      // Known open at once: the plugin reports it only once its animation ends.
      fannedCluster = parent
      return
    }
  }
}

// One redraw however many of the three change at once, as a refresh changes all of them.
watch([validMarkers, validPolygons, validLines], renderAll, { deep: true })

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

// How close the map comes in on the viewer's position, unless the reading is too
// rough to show at that zoom.
const LOCATE_ZOOM = 15
const LOCATION_COLOR = '#1a73e8'
const LOCATION_PANE = 'cMapLocation'
const LOCATION_ERROR_MS = 8000

function showLocationError(reason) {
  if (locationErrorTimer) clearTimeout(locationErrorTimer)
  locationError.value = $t(`field.kind.geometry.location.${reason}`)
  locationErrorTimer = setTimeout(() => {
    locationError.value = ''
    locationErrorTimer = null
  }, LOCATION_ERROR_MS)
}

/** Draws the viewer's position: a blue dot, and a pale circle as wide as the reading's accuracy. */
function showLocation({ latitude, longitude, accuracy }) {
  const map = leafletMap.value
  if (!map || !locationLayer) return
  const latLng = [latitude, longitude]

  locationLayer.clearLayers()
  if (accuracy > 0) {
    L.circle(latLng, {
      radius: accuracy,
      color: LOCATION_COLOR,
      weight: 1,
      opacity: 0.35,
      fillColor: LOCATION_COLOR,
      fillOpacity: 0.12,
      interactive: false,
      className: 'c-map-you-accuracy',
    }).addTo(locationLayer)
  }
  L.marker(latLng, {
    icon: L.divIcon({
      className: 'c-map-you',
      html: '<span></span>',
      iconSize: [18, 18],
      iconAnchor: [9, 9],
    }),
    keyboard: false,
    pane: LOCATION_PANE,
  })
    .bindTooltip(document.createTextNode($t('field.kind.geometry.location.youAreHere')))
    .addTo(locationLayer)
  locationShown.value = true

  // A map locked to an area stays on it; the viewer is told they are outside.
  const area = effectiveMaxBounds.value
  if (area && !L.latLngBounds(area).contains(latLng)) {
    showLocationError('outsideArea')
    return
  }

  const near = Math.max(map.getZoom(), LOCATE_ZOOM)
  const fits = accuracy > 0 ? map.getBoundsZoom(L.latLng(latLng).toBounds(accuracy * 2)) : near
  map.flyTo(latLng, Math.min(near, fits, map.getMaxZoom()))
}

function goToCurrentLocation() {
  if (locationErrorTimer) clearTimeout(locationErrorTimer)
  locationError.value = ''
  if (!navigator.geolocation) {
    showLocationError('unsupported')
    return
  }

  locating.value = true
  navigator.geolocation.getCurrentPosition(
    ({ coords }) => {
      locating.value = false
      showLocation(coords)
      emit('location-found', { latlng: { lat: coords.latitude, lng: coords.longitude } })
    },
    err => {
      locating.value = false
      if (err?.code === 1) {
        // Browsers refuse every request from a page that is not served over HTTPS.
        showLocationError(window.isSecureContext === false ? 'insecure' : 'denied')
      } else {
        showLocationError(err?.code === 3 ? 'timeout' : 'unavailable')
      }
    },
    { enableHighAccuracy: true, timeout: 10000, maximumAge: 30000 },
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
  if (locationErrorTimer) clearTimeout(locationErrorTimer)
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
  locationLayer = null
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
  map.setMaxBounds(bounds || THREE_WORLDS)
  applyZoomFloor(map)
})
</script>

<style>
.c-map-marker-static {
  cursor: default;
}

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

/* Map controls in the bottom-right corner, sized and shaped like Google Maps':
   29px buttons with 8px corners, the zoom pair one box split by a short
   divider. Theme tokens keep them readable in dark mode. */
.map-controls {
  position: absolute;
  bottom: 28px;
  inset-inline-end: 20px;
  z-index: 1000;
  display: flex;
  flex-direction: column;
  gap: 3px;
  align-items: flex-end;
}

.c-map-control {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 29px;
  height: 29px;
  padding: 0;
  border: 0;
  border-radius: 8px;
  background: var(--p-content-background, #ffffff);
  color: var(--p-text-color, #1f1f1f);
  box-shadow:
    0 1px 2px 0 rgba(60, 64, 67, 0.3),
    0 1px 3px 1px rgba(60, 64, 67, 0.15);
  cursor: pointer;
}
.c-map-control:hover:not(:disabled) {
  background: var(--p-content-hover-background, #f2f2f2);
}
.c-map-control:focus-visible {
  outline: 2px solid var(--p-primary-color, #1a73e8);
  outline-offset: 2px;
}
.c-map-control:disabled {
  cursor: default;
}
.c-map-zoom .c-map-control:disabled .c-map-control-icon {
  opacity: 0.35;
}

.c-map-control-icon {
  width: 18px;
  height: 18px;
  flex-shrink: 0;
}
.c-map-control-spinner {
  font-size: 15px;
}

.c-map-zoom {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 29px;
  border-radius: 8px;
  background: var(--p-content-background, #ffffff);
  box-shadow: 0 1px 4px 0 rgba(0, 0, 0, 0.3);
}
.c-map-zoom .c-map-control {
  height: 28px;
  box-shadow: none;
}
.c-map-zoom-in {
  border-radius: 8px 8px 0 0;
}
.c-map-zoom-out {
  border-radius: 0 0 8px 8px;
}
.c-map-zoom-divider {
  display: block;
  width: 19px;
  height: 1px;
  background: var(--p-content-border-color, #e3e3e3);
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

/* The viewer's own position: a blue dot in a white ring, like a phone's map app. */
.c-map-you {
  background: transparent;
  border: 0;
}
.c-map-you span {
  display: block;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: #1a73e8;
  border: 3px solid #ffffff;
  box-shadow:
    0 0 0 1px rgba(0, 0, 0, 0.12),
    0 1px 4px rgba(0, 0, 0, 0.35);
}

/* The locate button turns blue while the map shows the viewer's position. */
.c-map-locate-active .c-map-locate-icon {
  color: #1a73e8;
}

/* Why the viewer's position could not be shown, under the map controls. */
.c-map-location-message {
  position: absolute;
  z-index: 1000;
  bottom: 28px;
  inset-inline-end: 59px;
  max-width: min(320px, calc(100% - 79px));
  padding: 0.5rem 0.75rem;
  border-radius: 0.375rem;
  background: var(--p-content-background);
  color: var(--p-text-color);
  border: 1px solid var(--p-content-border-color);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  font-size: 0.85rem;
  white-space: normal;
  overflow-wrap: break-word;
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
