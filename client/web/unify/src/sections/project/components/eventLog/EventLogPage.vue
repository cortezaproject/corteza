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
            <li
              v-for="e in g.entries"
              :key="e.actionID"
              class="flex items-start gap-3 px-4 py-3 border-b border-surface last:border-b-0"
              :data-test-id="`event-log-entry-${e.actionID}`"
              :data-area="e.area"
              :data-kind="typeOf(e.resource)"
              :data-action="e.action"
              :data-failed="e.error ? 'true' : undefined"
            >
              <CIconTile
                :icon="e.error ? 'pi pi-times' : areaIcon(e)"
                :hue="e.error ? 'red' : 'blue'"
                tile="soft"
                size="sm"
              />
              <div class="flex-1 min-w-0 flex flex-col gap-1.5">
                <div class="flex items-center gap-x-2 gap-y-1 flex-wrap text-body">
                  <span class="whitespace-normal break-words">
                    <span class="font-semibold text-color" data-test-id="event-log-object">
                      {{ words(e).object }}
                    </span>
                    {{ words(e).done }}
                  </span>
                  <span
                    class="inline-flex items-center gap-1.5 text-muted-color"
                    data-test-id="event-log-by"
                  >
                    {{ $t(`${E}.by`) }}
                    <CUserAvatar
                      v-if="Number(e.actorID)"
                      :userID="String(e.actorID)"
                      :name="who(e)"
                      size="sm"
                      tooltip=""
                    />
                    <span class="whitespace-normal break-words">{{ who(e) }}</span>
                  </span>
                  <CPill v-if="e.error" tone="negative" data-test-id="event-log-failed-pill">
                    {{ $t(`${E}.failed`) }}
                  </CPill>
                  <Button
                    :icon="open[e.actionID] ? 'pi pi-chevron-up' : 'pi pi-chevron-down'"
                    severity="secondary"
                    size="small"
                    text
                    rounded
                    class="!w-6 !h-6"
                    :aria-label="$t(`${E}.showDetails`)"
                    :aria-expanded="!!open[e.actionID]"
                    :data-test-id="`event-log-toggle-${e.actionID}`"
                    @click="open[e.actionID] = !open[e.actionID]"
                  />
                </div>
                <ul
                  v-if="open[e.actionID] && lines(e).length"
                  class="m-0 p-0 list-none flex flex-col gap-0.5"
                  :data-test-id="`event-log-changes-${e.actionID}`"
                >
                  <li
                    v-for="d in lines(e)"
                    :key="d.key"
                    class="flex items-center gap-2.5 flex-wrap font-mono text-[11.5px]"
                  >
                    <template v-if="d.field">
                      <span>
                        {{ $t(`project.console.changeLog.field.${d.field}`, { name: d.key }) }}
                      </span>
                    </template>
                    <template v-else>
                      <span class="text-color whitespace-normal break-words">{{ d.key }}</span>
                      <template v-if="d.long">
                        <span class="text-muted-color">{{ $t(`${E}.changed`) }}</span>
                      </template>
                      <template v-else>
                        <span class="text-red-700 dark:text-red-300 line-through">
                          {{ d.before || '∅' }}
                        </span>
                        <span class="text-muted-color" aria-hidden="true">→</span>
                        <span class="text-green-700 dark:text-green-300">{{ d.after || '∅' }}</span>
                      </template>
                    </template>
                  </li>
                </ul>
                <ChainTree
                  v-if="open[e.actionID]"
                  class="mt-1"
                  :data-test-id="`event-log-chain-${e.actionID}`"
                  :focusID="String(e.actionID)"
                  :load="() => store.loadEventChain(props.project, e.actionID)"
                  :label="chainLabel"
                  :detail="chainDetail"
                />
                <div class="text-caption whitespace-normal break-words">
                  <span v-tooltip.top="formatDate(e.timestamp, locale)">
                    {{ relativeTime(e.timestamp, locale) }}
                  </span>
                  · {{ areaLabel(e) }}
                  <template v-if="e.error">· {{ e.error }}</template>
                </div>
              </div>
            </li>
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
import ChainTree from '@/components/eventChain/ChainTree.vue'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../../composables/useRoleText'
import { deltaLines, isProjectAction, nameOf, typeOf } from '../../config/changelog'
import {
  OUTCOMES,
  RANGES,
  areaParts,
  chartBins,
  chartTop,
  dayGroups,
  described,
  eventQuery,
  phraseOf,
  slaWords,
} from '../../config/eventLog'
import { textMatches } from '../../config/registerFilters'
import { STAGES, stageByKey } from '../../config/stages'
import { useConsoleStore, versionLabel as labelOf } from '../../stores/console'
import { formatDate, formatDay, relativeTime } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'

