<template>
  <PageBlock :block="block" :record="record" @refreshBlock="refresh">
    <div class="flex flex-col h-full relative">
      <CLoadingState
        v-if="processing"
        size="sm"
        fill
        class="absolute inset-0 z-10 loading-overlay"
      />

      <CMap
        :center="mapCenter"
        :zoom="zoomStarting"
        :min-zoom="zoomMin"
        :max-zoom="zoomMax"
        :max-bounds="lockedBounds"
        :markers="markers"
        :polygons="polygons"
        :lines="lines"
        :hide-geo-search="hideGeoSearch"
        cluster
        class="h-full w-full"
        @marker-click="onMarkerClick"
      />

      <div
        v-if="feedErrors.length"
        class="absolute top-2 inset-x-2 z-[1000] flex flex-col gap-1.5 pointer-events-none"
      >
        <CNotice
          v-for="(failed, i) in feedErrors"
          :key="i"
          tone="attention"
          class="pointer-events-auto shadow-sm"
          data-test-id="geometry-feed-error"
        >
          <span class="font-medium">{{ $t(`block.geometry.${failed.title}`, failed.params) }}</span>
          <span class="block mt-0.5">
            {{
              failed.detail ? $t(`block.geometry.${failed.detail}`, failed.params) : failed.reason
            }}
          </span>
        </CNotice>
      </div>
    </div>
  </PageBlock>
</template>

