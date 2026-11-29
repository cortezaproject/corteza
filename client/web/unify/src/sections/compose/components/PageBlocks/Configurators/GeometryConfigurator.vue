<template>
  <div class="flex flex-col gap-5">
    <CFormSection :title="$t('block.geometry.viewLabel')">
      <div class="flex flex-col gap-3">
        <CFormGroup
          :label="$t('block.geometry.startingView')"
          :description="
            lockBounds ? $t('block.geometry.boundsLockedHint') : $t('block.geometry.mapHelpText')
          "
        >
          <CMap
            :center="center"
            :zoom="zoomStarting"
            :min-zoom="zoomMin"
            :max-zoom="zoomMax"
            :max-bounds="lockedBounds"
            :polygons="boundsOutline"
            :hide-geo-search="hideGeoSearch"
            hide-current-location-button
            style="height: 40vh"
            @update:center="onMapCenter"
            @update:zoom="onMapZoom"
            @update:bounds="onMapBounds"
          />
        </CFormGroup>

        <CFormGroup
          :label="$t('block.geometry.zoomRange')"
          :description="$t('block.geometry.zoomRangeDescription')"
        >
          <div class="flex items-center gap-4">
            <span class="text-sm text-muted-color whitespace-nowrap">
              {{ $t('block.geometry.zoomMin') }} {{ zoomRange[0] }}
            </span>
            <Slider
              :model-value="zoomRange"
              range
              :min="1"
              :max="20"
              class="flex-1"
              @update:model-value="onZoomRange"
            />
            <span class="text-sm text-muted-color whitespace-nowrap">
              {{ $t('block.geometry.zoomMax') }} {{ zoomRange[1] }}
            </span>
          </div>
        </CFormGroup>

        <div class="grid grid-cols-2 gap-3 items-start">
          <CInputToggleCard
            v-model="hideGeoSearch"
            :label="$t('block.geometry.hideGeoSearch')"
            :description="$t('block.geometry.hideGeoSearchDescription')"
          />
          <CInputToggleCard
            :model-value="lockBounds"
            :label="$t('block.geometry.lockBounds')"
            @update:model-value="onLockBoundsToggle"
          >
            <template #description>
              {{ $t('block.geometry.lockBoundsDescription') }}
              <Button
                v-if="lockBounds"
                :label="$t('block.geometry.updateBounds')"
                :disabled="!boundsDifferFromView"
                size="small"
                severity="secondary"
                class="mt-2"
                @click.stop="updateBoundsToView"
              />
            </template>
          </CInputToggleCard>
        </div>
      </div>
    </CFormSection>

    <CFormSection>
      <div class="grid grid-cols-12 gap-3">
        <CFormGroup :label="$t('block.geometry.displayOption.label')" class="col-span-6">
          <CInputSelect
            v-model="displayOption"
            :options="displayOptions"
            option-label="label"
            option-value="value"
            class="w-full"
          />
        </CFormGroup>

        <CInputToggleCard
          v-model="openRecordInEditMode"
          :label="$t('block.geometry.openRecordInEditMode')"
          :description="$t('block.geometry.openRecordInEditModeDescription')"
          class="col-span-6 col-start-1"
        />

        <CInputToggleCard
          v-model="enableRecordPageNavigation"
          :label="$t('block.geometry.enableRecordPageNavigation')"
          :description="$t('block.geometry.enableRecordPageNavigationDescription')"
          class="col-span-6"
        />
      </div>

      <CFormGroup :label="$t('block.geometry.feeds')">
        <template #actions>
          <Button
            :label="$t('general.label.add')"
            icon="pi pi-plus"
            severity="secondary"
            size="small"
            @click="addFeed"
          />
        </template>

        <CListDetail
          v-model="feedsModel"
          v-model:selected="selectedFeed"
          :empty-message="$t('block.geometry.feedsEmpty')"
        >
          <template #item="{ item: feed, index, selected }">
            <span
              class="block w-full text-sm whitespace-normal break-words"
              :class="selected ? 'text-primary font-medium' : ''"
            >
              {{ feedLabel(feed, index) }}
            </span>
          </template>

          <template #detail="{ item: feed, index: i }">
            <CFormSection :columns="2">
              <CFormGroup :label="$t('block.geometry.feedModule')" required>
                <CInputModule
                  :model-value="feed.options?.moduleID || ''"
                  :namespaceID="namespace?.namespaceID"
                  :placeholder="$t('block.geometry.feedModulePlaceholder')"
                  @update:model-value="onFeedModule(i, $event || '')"
                />
              </CFormGroup>

              <template v-if="feed.options?.moduleID">
                <CFormGroup :label="$t('block.geometry.feedGeometryField')" required>
                  <CInputModuleField
                    :model-value="feed.geometryField || ''"
                    :module-i-d="feed.options?.moduleID"
                    :kinds="['Geometry']"
                    :disabled="!feed.options?.moduleID"
                    @update:model-value="updateFeed(i, 'geometryField', $event || '')"
                  />
                </CFormGroup>

                <CFormGroup :label="$t('block.geometry.feedTitleField')">
                  <CInputModuleField
                    :model-value="feed.titleField || ''"
                    :module-i-d="feed.options?.moduleID"
                    :kinds="['String', 'Email', 'Url']"
                    :disabled="!feed.options?.moduleID"
                    @update:model-value="updateFeed(i, 'titleField', $event || '')"
                  />
                </CFormGroup>

                <CFormGroup :label="$t('block.geometry.feedColor')">
                  <CInputColorPicker
                    :model-value="feed.options?.color || getPrimaryColor()"
                    show-text
                    @update:model-value="updateFeedOption(i, 'color', $event)"
                  />
                </CFormGroup>
              </template>
            </CFormSection>

            <CFormGroup :label="$t('block.geometry.feedPrefilter')">
              <CInputExpression
                :ref="el => (prefilterInputs[i] = el)"
                :model-value="feed.options?.prefilter || ''"
                dialect="ql"
                :scope="scope"
                :query-fields="getFields(feed.options?.moduleID)"
                :placeholder="$t('block.geometry.feedPrefilterPlaceholder')"
                @update:model-value="updateFeedOption(i, 'prefilter', $event || '')"
              />
              <CExpressionHint :scope="scope" @insert="prefilterInputs[i]?.insert($event)" />
            </CFormGroup>

            <CFormGroup :label="$t('block.geometry.recordFeed.displayLabel')">
              <div class="grid grid-cols-2 gap-3 items-end">
                <CCheckbox
                  :model-value="feed.displayMarker !== false"
                  :input-id="`marker-${i}`"
                  :label="$t('block.geometry.displayMarker')"
                  class="self-center"
                  @update:model-value="updateFeed(i, 'displayMarker', $event)"
                />
                <CFormGroup :label="$t('block.geometry.recordFeed.markerShape')">
                  <CInputSelect
                    :model-value="feed.markerShape || 'pin'"
                    :options="markerShapeOptions"
                    option-label="label"
                    option-value="value"
                    :disabled="feed.displayMarker === false"
                    :input-id="`marker-shape-${i}`"
                    class="w-full"
                    @update:model-value="updateFeed(i, 'markerShape', $event)"
                  />
                </CFormGroup>

                <CFormGroup
                  :label="$t('block.geometry.recordFeed.connect')"
                  :description="$t('block.geometry.recordFeed.connectDescription')"
                >
                  <CInputSelect
                    :model-value="feedShape(feed)"
                    :options="connectOptions"
                    option-label="label"
                    option-value="value"
                    :input-id="`connect-${i}`"
                    class="w-full"
                    @update:model-value="onFeedShape(i, $event)"
                  />
                </CFormGroup>
                <CCheckbox
                  :model-value="!!feed.dashed"
                  :input-id="`dashed-${i}`"
                  :label="$t('block.geometry.recordFeed.dashed')"
                  :disabled="feedShape(feed) === 'none'"
                  class="self-center"
                  @update:model-value="updateFeed(i, 'dashed', $event)"
                />
              </div>
            </CFormGroup>

            <CFormGroup
              v-if="feedShape(feed) === 'line' && feed.options?.moduleID"
              :label="$t('block.geometry.recordFeed.sortField')"
              :description="$t('block.geometry.recordFeed.sortFieldDescription')"
            >
              <CInputModuleField
                :model-value="feed.sortField || ''"
                :module-i-d="feed.options?.moduleID"
                :placeholder="$t('block.geometry.recordFeed.sortFieldPlaceholder')"
                @update:model-value="updateFeed(i, 'sortField', $event || '')"
              />
            </CFormGroup>

            <CFormSection v-if="feedShape(feed) === 'polygon'" :columns="2">
              <CFormGroup :label="$t('block.geometry.recordFeed.fillColor')">
                <CInputColorPicker
                  :model-value="feed.options?.fillColor || feed.options?.color || getPrimaryColor()"
                  show-text
                  @update:model-value="updateFeedOption(i, 'fillColor', $event)"
                />
              </CFormGroup>
              <CFormGroup
                :label="
                  $t('block.geometry.recordFeed.fillOpacity', {
                    percent: Math.round(fillOpacity(feed) * 100),
                  })
                "
              >
                <Slider
                  :model-value="Math.round(fillOpacity(feed) * 100)"
                  :min="0"
                  :max="100"
                  :step="5"
                  class="mt-3"
                  @update:model-value="updateFeedOption(i, 'fillOpacity', $event / 100)"
                />
              </CFormGroup>
            </CFormSection>
          </template>
        </CListDetail>
      </CFormGroup>
    </CFormSection>
  </div>
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { components, mapGeo, useModuleStore } from '@planetcrust/human-vue'
import { compose } from '@planetcrust/human-js'
import { useI18n } from 'vue-i18n'
import { useExpressionScope } from '@/sections/compose/composables/useExpressionScope'

