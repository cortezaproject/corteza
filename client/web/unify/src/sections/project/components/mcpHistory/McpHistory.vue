<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="mcp-history">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="mcp-history-count"
      >
        {{ $t(`${BASE}.count`, { count: total }, total) }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:query="query"
      v-model:filter="filter"
      :filters="filterSpecs"
      :search-placeholder="$t(`${BASE}.search`)"
      test-id="mcp-history"
    />

    <CEmptyState v-if="failed" data-test-id="mcp-history-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CCardGrid
      v-else-if="pending"
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      loading
    />

    <CEmptyState v-else-if="!cards.length" data-test-id="mcp-history-empty">
      {{ filtered || searched ? $t(`${BASE}.noMatch`) : $t(`${BASE}.empty`) }}
    </CEmptyState>

    <template v-else>
      <CPanel v-if="view === 'list'" flush>
        <DataTable
          :pt="LIST_PT"
          :value="cards"
          data-key="sessionID"
          row-hover
          :row-class="() => 'cursor-pointer'"
          data-test-id="mcp-history-table"
          @row-click="open($event.data.sessionID)"
        >
          <Column :header="$t(`${BASE}.columns.session`)">
            <template #body="{ data: s }">
              <CEntityLabel
                lift
                size="sm"
                :icon="SESSION.icon"
                :hue="SESSION.hue"
                :title="s.who"
                :subtitle="s.roles"
                :data-test-id="`mcp-row-${s.sessionID}`"
              />
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.status`)">
            <template #body="{ data: s }">
              <CPill :tone="STATUS_TONES[s.status]" :data-test-id="`mcp-row-status-${s.status}`">
                {{ $t(`${BASE}.status.${s.status}`) }}
              </CPill>
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.tools`)">
            <template #body="{ data: s }">
              <p class="text-caption font-mono leading-relaxed">{{ s.chain }}</p>
              <p class="text-caption whitespace-normal break-words">{{ s.stats }}</p>
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.sections`)">
            <template #body="{ data: s }">
              <div class="flex flex-wrap gap-1.5">
                <CTypeChip v-for="c in s.sections" :key="c.key" :icon="c.icon" :label="c.label" />
              </div>
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.started`)">
            <template #body="{ data: s }">
              <div class="text-sm whitespace-normal break-words">{{ s.started }}</div>
              <div class="text-caption whitespace-normal break-words">{{ s.client }}</div>
            </template>
          </Column>
        </DataTable>
      </CPanel>

      <CCardGrid
        v-else
        :min-width="CARD_MIN_WIDTH"
        :max-columns="CARD_COLUMNS"
        data-test-id="mcp-history-grid"
      >
        <CCard
          v-for="s in cards"
          :key="s.sessionID"
          :icon="SESSION.icon"
          :hue="SESSION.hue"
          clickable
          :data-test-id="`mcp-session-${s.sessionID}`"
          @click="open(s.sessionID)"
        >
          <template #title>
            <span class="font-bold whitespace-normal break-words" data-test-id="mcp-session-who">
              {{ s.who }}
            </span>
          </template>
          <template #subtitle>
            <span class="whitespace-normal break-words">{{ s.roles }}</span>
          </template>
          <template #aside>
            <CPill :tone="STATUS_TONES[s.status]" :data-test-id="`mcp-session-status-${s.status}`">
              {{ $t(`${BASE}.status.${s.status}`) }}
            </CPill>
          </template>
          <p class="text-caption font-mono leading-relaxed" data-test-id="mcp-session-tools">
            {{ s.chain }}
          </p>
          <p class="text-caption whitespace-normal break-words" data-test-id="mcp-session-stats">
            {{ s.stats }}
          </p>
          <template v-if="s.sections.length" #chips>
            <CTypeChip v-for="c in s.sections" :key="c.key" :icon="c.icon" :label="c.label" />
          </template>
          <template #footer>
            <span class="flex-1 min-w-0 whitespace-normal break-words">
              {{ s.started }} · {{ s.client }}
            </span>
            <span class="shrink-0 font-mono text-[11px] font-semibold text-muted-color">
              {{ s.sessionID }}
            </span>
          </template>
        </CCard>
      </CCardGrid>

      <CPagerBar
        v-if="sessions.length"
        class="rounded-lg border border-surface bg-surface-0 dark:bg-surface-900"
        :pagination="pagination"
        :rows="sessions.length"
        :translations="{
          showingRange: 'general.resourceList.pagination.range',
          recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        }"
        data-test-id="mcp-history-pager"
        @page-change="onPageChange"
      />
    </template>
  </div>

  <McpSessionPanel v-else :project="project" :session-id="openId" @back="close" />
