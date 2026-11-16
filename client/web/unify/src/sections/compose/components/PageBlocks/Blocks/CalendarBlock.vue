<template>
  <PageBlock :block="block" :record="record" @refreshBlock="refresh">
    <div ref="containerRef" :dir="direction" class="flex flex-col h-full calendar-container">
      <div
        v-if="showToolbar"
        class="flex flex-wrap items-center gap-x-3 gap-y-2 px-3 pt-3 pb-2"
        data-test-id="calendar-toolbar"
      >
        <h3
          v-if="!header.hideTitle"
          class="m-0 text-lg font-semibold whitespace-normal break-words"
          data-test-id="calendar-title"
        >
          {{ title }}
        </h3>

        <div
          v-if="!header.hidePrevNext || !header.hideToday"
          class="inline-flex items-stretch border border-surface rounded-lg overflow-hidden"
          role="group"
        >
          <button
            v-if="!header.hidePrevNext"
            type="button"
            class="calendar-nav"
            :aria-label="$t('block.calendar.previousPeriod')"
            data-test-id="calendar-prev"
            @click="calendarApi?.prev()"
          >
            <i class="pi pi-angle-left" />
          </button>
          <button
            v-if="!header.hideToday"
            type="button"
            class="calendar-nav font-medium text-color"
            data-test-id="calendar-today"
            @click="calendarApi?.today()"
          >
            {{ $t('block.calendar.today') }}
          </button>
          <button
            v-if="!header.hidePrevNext"
            type="button"
            class="calendar-nav"
            :aria-label="$t('block.calendar.nextPeriod')"
            data-test-id="calendar-next"
            @click="calendarApi?.next()"
          >
            <i class="pi pi-angle-right" />
          </button>
        </div>

        <CSegmented
          v-if="viewOptions.length > 1"
          class="ms-auto"
          :options="viewOptions"
          :model-value="currentView"
          test-id="calendar-view"
          @update:model-value="pickView"
        />
      </div>

      <div
        v-if="legend.length > 1"
        class="flex flex-wrap items-center gap-1.5 px-3 pb-2"
        :aria-label="$t('block.calendar.legend')"
        role="group"
        data-test-id="calendar-legend"
      >
        <button
          v-for="item in legend"
          :key="item.key"
          type="button"
          class="group calendar-legend-chip"
          :class="{ 'calendar-legend-chip-on': shownFeeds.has(item.index) }"
          :aria-pressed="shownFeeds.has(item.index)"
          :title="$t('block.calendar.legendFilter')"
          :data-test-id="`calendar-legend-${item.index}`"
          @click="toggleFeed(item.index)"
          @mouseenter="hoverFeed(item.index)"
          @mouseleave="unhoverFeed"
          @focus="hoverFeed(item.index)"
          @blur="unhoverFeed"
        >
          <CIconTile
            v-if="item.icon"
            :icon="item.icon"
            :hue="item.hue"
            :tile="item.hue ? 'soft' : 'bare'"
            size="xs"
            :lift="!!item.hue"
          />
          <span
            v-else
            class="w-2 h-2 mx-1.5 rounded-sm shrink-0"
            :style="{ background: item.color }"
          />
          {{ item.label }}
        </button>
        <button
          v-if="shownFeeds.size"
          type="button"
          class="calendar-legend-reset"
          data-test-id="calendar-legend-all"
          @click="shownFeeds = new Set()"
        >
          {{ $t('block.calendar.showAll') }}
        </button>
      </div>

      <div class="flex-1 min-h-0 overflow-hidden relative">
        <CLoadingState
          v-if="processing"
          size="sm"
          fill
          class="absolute inset-0 z-10 loading-overlay"
        />

        <FullCalendar ref="calendarRef" class="h-full" :options="calendarOptions">
          <template #eventContent="arg">
            <div
              class="calendar-event"
              :class="{
                'calendar-event-allday': arg.event.allDay,
                'calendar-event-stacked': arg.view.type.startsWith('timeGrid'),
                'calendar-event-clickable': arg.event.extendedProps.clickable,
              }"
            >
              <span class="calendar-event-when">
                <i
                  v-if="arg.event.extendedProps.icon"
                  :class="[arg.event.extendedProps.icon, hueText(arg.event.extendedProps.hue)]"
                  class="calendar-event-icon"
                />
                <span
                  v-else-if="arg.event.extendedProps.point"
                  class="calendar-event-point"
                  :style="{ background: arg.event.extendedProps.feedColor }"
                />
                <span v-if="arg.timeText" class="calendar-event-time">{{ arg.timeText }}</span>
              </span>
              <wbr />
              <span class="calendar-event-title" dir="auto">{{ arg.event.title }}</span>
            </div>
          </template>
        </FullCalendar>
      </div>
    </div>
  </PageBlock>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount, inject, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { compose } from '@planetcrust/human-js'