<script setup>
import { ref, computed, watch, inject, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { compose } from '@planetcrust/human-js'
import {
  components,
  mapGeo,
  useModuleStore,
  usePageStore,
  useRecordStore,
} from '@planetcrust/human-vue'
import PageBlock from './PageBlock.vue'
import { evaluatePrefilter, usesRecordVariables } from '../../../lib/record-filter'

const { CLoadingState, CMap, CNotice } = components

const props = defineProps({
  block: { type: Object, required: true },
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  record: { type: Object, default: undefined },
})

const $ComposeAPI = inject('$ComposeAPI')
const $Auth = inject('$Auth', {})
const $eventBus = inject('$eventBus', null)
const route = useRoute()
const router = useRouter()
const moduleStore = useModuleStore()
const pageStore = usePageStore()
const recordStore = useRecordStore()

const processing = ref(false)
// The feeds that failed to load, by name, with the server's reason.
const feedErrors = ref([])
const markers = ref([])
const polygons = ref([])
const lines = ref([])

const options = computed(() => props.block.options || {})
const zoomStarting = computed(() => options.value.zoomStarting || 2)
const zoomMin = computed(() => options.value.zoomMin || 0)
const zoomMax = computed(() => options.value.zoomMax || 0)
const hideGeoSearch = computed(() => options.value.hideGeoSearch !== false)

const mapCenter = computed(() => {
  const c = options.value.center
  return Array.isArray(c) && c.length === 2 ? c : [...compose.PageBlockGeometry.defaultCenter]
})

// options.bounds is [[swLat, swLng], [neLat, neLng]], and holds the locked area
// the configurator captured — it caps panning, the starting view stays
// center/zoom.
const lockedBounds = computed(() =>
  options.value.lockBounds ? mapGeo.parseBounds(options.value.bounds) : null,
)

// The dash pattern of a dashed line or polygon edge: 8 px drawn, 6 px gap.
const DASH_PATTERN = '8 6'
// How strongly a polygon with no fill colour of its own is filled with its line colour.
const DEFAULT_FILL_OPACITY = 0.2

// A stored point is {coordinates: [lat, lng]}; numbers written as text are
// read as numbers, and a third (altitude) value is ignored.
function parseCoords(raw) {
  if (!raw) return null
  try {
    const coords = (typeof raw === 'string' ? JSON.parse(raw) : raw)?.coordinates
    if (!Array.isArray(coords) || coords.length < 2 || coords.length > 3) return null
    const latLng = coords.slice(0, 2).map(c => (typeof c === 'string' && c.trim() ? Number(c) : c))
    return latLng.every(c => typeof c === 'number' && Number.isFinite(c)) ? latLng : null
  } catch {
    return null
  }
}

/**
 * Extract all valid [lat,lng] pairs from a record's geometry field
 * (handles multi-value fields).
 */
function recordPoints(record, feed, module) {
  const field = module.fields.find(f => f.name === feed.geometryField)
  if (!field) return []

  const raw = record.values?.[feed.geometryField]
  const values = field.isMulti && Array.isArray(raw) ? raw : [raw]
  return values.map(parseCoords).filter(Boolean)
}

async function loadFeeds() {
  if (!$ComposeAPI) return

  processing.value = true
  try {
    const outMarkers = []
    const outErrors = []
    const outPolygons = []
    const outLines = []
    const feeds = options.value.feeds || []

    for (const feed of feeds) {
      if (feed.resource !== 'compose:record') continue
      if (!feed.options?.moduleID || !feed.geometryField) continue

      let module = moduleStore.getByID(feed.options.moduleID)
      if (!module) {
        try {
          await moduleStore.findByID({
            namespaceID: props.namespace.namespaceID,
            moduleID: feed.options.moduleID,
          })
          module = moduleStore.getByID(feed.options.moduleID)
        } catch {
          continue
        }
      }
      if (!module) continue

      let records = []
      const feedClone = compose.PageBlockGeometry.makeFeed(feed)
      // Only a line's or polygon's points need an order; the server sorts by this field.
      if (feedClone.shape === 'none') feedClone.sortField = ''
      try {
        const prefilter = feedClone.options.prefilter

        if (prefilter) {
          const record = props.record
          const user = $Auth?.user || {}

          if (!record && usesRecordVariables(prefilter)) {
            console.warn(
              'Skipping geometry feed: prefilter uses record variables outside a record page',
            )
            continue
          }

          feedClone.options.prefilter = evaluatePrefilter(prefilter, {
            record,
            user,
            recordID: record?.recordID || '0',
            ownerID: record?.ownedBy || '0',
            userID: user?.userID || '0',
          })
        }

        records = await compose.PageBlockGeometry.RecordFeed(
          $ComposeAPI,
          module,
          props.namespace,
          feedClone,
        )
      } catch (e) {
        const reason = e?.message || String(e)
        const name = module.name || module.handle
        const sortField = feedClone.sortField
        if (sortField && reason.includes(`"${sortField}"`)) {
          // The order field no longer exists: draw the records in their own order and say so.
          outErrors.push({
            title: 'feedSortMissing',
            detail: 'feedSortMissingDetail',
            params: { feed: name, field: sortField },
          })
          feedClone.sortField = ''
          try {
            records = await compose.PageBlockGeometry.RecordFeed(
              $ComposeAPI,
              module,
              props.namespace,
              feedClone,
            )
          } catch (retry) {
            outErrors.push(feedError(name, feed, retry))
            continue
          }
        } else {
          outErrors.push(feedError(name, feed, e))
          continue
        }
      }

      const color = feedClone.options.color
      const feedPoints = []

      for (const r of records) {
        const pts = recordPoints(r, feed, module)
        feedPoints.push(...pts)

        if (feedClone.displayMarker) {
          for (const coords of pts) {
            outMarkers.push({
              value: coords,
              color,
              shape: feedClone.markerShape,
              title: feed.titleField ? r.values?.[feed.titleField] : undefined,
              recordID: r.recordID,
              moduleID: module.moduleID,
              // A module with no record page has nothing for its markers to open.
              clickable: hasRecordPage(module.moduleID),
              canUpdateRecord: r.canUpdateRecord,
            })
          }
        }
      }

      const dashArray = feedClone.dashed ? DASH_PATTERN : undefined
      const title = feedClone.label || module.name || module.handle

      if (feedClone.shape === 'line' && feedPoints.length >= 2) {
        outLines.push({ latLngs: feedPoints, color, dashArray, title })
      }

      if (feedClone.shape === 'polygon' && feedPoints.length >= 3) {
        // A fill colour carries its own alpha; without one the line colour fills faintly.
        const fillColor = feedClone.options.fillColor
        outPolygons.push({
          latLngs: feedPoints,
          color,
          fillColor: fillColor || color,
          fillOpacity: fillColor ? 1 : DEFAULT_FILL_OPACITY,
          dashArray,
          title,
        })
      }
    }

    feedErrors.value = outErrors
    markers.value = outMarkers
    polygons.value = outPolygons
    lines.value = outLines
  } finally {
    processing.value = false
  }
}

// The records of one module among the markers, by title and each once, for the
// opened record's previous/next arrows.
function navigationIDs(moduleID) {
  const own = markers.value
    .filter(m => m.moduleID === moduleID && m.recordID)
    .sort((a, b) => String(a.title ?? '').localeCompare(String(b.title ?? '')))
  return [...new Set(own.map(m => m.recordID))]
}

// A feed that could not be loaded: what failed as the title, why as the detail.
function feedError(name, feed, e) {
  const reason = e?.message || String(e)
  const prefilter = feed.options?.prefilter
  return {
    title: 'feedLoadError',
    detail: prefilter ? 'feedPrefilterError' : '',
    params: { feed: name, prefilter, reason },
    reason,
  }
}

function hasRecordPage(moduleID) {
  return (pageStore.set || []).some(p => p.moduleID === moduleID)
}

/**
 * Marker click → navigate to the record page (same pattern as CalendarBlock).
 */
function onMarkerClick({ marker }) {
  const { recordID, moduleID, canUpdateRecord } = marker || {}
  if (!recordID || !moduleID) return

  const recordPage = (pageStore.set || []).find(p => p.moduleID === moduleID)
  if (!recordPage) return

  recordStore.setNavigationIDs(
    options.value.enableRecordPageNavigation !== false ? navigationIDs(moduleID) : [],
  )

  const displayOption = options.value.displayOption || 'sameTab'
  const isEditMode = options.value.openRecordInEditMode && canUpdateRecord

  if (displayOption === 'modal') {
    const query = {
      ...route.query,
      recordPageID: recordPage.pageID,
      recordID,
    }
    if (isEditMode) {
      query.edit = '1'
    }
    router.push({ query })
    return
  }

  const routeObj = { name: 'page.record', params: { recordID, pageID: recordPage.pageID } }
  if (isEditMode) {
    routeObj.query = { edit: '1' }
  }
  if (displayOption === 'newTab') {
    window.open(router.resolve(routeObj).href)
  } else {
    router.push(routeObj)
  }
}

function refresh() {
  loadFeeds()
}

watch(() => options.value, refresh, { deep: true, immediate: true })
watch(() => props.record?.recordID, refresh)

const offRefetch = $eventBus?.on('refetch-records', refresh)

onBeforeUnmount(() => {
  markers.value = []
  polygons.value = []
  lines.value = []
  offRefetch?.()
})
</script>

<style scoped>
.loading-overlay {
  background: var(--p-mask-background);
}
</style>
