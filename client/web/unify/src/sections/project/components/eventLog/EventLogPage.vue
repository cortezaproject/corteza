<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="event-log">
    <SectionLead :text="$t(`${E}.lead`, { version: versionLabel })">
      <span class="flex items-center gap-1">
        <span
          v-if="counts"
          class="text-xs text-muted-color whitespace-nowrap"
          data-test-id="event-log-count"
        >
          {{ $t(`${E}.count`, { count: counts.events }, counts.events) }}
        </span>
        <Button
          icon="pi pi-refresh"
          severity="secondary"
          size="small"
          text
          rounded
          class="!w-7 !h-7"
          :aria-label="$t(`${E}.refresh`)"
          v-tooltip.top="$t(`${E}.refresh`)"
          :loading="loading"
          data-test-id="event-log-refresh"
          @click="load"
        />
      </span>
    </SectionLead>

    <div v-if="trace" class="flex" data-test-id="event-log-trace">
      <span
        class="inline-flex items-center gap-1.5 pl-2.5 pr-1 py-1 rounded-lg border text-xs font-medium border-orange-200 bg-orange-50 text-orange-800 dark:border-orange-800 dark:bg-orange-950/40 dark:text-orange-200"
      >
        <i class="pi pi-link text-[11px]" aria-hidden="true" />
        <span class="whitespace-normal break-words">{{ $t(`${E}.trace`, { id: trace }) }}</span>
        <Button
          icon="pi pi-times"
          severity="secondary"
          size="small"
          text
          rounded
          class="!w-6 !h-6"
          :aria-label="$t(`${E}.clearTrace`)"
          v-tooltip.top="$t(`${E}.clearTrace`)"
          data-test-id="event-log-trace-clear"
          @click="clearTrace"
        />
      </span>
    </div>

    <RegisterToolbar
      v-model:query="query"
      v-model:filter="filter"
      :filters="filterSpecs"
      :search-placeholder="$t(`${E}.search`)"
      test-id="event-log"
    />

    <CEmptyState v-if="failed" data-test-id="event-log-failed">
      {{ $t(`${E}.loadFailed`) }}
    </CEmptyState>

    <CPanel v-else flush data-test-id="event-log-panel">
      <div class="flex flex-wrap items-start gap-x-9 gap-y-3 px-4 pt-4 pb-1.5">
        <div v-for="s in stats" :key="s.key" :data-test-id="`event-log-stat-${s.key}`">
          <div class="text-2xl font-semibold tabular-nums text-color" data-test-id="stat-value">
            {{ counts ? s.value : '–' }}
          </div>
          <div class="text-caption">{{ s.label }}</div>
        </div>
      </div>

      <div class="flex items-stretch gap-2 px-4 pt-1 pb-3.5" data-test-id="event-log-chart">
        <div
          class="shrink-0 flex flex-col justify-between h-24 text-[10px] leading-none text-muted-color text-right tabular-nums"
          aria-hidden="true"
        >
          <span v-for="(v, i) in axis" :key="i">{{ v }}</span>
        </div>
        <div class="flex-1 min-w-0">
          <div class="flex items-end gap-0.5 h-24 border-b border-surface">
            <div
              v-for="b in bins"
              :key="b.key"
              class="flex-1 min-w-0 h-full flex items-end justify-center"
              :title="binTitle(b)"
              :data-test-id="`event-log-bar-${b.key}`"
              :data-events="b.events"
            >
              <div
                class="w-full max-w-4 rounded-t-[1px]"
                :class="b.events ? 'bg-indigo-500' : ''"
                :style="{ height: `${Math.round((b.events / top) * 100)}%` }"
              />
            </div>
          </div>
          <div class="flex gap-0.5 mt-1" aria-hidden="true">
            <span
              v-for="(b, i) in bins"
              :key="b.key"
              class="flex-1 min-w-0 text-center text-[9.5px] text-muted-color whitespace-nowrap"
            >
              {{ i === 0 || i === bins.length - 1 || i % 3 === 0 ? binTick(b) : '' }}
            </span>
          </div>
          <div class="text-[10px] text-muted-color mt-1" data-test-id="event-log-span">
            {{ spanCaption }}
          </div>
        </div>
      </div>

      <CLoadingState v-if="loading && !entries.length" />

      <div
        v-else-if="!shown.length"
        class="mx-4 mb-6 mt-2 p-5 rounded-lg border border-surface body-bg text-center text-sm text-muted-color"
        data-test-id="event-log-empty"
      >
        {{ entries.length || filtered ? $t(`${E}.noMatch`) : $t(`${E}.empty`) }}
      </div>

      <div v-else data-test-id="event-log-list">
        <section v-for="g in groups" :key="g.key">
          <h4
            class="m-0 px-4 py-2 border-y border-surface body-bg text-xs font-semibold text-muted-color"
          >
            {{ formatDay(g.at, locale) }}
          </h4>
          <ol class="m-0 p-0 list-none">
            <EventLogEntry v-for="e in g.entries" :key="e.actionID" :entry="e" :project="project" />
          </ol>
        </section>
      </div>

      <div v-if="more && entries.length" class="flex justify-center p-3 border-t border-surface">
        <Button
          :label="$t(`${E}.more`)"
          severity="secondary"
          size="small"
          outlined
          :loading="loadingMore"
          data-test-id="event-log-more"
          @click="loadMore"
        />
      </div>
    </CPanel>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useEventWords } from '../../composables/useEventWords'