// Event log: everything recorded against this version — configuration and
// operations, failures included, reads left out — with its totals and a bar
// a day (week, month) over the range, then the events under their day, who
// did what, newest first. Pages of fifty, older ones on request.
const props = defineProps({
  project: { type: Object, required: true },
})

defineOptions({ inheritAttrs: false })

const E = 'project.console.eventLog'
const C = 'project.console.changeLog'
const PAGE = 50

const { CEmptyState, CIconTile, CLoadingState, CPanel, CPill, CUserAvatar } = components
const { t, te, locale } = useI18n()
const store = useConsoleStore()
const { stageName, sectionName } = useRoleText()

const entries = ref([])
const counts = ref(null)
const loading = ref(true)
const loadingMore = ref(false)
const failed = ref(false)
const more = ref(false)
const open = reactive({})
// Everyone the counts have named so far, so picking one keeps the others.
const actors = ref([])

const query = ref('')
const filter = ref({ range: '', stage: '', outcome: '', actor: '' })
const filtered = computed(() => Object.values(filter.value).some(Boolean))

const uniq = list => list.filter((v, i) => list.indexOf(v) === i)

const versionLabel = computed(() => labelOf(props.project))

const load = async () => {
  loading.value = true
  failed.value = false
  const q = eventQuery(filter.value)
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
    const set = await store.loadEventLog(
      props.project,
      eventQuery(filter.value),
      last?.actionID || '',
    )
    entries.value = [...entries.value, ...set]
    more.value = set.length === PAGE
  } finally {
    loadingMore.value = false
  }
}

onMounted(load)
watch(filter, load, { deep: true })

const userName = id =>
  Number(id) ? store.userById(String(id))?.name || String(id) : t(`${E}.system`)
const who = e => userName(e.actorID)

const areaLabel = e => {
  const [stage, section] = areaParts(e)
  if (!stage) return t(`${E}.noArea`)
  return section ? `${stageName(stage)} › ${sectionName(section)}` : stageName(stage)
}

const areaIcon = e => {
  const [stage, section] = areaParts(e)
  const s = stageByKey(stage)
  return s?.sections.find(x => x.key === section)?.icon || s?.icon || 'pi pi-circle'
}

// What happened, the thing first: the project's own actions by name, a known
// action as the kind and name of what it was on and what was done to it,
// anything else as the log wrote it. Who did it follows.
const kindOf = e => {
  const type = typeOf(e.resource).replace(':', '.')
  for (const key of [`${E}.types.${type}`, `${C}.types.${type}`]) if (te(key)) return t(key)
  return ''
}

const capital = text => text.charAt(0).toUpperCase() + text.slice(1)

const words = e => {
  if (isProjectAction(e)) {
    const key = `${C}.project.${e.action}`
    return { object: te(key) ? t(key) : capital(described(e) || e.action), done: '' }
  }
  const phrase = phraseOf(e)
  if (phrase) return { object: t(`${E}.${phrase}`), done: '' }
  const sla = slaWords(e)
  if (sla) {
    const names = sla.userIDs.map(userName).join(', ')
    return {
      object: capital(sla.request || kindOf(e)),
      done: t(`${E}.sla.${sla.key}`, { clock: t(`${E}.sla.clocks.${sla.clock}`), names }),
    }
  }
  const doneKey = `${E}.done.${e.action}`
  const kind = kindOf(e)
  if (!te(doneKey) || !kind) return { object: capital(described(e) || e.action), done: '' }
  const name = nameOf(e)
  return {
    object: capital(name ? t(`${E}.object`, { kind, name }) : kind),
    done: t(doneKey),
  }
}

const lines = e => deltaLines(e)

// A chain entry in the feed's own words; the one that started it says who.
const chainLabel = e => `${words(e).object} ${words(e).done}`.trim()
const chainDetail = e => (Number(e.parentActionID) ? '' : who(e))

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
