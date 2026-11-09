<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.mcpHistory.list.title') }}</span>
  </Teleport>

  <CViewContainer class="flex flex-col gap-3">
    <CResourceList
      resource="console:mcp-history"
      :title="$t('system.mcpHistory.list.title')"
      :description="$t('system.mcpHistory.list.description')"
      primary-key="sessionID"
      :fields="fields"
      :items="items"
      :filter="filter"
      :filter-defaults="FILTER_DEFAULTS"
      :filter-labels="filterLabels"
      :sorting="{}"
      :pagination="{}"
      :loading="loading && items.length === 0"
      hide-search
      hide-pagination
      :translations="{
        noItems: filtered ? $t(`${P}.noMatch`) : $t('system.mcpHistory.list.empty'),
      }"
      clickable
      class="flex-1 min-h-0"
      data-test-id="admin-mcp-history"
      @update:filter="setFilter"
      @row-click="
        ({ data }) =>
          $router.push({ name: 'system.mcpHistory.session', params: { sessionID: data.sessionID } })
      "
    >
      <template #header>
        <CSegmented
          v-model="filter.range"
          :options="rangeOptions"
          option-label="label"
          option-value="value"
          test-id="mcp-filter-range"
          :aria-label="$t('system.mcpHistory.list.filter.range')"
          data-test-id="mcp-filter-range"
          @update:model-value="reload"
        />
      </template>

      <template #filter>
        <Button
          :label="$t('general.filter.label')"
          icon="pi pi-filter"
          severity="secondary"
          size="small"
          outlined
          data-test-id="mcp-filter-open"
          @click="filterMenu.toggle($event)"
        />
      </template>

      <template #body-started="{ data }">
        <div class="flex flex-col min-w-28 whitespace-nowrap">
          <span>{{ relativeTime(data.startedAt, locale) }}</span>
          <span class="text-xs text-muted-color">{{ formatDate(data.startedAt, locale) }}</span>
        </div>
      </template>

      <template #body-who="{ data }">
        <CUserAvatar :userID="String(data.userID)" :name="userName(data.userID)" with-name />
      </template>

      <template #body-client="{ data }">
        <div class="flex flex-col min-w-32">
          <span class="whitespace-normal break-words">{{ data.clientName || '–' }}</span>
          <span v-if="data.clientVersion" class="text-xs text-muted-color">
            {{ data.clientVersion }}
          </span>
        </div>
      </template>

      <template #body-projects="{ data }">
        <div class="flex flex-wrap gap-1.5 min-w-40" data-test-id="mcp-row-projects">
          <CEntityTag v-for="p in data.projects || []" :key="p.projectID" v-bind="projectTag(p)" />
        </div>
      </template>

      <template #body-calls="{ data }">
        <div class="flex flex-col min-w-48 max-w-[28rem]">
          <span>{{ callsLabel(data) }}</span>
          <span
            class="text-xs text-muted-color font-mono whitespace-normal [overflow-wrap:anywhere]"
          >
            {{ toolChain(data.tools) }}
          </span>
        </div>
      </template>

      <template #body-status="{ data }">
        <CPill :tone="STATUS_TONES[data.status]" :data-test-id="`mcp-row-status-${data.status}`">
          {{ $t(`${P}.status.${data.status}`) }}
        </CPill>
      </template>

      <template v-if="items.length && more" #footer>
        <div class="flex justify-center px-3 py-2">
          <Button
            :label="$t(`${P}.more`)"
            :loading="loading"
            severity="secondary"
            size="small"
            data-test-id="admin-mcp-history-more"
            @click="load(false)"
          />
        </div>
      </template>
    </CResourceList>

    <Popover ref="filterMenu">
      <div class="flex flex-col gap-4 p-2 w-72" data-test-id="mcp-filter-menu">
        <CFormGroup v-for="f in selects" :key="f.key" :label="f.label">
          <CInputSelect
            v-model="filter[f.key]"
            :options="f.options"
            option-label="label"
            option-value="value"
            :placeholder="f.all"
            :hide-search="f.options.length < 8"
            show-clear
            size="small"
            :data-test-id="`mcp-filter-${f.key}`"
            @update:model-value="reload"
          />
        </CFormGroup>
      </div>
    </Popover>
  </CViewContainer>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { RANGES } from '@/sections/project/config/eventLog'
import {
  MCP_STATUSES,
  STATUS_TONES,
  historyQuery,
  toolChain,
} from '@/sections/project/config/mcpHistory'
import { MCP_SESSION_PAGE, useConsoleStore } from '@/sections/project/stores/console'
import { formatDate, relativeTime } from '@/sections/project/utils/time'
import { useNames } from '../ActionLog/names'

// Admin › AI › MCP History: every session an MCP client held with the
// organisation's MCP server, newest first, a row each — when, who authorised
// it, the client, the projects it called into, its calls and what it amounted
// to — filtered on the server by period, status, client, person and project.
const P = 'project.console.mcpHistory'

const { CEntityTag, CInputSelect, CPill, CResourceList, CSegmented, CUserAvatar, CViewContainer } =
  components

