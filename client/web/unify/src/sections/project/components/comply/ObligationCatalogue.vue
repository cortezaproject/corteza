<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="comply-obligations">
    <SectionLead :text="lead">
      <span class="text-caption whitespace-nowrap" data-test-id="comply-obl-count">
        {{
          w(
            `catalogue.count`,
            { shown: shown.length, total: obligations.length },
            obligations.length,
          )
        }}
      </span>
    </SectionLead>
    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="w(`catalogue.search`)"
      test-id="comply-obl"
    />

    <CCardGrid v-if="pending" :min-width="560" :max-columns="1" loading />

    <CEmptyState v-else-if="!shown.length" data-test-id="comply-obl-empty">
      {{ w(`catalogue.noMatch`) }}
    </CEmptyState>

    <div v-else class="flex flex-col gap-3" data-test-id="comply-obl-list">
      <CPanel v-for="o in shown" :key="o.key" :data-test-id="`comply-obl-${o.key}`">
        <div class="flex flex-wrap items-start gap-3">
          <CIconTile :icon="obligationIcon(o)" :hue="obligationHue(o)" />
          <div class="flex-[1_1_420px] min-w-0 flex flex-col gap-1.5">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-item-title">{{ o.name }}</span>
              <span :class="LEGAL_REF">{{ o.art }}</span>
              <CTypeChip>{{ o.role }}</CTypeChip>
              <CPill :tone="riskTone(o.risk)">{{ o.risk }}</CPill>
              <CTypeChip
                v-if="o.regulator"
                icon="pi pi-building"
                hue="red"
                filled
                :data-test-id="`comply-obl-regulator-${o.key}`"
              >
                {{ o.regulator }}
              </CTypeChip>
            </div>
            <p class="text-description">{{ o.blurb }}</p>
            <p class="text-caption">{{ o.recipient }} · {{ o.cadence }}</p>
          </div>
          <div class="flex-[0_0_260px] min-w-[220px] flex flex-col items-start gap-2">
            <span
              class="text-sm"
              :class="
                latest(o) ? 'text-muted-color' : 'font-semibold text-red-600 dark:text-red-400'
              "
              :data-test-id="`comply-obl-latest-${o.key}`"
            >
              {{ latestLine(o) }}
            </span>
            <span class="text-caption" :data-test-id="`comply-obl-rows-${o.key}`">
              {{ w(`catalogue.rows`, { rows: o.rows, sourced: o.sourced }) }}
            </span>
            <div class="flex flex-wrap items-center gap-2">
              <Button
                v-if="canGenerate"
                :label="w(`catalogue.${latest(o) ? 'generateAgain' : 'generate'}`)"
                icon="pi pi-refresh"
                severity="secondary"
                size="small"
                :data-test-id="`comply-obl-generate-${o.key}`"
                @click="$emit('generate', o.key)"
              />
              <Button
                v-if="latest(o)"
                :label="w(`catalogue.openLatest`)"
                variant="link"
                size="small"
                :data-test-id="`comply-obl-open-${o.key}`"
                @click="$emit('open', latest(o).id)"
              />
            </div>
          </div>
        </div>
      </CPanel>
    </div>
  </div>
</template>

<script setup>
import { useComplyWords } from '../../composables/useComplyWords'
import { components } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  LEGAL_REF,
  latestOf,
  obligationHue,
  obligationIcon,
  regulatorMatches,
  riskTone,
  roleMatches,
} from '../../config/comply'
import { blankFilter, textMatches } from '../../config/registerFilters'
import { useRegulatorFilter } from '../../composables/useRegulatorFilter'
import { formatDay } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'

const { CCardGrid, CEmptyState, CIconTile, CPanel, CPill, CTypeChip } = components

// Every obligation the regime can place on the project, in either role and
// at every risk tier, whether or not this project has generated it yet: what
// it is, who it goes to, how much of it the project can source, and the
// latest submission for it.
const props = defineProps({
  lead: { type: String, default: '' },
  obligations: { type: Array, required: true },
  submissions: { type: Array, required: true },
  regulators: { type: Array, default: () => [] },
  regulator: { type: String, default: '' },
  pending: { type: Boolean, default: false },
  canGenerate: { type: Boolean, default: false },
  systemName: { type: Function, required: true },
  versionName: { type: Function, required: true },
})

const emit = defineEmits(['generate', 'open', 'update:regulator'])

const { w, regime } = useComplyWords()
const { locale } = useI18n()

const filters = computed(() => [
  {
    key: 'role',
    label: w(`catalogue.filters.role`),
    all: w(`catalogue.filters.roles.all`),
    radio: true,
    options: regime.value.roles
      .filter(k => k !== 'all')
      .map(value => ({
        value,
        label: w(`catalogue.filters.roles.${value}`),
        count: props.obligations.filter(o => roleMatches(o, value)).length,
      })),
  },
  ...(props.regulators.length
    ? [
        {
          key: 'regulator',
          label: w(`list.filters.regulator`),
          all: w(`list.filters.allRegulators`),
          options: props.regulators.map(r => ({ value: r.key, label: r.key })),
        },
      ]
    : []),
])

const filter = ref(blankFilter(filters.value))
const query = ref('')
useRegulatorFilter(filter, props, emit)

const shown = computed(() =>
  props.obligations.filter(
    o =>
      roleMatches(o, filter.value.role) &&
      regulatorMatches(o, filter.value.regulator) &&
      textMatches(query.value, o.name, o.art, o.role, o.risk, o.blurb, o.recipient),
  ),
)

const latest = o => latestOf(props.submissions, o.key)

const latestLine = o => {
  const s = latest(o)
  if (!s) return w(`catalogue.never`)
  return [
    w(`status.${s.status}`),
    [s.aiSystemID ? props.systemName(s.aiSystemID) : '', props.versionName(s.revisionID)]
      .filter(Boolean)
      .join(' '),
    s.submittedAt ? formatDay(s.submittedAt, locale.value) : '',
  ]
    .filter(Boolean)
    .join(' · ')
}
</script>
