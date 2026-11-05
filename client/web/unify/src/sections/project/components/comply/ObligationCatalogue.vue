<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="comply-obligations">
    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${T}.catalogue.search`)"
      test-id="comply-obl"
    />

    <CCardGrid v-if="pending" :min-width="440" :max-columns="3" loading />

    <CEmptyState v-else-if="!shown.length" data-test-id="comply-obl-empty">
      {{ $t(`${T}.catalogue.noMatch`) }}
    </CEmptyState>

    <CCardGrid v-else :min-width="440" :max-columns="3" data-test-id="comply-obl-grid">
      <CCard
        v-for="o in shown"
        :key="o.key"
        :title="o.name"
        :subtitle="`${o.recipient} · ${o.cadence}`"
        :icon="obligationIcon(o)"
        :hue="obligationHue(o)"
        :data-test-id="`comply-obl-${o.key}`"
      >
        {{ o.blurb }}
        <template #chips>
          <span :class="LEGAL_REF">{{ o.art }}</span>
          <CPill>{{ o.role }}</CPill>
          <CPill :tone="riskTone(o.risk)">{{ o.risk }}</CPill>
        </template>
        <template #buttons>
          <Button
            v-if="latest(o)"
            :label="$t(`${T}.catalogue.openLatest`)"
            variant="link"
            size="small"
            :data-test-id="`comply-obl-open-${o.key}`"
            @click="$emit('open', latest(o).id)"
          />
          <Button
            v-if="canGenerate"
            :label="$t(`${T}.catalogue.${latest(o) ? 'generateAgain' : 'generate'}`)"
            icon="pi pi-refresh"
            severity="secondary"
            size="small"
            :data-test-id="`comply-obl-generate-${o.key}`"
            @click="$emit('generate', o.key)"
          />
        </template>
        <template #footer>
          <span
            class="flex-1 min-w-0 whitespace-normal break-words"
            :class="{ 'font-semibold text-red-600 dark:text-red-400': !latest(o) }"
            :data-test-id="`comply-obl-latest-${o.key}`"
          >
            {{ latestLine(o) }}
          </span>
          <span :data-test-id="`comply-obl-rows-${o.key}`">
            {{ $t(`${T}.catalogue.rows`, { rows: o.rows, sourced: o.sourced }) }}
          </span>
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
  LEGAL_REF,
  latestOf,
  obligationHue,
  obligationIcon,
  riskTone,
  ROLE_FILTERS,
  roleMatches,
} from '../../config/comply'
import { blankFilter, textMatches } from '../../config/registerFilters'
import { formatDay } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'

const { CCard, CCardGrid, CEmptyState, CPill } = components

// Every obligation the regime can place on the project, in either role and
// at every risk tier, whether or not this project has generated it yet: what
// it is, who it goes to, how much of it the project can source, and the
// latest submission for it.
const props = defineProps({
  obligations: { type: Array, required: true },
  submissions: { type: Array, required: true },
  pending: { type: Boolean, default: false },
  canGenerate: { type: Boolean, default: false },
  systemName: { type: Function, required: true },
  versionName: { type: Function, required: true },
})

defineEmits(['generate', 'open'])

const T = 'project.console.comply'
const { t, locale } = useI18n()

const filters = computed(() => [
  {
    key: 'role',
    label: t(`${T}.catalogue.filters.role`),
    all: t(`${T}.catalogue.filters.roles.all`),
    radio: true,
    options: ROLE_FILTERS.filter(k => k !== 'all').map(value => ({
      value,
      label: t(`${T}.catalogue.filters.roles.${value}`),
      count: props.obligations.filter(o => roleMatches(o, value)).length,
    })),
  },
])

const filter = ref(blankFilter(filters.value))
const query = ref('')

const shown = computed(() =>
  props.obligations.filter(
    o =>
      roleMatches(o, filter.value.role) &&
      textMatches(query.value, o.name, o.art, o.role, o.risk, o.blurb, o.recipient),
  ),
)

const latest = o => latestOf(props.submissions, o.key)

const latestLine = o => {
  const s = latest(o)
  if (!s) return t(`${T}.catalogue.never`)
  return [
    t(`${T}.status.${s.status}`),
    [s.aiSystemID ? props.systemName(s.aiSystemID) : '', props.versionName(s.revisionID)]
      .filter(Boolean)
      .join(' '),
    s.submittedAt ? formatDay(s.submittedAt, locale.value) : '',
  ]
    .filter(Boolean)
    .join(' · ')
}
</script>
