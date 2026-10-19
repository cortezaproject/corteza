<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.actionlog.list.title') }}</span>
  </Teleport>

  <CViewContainer class="flex flex-col gap-3">
    <CResourceList
      ref="list"
      primary-key="actionID"
      :fields="fields"
      :items="items"
      :filter="filter"
      :sorting="{}"
      :pagination="{}"
      :loading="loading && items.length === 0"
      :expandable="true"
      hide-search
      hide-pagination
      class="flex-1 min-h-0"
    >
      <template #header>
        <div class="flex flex-col gap-3 w-full">
          <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-4 xl:grid-cols-7 gap-3 w-full">
            <CFormGroup :label="$t('system.actionlog.list.filter.from')">
              <CInputDateTime
                v-model="filter.from"
                value-type="date"
                size="small"
                @update:model-value="reload"
              />
            </CFormGroup>

            <CFormGroup :label="$t('system.actionlog.list.filter.to')">
              <CInputDateTime
                v-model="filter.to"
                value-type="date"
                size="small"
                @update:model-value="reload"
              />
            </CFormGroup>

            <CFormGroup :label="$t('system.actionlog.list.filter.actor')">
              <CInputUser v-model="filter.actorID" size="small" @update:modelValue="reload" />
            </CFormGroup>

            <CFormGroup :label="$t('system.actionlog.list.filter.origin')">
              <Select
                v-model="filter.origin"
                :options="originOptions"
                option-label="label"
                option-value="value"
                filter
                show-clear
                size="small"
                @update:modelValue="reload"
              />
            </CFormGroup>

            <CFormGroup :label="$t('system.actionlog.list.filter.resource')">
              <Select
                v-model="filter.resource"
                :options="resourceOptions"
                option-label="label"
                option-value="value"
                filter
                show-clear
                size="small"
                data-test-id="filter-resource"
                @update:modelValue="reload"
              />
            </CFormGroup>

            <CFormGroup :label="$t('system.actionlog.list.filter.action')">
              <Select
                v-model="filter.action"
                :options="actionOptions"
                option-label="label"
                option-value="value"
                filter
                show-clear
                size="small"
                @update:modelValue="reload"
              />
            </CFormGroup>

            <CFormGroup :label="$t('system.actionlog.list.filter.severity')">
              <Select
                v-model="filter.severity"
                :options="severityOptions"
                option-label="label"
                option-value="value"
                show-clear
                size="small"
                @update:modelValue="reload"
              />
            </CFormGroup>
          </div>

          <div
            v-if="drilled.length"
            class="flex flex-wrap items-center gap-2"
            data-test-id="active-filters"
          >
            <span class="text-sm text-muted-color">
              {{ $t('system.actionlog.list.filter.only') }}
            </span>
            <Button
              v-for="d in drilled"
              :key="d.field"
              :label="`${$t(d.label)}: ${d.value}`"
              icon="pi pi-times"
              icon-pos="right"
              severity="secondary"
              size="small"
              outlined
              @click="drillDown(d.field, filter[d.field])"
            />
          </div>
        </div>
      </template>

      <template #body-timestamp="{ data }">
        <span class="inline-block min-w-36 max-w-48 whitespace-normal">
          {{ locFullDateTime(data.timestamp) }}
        </span>
      </template>

      <template #body-description="{ data }">
        <span class="inline-block min-w-48 max-w-80 whitespace-normal break-words">
          {{ data.description }}
        </span>
      </template>

      <template #body-actor="{ data }">
        <div class="flex flex-col">
          <span
            v-if="data.actor || data.actorID"
            v-tooltip.top="data.actorID"
            :class="filterLinkClass(filter.actorID, data.actorID)"
            @click.stop="drillDown('actorID', data.actorID)"
          >
            {{ actorLabel(data) }}
          </span>
          <span
            v-if="hasVia(data)"
            class="text-xs text-muted-color whitespace-normal max-w-64"
            data-test-id="actor-via"
          >
            {{ $t('system.actionlog.list.via') }}
            <span
              v-if="given(data.agentID)"
              :class="filterLinkClass(filter.agentID, data.agentID)"
              @click.stop="drillDown('agentID', data.agentID)"
            >
              {{ names.name('agent', data.agentID) }}
            </span>
            <template v-if="given(data.agentID) && given(data.authClientID)">·</template>
            <span
              v-if="given(data.authClientID)"
              :class="filterLinkClass(filter.authClientID, data.authClientID)"
              @click.stop="drillDown('authClientID', data.authClientID)"
            >
              {{ names.name('client', data.authClientID) }}
            </span>
          </span>
        </div>
      </template>

      <template #body-project="{ data }">
        <span
          v-if="given(data.projectID)"
          v-tooltip.top="data.projectID"
          :class="filterLinkClass(filter.projectID, data.projectID)"
          @click.stop="drillDown('projectID', data.projectID)"
        >
          {{ names.name('project', data.projectID) }}
        </span>
      </template>

      <template #body-resource="{ data }">
        <span
          v-if="data.resource"
          v-tooltip.top="data.resource"
          :class="[
            filterLinkClass(filter.resource, data.resource),
            'inline-block max-w-56 whitespace-normal break-all',
          ]"
          @click.stop="drillDown('resource', data.resource)"
        >
          {{ resourceLabel(data.resource) }}
        </span>
      </template>

      <template #body-action="{ data }">
        <span
          v-if="data.action"
          v-tooltip.top="data.action"
          :class="filterLinkClass(filter.action, data.action)"
          @click.stop="drillDown('action', data.action)"
        >
          {{ actionLabel(data.action) }}
        </span>
      </template>

      <template #body-requestOrigin="{ data }">
        <span v-if="data.requestOrigin" v-tooltip.top="data.requestOrigin">
          {{ originLabel(data.requestOrigin) }}
        </span>
      </template>

      <template #body-severity="{ data }">
        <CPill :tone="pillTone(severityMap[data.severity]?.severity ?? 'info')" variant="outline">
          {{
            $t('system.actionlog.list.severity.' + (severityMap[data.severity]?.label ?? 'info'))
          }}
        </CPill>
      </template>

      <template v-if="items.length" #footer>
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
          class="sticky left-0 flex flex-col gap-6 p-4"
          :style="{ width: panelWidth ? `${panelWidth}px` : undefined }"
        >
          <EntryDetails :entry="selected[data.actionID] || data" :name="names.name" />
          <Divider class="!my-0" />
          <ChainTree
            :entry="data"
            :selectedID="(selected[data.actionID] || data).actionID"
            :name="names.name"
            :resolve="names.resolve"
            @select="e => (selected[data.actionID] = e)"
          />
        </div>
      </template>
    </CResourceList>
  </CViewContainer>
