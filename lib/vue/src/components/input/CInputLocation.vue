<template>
  <div class="flex flex-col gap-2">
    <div class="flex gap-2 items-center overflow-hidden">
      <InputGroup class="flex-1 min-w-0">
        <!-- novalidate: these inner inputs commit on blur; letting them register
             with an enclosing FormField triggers validation per keystroke while
             the bound value is still stale -->
        <InputNumber
          :model-value="latitude"
          :disabled="disabled"
          :step="0.000001"
          :max-fraction-digits="7"
          :placeholder="$t('field.kind.geometry.latitude')"
          :form-control="{ novalidate: true }"
          class="flex-1 min-w-0"
          @update:model-value="onLatChange"
        />
        <InputNumber
          :model-value="longitude"
          :disabled="disabled"
          :step="0.000001"
          :max-fraction-digits="7"
          :placeholder="$t('field.kind.geometry.longitude')"
          :form-control="{ novalidate: true }"
          class="flex-1 min-w-0"
          @update:model-value="onLngChange"
        />
        <InputGroupAddon v-if="!disabled && hasValue">
          <Button
            v-tooltip.top="$t('general.label.clear')"
            icon="pi pi-times"
            text
            severity="secondary"
            class="!p-2"
            @click="clearValue"
          />
        </InputGroupAddon>
      </InputGroup>
      <Button
        v-tooltip.top="$t('field.kind.geometry.tooltip.openMap')"
        icon="pi pi-map"
        text
        severity="primary"
        :disabled="disabled"
        class="flex-shrink-0"
        @click="openMap"
      />
      <Button
        v-if="!hideCurrentLocationButton"
        v-tooltip.top="$t('field.kind.geometry.tooltip.useCurrentLocation')"
        :aria-label="$t('field.kind.geometry.tooltip.useCurrentLocation')"
        text
        severity="primary"
        :disabled="disabled"
        :loading="locating"
        :aria-busy="locating"
        class="flex-shrink-0 c-input-location-locate"
        @click="useCurrentLocation()"
      >
        <template #icon>
          <!-- The crosshair the map's own location button shows. -->
          <svg viewBox="0 0 24 24" aria-hidden="true" class="c-input-location-icon">
            <path
              fill="currentColor"
              d="M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8zm8.94 3A8.99 8.99 0 0 0 13 3.06V1h-2v2.06A8.99 8.99 0 0 0 3.06 11H1v2h2.06A8.99 8.99 0 0 0 11 20.94V23h2v-2.06A8.99 8.99 0 0 0 20.94 13H23v-2h-2.06zM12 19a7 7 0 1 1 0-14 7 7 0 0 1 0 14z"
            />
          </svg>
        </template>
      </Button>
    </div>

    <div v-if="locationError" class="c-input-location-message" role="status">
      {{ locationError }}
    </div>

    <CDialog
      v-model:visible="showMapDialog"
      :title="dialogHeader"
      :pt="{
        root: 'flex flex-col',
        content: 'flex flex-col flex-1 min-h-0 p-0',
      }"
      @after-show="mapComponentRef?.invalidateSize()"
      @hide="cancelMap"
      :style="{ height: '80vh' }"
      size="xl"
    >
      <CMap
        ref="mapComponentRef"
        :center="dialogCenter"
        :zoom="dialogZoom"
        :markers="dialogMarkers"
        :max-bounds="bounds || null"
        :hide-geo-search="hideGeoSearch"
        :hide-current-location-button="hideCurrentLocationButton"
        class="flex-1 min-h-0 w-full"
        @map-click="onMapClick"
        @marker-click="onMarkerClick"
        @location-found="onLocationFound"
      />

      <template #footer>
        <div class="flex items-center text-muted-color text-sm me-auto">
          {{ $t('field.kind.geometry.clickToPlaceMarker') }}
        </div>
        <Button
          :label="$t('general.label.cancel')"
          severity="secondary"
          text
          size="small"
          @click="cancelMap"
        />
        <Button
          :label="$t('general.label.save')"
          severity="primary"
          size="small"
          @click="saveMapValue"
        />
      </template>
    </CDialog>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import CMap from '../map/CMap.vue'
import { LOCATE_OPTIONS, LOCATION_MESSAGE_MS, locationErrorReason } from '../map/locate'

const { t: $t } = useI18n()

const props = defineProps({
  // GeoJSON Point — { type: 'Point', coordinates: [lng, lat] } — or null
  modelValue: { type: Object, default: null },
  disabled: { type: Boolean, default: false },
  hideGeoSearch: { type: Boolean, default: false },
  hideCurrentLocationButton: { type: Boolean, default: false },
  prefillWithCurrentLocation: { type: Boolean, default: false },
  // initialCenter is [lat, lng] (Leaflet convention) for the map dialog
  initialCenter: { type: Array, default: () => [30, 30] },
  initialZoom: { type: Number, default: 3 },
  bounds: { type: Array, default: null },
  dialogHeader: { type: String, default: '' },
})

const emit = defineEmits(['update:modelValue'])

const showMapDialog = ref(false)
const mapComponentRef = ref(null)

