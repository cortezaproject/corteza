<template>
  <div class="flex flex-col gap-4">
    <CFormSection :title="$t('block.calendar.viewLabel')">
      <CFormSection :columns="2">
        <CInputChoices
          multiple
          layout="row"
          :model-value="enabledViews"
          :label="$t('block.calendar.view.enabled')"
          :options="viewOptions"
          :disabled="isHeaderHidden"
          input-id="view"
          @update:model-value="updateHeader('views', $event)"
        />

        <CFormGroup
          :label="$t('block.calendar.view.default')"
          :description="$t('block.calendar.view.footnote')"
        >
          <CInputSelect
            :model-value="localOptions.defaultView"
            :options="viewOptions"
            option-label="label"
            option-value="value"
            class="w-full"
            @update:model-value="updateOption('defaultView', $event)"
          />
        </CFormGroup>

        <div class="flex flex-col gap-3">
          <CFormGroup :label="$t('block.calendar.view.onEventClick')">
            <CInputSelect
              :model-value="localOptions.eventDisplayOption || 'sameTab'"
              :options="eventDisplayOptions"
              option-label="label"
              option-value="value"
              class="w-full"
              @update:model-value="updateOption('eventDisplayOption', $event)"
            />
          </CFormGroup>

          <CInputToggleCard
            :model-value="!!localOptions.openRecordInEditMode"
            :label="$t('block.calendar.view.openRecordInEditMode')"
            :description="$t('block.calendar.view.openRecordInEditModeDescription')"
            @update:model-value="updateOption('openRecordInEditMode', $event)"
          />

          <CInputToggleCard
            :model-value="localOptions.enableRecordPageNavigation !== false"
            :label="$t('block.calendar.view.enableRecordPageNavigation')"
            :description="$t('block.calendar.view.enableRecordPageNavigationDescription')"
            @update:model-value="updateOption('enableRecordPageNavigation', $event)"
          />
        </div>

        <CFormGroup :label="$t('block.calendar.calendarHeader')">
          <div class="flex flex-col gap-2">
            <CCheckbox
              v-model="headerHide"
              input-id="hide-header"
              :label="$t('block.calendar.hideHeader')"
            />
            <CCheckbox
              v-model="headerHidePrevNext"
              input-id="hide-nav"
              :disabled="isHeaderHidden"
              :label="$t('block.calendar.hideNavigation')"
            />
            <CCheckbox
              v-model="headerHideToday"
              input-id="hide-today"
              :disabled="isHeaderHidden"
              :label="$t('block.calendar.hideToday')"
            />
            <CCheckbox
              v-model="headerHideTitle"
              input-id="hide-title"
              :disabled="isHeaderHidden"
              :label="$t('block.calendar.hideTitle')"
            />
          </div>
        </CFormGroup>
      </CFormSection>
    </CFormSection>

    <CFormSection>
      <CFormGroup :label="$t('block.calendar.feeds')">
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
          :empty-message="$t('block.calendar.feedsEmpty')"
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
              <CFormGroup :label="$t('block.calendar.eventSource')" class="md:col-span-2">
                <CInputSelect
                  :model-value="feed.resource || feedResources.record"
                  :options="feedSourceOptions"
                  option-label="label"
                  option-value="value"
                  class="w-full"
                  @update:model-value="feed.resource = $event"
                />
              </CFormGroup>

              <!-- Module and field mapping describe a record feed; a reminder
                 feed carries its own dates and title. -->
              <template v-if="isRecordFeed(feed)">
                <CFormGroup :label="$t('block.calendar.recordFeed.moduleLabel')" required>
                  <CInputModule
                    :model-value="feed.options?.moduleID"
                    :namespaceID="namespace?.namespaceID"
                    :placeholder="$t('block.calendar.recordFeed.modulePlaceholder')"
                    @update:model-value="onModuleChange(feed, $event)"
                  />
                </CFormGroup>

                <template v-if="feed.options?.moduleID">
                  <CFormGroup :label="$t('block.calendar.recordFeed.titleLabel')">
                    <CInputModuleField
                      v-model="feed.titleField"
                      :module-i-d="feed.options?.moduleID"
                      :kinds="['String', 'Email', 'Url']"
                      :placeholder="$t('block.calendar.recordFeed.titlePlaceholder')"
                      :disabled="!feed.options?.moduleID"
                    />
                  </CFormGroup>

                  <CFormGroup
                    :label="$t('block.calendar.recordFeed.eventStartFieldLabel')"
                    required
                  >
                    <CInputModuleField
                      v-model="feed.startField"
                      :module-i-d="feed.options?.moduleID"
                      :kinds="['DateTime']"
                      exclude-multi
                      include-system
                      :placeholder="$t('block.calendar.recordFeed.eventStartFieldPlaceholder')"
                      :disabled="!feed.options?.moduleID"
                    />
                  </CFormGroup>

                  <CFormGroup :label="$t('block.calendar.recordFeed.eventEndFieldLabel')">
                    <CInputModuleField
                      v-model="feed.endField"
                      :module-i-d="feed.options?.moduleID"
                      :kinds="['DateTime']"
                      exclude-multi
                      include-system
                      :placeholder="$t('block.calendar.recordFeed.eventEndFieldPlaceholder')"
                      :disabled="!feed.options?.moduleID || feed.allDay"
                    />
                    <CCheckbox
                      v-model="feed.allDay"
                      :input-id="`all-day-${i}`"
                      class="mt-1"
                      :label="$t('block.calendar.recordFeed.eventAllDay')"
                    />
                  </CFormGroup>

                  <CFormGroup
                    :label="$t('block.calendar.recordFeed.prefilterLabel')"
                    class="md:col-span-2"
                  >
                    <CInputExpression
                      :ref="el => (prefilterInputs[i] = el)"
                      v-model="feed.options.prefilter"
                      dialect="ql"
                      :scope="scope"
                      :query-fields="moduleFields(feed.options?.moduleID)"
                      :placeholder="$t('block.calendar.recordFeed.prefilterPlaceholder')"
                    />
                    <CExpressionHint :scope="scope" @insert="prefilterInputs[i]?.insert($event)" />
                  </CFormGroup>
                </template>
              </template>

              <CFormGroup :label="$t('block.calendar.colorLabel')" class="md:col-span-2">
                <div class="flex flex-col gap-2">
                  <CSegmented
                    v-if="sourceOffer(feed, feedModule(feed))"
                    :options="colorSourceOptions(feed)"
                    :model-value="colorSourceOf(feed)"
                    :test-id="`calendar-color-source-${i}`"
                    @update:model-value="feed.options.colorSource = $event"
                  />

                  <div
                    v-if="followsFullSource(feed)"
                    class="flex flex-wrap items-center gap-2"
                    :data-test-id="`calendar-source-identity-${i}`"
                  >
                    <CTypeChip
                      :icon="sourceIdentity(feed, feedModule(feed)).icon"
                      :hue="sourceIdentity(feed, feedModule(feed)).hue"
                      :label="feedLabel(feed, i)"
                    />
                    <span class="text-sm text-muted-color">
                      {{ $t('block.calendar.colorSource.followsHint') }}
                    </span>
                  </div>

                  <template v-else>
                    <CInputColorPicker
                      :model-value="feed.options?.color || getPrimaryColor()"
                      show-text
                      @update:model-value="feed.options.color = $event"
                    />
                    <span
                      v-if="colorSourceOf(feed) === 'module'"
                      class="text-sm text-muted-color"
                      :data-test-id="`calendar-icon-only-hint-${i}`"
                    >
                      {{ $t('block.calendar.colorSource.iconOnlyHint') }}
                    </span>
                  </template>
                </div>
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
import { compose } from '@planetcrust/human-js'
import { components } from '@planetcrust/human-vue'
import { useModuleStore } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { useExpressionScope } from '@/sections/compose/composables/useExpressionScope'
import { sourceIdentity, sourceOffer } from '@/sections/compose/lib/calendar-feed-identity'