</template>

<script setup>
import { pillTone } from '@/sections/admin/components/pillTone'
import { inject, reactive, computed, onMounted, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, filters } from '@planetcrust/human-vue'
import {
  RESOURCE_TYPES,
  COMMON_ACTIONS,
  ORIGINS,
  SEVERITY_MAP,
  actionLabel,
  resourceLabel,
  originLabel,
} from './vocab'
import { useNames } from './names'
import { buildParams } from './params'
import EntryDetails from './EntryDetails.vue'
import ChainTree from './ChainTree.vue'

const { CInputDateTime, CInputUser, CPill, CResourceList, CViewContainer } = components
const { locFullDateTime } = filters

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')

const items = ref([])
const loading = ref(false)

const filter = reactive({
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
})

// The entry whose details are open in each expanded row, once one is picked
// from its chain; the row's own until then.
const selected = reactive({})

const names = useNames($SystemAPI)

const given = id => id && id !== '0'

// Severity (uint8 0–7) → Tag severity + label key; shared via ActionLog vocab.
const severityMap = SEVERITY_MAP

const fields = [
  {
    key: 'timestamp',
    sortable: false,
    header: t('system.actionlog.list.columns.timestamp'),
  },
  {
    key: 'actor',
    sortable: false,
    header: t('system.actionlog.list.columns.actor'),
  },
  {
    key: 'requestOrigin',
    sortable: false,
    header: t('system.actionlog.list.columns.requestOrigin'),
  },
  {
    key: 'project',
    sortable: false,
    header: t('system.actionlog.list.columns.project'),
  },
  {
    key: 'resource',
    sortable: false,
    header: t('system.actionlog.list.columns.resource'),
  },
  {
    key: 'action',
    sortable: false,
    header: t('system.actionlog.list.columns.action'),
  },
  {
    key: 'description',
    sortable: false,
    header: t('system.actionlog.list.columns.description'),
  },
  {
    key: 'severity',
    sortable: false,
    header: t('system.actionlog.list.columns.severity'),
    class: 'text-right',
    pt: { columnHeaderContent: 'justify-end' },
  },
]

