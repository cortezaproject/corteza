<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="comply-submissions">
    <SectionLead :text="lead">
      <span class="text-caption whitespace-nowrap" data-test-id="comply-count">
        {{
          $t(
            `${T}.list.count`,
            { shown: shown.length, total: submissions.length },
            submissions.length,
          )
        }}
      </span>
    </SectionLead>
    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${T}.list.search`)"
      test-id="comply"
    >
      <template #actions>
        <Button
          v-if="canGenerate"
          :label="$t(`${T}.list.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="comply-new"
          @click="$emit('new')"
        />
      </template>
    </RegisterToolbar>

    <CCardGrid v-if="pending" :min-width="360" :max-columns="CARD_COLUMNS" loading />

    <CEmptyState v-else-if="!shown.length" data-test-id="comply-empty">
      {{ emptyText }}
      <template v-if="!submissions.length" #action>
        <Button
          :label="$t(`${T}.list.toCatalogue`)"
          severity="secondary"
          size="small"
          data-test-id="comply-empty-catalogue"
          @click="$emit('catalogue')"
        />
      </template>
    </CEmptyState>

    <CCardGrid v-else :min-width="360" :max-columns="CARD_COLUMNS" data-test-id="comply-grid">
      <CCard
        v-for="s in shown"
        :key="s.id"
        :title="obl(s).name"
        :subtitle="obl(s).art"
        :icon="obligationIcon(obl(s))"
        :hue="obligationHue(obl(s))"
        clickable
        :data-test-id="`comply-card-${s.id}`"
        @click="$emit('open', s.id)"
      >
        <template #aside>
          <CPill :tone="STATUS_TONE[s.status]" :data-test-id="`comply-status-${s.id}`">
            {{ $t(`${T}.status.${s.status}`) }}
          </CPill>
        </template>
        <div class="flex flex-col gap-3">
          <p class="text-body rounded-lg border border-surface bg-emphasis px-3 py-2">
            {{ obl(s).recipient }}
          </p>
          <div class="flex flex-col gap-1.5" :data-test-id="`comply-coverage-${s.id}`">
            <span
              class="text-xs font-semibold"
              :class="s.coverage.filled === s.coverage.total ? DONE : OPEN"
            >
              {{ coverageLine(s) }}
            </span>
            <div class="h-1.5 rounded-full bg-emphasis overflow-hidden">
              <div
                class="h-full rounded-full"
                :class="s.coverage.filled === s.coverage.total ? DONE_BAR : OPEN_BAR"
                :style="{ width: `${pct(s)}%` }"
              />
            </div>
          </div>
        </div>
        <template #chips>
          <CPill tone="info" variant="outline">{{ systemLine(s) }}</CPill>
          <span v-if="s.scope" class="text-caption">{{ s.scope }}</span>
        </template>
        <template #meta>
          <span
            :class="{ 'font-semibold text-red-600 dark:text-red-400': s.status === 'overdue' }"
            :data-test-id="`comply-date-${s.id}`"
          >
            {{ dateLine(s) }}
          </span>
        </template>
        <template #footer-end>
          <span class="font-mono">{{ s.ref }}</span>
        </template>
      </CCard>
    </CCardGrid>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  obligationHue,
  obligationIcon,
  STATUS_FILTERS,
  STATUS_TONE,
  statusMatches,
} from '../../config/comply'
import { CARD_COLUMNS } from '../../config/projects'
import { blankFilter, textMatches } from '../../config/registerFilters'
import { formatDay } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'

const { CCard, CCardGrid, CEmptyState, CPill } = components

// The submissions generated so far, newest first, as cards: what each
// answers, for which AI system and version, how much of it the project
// filled, and when it is due or went out.
const props = defineProps({
  lead: { type: String, default: '' },
  obligations: { type: Array, required: true },
  submissions: { type: Array, required: true },
  pending: { type: Boolean, default: false },
  canGenerate: { type: Boolean, default: false },
  systems: { type: Array, default: () => [] },
  versions: { type: Array, default: () => [] },
  systemName: { type: Function, required: true },
  versionName: { type: Function, required: true },
})

defineEmits(['new', 'open', 'catalogue'])

const T = 'project.console.comply'
const { t, locale } = useI18n()

const DONE = 'text-green-700 dark:text-green-400'
const OPEN = 'text-amber-700 dark:text-amber-400'
const DONE_BAR = 'bg-green-600'
const OPEN_BAR = 'bg-amber-500'

const obl = s => props.obligations.find(o => o.key === s.obligation) || { name: s.obligation }

const filters = computed(() => [
  {
    key: 'system',
    label: t(`${T}.list.filters.system`),
    all: t(`${T}.list.filters.allSystems`),
    options: props.systems
      .filter(x => props.submissions.some(s => s.aiSystemID === x.id))
      .map(x => ({ value: x.id, label: x.name || t(`${T}.untitledSystem`) })),
  },
  {
    key: 'obligation',
    label: t(`${T}.list.filters.obligation`),
    all: t(`${T}.list.filters.allObligations`),
    options: props.obligations.map(o => ({ value: o.key, label: `${o.art} — ${o.name}` })),
  },
  {
    key: 'version',
    label: t(`${T}.list.filters.version`),
    all: t(`${T}.list.filters.allVersions`),
    options: props.versions.map(v => ({ value: v.id, label: v.label })),
  },
  {
    key: 'status',
    label: t(`${T}.list.filters.status`),
    all: t(`${T}.list.filters.allStatuses`),
    radio: true,
    options: STATUS_FILTERS.map(value => ({
      value,
      label: t(`${T}.list.filters.statuses.${value}`),
      count: props.submissions.filter(s => statusMatches(s.status, value)).length,
    })),
  },
])

const filter = ref(blankFilter(filters.value))
const query = ref('')

const shown = computed(() =>
  props.submissions
    .filter(
      s =>
        (!filter.value.system || s.aiSystemID === filter.value.system) &&
        (!filter.value.obligation || s.obligation === filter.value.obligation) &&
        (!filter.value.version || s.revisionID === filter.value.version) &&
        statusMatches(s.status, filter.value.status) &&
        textMatches(
          query.value,
          obl(s).name,
          obl(s).art,
          props.systemName(s.aiSystemID),
          s.ref,
          s.scope,
        ),
    )
    .sort((a, b) => new Date(b.createdAt) - new Date(a.createdAt)),
)

const emptyText = computed(() =>
  props.submissions.length ? t(`${T}.list.noMatch`) : t(`${T}.list.empty`),
)

const pct = s => (s.coverage.total ? Math.round((s.coverage.filled / s.coverage.total) * 100) : 0)

const systemLine = s =>
  [
    s.aiSystemID ? props.systemName(s.aiSystemID) : t(`${T}.noSystem`),
    props.versionName(s.revisionID),
  ]
    .filter(Boolean)
    .join(' · ')

const coverageLine = s => {
  const { total, filled } = s.coverage
  return filled === total
    ? t(`${T}.list.coverageAll`, { total })
    : t(`${T}.list.coverage`, { filled, total, gaps: total - filled })
}

const day = at => formatDay(at, locale.value)

const dateLine = s => {
  if (s.submittedAt) return t(`${T}.list.submittedOn`, { day: day(s.submittedAt) })
  if (!s.dueAt) return t(`${T}.list.noDeadline`)
  const due = t(`${T}.list.due`, { day: day(s.dueAt) })
  return s.dueNote ? `${due} · ${s.dueNote}` : due
}
</script>