// Dialog-local working copy: GeoJSON coordinates [lng, lat] or null
const draftCoords = ref(null)

// View (center/zoom) is snapshotted on dialog open and NEVER updated from the
// draft afterwards. If we let it follow draftCoords, removing a marker would
// fall back to initialCenter/initialZoom and visibly jump/zoom the map.
const dialogCenter = ref([30, 30])
const dialogZoom = ref(3)

// A point needs both coordinates, so a half-entered one has no representation in
// the model and entering latitude alone emits null. Hold what was typed locally
// until the pair completes, or the second keystroke has nothing to pair with.
const typedLng = ref(null)
const typedLat = ref(null)

const longitude = computed(() => props.modelValue?.coordinates?.[0] ?? typedLng.value)
const latitude = computed(() => props.modelValue?.coordinates?.[1] ?? typedLat.value)
// Either coordinate alone is still worth a clear button.
const hasValue = computed(() => latitude.value != null || longitude.value != null)

function round7(n) {
  return Math.round(n * 1e7) / 1e7
}

function buildPoint(lng, lat) {
  if (lng == null || lat == null || Number.isNaN(lng) || Number.isNaN(lat)) {
    return null
  }
  return { type: 'Point', coordinates: [round7(lng), round7(lat)] }
}

// Every path that sets a coordinate goes through here, so the retained pair
// never drifts from what the model was last told.
function emitValue(lng, lat) {
  typedLng.value = lng ?? null
  typedLat.value = lat ?? null
  emit('update:modelValue', buildPoint(lng, lat))
}

function onLatChange(val) {
  emitValue(longitude.value, val)
}

function onLngChange(val) {
  emitValue(val, latitude.value)
}

function clearValue() {
  emitValue(null, null)
}

function openMap() {
  draftCoords.value = props.modelValue?.coordinates ? [...props.modelValue.coordinates] : null
  // Snapshot view once — based on the value at open time, not the live draft.
  if (props.modelValue?.coordinates) {
    const [lng, lat] = props.modelValue.coordinates
    dialogCenter.value = [lat, lng]
    dialogZoom.value = 13
  } else {
    dialogCenter.value = props.initialCenter
    dialogZoom.value = props.initialZoom
  }
  showMapDialog.value = true
}

const dialogMarkers = computed(() => {
  if (!draftCoords.value) return []
  const [lng, lat] = draftCoords.value
  // No `color` — falls through to L.marker so we get leaflet's default
  // teardrop pin (proper marker that stays visually anchored at any zoom).
  return [{ value: [lat, lng] }]
})

function onMapClick(e) {
  const { lat, lng } = e.latlng || {}
  if (lat == null || lng == null) return
  draftCoords.value = [round7(lng), round7(lat)]
}

function onLocationFound(e) {
  onMapClick(e)
}

function onMarkerClick() {
  draftCoords.value = null
}

function saveMapValue() {
  if (draftCoords.value) {
    const [lng, lat] = draftCoords.value
    emitValue(lng, lat)
  } else {
    emitValue(null, null)
  }
  showMapDialog.value = false
  draftCoords.value = null
}

function cancelMap() {
  draftCoords.value = null
  showMapDialog.value = false
}

const locating = ref(false)
const locationError = ref('')
let locationErrorTimer = null

function showLocationError(reason) {
  if (locationErrorTimer) clearTimeout(locationErrorTimer)
  locationError.value = $t(`field.kind.geometry.location.${reason}`)
  locationErrorTimer = setTimeout(() => {
    locationError.value = ''
    locationErrorTimer = null
  }, LOCATION_MESSAGE_MS)
}

// Asked from the button, a failure is explained; the prefill on opening stays silent.
function useCurrentLocation({ quiet = false } = {}) {
  if (locationErrorTimer) clearTimeout(locationErrorTimer)
  locationError.value = ''
  if (!navigator.geolocation) {
    if (!quiet) showLocationError('unsupported')
    return
  }

  locating.value = true
  navigator.geolocation.getCurrentPosition(
    ({ coords }) => {
      locating.value = false
      emitValue(coords.longitude, coords.latitude)
    },
    err => {
      locating.value = false
      if (!quiet) showLocationError(locationErrorReason(err))
    },
    LOCATE_OPTIONS,
  )
}

onMounted(() => {
  if (props.prefillWithCurrentLocation && !hasValue.value) {
    useCurrentLocation({ quiet: true })
  }
})

onBeforeUnmount(() => {
  if (locationErrorTimer) clearTimeout(locationErrorTimer)
})
</script>

<style>
/* A Button's #icon slot lays its content out in a row and shrinks an <svg>. */
.c-input-location-icon {
  width: 1.125rem;
  height: 1.125rem;
  flex-shrink: 0;
}

.c-input-location-message {
  padding: 0.5rem 0.75rem;
  border-radius: 0.375rem;
  background: var(--p-content-background);
  color: var(--p-text-color);
  border: 1px solid var(--p-content-border-color);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  font-size: 0.85rem;
  white-space: normal;
  overflow-wrap: break-word;
}
</style>