// Authoritative option lists from server enums; actions also merge any unusual
// values present in loaded items so service-specific names stay discoverable.
// If user drills down by clicking a row, filter.resource may carry an ID
// suffix that's not in RESOURCE_TYPES. Append it as a virtual option so the
// Select can render it instead of going blank with only the clear button.
const resourceOptions = computed(() => {
  const v = filter.resource
  if (!v) return RESOURCE_TYPES
  if (RESOURCE_TYPES.some(o => o.value === v)) return RESOURCE_TYPES
  return [...RESOURCE_TYPES, { value: v, label: resourceLabel(v) }]
})

const originOptions = ORIGINS

const actionOptions = computed(() => {
  const known = new Set(COMMON_ACTIONS.map(o => o.value))
  const extras = [...new Set(items.value.map(i => i.action).filter(v => v && !known.has(v)))].map(
    value => ({ value, label: actionLabel(value) }),
  )
  return [...COMMON_ACTIONS, ...extras].sort((a, b) => a.label.localeCompare(b.label))
})

// "At least as severe as", from the most severe down to Info.
const severityOptions = [0, 3, 4, 5, 6].map(value => ({
  value,
  label: t('system.actionlog.list.filter.atLeast', {
    severity: t('system.actionlog.list.severity.' + SEVERITY_MAP[value].label),
  }),
}))

// The filters set only by clicking a value in a row, shown so they can be cleared.
const DRILLED = [
  ['agentID', 'system.actionlog.list.details.agent', 'agent'],
  ['authClientID', 'system.actionlog.list.details.client', 'client'],
  ['projectID', 'system.actionlog.list.details.project', 'project'],
]

const drilled = computed(() =>
  DRILLED.filter(([field]) => filter[field]).map(([field, label, kind]) => ({
    field,
    label,
    value: names.name(kind, filter[field]),
  })),
)

// Click a cell value to filter by it; click the active filter value to clear it
function drillDown(field, value) {
  filter[field] = filter[field] === value ? '' : value
  reload()
}

function filterLinkClass(currentFilterValue, cellValue) {
  const isActive = currentFilterValue === cellValue
  return [
    'cursor-pointer hover:underline',
    isActive ? 'text-primary font-medium' : 'text-primary-500',
  ]
}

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
    names.resolve(set ?? [])
  } finally {
    if (mySeq === loadSeq) loading.value = false
  }
}

function reload() {
  load(true)
}

function actorLabel(data) {
  return (given(data.actorID) && names.name('user', data.actorID)) || data.actor || ''
}

function loadOlder() {
  load(false)
}

// An expanded event's panel spans what the table shows, not the table's full
// scrolled width, so none of it sits off to the side.
const list = ref(null)
const panelWidth = ref(0)
let resized = null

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
