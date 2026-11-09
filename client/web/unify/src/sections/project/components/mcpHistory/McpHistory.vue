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

    <CEmptyState v-if="failed" data-test-id="mcp-history-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CCardGrid
      v-else-if="pending"
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      loading
    />

    <CEmptyState v-else-if="!sessions.length" data-test-id="mcp-history-empty">
      {{ $t(`${BASE}.empty`) }}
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
import { STATUS_TONES, clientLabel, statsLine, toolChain } from '../../config/mcpHistory'
import { MCP_SESSION_PAGE, useConsoleStore } from '../../stores/console'
import { formatDate } from '../../utils/time'
import SectionLead from '../shared/SectionLead.vue'
import McpSessionPanel from './McpSessionPanel.vue'
import { useSectionChips } from './useSectionChips'

// Setup › MCP History: every session an MCP client held with the project's
// MCP server, newest first, as a card each — who authorised it, the tools it
// called, what it amounted to — opening to its tool calls.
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

const rolesOf = s => (s.roles?.length ? s.roles.map(roleName).join(', ') : t(`${BASE}.noRole`))

const cards = computed(() =>
  sessions.value.map(s => ({
    ...s,
    who: store.userById(String(s.userID))?.name || s.userID,
    roles: rolesOf(s),
    chain: toolChain(s.tools),
    stats: statsLine(t, s),
    sections: sectionChips(s.sections),
    started: formatDate(s.startedAt, locale.value),
    client: clientLabel(s),
  })),
)

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const set = await store.loadMcpSessions(props.project)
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
    const set = await store.loadMcpSessions(props.project, last?.sessionID || '')
    sessions.value = [...sessions.value, ...set]
    more.value = set.length === MCP_SESSION_PAGE
  } finally {
    loadingMore.value = false
  }
}

onMounted(load)
watch(() => props.project?.projectID, load)
</script>
