<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.actionlog.list.title') }}</span>
  </Teleport>

  <CViewContainer class="flex flex-col gap-3">
    <CResourceList
      resource="console:action-log"
      :title="$t('system.actionlog.list.title')"
      :description="$t('system.actionlog.list.description')"
      ref="list"
      primary-key="actionID"
      :fields="fields"
      :items="items"
      :filter="filter"
      :filter-defaults="FILTER_DEFAULTS"
      :filter-labels="filterLabels"
      :sorting="{}"
      :pagination="{}"
      :loading="loading && items.length === 0"
      :expandable="true"
      hide-search
      hide-pagination
      class="flex-1 min-h-0"
      @update:filter="setFilter"
    >
      <template #header>
        <div class="flex flex-wrap items-center gap-2">
          <CSegmented
            v-model="filter.range"
            :options="rangeOptions"
            option-label="label"
            option-value="value"
            test-id="filter-range"
            :aria-label="$t('system.actionlog.list.range.label')"
            data-test-id="filter-range"
            @update:model-value="reload"
          />
          <div v-if="filter.range === 'custom'" class="flex items-center gap-2">
            <CInputDateTime
              v-model="filter.from"
              class="w-52"
              value-type="date"
              size="small"
              :placeholder="$t('system.actionlog.list.filter.from')"
              @update:model-value="reload"
            />
            <span class="text-muted-color">–</span>
            <CInputDateTime
              v-model="filter.to"
              class="w-52"
              value-type="date"
              size="small"
              :placeholder="$t('system.actionlog.list.filter.to')"
              @update:model-value="reload"
            />
          </div>
        </div>
      </template>

      <template #filter>
        <Button
          :label="$t('general.filter.label')"
          icon="pi pi-filter"
          severity="secondary"
          size="small"
          outlined
          data-test-id="filter-open"
          @click="filterMenu.toggle($event)"
        />
      </template>

      <template #body-timestamp="{ data }">
        <div
          class="flex flex-col min-w-28 whitespace-nowrap"
          v-tooltip.top="locFullDateTime(data.timestamp)"
        >
          <span>{{ relativeTime(data.timestamp, locale) }}</span>
          <span class="text-xs text-muted-color">{{ formatDate(data.timestamp, locale) }}</span>
        </div>
      </template>

      <template #body-event="{ data }">
        <div class="flex items-start gap-3 min-w-64 max-w-[40rem]" data-test-id="event-cell">
          <span
            class="relative shrink-0 mt-0.5"
            v-tooltip.top="eventBadge(data) ? severityLabel(data.severity) : undefined"
            data-test-id="event-tile"
          >
            <CIconTile v-bind="eventTile(data)" tile="soft" size="sm" />
            <span
              v-if="eventBadge(data)"
              class="absolute -right-1 -bottom-1 w-4 h-4 rounded-full grid place-items-center text-white ring-2 ring-surface-0 dark:ring-surface-900"
              :class="eventBadge(data).bg"
              :data-severity-badge="eventBadge(data).key"
            >
              <i
                v-if="eventBadge(data).icon"
                :class="eventBadge(data).icon"
                class="text-[0.5rem]"
                aria-hidden="true"
              />
              <span v-else class="text-[0.65rem] font-bold leading-none" aria-hidden="true">!</span>
            </span>
          </span>
          <div class="flex flex-col min-w-0">
            <span
              :class="[
                'self-start font-medium whitespace-normal [overflow-wrap:anywhere]',
                FILTER_HOVER,
              ]"
              @click.stop="drillEvent(data)"
            >
              {{ describeEvent(data.resource, data.action) }}
            </span>
            <span
              v-if="subject(data) || detail(data)"
              class="text-description whitespace-normal [overflow-wrap:anywhere]"
            >
              <span
                v-if="subject(data)"
                :class="[FILTER_HOVER, 'text-primary-500']"
                data-test-id="event-resource"
                @click.stop="drill('resource', data.resource)"
              >
                {{ subject(data) }}
              </span>
              {{ subject(data) && detail(data) ? `· ${detail(data)}` : detail(data) }}
            </span>
          </div>
        </div>
      </template>

      <template #body-actor="{ data }">
        <div class="flex flex-col min-w-40">
          <span
            v-if="data.actor || given(data.actorID)"
            v-tooltip.top="data.actorID"
            class="self-start"
            :class="FILTER_HOVER"
            @click.stop="drill('actorID', data.actorID)"
          >
            <CUserAvatar :userID="data.actorID" :name="actorLabel(data)" with-name />
          </span>
          <span
            v-if="hasVia(data) || mcpOf(data)"
            class="text-xs text-muted-color whitespace-normal max-w-64 [overflow-wrap:anywhere]"
            data-test-id="actor-via"
          >
            {{ $t('system.actionlog.list.via') }}
            <span
              v-if="given(data.agentID)"
              :class="FILTER_HOVER"
              @click.stop="drill('agentID', data.agentID)"
            >
              {{ names.name('agent', data.agentID) }}
            </span>
            <template v-if="given(data.agentID) && given(data.authClientID)">·</template>
            <span
              v-if="given(data.authClientID)"
              :class="FILTER_HOVER"
              @click.stop="drill('authClientID', data.authClientID)"
            >
              {{ names.name('client', data.authClientID) }}
            </span>
            <template v-if="mcpOf(data)">
              <span v-if="hasVia(data)" class="mx-1">·</span>
              {{ mcpOf(data).clientName }} ·
              <router-link
                :to="{
                  name: 'system.mcpHistory.session',
                  params: { sessionID: mcpOf(data).sessionID },
                }"
                class="text-primary hover:underline"
                data-test-id="actor-mcp-session"
                @click.stop
              >
                {{ $t('system.actionlog.list.mcpSession') }}
                <i class="pi pi-arrow-up-right text-[10px]" aria-hidden="true" />
              </router-link>
            </template>
          </span>
        </div>
      </template>

      <template #body-project="{ data }">
        <button
          v-if="given(data.projectID)"
          type="button"
          class="max-w-full text-left cursor-pointer rounded-lg [&_span]:[overflow-wrap:anywhere] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
          data-test-id="event-project"
          @click.stop="drill('projectID', data.projectID)"
        >
          <CEntityTag
            class="hover:bg-surface-200 dark:hover:bg-surface-700"
            v-bind="
              names.project(data.projectID) || { name: names.name('project', data.projectID) }
            "
          />
        </button>
      </template>

      <template v-if="items.length && more" #footer>
        <div class="flex justify-center px-3 py-2">
          <Button
            :label="$t('system.actionlog.list.loadOlder')"
            :loading="loading"
            severity="secondary"
            size="small"
            @click="loadOlder"
          />
        </div>
      </template>

      <template #expansion="{ data }">
        <div
          class="sticky left-0 flex flex-col gap-4 p-4"
          :ref="measureCell"
          :style="{ width: panelWidth ? `${panelWidth - cellPadding}px` : undefined }"
        >
          <EntryDetails :entry="selected[data.actionID] || data" :name="names.name" />
          <CPanel :title="$t('general.eventChain.title')">
            <ChainTree
              :titled="false"
              :focusID="data.actionID"
              :load="() => loadChain(data)"
              :label="e => describeEvent(e.resource, e.action)"
              :detail="chainDetail"
              :limit="CHAIN_LIMIT"
              selectable
              :selectedID="(selected[data.actionID] || data).actionID"
              @select="e => (selected[data.actionID] = e)"
            />
          </CPanel>
        </div>
      </template>
    </CResourceList>

    <Popover ref="filterMenu">
      <div class="flex flex-col gap-4 p-2 w-72" data-test-id="filter-menu">
        <CFormGroup :label="$t('system.actionlog.list.filter.actor')">
          <CInputUser v-model="filter.actorID" size="small" @update:model-value="reload" />
        </CFormGroup>

        <CFormGroup :label="$t('system.actionlog.list.filter.resource')">
          <CInputSelect
            v-model="filter.resource"
            :options="resourceOptions"
            option-label="label"
            option-value="value"
            :hide-search="false"
            show-clear
            size="small"
            data-test-id="filter-resource"
            @update:model-value="onResourcePicked"
          />
        </CFormGroup>

        <CFormGroup
          :label="$t('system.actionlog.list.filter.action')"
          :description="
            filter.resource ? $t('system.actionlog.list.filter.actionsOfType') : undefined
          "
        >
          <CInputSelect
            v-model="filter.action"
            :options="actionOptions"
            option-label="label"
            option-value="value"
            :loading="loadingActions"
            :hide-search="false"
            show-clear
            size="small"
            data-test-id="filter-action"
            @update:model-value="reload"
          />
        </CFormGroup>

        <CFormGroup :label="$t('system.actionlog.list.filter.severity')">
          <CInputSelect
            v-model="filter.severity"
            :options="severityOptions"
            option-label="label"
            option-value="value"
            show-clear
            size="small"
            @update:model-value="reload"
          />
        </CFormGroup>

        <CFormGroup :label="$t('system.actionlog.list.filter.origin')">
          <CInputSelect
            v-model="filter.origin"
            :options="ORIGINS"
            option-label="label"
            option-value="value"
            :hide-search="false"
            show-clear
            size="small"
            @update:model-value="reload"
          />
        </CFormGroup>
      </div>
    </Popover>
  </CViewContainer>