const { t, locale } = useI18n()
const store = useConsoleStore()
const names = useNames({
  system: inject('$SystemAPI'),
  compose: inject('$ComposeAPI'),
  automation: inject('$AutomationAPI'),
})

const FILTER_DEFAULTS = { range: 'any', status: '', client: '', person: '', project: '' }
const filter = reactive({ ...FILTER_DEFAULTS })
const filtered = computed(() =>
  Object.keys(FILTER_DEFAULTS).some(k => filter[k] !== FILTER_DEFAULTS[k]),
)

const items = ref([])
const loading = ref(false)
const more = ref(false)
const facets = ref({ userIDs: [], clientNames: [], projects: [] })
const filterMenu = ref(null)

const userName = id => store.userById(String(id))?.name || String(id)

// A project a session called into as the admin event log tags it, its
// version left out: the session's calls span the whole chain.
const projectTag = p => {
  const tag = names.project(String(p.projectID))
  if (!tag) return { name: projectLabel(p) }
  const { version: _version, ...rest } = tag
  return rest
}
const projectLabel = p =>
  p.projectID === '0' || !p.projectID ? t(`${P}.organisation`) : p.name || p.projectID

const callsLabel = s =>
  t(`${P}.toolCallsValue`, {
    calls: s.callCount,
    writes: t(`${P}.stats.writes`, { count: s.writeCount }, s.writeCount),
  })

const fields = [
  { key: 'started', sortable: false, header: t('system.mcpHistory.list.columns.started') },
  { key: 'who', sortable: false, wrap: true, header: t('system.mcpHistory.list.columns.who') },
  {
    key: 'client',
    sortable: false,
    wrap: true,
    header: t('system.mcpHistory.list.columns.client'),
  },
  {
    key: 'projects',
    sortable: false,
    wrap: true,
    header: t('system.mcpHistory.list.columns.projects'),
  },
  { key: 'calls', sortable: false, wrap: true, header: t('system.mcpHistory.list.columns.calls') },
  { key: 'status', sortable: false, header: t('system.mcpHistory.list.columns.status') },
]

const rangeOptions = [
  { value: 'any', label: t(`${P}.filters.allTime`) },
  ...RANGES.map(([value]) => ({ value, label: t(`project.console.eventLog.ranges.${value}`) })),
]

const statusOptions = MCP_STATUSES.map(value => ({ value, label: t(`${P}.status.${value}`) }))
const clientOptions = computed(() =>
  facets.value.clientNames.map(value => ({ value, label: value })),
)
const personOptions = computed(() =>
  facets.value.userIDs.map(value => ({ value, label: userName(value) })),
)
const projectOptions = computed(() =>
  facets.value.projects.map(p => ({ value: String(p.projectID), label: projectLabel(p) })),
)

const selects = computed(() => [
  {
    key: 'status',
    label: t(`${P}.filters.status`),
    all: t(`${P}.filters.anyStatus`),
    options: statusOptions,
  },
  {
    key: 'client',
    label: t(`${P}.filters.client`),
    all: t(`${P}.filters.anyClient`),
    options: clientOptions.value,
  },
  {
    key: 'person',
    label: t(`${P}.filters.person`),
    all: t(`${P}.filters.anyone`),
    options: personOptions.value,
  },
  {
    key: 'project',
    label: t('system.mcpHistory.list.filter.project'),
    all: t('system.mcpHistory.list.filter.anyProject'),
    options: projectOptions.value,
  },
])

// Every filter set but the period, as a removable chip above the table.
const optionLabel = (options, v) => options.find(o => o.value === v)?.label ?? v
const filterLabels = computed(() => ({
  status: { label: t(`${P}.filters.status`), value: v => optionLabel(statusOptions, v) },
  client: { label: t(`${P}.filters.client`), value: v => v },
  person: { label: t(`${P}.filters.person`), value: userName },
  project: {
    label: t('system.mcpHistory.list.filter.project'),
    value: v => optionLabel(projectOptions.value, v),
  },
}))

let loadSeq = 0

async function load(reset = false) {
  if (loading.value && !reset) return
  const before = reset ? '' : items.value[items.value.length - 1]?.sessionID || ''
  loading.value = true
  const mySeq = ++loadSeq
  try {
    const query = historyQuery({ ...filter, range: filter.range === 'any' ? '' : filter.range })
    const set = await store.loadOrgMcpSessions(before, query)
    if (mySeq !== loadSeq) return
    items.value = reset ? set : [...items.value, ...set]
    names.resolve(
      set.flatMap(s => (s.projects || []).map(p => ({ projectID: String(p.projectID) }))),
    )
    more.value = set.length === MCP_SESSION_PAGE
  } finally {
    if (mySeq === loadSeq) loading.value = false
  }
}

function reload() {
  load(true)
}

function setFilter(changes) {
  Object.assign(filter, changes)
  reload()
}

onMounted(async () => {
  load(true)
  try {
    facets.value = await store.loadOrgMcpSessionFacets()
  } catch {
    facets.value = { userIDs: [], clientNames: [], projects: [] }
  }
})
</script>