import { useI18n } from 'vue-i18n'
import {
  components,
  localeDirection,
  localeFirstDayOfWeek,
  hue as hueOf,
  useIsDark,
  useModuleStore,
  useRecordStore,
} from '@planetcrust/human-vue'
import { usePageStore } from '@planetcrust/human-vue'
import { useReminderStore } from '@/reminders/store'
import PageBlock from './PageBlock.vue'
import FullCalendar from '@fullcalendar/vue3'
import formaTheme from '@fullcalendar/vue3/themes/forma'
import dayGridPlugin from '@fullcalendar/vue3/daygrid'
import timeGridPlugin from '@fullcalendar/vue3/timegrid'
import listPlugin from '@fullcalendar/vue3/list'
import '@fullcalendar/vue3/skeleton.css'
import '@fullcalendar/vue3/themes/forma/theme.css'
import { evaluatePrefilter, usesRecordVariables } from '../../../lib/record-filter'
import { feedIdentity } from '../../../lib/calendar-feed-identity'

const { CIconTile, CLoadingState, CSegmented } = components

// Below this width a month or week grid has no room for titles, so the block
// shows the agenda instead.
const NARROW_WIDTH = 760
const AGENDA_VIEW = 'listMonth'

// One clock format for event times and the time axis; the locale decides
// between 12 and 24 hours.
const TIME_FORMAT = { hour: 'numeric', minute: '2-digit' }

const props = defineProps({
  block: { type: Object, required: true },
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  record: { type: Object, default: undefined },
})

const $ComposeAPI = inject('$ComposeAPI')
const $SystemAPI = inject('$SystemAPI')
const $Auth = inject('$Auth', {})
const $eventBus = inject('$eventBus', null)
const route = useRoute()
const router = useRouter()
const moduleStore = useModuleStore()
const pageStore = usePageStore()
const recordStore = useRecordStore()
const reminderStore = useReminderStore()
const { t } = useI18n()
const isDark = useIsDark()

const calendarRef = ref(null)
const containerRef = ref(null)
const processing = ref(false)
const title = ref('')
const currentView = ref('')
const events = ref([])

const loaded = ref({ start: null, end: null })
const refreshing = ref(false)

const options = computed(() => props.block.options || {})

const header = computed(() => options.value.header || {})

// The views the author enabled, whether or not the header shows them.
const enabledViews = computed(() => {
  const h = header.value
  return props.block.reorderViews
    ? props.block.reorderViews(h.views)
    : h.views || ['dayGridMonth', 'timeGridWeek', 'timeGridDay', 'listMonth']
})

const views = computed(() => (header.value.hide ? [] : enabledViews.value))

const viewOptions = computed(() =>
  views.value.map(value => ({ value, label: t(`block.calendar.view.${value}`) })),
)

const showToolbar = computed(() => {
  const h = header.value
  if (h.hide) return false
  return !h.hideTitle || !h.hidePrevNext || !h.hideToday || viewOptions.value.length > 1
})

const calendarApi = computed(() => {
  return calendarRef.value?.getApi?.()
})

const isReminderFeed = feed => feed.resource === compose.PageBlockCalendar.feedResources.reminder

const feedModule = feed =>
  isReminderFeed(feed) ? null : moduleStore.getByID(feed.options?.moduleID)

// Each feed's icon and colour, by position.
const identities = computed(() =>
  (options.value.feeds || []).map(feed => feedIdentity(feed, feedModule(feed))),
)

