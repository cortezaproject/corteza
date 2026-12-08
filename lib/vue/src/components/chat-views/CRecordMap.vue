<template>
  <div ref="rootEl" data-test-id="chat-view-map">
    <div
      class="border-t border-surface"
      :class="strip ? 'h-36' : 'h-64'"
      @pointerdown="onPointerDown"
    >
      <CMap
        class="w-full h-full"
        :markers="map.pins"
        hide-geo-search
        hide-current-location-button
        @ready="onReady"
        @marker-click="onPin"
      />
    </div>
    <div
      v-if="!strip && map.legend.length"
      class="flex flex-wrap gap-x-4 gap-y-1 px-4 py-2 border-t border-surface text-xs text-muted-color"
      data-test-id="chat-view-map-legend"
    >
      <span v-for="l in map.legend" :key="l.label" class="inline-flex items-center gap-1.5">
        <span class="inline-block w-2.5 h-2.5 rounded-full" :style="{ background: l.color }" />
        {{ l.label }}
      </span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { defineAsyncComponent, onBeforeUnmount, onMounted, ref } from 'vue'
import { type Pin, type RecordMap, boundsOf } from './recordMap'

// A lookup's records as pins on the shared map, fitted to them when it opens,
// with the statuses they are coloured by beneath. The wheel scrolls the chat
// rather than zooming, and a resize fits it again until the person has
// touched it. A pin opens its record through `open`. A strip is the
// short map under a record card, without the legend.
defineOptions({ name: 'CRecordMap' })

const CMap = defineAsyncComponent(() => import('../map/CMap.vue'))

const props = withDefaults(defineProps<{ map: RecordMap; strip?: boolean }>(), { strip: false })

const emit = defineEmits<{ open: [recordID: string] }>()

// The closest a fit zooms, so one pin shows its town rather than its street.
// The room above the pins is a pin's height, since a pin stands on its point,
// and the room on the right clears the zoom buttons.
const fitZoomMax = 13

type LeafletMap = {
  scrollWheelZoom: { disable: () => void }
  fitBounds: (b: unknown, o: unknown) => void
  invalidateSize: () => void
}

const rootEl = ref<HTMLElement>()
let leaflet: LeafletMap | undefined
let moved = false
let resizeObserver: ResizeObserver | undefined

function onReady(map: LeafletMap) {
  leaflet = map
  map.scrollWheelZoom.disable()
  fit(map)
}

function fit(map: LeafletMap) {
  const box = boundsOf(props.map.pins)
  if (box) {
    map.fitBounds(box, {
      paddingTopLeft: [24, 48],
      paddingBottomRight: [48, 16],
      maxZoom: fitZoomMax,
      animate: false,
    })
  }
}

onMounted(() => {
  if (!rootEl.value || typeof ResizeObserver === 'undefined') return
  resizeObserver = new ResizeObserver(() => {
    if (!leaflet || moved) return
    leaflet.invalidateSize()
    fit(leaflet)
  })
  resizeObserver.observe(rootEl.value)
})

onBeforeUnmount(() => resizeObserver?.disconnect())

// A map the person has moved keeps its view through resizes
function onPointerDown() {
  moved = true
}

function onPin({ marker }: { marker: Pin }) {
  if (marker?.recordID) emit('open', marker.recordID)
}
</script>
