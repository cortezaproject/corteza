<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="comply-submissions">
    <SectionLead :text="lead">
      <span class="text-caption whitespace-nowrap" data-test-id="comply-count">
        {{
          w(`list.count`, { shown: shown.length, total: submissions.length }, submissions.length)
        }}
      </span>
    </SectionLead>
    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="w(`list.search`)"
      test-id="comply"
    >
      <template #actions>
        <Button
          v-if="canGenerate"
          :label="w(`list.new`)"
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
          :label="w(`list.toCatalogue`)"
          severity="secondary"
          size="small"
          data-test-id="comply-empty-catalogue"
          @click="$emit('catalogue')"
        />
      </template>
    </CEmptyState>

    <CPanel v-else-if="view === 'list'" flush>
      <DataTable
        :pt="LIST_PT"
        :value="shown"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="comply-table"
        @row-click="$emit('open', $event.data.id)"
      >
        <Column :header="w(`list.columns.report`)">
          <template #body="{ data: s }">
            <CEntityLabel
              lift
              size="sm"
              :icon="obligationIcon(obl(s))"
              :hue="obligationHue(obl(s))"
              :title="obl(s).name"
              :subtitle="[obl(s).art, s.ref].filter(Boolean).join(' · ')"
              :data-test-id="`comply-row-${s.id}`"
            />
          </template>
        </Column>
        <Column :header="w(`list.columns.status`)">
          <template #body="{ data: s }">
            <CPill :tone="STATUS_TONE[s.status]" :data-test-id="`comply-row-status-${s.id}`">
              {{ w(`status.${s.status}`) }}
            </CPill>
          </template>
        </Column>
        <Column :header="w(`list.columns.coverage`)">
          <template #body="{ data: s }">
            <div class="flex flex-col gap-1.5 min-w-40">
              <span
                class="text-xs font-semibold whitespace-normal break-words"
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
          </template>
        </Column>
        <Column :header="w(`list.columns.system`)">
          <template #body="{ data: s }">
            <div class="flex flex-wrap items-center gap-1.5">
              <CTypeChip v-if="obl(s).regulator" icon="pi pi-building" hue="red" filled>
                {{ obl(s).regulator }}
              </CTypeChip>
              <CPill tone="info" variant="outline">{{ systemLine(s) }}</CPill>
            </div>
          </template>
        </Column>
        <Column :header="w(`list.columns.date`)">
          <template #body="{ data: s }">
            <span
              class="text-sm whitespace-normal break-words"
              :class="{ 'font-semibold text-red-600 dark:text-red-400': s.status === 'overdue' }"
            >
              {{ dateLine(s) }}
            </span>
          </template>
        </Column>
      </DataTable>
    </CPanel>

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
            {{ w(`status.${s.status}`) }}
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
          <CTypeChip
            v-if="obl(s).regulator"
            icon="pi pi-building"
            hue="red"
            filled
            :data-test-id="`comply-regulator-chip-${s.id}`"
          >
            {{ obl(s).regulator }}
          </CTypeChip>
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
import { useComplyWords } from '../../composables/useComplyWords'
import { components } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  obligationHue,
  obligationIcon,
  regulatorMatches,
  STATUS_FILTERS,
  STATUS_TONE,
  statusMatches,
} from '../../config/comply'
import { CARD_COLUMNS, LIST_PT } from '../../config/projects'
import { blankFilter, textMatches } from '../../config/registerFilters'
import { useRegulatorFilter } from '../../composables/useRegulatorFilter'
import { formatDay } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'

const { CCard, CCardGrid, CEmptyState, CEntityLabel, CPanel, CPill, CTypeChip } = components