import { OUTCOMES, RANGES, chartBins, chartTop, dayGroups, eventQuery } from '../../config/eventLog'
import { textMatches } from '../../config/registerFilters'
import { STAGES } from '../../config/stages'
import { useConsoleStore, versionLabel as labelOf } from '../../stores/console'
import { formatDay } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import EventLogEntry from './EventLogEntry.vue'

// Event log: everything recorded against this version — configuration and
// operations, failures included, reads left out — with its totals and a bar
// a day (week, month) over the range, then the events under their day, who
// did what, newest first. Pages of fifty, older ones on request.
const props = defineProps({
  project: { type: Object, required: true },
})

defineOptions({ inheritAttrs: false })

const E = 'project.console.eventLog'
const PAGE = 50

const { CEmptyState, CLoadingState, CPanel } = components
const { t, locale } = useI18n()
const store = useConsoleStore()
const { userName, who, areaLabel, words } = useEventWords()

const entries = ref([])
const counts = ref(null)
const loading = ref(true)
const loadingMore = ref(false)
const failed = ref(false)
const more = ref(false)
// Everyone the counts have named so far, so picking one keeps the others.
const actors = ref([])

const query = ref('')
const filter = ref({ range: '', stage: '', outcome: '', actor: '' })
// The action-log trace the log is narrowed to, from the link an MCP
// session's Article 12 reference opens it with.
const route = useRoute()
const router = useRouter()
const trace = computed(() => String(route.query.trace || ''))
const clearTrace = () => {
  const { trace: _trace, ...rest } = route.query
  router.replace({ query: rest })
}
const logQuery = () => eventQuery({ ...filter.value, trace: trace.value })

const filtered = computed(() => !!trace.value || Object.values(filter.value).some(Boolean))

const uniq = list => list.filter((v, i) => list.indexOf(v) === i)

const versionLabel = computed(() => labelOf(props.project))

const load = async () => {
  loading.value = true
  failed.value = false
  const q = logQuery()
  try {
    const [set, totals] = await Promise.all([
      store.loadEventLog(props.project, q),
      store.loadEventLogCounts(props.project, q),
    ])
    entries.value = set
    counts.value = totals
    actors.value = uniq([...actors.value, ...(totals.actors || [])])
    more.value = set.length === PAGE
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

const loadMore = async () => {
  loadingMore.value = true
  try {
    const last = entries.value[entries.value.length - 1]
    const set = await store.loadEventLog(props.project, logQuery(), last?.actionID || '')
    entries.value = [...entries.value, ...set]
    more.value = set.length === PAGE
  } finally {
    loadingMore.value = false
  }
}

onMounted(load)
watch(filter, load, { deep: true })
watch(trace, load)

const groups = computed(() => dayGroups(shown.value))

const shown = computed(() =>
  entries.value.filter(e => {
    const w = words(e)
    return textMatches(query.value, who(e), w.object, w.done, areaLabel(e), e.error || '')
  }),
)

const stats = computed(() => [
  {
    key: 'events',
    value: counts.value?.events ?? 0,
    label: t(`${E}.stats.events`, counts.value?.events ?? 0),
  },
  {
    key: 'people',
    value: counts.value?.actors?.length ?? 0,
    label: t(`${E}.stats.people`, counts.value?.actors?.length ?? 0),
  },
  {
    key: 'errors',
    value: counts.value?.errors ?? 0,
    label: t(`${E}.stats.errors`, counts.value?.errors ?? 0),
  },
])

const bins = computed(() => chartBins(counts.value?.days || [], filter.value.range))
const top = computed(() => chartTop(bins.value))
const axis = computed(() => [top.value, Math.round(top.value / 2), 0])

const binStart = b => new Date(`${b.key}T00:00:00Z`)
const binTick = b =>
  b.unit === 'month'
    ? binStart(b).toLocaleDateString(locale.value, { month: 'short', timeZone: 'UTC' })
    : String(binStart(b).getUTCDate())
const binDay = b =>
  binStart(b).toLocaleDateString(locale.value, {
    day: 'numeric',
    month: 'short',
    ...(b.unit === 'month' ? { day: undefined, year: 'numeric' } : {}),
    timeZone: 'UTC',
  })
const binTitle = b => t(`${E}.bar.${b.unit}`, { count: b.events, day: binDay(b) }, b.events)

const spanCaption = computed(() => {
  const list = bins.value
  if (!list.length) return ''
  const fmt = d =>
    d.toLocaleDateString(locale.value, {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
      timeZone: 'UTC',
    })
  return t(`${E}.span`, { from: fmt(binStart(list[0])), to: fmt(new Date()) })
})

const filterSpecs = computed(() => [
  {
    key: 'range',
    radio: true,
    label: t(`${E}.filters.range`),
    all: t(`${E}.filters.allTime`),
    options: RANGES.map(([value]) => ({ value, label: t(`${E}.ranges.${value}`) })),
  },
  {
    key: 'stage',
    label: t(`${E}.filters.stage`),
    all: t(`${E}.filters.anyStage`),
    options: STAGES.map(s => ({ value: s.key, label: t(s.labelKey) })),
  },
  {
    key: 'outcome',
    radio: true,
    label: t(`${E}.filters.outcome`),
    all: t(`${E}.filters.anyOutcome`),
    options: OUTCOMES.map(value => ({ value, label: t(`${E}.outcomes.${value}`) })),
  },
  {
    key: 'actor',
    label: t(`${E}.filters.actor`),
    all: t(`${E}.filters.anyone`),
    options: actors.value.map(value => ({ value, label: userName(value) })),
  },
])
</script>