const { CInputColorPicker, CInputExpression, CInputSelect, CInputToggleCard, CMap } = components

const { t } = useI18n()
const moduleStore = useModuleStore()

const props = defineProps({
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
})

const prefilterInputs = ref([])
const { scope } = useExpressionScope({ page: computed(() => props.page) })

const block = inject('blockDraft')

const displayOptions = [
  { value: 'sameTab', label: t('block.geometry.displayOption.sameTab') },
  { value: 'newTab', label: t('block.geometry.displayOption.newTab') },
  { value: 'modal', label: t('block.geometry.displayOption.modal') },
]

const markerShapeOptions = ['pin', 'circle', 'square', 'triangle', 'star'].map(value => ({
  value,
  label: t(`block.geometry.recordFeed.markerShapes.${value}`),
}))

const connectOptions = ['none', 'line', 'polygon'].map(value => ({
  value,
  label: t(`block.geometry.recordFeed.connectOptions.${value}`),
}))

// A feed saved before `shape` existed says the same through `displayPolygon`.
function feedShape(feed) {
  if (['none', 'line', 'polygon'].includes(feed.shape)) return feed.shape
  return feed.displayPolygon ? 'polygon' : 'none'
}

function fillOpacity(feed) {
  const v = Number(feed.options?.fillOpacity)
  return Number.isFinite(v) ? Math.min(1, Math.max(0, v)) : 0.2
}