// The submissions generated so far, newest first, as cards or rows: what each
// answers, for which AI system and version, how much of it the project
// filled, and when it is due or went out.
const props = defineProps({
  lead: { type: String, default: '' },
  obligations: { type: Array, required: true },
  submissions: { type: Array, required: true },
  regulators: { type: Array, default: () => [] },
  regulator: { type: String, default: '' },
  pending: { type: Boolean, default: false },
  canGenerate: { type: Boolean, default: false },
  systems: { type: Array, default: () => [] },
  versions: { type: Array, default: () => [] },
  systemName: { type: Function, required: true },
  versionName: { type: Function, required: true },
  view: { type: String, default: 'cards' },
})

const emit = defineEmits(['new', 'open', 'catalogue', 'update:regulator'])

const { w } = useComplyWords()
const { locale } = useI18n()

const DONE = 'text-green-700 dark:text-green-400'
const OPEN = 'text-amber-700 dark:text-amber-400'
const DONE_BAR = 'bg-green-600'
const OPEN_BAR = 'bg-amber-500'

const obl = s => props.obligations.find(o => o.key === s.obligation) || { name: s.obligation }

// The regulator filter, for a regime that names regulators; the band above
// the list sets the same value.
const regulatorFilter = computed(() =>
  props.regulators.length
    ? [
        {
          key: 'regulator',
          label: w(`list.filters.regulator`),
          all: w(`list.filters.allRegulators`),
          options: props.regulators.map(r => ({ value: r.key, label: r.key })),
        },
      ]
    : [],
)

const filters = computed(() => [
  {
    key: 'system',
    label: w(`list.filters.system`),
    all: w(`list.filters.allSystems`),
    options: props.systems
      .filter(x => props.submissions.some(s => s.aiSystemID === x.id))
      .map(x => ({ value: x.id, label: x.name || w(`untitledSystem`) })),
  },
  {
    key: 'obligation',
    label: w(`list.filters.obligation`),
    all: w(`list.filters.allObligations`),
    options: props.obligations.map(o => ({ value: o.key, label: `${o.art} — ${o.name}` })),
  },
  ...regulatorFilter.value,
  {
    key: 'version',
    label: w(`list.filters.version`),
    all: w(`list.filters.allVersions`),
    options: props.versions.map(v => ({ value: v.id, label: v.label })),
  },
  {
    key: 'status',
    label: w(`list.filters.status`),
    all: w(`list.filters.allStatuses`),
    radio: true,
    options: STATUS_FILTERS.map(value => ({
      value,
      label: w(`list.filters.statuses.${value}`),
      count: props.submissions.filter(s => statusMatches(s.status, value)).length,
    })),
  },
])

const filter = ref(blankFilter(filters.value))
const query = ref('')
useRegulatorFilter(filter, props, emit)

const shown = computed(() =>
  props.submissions
    .filter(
      s =>
        (!filter.value.system || s.aiSystemID === filter.value.system) &&
        (!filter.value.obligation || s.obligation === filter.value.obligation) &&
        regulatorMatches(obl(s), filter.value.regulator) &&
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

const emptyText = computed(() => (props.submissions.length ? w(`list.noMatch`) : w(`list.empty`)))

const pct = s => (s.coverage.total ? Math.round((s.coverage.filled / s.coverage.total) * 100) : 0)

const systemLine = s =>
  [s.aiSystemID ? props.systemName(s.aiSystemID) : w(`noSystem`), props.versionName(s.revisionID)]
    .filter(Boolean)
    .join(' · ')

const coverageLine = s => {
  const { total, filled } = s.coverage
  return filled === total
    ? w(`list.coverageAll`, { total })
    : w(`list.coverage`, { filled, total, gaps: total - filled })
}

const day = at => formatDay(at, locale.value)

const dateLine = s => {
  if (s.submittedAt) return w(`list.submittedOn`, { day: day(s.submittedAt) })
  if (!s.dueAt) return w(`list.noDeadline`)
  const due = w(`list.due`, { day: day(s.dueAt) })
  return s.dueNote ? `${due} · ${s.dueNote}` : due
}
</script>