</template>

<script setup>
import { components, resourceKind, useCursorPages, useHeldLoading } from '@planetcrust/human-vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useRoleText } from '../../composables/useRoleText'
import { useServerSearch } from '../../composables/useServerSearch'
import { RANGES } from '../../config/eventLog'
import { listedName } from '../../config/people'
import {
  MCP_STATUSES,
  STATUS_TONES,
  clientLabel,
  historyQuery,
  statsLine,
  toolChain,
} from '../../config/mcpHistory'
import { MCP_SESSION_PAGE, useConsoleStore } from '../../stores/console'
import { formatDate } from '../../utils/time'
import { LIST_PT } from '../../config/projects'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import McpSessionPanel from './McpSessionPanel.vue'
import { useSectionChips } from './useSectionChips'

// Setup › MCP History: every session an MCP client held with the project's
// MCP server, newest first, as a card or a row each — who authorised it, the tools it
// called, what it amounted to — opening to its tool calls. Filtered on the
// server by status, MCP client, person and period, a page at a time; searched
// within the page shown.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.mcpHistory'
const SESSION = resourceKind('console:mcp-history')
const CARD_MIN_WIDTH = 300
const CARD_COLUMNS = 3

const { CCard, CCardGrid, CEmptyState, CEntityLabel, CPagerBar, CPanel, CPill, CTypeChip } =
  components
const { t, locale } = useI18n()
const store = useConsoleStore()
const { roleName } = useRoleText()
const sectionChips = useSectionChips()
const { openId, open, close } = useOpenPanel()

const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)
const facets = ref({ userIDs: [], clientNames: [] })

const { query, searched, params: searchParams } = useServerSearch()
const total = ref(0)
const filter = ref({ status: '', client: '', person: '', range: '' })
const filtered = computed(() => Object.values(filter.value).some(Boolean))
const userName = id => listedName(id, store.userById, t('project.console.people.hidden'))

const rolesOf = s => (s.roles?.length ? s.roles.map(roleName).join(', ') : t(`${BASE}.noRole`))

const cards = computed(() =>
  sessions.value.map(s => ({
    ...s,
    who: userName(s.userID),
    roles: rolesOf(s),
    chain: toolChain(s.tools),
    stats: statsLine(t, s),
    sections: sectionChips(s.sections),
    started: formatDate(s.startedAt, locale.value),
    client: clientLabel(s),
  })),
)

const filterSpecs = computed(() => [
  {
    key: 'status',
    quick: true,
    radio: true,
    label: t(`${BASE}.filters.status`),
    all: t(`${BASE}.filters.anyStatus`),
    options: MCP_STATUSES.map(value => ({ value, label: t(`${BASE}.status.${value}`) })),
  },
  {
    key: 'client',
    label: t(`${BASE}.filters.client`),
    all: t(`${BASE}.filters.anyClient`),
    options: facets.value.clientNames.map(value => ({ value, label: value })),
  },
  {
    key: 'person',
    label: t(`${BASE}.filters.person`),
    all: t(`${BASE}.filters.anyone`),
    options: facets.value.userIDs.map(value => ({ value, label: userName(value) })),
  },
  {
    key: 'range',
    radio: true,
    label: t(`${BASE}.filters.range`),
    all: t(`${BASE}.filters.allTime`),
    options: RANGES.map(([value]) => ({
      value,
      label: t(`project.console.eventLog.ranges.${value}`),
    })),
  },
])

const {
  rows: sessions,
  failed: pageFailed,
  pagination,
  first,
  onPageChange,
} = useCursorPages({
  limit: MCP_SESSION_PAGE,
  cursorOf: s => s.sessionID,
  fetch: async (before, limit) => {
    const query = { ...historyQuery(filter.value), ...searchParams() }
    const { set, total: all } = await store.loadMcpSessions(props.project, before, query, limit)
    if (!before) total.value = all ?? set.length
    return set
  },
})

const load = async () => {
  loading.value = true
  failed.value = false
  await first()
  failed.value = pageFailed.value
  loading.value = false
}

const loadFacets = async () => {
  try {
    facets.value = await store.loadMcpSessionFacets(props.project)
  } catch {
    facets.value = { userIDs: [], clientNames: [] }
  }
}

onMounted(() => {
  load()
  loadFacets()
})
watch(
  () => props.project?.projectID,
  () => {
    load()
    loadFacets()
  },
)
watch(filter, load, { deep: true })
watch(searched, load)
</script>