// Default feed colour follows the live theme primary so it doesn't drift
// from a customized brand colour; the brand hex is kept only as the
// defensive fallback for when the CSS var isn't available.
function getPrimaryColor() {
  return (
    getComputedStyle(document.documentElement).getPropertyValue('--p-primary-color').trim() ||
    '#E56B5B'
  )
}

function getFields(moduleID) {
  if (!moduleID) return []
  const mod = moduleStore.getByID(moduleID)
  return mod?.fields || []
}

function updateOptions(patch) {
  if (!block.value.options) block.value.options = {}
  Object.assign(block.value.options, patch)
}

const hideGeoSearch = computed({
  get: () => block.value.options?.hideGeoSearch ?? true,
  set: v => updateOptions({ hideGeoSearch: v }),
})

const displayOption = computed({
  get: () => block.value.options?.displayOption || 'sameTab',
  set: v => updateOptions({ displayOption: v }),
})

const openRecordInEditMode = computed({
  get: () => !!block.value.options?.openRecordInEditMode,
  set: v => updateOptions({ openRecordInEditMode: v }),
})

const enableRecordPageNavigation = computed({
  get: () => block.value.options?.enableRecordPageNavigation !== false,
  set: v => updateOptions({ enableRecordPageNavigation: v }),
})

// center: [lat, lng]
const center = computed(() => {
  const c = block.value.options?.center
  return Array.isArray(c) && c.length === 2 ? c : [...compose.PageBlockGeometry.defaultCenter]
})

const zoomStarting = computed(() => block.value.options?.zoomStarting ?? 2)

function onMapCenter(center) {
  const rounded = mapGeo.roundLatLng(center)
  if (rounded) updateOptions({ center: rounded })
}

function onMapZoom(z) {
  updateOptions({ zoomStarting: z })
}
const zoomMin = computed(() => block.value.options?.zoomMin ?? 1)
const zoomMax = computed(() => block.value.options?.zoomMax ?? 18)