// One entry per feed, in its icon and colour: a module's name, or Reminders.
const legend = computed(() =>
  (options.value.feeds || []).map((feed, i) => ({
    key: `${i}-${feed.options?.moduleID || feed.resource}`,
    index: i,
    ...identities.value[i],
    label: isReminderFeed(feed)
      ? t('block.calendar.reminderFeed.optionLabel')
      : feedModule(feed)?.name || t('block.calendar.label'),
  })),
)

// The feeds the viewer picked in the legend, for this visit; none picked shows
// every feed. The hovered (or focused) chip's feed stays bright and the rest dim.
const shownFeeds = ref(new Set())
const hoveredFeed = ref(null)

// The hover settles before the calendar follows it: dimming starts once the
// pointer rests on a chip, and lifts only once it has left the legend, so
// moving from chip to chip crossfades without the events flashing back.
const HOVER_IN_MS = 120
const HOVER_OUT_MS = 180
let hoverTimer = null

function hoverFeed(index) {
  clearTimeout(hoverTimer)
  if (hoveredFeed.value !== null) {
    hoveredFeed.value = index
    return
  }
  hoverTimer = setTimeout(() => (hoveredFeed.value = index), HOVER_IN_MS)
}

function unhoverFeed() {
  clearTimeout(hoverTimer)
  hoverTimer = setTimeout(() => (hoveredFeed.value = null), HOVER_OUT_MS)
}

function toggleFeed(index) {
  const next = new Set(shownFeeds.value)
  if (next.has(index)) next.delete(index)
  else next.add(index)
  shownFeeds.value = next
}

const shownEvents = computed(() =>
  shownFeeds.value.size
    ? events.value.filter(e => shownFeeds.value.has(e.extendedProps?.feedIndex))
    : events.value,
)

// The glyph on an event takes its tile's hue, as the console colours an icon.
const hueText = name => (name ? hueOf(name).text : '')

// The record page an event opens, if there is one: a reminder opens nothing,
// nor does a record of a module without a record page.
function recordPageFor({ moduleID, recordID } = {}) {
  if (!moduleID || !recordID) return undefined
  return (pageStore.set || []).find(p => p.moduleID === moduleID)
}

// The theme tints each event from its colour; the content also draws the
// feed's icon, and an event looks clickable only when a click opens something.
const displayEvents = computed(() =>
  shownEvents.value.map(e => {
    const { icon, hue, color } = identities.value[e.extendedProps?.feedIndex] || {
      color: e.color,
    }
    const clickable = !!recordPageFor(e.extendedProps)
    return {
      ...e,
      color,
      interactive: clickable,
      extendedProps: {
        ...e.extendedProps,
        feedColor: color,
        icon,
        hue,
        clickable,
        point: (e.className || []).includes('event-point'),
      },
    }
  }),
)

// The system's locale decides dates, the week's first day and direction; the
// profile language picks translations only.
const dateLocale = computed(() => globalThis.navigator?.language || undefined)

const firstDay = computed(() => localeFirstDayOfWeek(dateLocale.value))

// The whole block, toolbar and legend included, runs in the language's
// direction.
const direction = computed(() => localeDirection(dateLocale.value))

// A new function per hovered feed, so the calendar redraws its events when the
// hover moves.
const dimmedClass = computed(() => {
  const hovered = hoveredFeed.value
  return ({ event }) =>
    hovered !== null && event.extendedProps?.feedIndex !== hovered
      ? 'calendar-event-fade calendar-event-dimmed'
      : 'calendar-event-fade'
})

const calendarOptions = computed(() => ({
  plugins: [formaTheme, dayGridPlugin, timeGridPlugin, listPlugin],
  class: 'human-calendar',
  colorScheme: isDark.value ? 'dark' : 'light',
  initialView: initialView(),
  locale: dateLocale.value,
  direction: direction.value,
  moreLinkText: count => t('block.calendar.moreEvents', { count }),
  allDayText: t('block.calendar.allDay'),
  noEventsText: t('block.calendar.noEvents'),
  ...(firstDay.value === undefined ? {} : { firstDay: firstDay.value }),
  editable: false,
  dayMaxEvents: true,
  fixedWeekCount: false,
  nowIndicator: true,
  scrollTime: '08:00:00',
  defaultTimedEventDuration: '00:30:00',
  eventTimeFormat: TIME_FORMAT,
  slotHeaderFormat: TIME_FORMAT,
  listDayFormat: { month: 'short', day: 'numeric' },
  listDayAltFormat: { weekday: 'long' },
  eventDisplay: 'block',
  views: {
    timeGridWeek: { titleFormat: { year: 'numeric', month: 'long', day: 'numeric' } },
  },
  events: displayEvents.value,
  height: '100%',
  expandRows: true,
  datesSet: onDatesSet,
  eventClick: handleEventClick,
  eventClass: dimmedClass.value,
}))

