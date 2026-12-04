<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="mr-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="mr-counts"
      >
        {{ countLine }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly" data-test-id="mr-read-only">
      {{ $t(`${T}.readOnly`) }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${T}.search`)"
      test-id="mr"
    >
      <template #actions>
        <Button
          v-if="editable"
          :label="$t(`${T}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="mr-new"
          @click="open('new')"
        />
        <Button
          v-tooltip.bottom="referenceHint"
          :label="$t(`${T}.reference.title`)"
          icon="pi pi-book"
          severity="secondary"
          outlined
          size="small"
          data-test-id="mr-evr-open"
          @click="referenceOpen = true"
        />
        <span
          v-if="!loading && scenarios.length"
          class="self-center text-xs whitespace-normal break-words"
          :class="
            uncovered ? 'font-semibold text-amber-600 dark:text-amber-400' : 'text-muted-color'
          "
          data-test-id="mr-uncovered"
        >
          {{
            uncovered ? $t(`${T}.uncovered`, { count: uncovered }, uncovered) : $t(`${T}.covered`)
          }}
        </span>
      </template>
    </RegisterToolbar>

    <EventLogReference
      :visible="referenceOpen"
      :catalogue="catalogue"
      :editable="editable"
      @close="referenceOpen = false"
      @create="createFrom"
    />

    <CPanel flush v-if="view === 'list'">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="mr-table"
        @row-click="open($event.data.id)"
      >
        <Column :header="$t(`${T}.columns.rule`)">
          <template #body="{ data: r }">
            <div class="flex flex-col gap-1 min-w-0" :data-test-id="`mr-row-${r.id}`">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-item-title">
                  {{ r.name || $t(`${T}.untitled`) }}
                </span>
                <StatusPill :tone="STATUS_TONE[r.status]">
                  {{ $t(`${T}.statuses.${r.status}`) }}
                </StatusPill>
              </div>
              <span class="text-caption">
                {{ scenarioName(r.riskScenarioID) }}
              </span>
              <span
                v-if="goneSteps(r, held).length"
                class="text-xs font-semibold text-amber-600 dark:text-amber-400 whitespace-normal break-words"
              >
                {{ goneLine(r) }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.watches`)">
          <template #body="{ data: r }">
            <span class="text-body">{{ summary(r) }}</span>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.pattern`)">
          <template #body="{ data: r }">
            <div class="flex flex-col items-start gap-1">
              <CTypeChip icon="pi pi-angle-double-right">
                {{ $t(`${T}.patterns.${r.pattern}.label`) }}
              </CTypeChip>
              <span class="text-xs text-muted-color">
                {{ $t(`${T}.stepCount`, { count: r.steps.length }, r.steps.length) }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.fired`)">
          <template #body="{ data: r }">
            <span class="text-xs font-semibold text-color whitespace-normal break-words">
              {{ firesLine(r) }}
            </span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: r }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(r)"
                :label="menuLabel(r)"
                :test-id="`mr-row-menu-${r.id}`"
              />
            </span>
          </template>
        </Column>
        <template #empty>
          <CTableSkeleton v-if="pending" />
          <CEmptyState v-else-if="emptyState" bare :data-test-id="emptyState.id">
            {{ emptyState.text }}
          </CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="pending"
      loading
    />

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      v-else
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      data-test-id="mr-grid"
    >
      <CCard
        v-for="r in paged"
        :key="r.id"
        :items="menuOf(r)"
        :menu-label="menuLabel(r)"
        :menu-test-id="`mr-menu-${r.id}`"
        :title="r.name || $t(`${T}.untitled`)"
        :subtitle="scenarioName(r.riskScenarioID)"
        :icon="ownOver(r, RULE).icon"
        :hue="ownOver(r, RULE).hue"
        clickable
        :data-test-id="`mr-card-${r.id}`"
        @click="open(r.id)"
      >
        <template #aside>
          <StatusPill :tone="STATUS_TONE[r.status]" :data-test-id="`mr-status-${r.id}`">
            {{ $t(`${T}.statuses.${r.status}`) }}
          </StatusPill>
        </template>

        <div
          class="rounded-lg border border-surface bg-emphasis px-3 py-2.5 text-body"
          :data-test-id="`mr-summary-${r.id}`"
        >
          {{ summary(r) }}
        </div>
        <div
          v-if="goneSteps(r, held).length"
          class="text-xs font-semibold text-amber-600 dark:text-amber-400 whitespace-normal break-words"
          :data-test-id="`mr-gone-${r.id}`"
        >
          {{ goneLine(r) }}
        </div>

        <template #chips>
          <CTypeChip icon="pi pi-angle-double-right" :data-test-id="`mr-pattern-${r.id}`">
            {{ $t(`${T}.patterns.${r.pattern}.label`) }}
          </CTypeChip>
          <span class="text-xs text-muted-color">
            {{ $t(`${T}.stepCount`, { count: r.steps.length }, r.steps.length) }}
          </span>
          <span class="text-xs font-semibold text-color" :data-test-id="`mr-fires-${r.id}`">
            {{ firesLine(r) }}
          </span>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="mr" />
  </div>
</template>

<script setup>
import { ownOver } from '@/utils/itemNav'
import { components, resourceKind, useClientPages } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  eventGroups,
  goneSteps,
  PATTERN_KEYS,
  ruleLive,
  ruleMatches,
  RULE_RESOURCE,
  STATUS_TONE,
} from '../../config/monitoringRules'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { useItemMenu } from '../../composables/useItemMenu'
import RegisterPager from '../shared/RegisterPager.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import EventLogReference from './EventLogReference.vue'
import { T, useRuleRegisterContext } from './useRuleRegister'

// Govern › Monitoring Rules' list: the version's rules as cards or table rows,
// searched and filtered by AI system, scenario and pattern.
defineProps({
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const { CCard, CCardGrid, CEmptyState, CItemMenu, CPanel, CTableSkeleton, CTypeChip } = components

const RULE = resourceKind('system:project-monitoring-rule')

const { t } = useI18n()
const {
  editable,
  readOnly,
  items,
  loading,
  failed,
  pending,
  catalogue,
  scenarios,
  systems,
  held,
  open,
  query,
  filter,
  startEvent,
  duplicate,
  remove,
  scenarioLabel,
  scenarioName,
  scenarioSystems,
  summary,
  goneLine,
  firesLine,
} = useRuleRegisterContext()

const filters = computed(() => [
  {
    key: 'aiSystemID',
    label: t(`${T}.fields.aiSystem`),
    all: t(`${T}.allSystems`),
    options: systems.value.map(s => ({
      value: s.id,
      label: s.name || t(`${T}.untitledSystem`),
      count: items.value.filter(r => scenarioSystems(r.riskScenarioID).includes(s.id)).length,
    })),
  },
  {
    key: 'riskScenarioID',
    label: t(`${T}.fields.scenario`),
    all: t(`${T}.allScenarios`),
    options: scenarios.value
      .filter(s => !filter.value.aiSystemID || s.aiSystemIDs.includes(filter.value.aiSystemID))
      .map(s => ({
        value: s.id,
        label: scenarioLabel(s),
        count: items.value.filter(r => r.riskScenarioID === s.id).length,
      })),
  },
  {
    key: 'pattern',
    label: t(`${T}.fields.pattern`),
    all: t(`${T}.allPatterns`),
    options: PATTERN_KEYS.map(value => ({
      value,
      label: t(`${T}.patterns.${value}.label`),
      count: items.value.filter(r => r.pattern === value).length,
    })),
  },
])

const shown = computed(() =>
  items.value
    .filter(r =>
      ruleMatches(
        r,
        filter.value,
        query.value,
        scenarioSystems,
        `${summary(r)} ${scenarioName(r.riskScenarioID)}`,
      ),
    )
    .sort((a, b) => (a.name || '').localeCompare(b.name || '')),
)

// A rule's ⋮: Duplicate on an editable version, then Permissions, and Delete
// for whoever may delete it.
const itemMenu = useItemMenu()
const nameOf = r => r.name || t(`${T}.untitled`)
const menuLabel = r => itemMenu.label(nameOf(r))
const menuOf = r => [
  ...(editable.value
    ? [
        {
          key: 'duplicate',
          label: t(`${T}.duplicate`),
          icon: 'pi pi-copy',
          command: () => duplicate(r),
        },
      ]
    : []),
  ...itemMenu.tail({
    resource: `${RULE_RESOURCE}/${r.id}`,
    name: nameOf(r),
    onDelete: editable.value && r.canDelete ? () => remove(r) : null,
  }),
]

const pages = useClientPages(shown, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (failed.value) return { id: 'mr-failed', text: t('project.console.panel.loadFailed') }
  if (!shown.value.length)
    return {
      id: 'mr-empty',
      text: items.value.length
        ? t('project.console.register.none')
        : t(`${T}.${editable.value ? 'empty' : 'emptyReadOnly'}`),
    }
  return null
})

const countLine = computed(() =>
  shown.value.length === items.value.length
    ? t(`${T}.count`, { count: items.value.length }, items.value.length)
    : t(`${T}.shown`, { shown: shown.value.length, count: items.value.length }),
)

// Harm scenarios of the version no live rule watches for.
const uncovered = computed(
  () =>
    scenarios.value.filter(
      s =>
        s.kind === 'harm' &&
        !items.value.some(r => ruleLive(r, held.value) && r.riskScenarioID === s.id),
    ).length,
)

// The Event log reference.
const referenceOpen = ref(false)

// The reference button's hint, with how many events and categories it holds
// once the catalogue is in.
const referenceHint = computed(() => {
  const card = t(`${T}.reference.card`)
  if (!catalogue.value.length) return card
  const groups = eventGroups(catalogue.value)
  const events = groups.reduce((n, g) => n + g.items.length, 0)
  const total = t(`${T}.reference.total`, {
    events: t(`${T}.reference.count`, { count: events }, events),
    categories: t(`${T}.reference.categories`, { count: groups.length }, groups.length),
  })
  return `${card} ${total}.`
})

const createFrom = event => {
  referenceOpen.value = false
  startEvent.value = event
  open('new')
}
</script>
