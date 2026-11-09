<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="mcp-history">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="mcp-history-count"
      >
        {{ $t(`${BASE}.count`, { count: sessions.length }, sessions.length) }}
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
      {{ sessions.length || filtered ? $t(`${BASE}.noMatch`) : $t(`${BASE}.empty`) }}
    </CEmptyState>

    <template v-else>
      <CCardGrid
        :min-width="CARD_MIN_WIDTH"
        :max-columns="CARD_COLUMNS"
        data-test-id="mcp-history-grid"
      >
        <CCard
          v-for="s in cards"
          :key="s.sessionID"
          icon="pi pi-link"
          hue="slate"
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

      <div v-if="more" class="flex justify-center">
        <Button
          :label="$t(`${BASE}.more`)"
          severity="secondary"
          size="small"
          outlined
          :loading="loadingMore"
          data-test-id="mcp-history-more"
          @click="loadMore"
        />
      </div>
    </template>
  </div>

  <McpSessionPanel v-else :project="project" :session-id="openId" @back="close" />
</template>

<script setup>
import { components, useHeldLoading } from '@planetcrust/human-vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useRoleText } from '../../composables/useRoleText'
import { RANGES } from '../../config/eventLog'
import {
  MCP_STATUSES,
  STATUS_TONES,
  clientLabel,
  historyQuery,
  statsLine,
  toolChain,
} from '../../config/mcpHistory'
import { textMatches } from '../../config/registerFilters'
import { MCP_SESSION_PAGE, useConsoleStore } from '../../stores/console'
import { formatDate } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import McpSessionPanel from './McpSessionPanel.vue'
import { useSectionChips } from './useSectionChips'

// Setup › MCP History: every session an MCP client held with the project's
// MCP server, newest first, as a card each — who authorised it, the tools it
// called, what it amounted to — opening to its tool calls. Filtered on the
// server by status, MCP client, person and period; searched among the loaded.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.mcpHistory'
const CARD_MIN_WIDTH = 300
const CARD_COLUMNS = 3

const { CCard, CCardGrid, CEmptyState, CPill, CTypeChip } = components
const { t, locale } = useI18n()
const store = useConsoleStore()
const { roleName } = useRoleText()
const sectionChips = useSectionChips()
const { openId, open, close } = useOpenPanel()

const sessions = ref([])
const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)
const loadingMore = ref(false)
const more = ref(false)
const facets = ref({ userIDs: [], clientNames: [] })

const query = ref('')
const filter = ref({ status: '', client: '', person: '', range: '' })
const filtered = computed(() => Object.values(filter.value).some(Boolean))
const userName = id => store.userById(String(id))?.name || String(id)

const rolesOf = s => (s.roles?.length ? s.roles.map(roleName).join(', ') : t(`${BASE}.noRole`))

const cards = computed(() =>
  sessions.value
    .map(s => ({
      ...s,
      who: userName(s.userID),
      roles: rolesOf(s),
      chain: toolChain(s.tools),
      stats: statsLine(t, s),
      sections: sectionChips(s.sections),
      started: formatDate(s.startedAt, locale.value),
      client: clientLabel(s),
    }))
    .filter(c => textMatches(query.value, c.who, c.roles, c.client, c.chain)),
)

const filterSpecs = computed(() => [
  {
    key: 'status',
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

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const set = await store.loadMcpSessions(props.project, '', historyQuery(filter.value))
    sessions.value = set
    more.value = set.length === MCP_SESSION_PAGE
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

const loadMore = async () => {
  loadingMore.value = true
  try {
    const last = sessions.value[sessions.value.length - 1]
    const set = await store.loadMcpSessions(
      props.project,
      last?.sessionID || '',
      historyQuery(filter.value),
    )
    sessions.value = [...sessions.value, ...set]
    more.value = set.length === MCP_SESSION_PAGE
  } finally {
    loadingMore.value = false
  }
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
</script>