// The records of one module among the events on screen, earliest first and
// each once, for the opened record's previous/next arrows.
function navigationIDs(moduleID) {
  const shown = shownEvents.value
    .filter(e => e.extendedProps?.moduleID === moduleID && e.extendedProps?.recordID)
    .sort(
      (a, b) =>
        new Date(a.start) - new Date(b.start) || String(a.title).localeCompare(String(b.title)),
    )
  return [...new Set(shown.map(e => e.extendedProps.recordID))]
}

/**
 * Called when the calendar date range changes (navigation, view change).
 */
function onDatesSet(info) {
  title.value = info.view.title
  currentView.value = info.view.type
  loadEvents(info.start, info.end)
}

// The view the author or the viewer chose; the agenda stands in for it while
// the block is narrow.
const chosenView = ref(options.value.defaultView || 'dayGridMonth')
const narrow = ref(false)

function initialView() {
  return narrow.value && enabledViews.value.includes(AGENDA_VIEW) ? AGENDA_VIEW : chosenView.value
}

function changeView(view) {
  if (view && view !== calendarApi.value?.view?.type) calendarApi.value?.changeView(view)
}

function pickView(view) {
  chosenView.value = view
  changeView(view)
}

function onResize(width) {
  const isNarrow = width > 0 && width < NARROW_WIDTH
  if (isNarrow === narrow.value) return
  narrow.value = isNarrow
  if (!enabledViews.value.includes(AGENDA_VIEW)) return
  changeView(isNarrow ? AGENDA_VIEW : chosenView.value)
}

/**
 * Loads events for all feeds within the given date range.
 */