const {
  CInputColorPicker,
  CInputExpression,
  CInputSelect,
  CInputToggleCard,
  CSegmented,
  CTypeChip,
} = components

const { t } = useI18n()
const moduleStore = useModuleStore()

const props = defineProps({
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
})

const prefilterInputs = ref([])
const { scope } = useExpressionScope({ page: computed(() => props.page) })

// Fields of the module this row queries — bare identifiers in its filter.
function moduleFields(moduleID) {
  return (moduleID && moduleStore.getByID(moduleID)?.fields) || []
}

const block = inject('blockDraft')

const localOptions = computed(() => block.value.options || {})

const availableViews = computed(() => compose.PageBlockCalendar.availableViews())

const viewOptions = computed(() =>
  availableViews.value.map(v => ({
    value: v,
    label: t(`block.calendar.view.${v}`),
  })),
)

const eventDisplayOptions = computed(() => [
  { value: 'sameTab', label: t('block.calendar.view.openInSameTab') },
  { value: 'newTab', label: t('block.calendar.view.openInNewTab') },
  { value: 'modal', label: t('block.calendar.view.openInModal') },
])

const feeds = computed(() => localOptions.value.feeds || [])

const feedsModel = computed({
  get: () => feeds.value,
  set: v => updateOption('feeds', v),
})