// One control for both ends: a min above the max is not a configuration
// anybody wants, and a range slider cannot express it.
const zoomRange = computed(() => [zoomMin.value, zoomMax.value])

function onZoomRange([min, max]) {
  updateOptions({ zoomMin: min, zoomMax: max })
}

const lockBounds = computed(() => !!block.value.options?.lockBounds)

// options.bounds is [[swLat, swLng], [neLat, neLng]], and holds the locked area
// only — unlocking clears it.
const lockedBounds = computed(() =>
  lockBounds.value ? mapGeo.parseBounds(block.value.options?.bounds) : null,
)

// Outlines the locked area, which stays visible when zooming out past it.
const boundsOutline = computed(() => {
  const ring = mapGeo.boundsRing(lockedBounds.value)
  if (!ring) return []
  return [
    {
      latLngs: ring,
      color: getPrimaryColor(),
      weight: 2,
      dashArray: '6 4',
      fillOpacity: 0.05,
      interactive: false,
    },
  ]
})

// The map's live viewport, reported by CMap on ready and on every move.
const currentMapBounds = ref(null)

function onMapBounds(b) {
  currentMapBounds.value = b
}

// While locked the map can still be zoomed, so the view and the saved area
// drift apart; the update button is offered only when they actually have.
const boundsDifferFromView = computed(
  () =>
    lockBounds.value &&
    !!currentMapBounds.value &&
    !mapGeo.sameBounds(mapGeo.roundBounds(currentMapBounds.value), lockedBounds.value),
)

// Capturing an area also raises the zoom floor to the zoom it was captured at:
// below that the map would show ground outside the area. The map enforces this
// on its own, so the option is written to keep the number beside it honest.
function captureView() {
  const bounds = mapGeo.roundBounds(currentMapBounds.value)
  return bounds ? { bounds, zoomMin: zoomStarting.value } : {}
}

function updateBoundsToView() {
  updateOptions(captureView())
}

// Locking captures the area on screen right now; unlocking drops it, since a
// map with nothing to bound it has no area to remember.
function onLockBoundsToggle(v) {
  if (!v) {
    updateOptions({ lockBounds: false, bounds: null })
    return
  }

  updateOptions({ lockBounds: true, ...captureView() })
}

// --- Feeds ---
const feeds = computed(() => block.value.options?.feeds || [])

function writeFeeds(next) {
  updateOptions({ feeds: next })
}

const feedsModel = computed({
  get: () => feeds.value,
  set: writeFeeds,
})

const selectedFeed = ref(0)

// A feed is named by its module until it has one.
function feedLabel(feed, index) {
  const module = feed.options?.moduleID && moduleStore.getByID(feed.options.moduleID)
  return module?.name || `${t('block.geometry.feed')} ${index + 1}`
}

function addFeed() {
  writeFeeds([
    ...feeds.value,
    {
      resource: 'compose:record',
      titleField: '',
      geometryField: '',
      displayMarker: true,
      displayPolygon: false,
      markerShape: 'pin',
      shape: 'none',
      dashed: false,
      sortField: '',
      options: {
        moduleID: '',
        color: getPrimaryColor(),
        prefilter: '',
        fillColor: '',
        fillOpacity: 0.2,
      },
    },
  ])
  selectedFeed.value = feeds.value.length - 1
}

function updateFeed(i, key, value) {
  const next = [...feeds.value]
  next[i] = { ...next[i], [key]: value }
  writeFeeds(next)
}

// The shape and the older polygon switch are written together, so a block read
// by either stays consistent.
function onFeedShape(i, shape) {
  const next = [...feeds.value]
  next[i] = { ...next[i], shape, displayPolygon: shape === 'polygon' }
  writeFeeds(next)
}

// The geometry and title fields name fields of the feed's module
function onFeedModule(i, moduleID) {
  const feed = feeds.value[i]
  if ((feed.options?.moduleID || '') === moduleID) return
  const next = [...feeds.value]
  next[i] = {
    ...feed,
    geometryField: '',
    titleField: '',
    sortField: '',
    options: { ...(feed.options || {}), moduleID },
  }
  writeFeeds(next)
}

function updateFeedOption(i, key, value) {
  const next = [...feeds.value]
  const feed = next[i]
  next[i] = {
    ...feed,
    options: { ...(feed.options || {}), [key]: value },
  }
  writeFeeds(next)
}
</script>