async function loadEvents(start, end) {
  if (!start || !end) return

  // Skip if same range and not refreshing
  if (
    loaded.value.start &&
    loaded.value.end &&
    start.getTime() === loaded.value.start.getTime() &&
    end.getTime() === loaded.value.end.getTime() &&
    !refreshing.value
  ) {
    return
  }

  loaded.value = { start, end }
  processing.value = true

  try {
    const allEvents = []
    const feeds = options.value.feeds || []

    const { feedResources } = compose.PageBlockCalendar

    for (const [feedIndex, feed] of feeds.entries()) {
      // Each event knows its feed, which decides its icon and colour.
      const fromFeed = list =>
        list.map(e => ({ ...e, extendedProps: { ...e.extendedProps, feedIndex } }))

      // Reminders are the signed-in user's own, so there is nothing to map:
      // the feed contributes its colour and the API supplies the rest.
      if (feed.resource === feedResources.reminder) {
        const user = $Auth?.user
        if (!$SystemAPI || !user?.userID) continue

        try {
          const feedEvents = await compose.PageBlockCalendar.ReminderFeed($SystemAPI, user, feed, {
            start,
            end,
          })
          allEvents.push(...fromFeed(feedEvents))
        } catch (e) {
          console.error('Failed to load calendar feed:', e)
        }

        continue
      }

      // A record feed without a module or a start field is one the page
      // builder flags as unfinished; it has nothing to query.
      if (
        feed.resource === feedResources.record &&
        $ComposeAPI &&
        feed.options?.moduleID &&
        feed.startField
      ) {
        const mod = moduleStore.getByID(feed.options.moduleID)
        if (!mod) {
          // Try to load the module
          try {
            await moduleStore.findByID({
              namespaceID: props.namespace.namespaceID,
              moduleID: feed.options.moduleID,
            })
          } catch {
            continue
          }
        }

        const module = moduleStore.getByID(feed.options.moduleID)
        if (!module) continue

        try {
          // Clone feed to avoid mutating the original (prefilter interpolation)
          const feedClone = compose.PageBlockCalendar.makeFeed(feed)
          const prefilter = feedClone.options.prefilter

          if (prefilter) {
            const record = props.record
            const user = $Auth?.user || {}

            if (!record && usesRecordVariables(prefilter)) {
              console.warn(
                'Skipping calendar feed: prefilter uses record variables outside a record page',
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

          const feedEvents = await compose.PageBlockCalendar.RecordFeed(
            $ComposeAPI,
            module,
            props.namespace,
            feedClone,
            { start, end },
          )
          allEvents.push(...fromFeed(feedEvents))
        } catch (e) {
          console.error('Failed to load calendar feed:', e)
        }
      }
    }

    events.value = allEvents
  } catch (e) {
    console.error('Calendar load error:', e)
  } finally {
    setTimeout(() => {
      processing.value = false
      refreshing.value = false
    }, 300)
  }
}

/**
 * Handles click on a calendar event — navigates to the record page.
 */
function handleEventClick({ event }) {
  const { recordID, moduleID, canUpdateRecord } = event.extendedProps || {}
  const recordPage = recordPageFor({ moduleID, recordID })
  if (!recordPage) return

  recordStore.setNavigationIDs(
    options.value.enableRecordPageNavigation !== false ? navigationIDs(moduleID) : [],
  )

  const displayOption = options.value.eventDisplayOption || 'sameTab'
  const isEditMode = options.value.openRecordInEditMode && canUpdateRecord

  if (displayOption === 'modal') {
    const query = {
      ...route.query,
      recordPageID: recordPage.pageID,
      recordID: recordID,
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

// Refresh when options change (e.g. feeds updated in configurator)
watch(
  () => options.value,
  () => {
    refreshing.value = true
    const api = calendarApi.value
    if (api) {
      loadEvents(api.view.activeStart, api.view.activeEnd)
    }
  },
  { deep: true },
)

// Refresh when record changes (record page context)
watch(
  () => props.record?.recordID,
  () => {
    refreshing.value = true
    const api = calendarApi.value
    if (api) {
      loadEvents(api.view.activeStart, api.view.activeEnd)
    }
  },
)

// A reminder feed reads the API rather than the store, so what the store holds
// is its signal that there is something else to show: which reminders exist,
// when they fire, whether they are dismissed, what they are called.
const reminderSignature = computed(() =>
  reminderStore.reminders
    .map(r => [r.reminderID, r.remindAt, r.dismissedAt, r.payload?.title].join(':'))
    .join('|'),
)

watch(reminderSignature, () => {
  const { reminder } = compose.PageBlockCalendar.feedResources

  if ((options.value.feeds || []).some(feed => feed.resource === reminder)) {
    refresh()
  }
})

let resizeObserver = null

onMounted(() => {
  nextTick(() => {
    const api = calendarApi.value
    if (api) {
      title.value = api.view.title
      currentView.value = api.view.type
    }
  })

  // grid-layout-plus resizes the block via CSS transforms, so no window resize
  // fires; the block's own width decides between grid and agenda.
  nextTick(() => {
    if (!containerRef.value) return
    resizeObserver = new ResizeObserver(entries => {
      onResize(entries[0]?.contentRect?.width ?? containerRef.value?.clientWidth ?? 0)
    })
    resizeObserver.observe(containerRef.value)
  })
})

onBeforeUnmount(() => {
  clearTimeout(hoverTimer)
  resizeObserver?.disconnect()
  resizeObserver = null
  events.value = []
  loaded.value = { start: null, end: null }
  offRefetch?.()
})

function refresh() {
  refreshing.value = true
  const api = calendarApi.value
  if (api) {
    loadEvents(api.view.activeStart, api.view.activeEnd)
  }
}

const offRefetch = $eventBus?.on('refetch-records', refresh)
</script>

<style>
.loading-overlay {
  background: var(--p-mask-background);
}

/* The Forma theme's palette, drawn from the console's PrimeVue tokens so the
   calendar follows the app's light and dark themes. */
.calendar-container {
  --fc-forma-primary: var(--p-primary-color);
  --fc-forma-primary-over: var(--p-primary-hover-color);
  --fc-forma-primary-down: var(--p-primary-active-color);
  --fc-forma-primary-foreground: var(--p-primary-contrast-color);
  --fc-forma-event: var(--p-primary-color);
  --fc-forma-event-contrast: var(--p-primary-contrast-color);
  --fc-forma-background-event: var(--p-primary-color);
  --fc-forma-highlight: var(--p-highlight-background);
  --fc-forma-background: var(--p-content-background);
  --fc-forma-faint: color-mix(in srgb, var(--p-text-color) 3%, transparent);
  --fc-forma-muted: color-mix(in srgb, var(--p-text-color) 6%, transparent);
  --fc-forma-strong: color-mix(in srgb, var(--p-text-color) 12%, transparent);
  --fc-forma-stronger: color-mix(in srgb, var(--p-text-color) 16%, transparent);
  --fc-forma-strongest: color-mix(in srgb, var(--p-text-color) 20%, transparent);
  --fc-forma-foreground: var(--p-text-color);
  --fc-forma-faint-foreground: color-mix(in srgb, var(--p-text-muted-color) 60%, transparent);
  --fc-forma-muted-foreground: var(--p-text-muted-color);
  --fc-forma-border: var(--p-content-border-color);
  --fc-forma-muted-border: var(--p-content-border-color);
  --fc-forma-strong-border: color-mix(in srgb, var(--p-text-color) 35%, transparent);
}

.calendar-container .human-calendar {
  font-size: 0.875rem;
  font-family: inherit;
}

.calendar-nav {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 2rem;
  height: 2rem;
  padding: 0 0.625rem;
  font-size: 0.875rem;
  color: var(--p-text-muted-color);
  border-inline-end: 1px solid var(--p-content-border-color);
  cursor: pointer;
}

.calendar-nav:last-child {
  border-inline-end: 0;
}

.calendar-nav:hover {
  background: var(--p-content-hover-background);
  color: var(--p-text-color);
}

.calendar-nav:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: -2px;
}

/* An event: its feed's icon, else a diamond when it is a moment with no end;
   the time; and a title that wraps under them. */
.calendar-event {
  display: block;
  min-width: 0;
  padding: 0.0625rem 0.25rem;
  text-align: start;
  white-space: normal;
  overflow-wrap: break-word;
  line-height: 1.3;
  cursor: default;
}

.calendar-event-clickable {
  cursor: pointer;
}

.calendar-container .calendar-event-fade {
  transition:
    opacity 220ms ease-out,
    filter 220ms ease-out;
}

.calendar-container .calendar-event-dimmed {
  opacity: 0.35;
  filter: saturate(0.4);
}

@media (prefers-reduced-motion: reduce) {
  .calendar-container .calendar-event-fade {
    transition: none;
  }
}

.calendar-container[dir='rtl'] .calendar-nav .pi {
  transform: scaleX(-1);
}

.calendar-legend-chip {
  display: inline-flex;
  align-items: center;
  gap: 0.375rem;
  padding-block: 0.125rem;
  padding-inline: 0.125rem 0.5rem;
  font-size: 0.75rem;
  color: var(--p-text-color);
  border: 1px solid var(--p-content-border-color);
  border-radius: 0.375rem;
  cursor: pointer;
}

.calendar-legend-chip:hover {
  border-color: var(--p-text-muted-color);
}

.calendar-legend-chip:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 1px;
}

.calendar-legend-chip-on {
  border-color: var(--p-text-color);
  box-shadow: inset 0 0 0 1px var(--p-text-color);
}

.calendar-legend-reset {
  padding: 0.125rem 0.375rem;
  font-size: 0.75rem;
  color: var(--p-primary-color);
  cursor: pointer;
}

.calendar-event-icon {
  margin-inline-end: 0.3rem;
  font-size: 0.75rem;
}

.calendar-event-point {
  display: inline-block;
  width: 0.4rem;
  height: 0.4rem;
  margin-inline-end: 0.35rem;
  border-radius: 1px;
  transform: rotate(45deg);
  vertical-align: 0.1em;
}

/* The icon and the time stay on one line; the title wraps after them. */
.calendar-event-when {
  white-space: nowrap;
}

.calendar-event-time {
  margin-inline-end: 0.3rem;
  font-variant-numeric: tabular-nums;
  opacity: 0.8;
}

.calendar-event-title {
  font-weight: 500;
}

.calendar-event-stacked .calendar-event-when {
  display: block;
  white-space: normal;
  font-size: 0.75rem;
}

.calendar-event-allday {
  font-weight: 500;
}
</style>