const selectedFeed = ref(0)

// A record feed is named by its module, a reminder feed by its source.
function feedLabel(feed, index) {
  if (!isRecordFeed(feed)) {
    return feedSourceOptions.value.find(o => o.value === feed.resource)?.label || ''
  }
  const module = feed.options?.moduleID && moduleStore.getByID(feed.options.moduleID)
  return module?.name || `${t('block.calendar.source.label')} ${index + 1}`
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

const isHeaderHidden = computed(() => localOptions.value.header?.hide || false)

// Header toggle v-model helpers
const headerHide = computed({
  get: () => localOptions.value.header?.hide || false,
  set: v => updateHeader('hide', v),
})
const headerHidePrevNext = computed({
  get: () => localOptions.value.header?.hidePrevNext || false,
  set: v => updateHeader('hidePrevNext', v),
})
const headerHideToday = computed({
  get: () => localOptions.value.header?.hideToday || false,
  set: v => updateHeader('hideToday', v),
})
const headerHideTitle = computed({
  get: () => localOptions.value.header?.hideTitle || false,
  set: v => updateHeader('hideTitle', v),
})

const enabledViews = computed(() => localOptions.value.header?.views || [])

function updateHeader(key, value) {
  const currentHeader = { ...(localOptions.value.header || {}) }
  currentHeader[key] = value
  updateOption('header', currentHeader)
}

function updateOption(key, value) {
  if (!block.value.options) block.value.options = {}
  block.value.options[key] = value
}

// A feed's module, or none for a reminder feed.
function feedModule(feed) {
  return isRecordFeed(feed) ? moduleStore.getByID(feed.options?.moduleID) : null
}

// The source the feed draws from as shown: following its module only while
// the module has an icon or colour to follow.
function colorSourceOf(feed) {
  return sourceOffer(feed, feedModule(feed)) && feed.options?.colorSource === 'module'
    ? 'module'
    : 'custom'
}

function followsFullSource(feed) {
  return colorSourceOf(feed) === 'module' && sourceOffer(feed, feedModule(feed)) === 'full'
}

function colorSourceOptions(feed) {
  const offer = sourceOffer(feed, feedModule(feed))
  const follow = !isRecordFeed(feed) ? 'reminder' : offer === 'icon' ? 'moduleIcon' : 'module'
  return [
    { value: 'module', label: t(`block.calendar.colorSource.${follow}`) },
    { value: 'custom', label: t('block.calendar.colorSource.custom') },
  ]
}

// A new feed follows its source's icon and colour; one saved before the choice
// existed keeps its custom colour.
function addFeed() {
  const newFeed = compose.PageBlockCalendar.makeFeed({
    resource: feedResources.record,
    options: { colorSource: 'module' },
  })
  const currentFeeds = [...feeds.value, newFeed]
  updateOption('feeds', currentFeeds)
  selectedFeed.value = currentFeeds.length - 1
}

function onModuleChange(feed, moduleID) {
  feed.options = { ...feed.options, moduleID }
  feed.titleField = ''
  feed.startField = ''
  feed.endField = ''
}

// A feed names its source with the resource it reads, which is what the block
// runtime dispatches on; the option list follows the model so a resource added
// there needs no change here.
const feedResources = compose.PageBlockCalendar.feedResources

const feedSourceOptions = computed(() =>
  Object.entries(feedResources).map(([key, value]) => ({
    value,
    label: t(`block.calendar.${key}Feed.optionLabel`),
  })),
)

function isRecordFeed(feed) {
  return (feed.resource || feedResources.record) === feedResources.record
}
</script>