</template>

<script setup>
import { inject, reactive, computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { components, filters, resourceKind } from '@planetcrust/human-vue'
import { describeEvent } from '@/sections/admin/components/Dashboard/eventLabel'
import { formatDate, relativeTime } from '@/sections/project/utils/time'
import {
  RESOURCE_TYPES,
  COMMON_ACTIONS,
  ORIGINS,
  SEVERITY_MAP,
  actionLabel,
  originLabel,
  resourceID,
  resourceType,
  resourceTypeLabel,
} from './vocab'
import { namedByParent, useNames } from './names'
import { detailOf, subjectOf } from './row'
import { PAGE_SIZE, RANGES, buildParams } from './params'
import EntryDetails from './EntryDetails.vue'
import ChainTree from '@/components/eventChain/ChainTree.vue'

const {
  CEntityTag,
  CIconTile,
  CInputDateTime,
  CInputSelect,
  CInputUser,
  CPanel,
  CResourceList,
  CSegmented,
  CUserAvatar,
  CViewContainer,
} = components
const { locFullDateTime } = filters

const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $AutomationAPI = inject('$AutomationAPI')

const items = ref([])
const loading = ref(false)
// Whether the last page came back full, so older events may remain.
const more = ref(false)

const FILTER_DEFAULTS = {
  range: 'any',
  from: null,
  to: null,
  resource: '',
  action: '',
  origin: '',
  actorID: '',
  agentID: '',
  authClientID: '',
  projectID: '',
  severity: null,
  traceID: '',
}

// `?trace=` narrows the log to one trace, the way an MCP session's Article 12
// reference opens it; the filter and the URL follow each other.
const route = useRoute()
const router = useRouter()
const filter = reactive({ ...FILTER_DEFAULTS, traceID: String(route.query.trace || '') })
watch(
  () => filter.traceID,
  trace => {
    if (trace === String(route.query.trace || '')) return
    const { trace: _trace, ...rest } = route.query
    router.replace({ query: trace ? { ...rest, trace } : rest })
  },
)

// The MCP session behind each loaded trace that one made, by trace ID.
const mcpByTrace = reactive({})
const mcpOf = e => (e.traceID && mcpByTrace[e.traceID]) || null

async function loadMcpSessions(set) {
  const traces = [...new Set(set.map(e => e.traceID).filter(id => id && !(id in mcpByTrace)))]
  if (!traces.length) return
  traces.forEach(id => (mcpByTrace[id] = null))
  try {
    const { set: sessions = [] } = await $SystemAPI.mcpSessionList({ traceID: traces })
    sessions.forEach(s => (mcpByTrace[s.traceID] = s))
  } catch {
    // The log reads without its MCP links.
  }
}

// The entry whose details are open in each expanded row, once one is picked
// from its chain; the row's own until then.
const selected = reactive({})

const names = useNames({ system: $SystemAPI, compose: $ComposeAPI, automation: $AutomationAPI })

const given = id => id && id !== '0'

const fields = [
  { key: 'timestamp', sortable: false, header: t('system.actionlog.list.columns.when') },
  { key: 'event', sortable: false, wrap: true, header: t('system.actionlog.list.columns.event') },
  { key: 'actor', sortable: false, wrap: true, header: t('system.actionlog.list.columns.who') },
  {
    key: 'project',
    sortable: false,
    wrap: true,
    header: t('system.actionlog.list.columns.project'),
  },
]

const rangeOptions = RANGES.map(r => ({
  value: r.key,
  label: t(`system.actionlog.list.range.${r.key}`),
}))

const severityLabel = s => t('system.actionlog.list.severity.' + (SEVERITY_MAP[s]?.label ?? 'info'))

// The second line of an event's row: what it acted on, then what its description adds.
const subject = e => subjectOf(e, names.resourceName(e.resource))
const detail = e => detailOf(e, subject(e))

// An event's tile: its resource's kind.
const eventTile = e => resourceKind(e.resource) ?? { icon: 'pi pi-circle', hue: 'gray' }

// The mark on a failed or warned event's tile; null for any other.
const eventBadge = e => {
  const severity = Number(e.severity)
  if (severity <= 3) return { key: 'error', icon: 'pi pi-times', bg: 'bg-red-600' }
  if (severity === 4) return { key: 'warning', bg: 'bg-orange-500' }
  return null
}

// "At least as severe as", from the most severe down to Info.
const severityOptions = [0, 3, 4, 5, 6].map(value => ({
  value,
  label: t('system.actionlog.list.filter.atLeast', { severity: severityLabel(value) }),
}))

// A resource type, or one resource picked from a row: its type and name, and
// its ID where the name is its parent's or unknown.
const resourceText = v => {
  const parts = [resourceTypeLabel(v), names.resourceName(v)]
  if (resourceID(v) && (!parts[1] || namedByParent(v))) parts.push(resourceID(v))
  return parts.filter(Boolean).join(' · ')
}

// The types to pick from, plus the one resource a row's click filtered on.
const resourceOptions = computed(() => {
  const v = filter.resource
  if (!v || RESOURCE_TYPES.some(o => o.value === v)) return RESOURCE_TYPES
  return [...RESOURCE_TYPES, { value: v, label: resourceText(v) }]
})

// The actions logged for the picked resource type, read from the log itself;
// without a type, the common ones and any the loaded rows carry.
const typeActions = ref([])
const loadingActions = ref(false)

const actionOptions = computed(() => {
  const values = filter.resource
    ? typeActions.value
    : [...new Set([...COMMON_ACTIONS.map(o => o.value), ...items.value.map(i => i.action)])]
  return values
    .filter(Boolean)
    .map(value => ({ value, label: actionLabel(value) }))
    .sort((a, b) => a.label.localeCompare(b.label))
})

async function loadTypeActions() {
  typeActions.value = []
  if (!filter.resource) return
  loadingActions.value = true
  try {
    const { set } = await $SystemAPI.actionlogReport({
      dimensions: ['action'],
      metrics: ['count'],
      from: new Date(0).toISOString(),
      to: new Date().toISOString(),
      resource: resourceType(filter.resource),
      limit: 500,
    })
    typeActions.value = (set ?? []).map(r => r.dimensions?.action)
  } catch {
    typeActions.value = []
  } finally {
    loadingActions.value = false
  }
}

function onResourcePicked() {
  loadTypeActions()
  reload()
}

// Every filter set, as a removable chip above the table.
const filterLabels = computed(() => ({
  actorID: {
    label: t('system.actionlog.list.filter.actor'),
    value: id => names.name('user', id),
  },
  resource: { label: t('system.actionlog.list.filter.resource'), value: resourceText },
  action: { label: t('system.actionlog.list.filter.action'), value: actionLabel },
  severity: {
    label: t('system.actionlog.list.filter.severity'),
    value: s => severityOptions.find(o => o.value === s)?.label ?? s,
  },
  origin: { label: t('system.actionlog.list.filter.origin'), value: originLabel },
  agentID: {
    label: t('system.actionlog.list.details.agent'),
    value: id => names.name('agent', id),
  },
  authClientID: {
    label: t('system.actionlog.list.details.client'),
    value: id => names.name('client', id),
  },
  projectID: {
    label: t('system.actionlog.list.details.project'),
    value: id => names.name('project', id),
  },
  traceID: {
    label: t('system.actionlog.list.mcpSession'),
    value: id => t('system.actionlog.list.filter.trace', { id }),
  },
}))

function setFilter(changes) {
  Object.assign(filter, changes)
  if ('resource' in changes) loadTypeActions()
  reload()
}

// Click a value in a row to filter by it; click it again to clear it.
function drill(field, value) {
  setFilter({ [field]: filter[field] === value ? FILTER_DEFAULTS[field] : value })
}

const isEventFiltered = data =>
  filter.resource === resourceType(data.resource) && filter.action === data.action

// The event's label filters by its kind: the resource type and the action.
function drillEvent(data) {
  setFilter(
    isEventFiltered(data)
      ? { resource: '', action: '' }
      : { resource: resourceType(data.resource), action: data.action },
  )
}

// Who acted reads in the text's own colour; it still filters on a click.
// What every filter target does under the pointer: a soft background a little
// wider than the text, one step darker than the row's own hover.
const FILTER_HOVER =
  'cursor-pointer rounded hover:bg-surface-200 hover:shadow-[0_0_0_3px_var(--p-surface-200)] dark:hover:bg-surface-700 dark:hover:shadow-[0_0_0_3px_var(--p-surface-700)]'

const hasVia = e => given(e.agentID) || given(e.authClientID)

// Sequence token: discard responses from filter changes that have been superseded.
let loadSeq = 0

async function load(reset = false) {
  // Allow reset to bypass the in-flight guard (filter change should always reload).
  if (loading.value && !reset) return

  if (reset) items.value = []

  const beforeActionID = reset
    ? undefined
    : items.value.length > 0
      ? items.value[items.value.length - 1].actionID
      : undefined

  loading.value = true
  const mySeq = ++loadSeq
  try {
    const { set } = await $SystemAPI.actionlogList(buildParams(filter, beforeActionID))
    if (mySeq !== loadSeq) return // stale response
    if (reset) {
      items.value = set ?? []
    } else {
      items.value = [...items.value, ...(set ?? [])]
    }
    more.value = (set ?? []).length >= PAGE_SIZE
    names.resolve(set ?? [])
    loadMcpSessions(set ?? [])
  } finally {
    if (mySeq === loadSeq) loading.value = false
  }
}

// The filter's chips name what it picked, whether or not a row names it too.
function reload() {
  names.resolve([filter])
  load(true)
}

function actorLabel(data) {
  return (given(data.actorID) && names.name('user', data.actorID)) || data.actor || ''
}

// The store's own ceiling on one page.
const CHAIN_LIMIT = 1000

// An event's whole trace, or the event alone when it was logged untraced.
async function loadChain(entry) {
  if (!entry.traceID) return { entries: [entry], traced: false }
  const { set = [] } = await $SystemAPI.actionlogList({
    traceID: entry.traceID,
    limit: CHAIN_LIMIT,
  })
  names.resolve(set)
  return { entries: set, traced: true, truncated: set.length >= CHAIN_LIMIT }
}

// What sets a chain entry apart from others of its kind: who acted at the top
// of the chain, the tool and its risk, the agent's model.
function chainDetail(e) {
  const m = e.meta || {}
  if (m.tool) return m.risk ? `${m.tool} (${m.risk})` : m.tool
  if (m.model) return m.model
  if (m['ngAutomation.handle']) return m['ngAutomation.handle']
  if (!e.parentActionID || e.parentActionID === '0') return names.name('user', e.actorID) || e.actor
  return ''
}

function loadOlder() {
  load(false)
}

const filterMenu = ref()

// An expanded event's panel spans what the table shows, less its cell's own
// padding, so none of it sits off to the side or widens the table.
const list = ref(null)
const panelWidth = ref(0)
const cellPadding = ref(0)
let resized = null

// Read once the cell is on the page; a cell still being mounted has no style.
function measureCell(el) {
  if (!el) return
  requestAnimationFrame(() => {
    const cell = el.parentElement
    if (!cell?.isConnected) return
    const style = getComputedStyle(cell)
    cellPadding.value = parseFloat(style.paddingLeft) + parseFloat(style.paddingRight) || 0
  })
}

onMounted(() => {
  load(true)
  const scroller = list.value?.$el?.querySelector('.p-datatable-table-container')
  if (scroller && typeof ResizeObserver !== 'undefined') {
    resized = new ResizeObserver(() => (panelWidth.value = scroller.clientWidth))
    resized.observe(scroller)
  }
})

onBeforeUnmount(() => resized?.disconnect())
</script>
