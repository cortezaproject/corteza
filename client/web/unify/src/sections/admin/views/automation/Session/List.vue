<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('automation.sessions.list.title') }}</span>
  </Teleport>

  <CViewContainer class="flex flex-col">
    <Card
      :pt="{
        root: { class: 'flex-1 flex flex-col min-h-0 overflow-hidden' },
        body: { class: 'p-0 flex flex-col flex-1 min-h-0' },
        content: { class: 'p-0 flex flex-col flex-1 min-h-0' },
      }"
    >
      <template #content>
        <CResourceList
          resource="corteza::automation:session"
          :title="$t('automation.sessions.list.title')"
          :description="$t('automation.sessions.list.description')"
          primary-key="runID"
          :fields="fields"
          :items="items"
          :filter="filter"
          :filter-defaults="filterDefaults"
          :filter-labels="filterLabels"
          :sorting="sorting"
          :pagination="pagination"
          :loading="loading"
          :translations="{
            showingPagination: 'general.resourceList.pagination.showing',
            singlePluralPagination: 'general.resourceList.pagination.single',
            prevPagination: $t('general.resourceList.pagination.prev'),
            nextPagination: $t('general.resourceList.pagination.next'),
            recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
            resourceSingle: $t('general.label.run.single'),
            resourcePlural: $t('general.label.run.plural'),
          }"
          clickable
          hide-search
          class="h-full"
          @update:filter="(Object.assign(filter, $event), filterList())"
          @row-click="({ data }) => $router.push(runRoute(data))"
          @page-change="handlePageChange"
        >
          <template #body-automation="{ data }">
            <router-link
              :to="automationRoute(data)"
              class="text-primary hover:underline whitespace-normal break-words"
              @click.stop
            >
              {{ automationLabel(data) }}
            </router-link>
          </template>

          <template #body-kind="{ data }">
            <RunKindChip :kind="data.kind" />
          </template>

          <template #body-status="{ data }">
            <RunStatusPill :status="data.status" />
          </template>

          <template #filter-chip-kind="{ value }">
            <RunKindChip v-for="kind in value" :key="kind" :kind="kind" />
          </template>

          <template #filter-chip-status="{ value }">
            <RunStatusPill v-for="status in value" :key="status" :status="status" />
          </template>

          <template #filter-chip-automationID="{ value, text }">
            <span class="inline-flex items-center gap-1">
              <i
                v-if="automationKind(value)"
                :class="[runKindIcon(automationKind(value)), 'text-xs text-muted-color']"
              />
              {{ text }}
            </span>
          </template>

          <template #body-trigger="{ data }">
            <div class="flex flex-col">
              <span class="font-mono text-sm whitespace-normal break-words">
                {{ data.eventType || '—' }}
              </span>
              <span
                v-if="data.resourceType"
                class="font-mono text-xs text-muted-color whitespace-normal break-words"
              >
                {{ data.resourceType }}
              </span>
            </div>
          </template>

          <template #body-startedBy="{ data }">
            <CUserAvatar
              :userID="data.startedBy"
              :name="actors.label(data.startedBy)"
              fallback="—"
              with-name
            />
          </template>

          <template #body-startedAt="{ data }">
            <span class="whitespace-nowrap">{{ locDateTime(data.startedAt) }}</span>
          </template>

          <template #body-duration="{ data }">
            {{ runDuration(data) || '—' }}
          </template>

          <template #filter>
            <Button
              :label="$t('general.filter.label')"
              icon="pi pi-filter"
              severity="secondary"
              size="small"
              outlined
              @click="filterMenu.toggle($event)"
            />
          </template>
        </CResourceList>

        <Popover ref="filterMenu" @show="loadAutomations">
          <div class="flex flex-col gap-4 p-2 w-72">
            <div class="flex flex-col gap-2">
              <span class="font-medium text-sm text-primary">
                {{ $t('automation.sessions.list.columns.kind') }}
              </span>
              <div class="flex items-center gap-2">
                <RadioButton v-model="kindChoice" input-id="kind-any" value="" />
                <label for="kind-any" class="text-sm cursor-pointer">
                  {{ $t('automation.sessions.list.filter.anyKind') }}
                </label>
              </div>
              <div v-for="kind in RUN_KINDS" :key="kind" class="flex items-center gap-2">
                <RadioButton v-model="kindChoice" :input-id="`kind-${kind}`" :value="kind" />
                <label :for="`kind-${kind}`" class="cursor-pointer">
                  <RunKindChip :kind="kind" />
                </label>
              </div>
            </div>

            <div class="flex flex-col gap-2">
              <span class="font-medium text-sm text-primary">
                {{ $t('automation.sessions.list.columns.status') }}
              </span>
              <div v-for="status in RUN_STATUSES" :key="status" class="flex items-center gap-2">
                <Checkbox v-model="filter.status" :inputId="`status-${status}`" :value="status" />
                <label :for="`status-${status}`" class="cursor-pointer">
                  <RunStatusPill :status="status" />
                </label>
              </div>
            </div>

            <div class="flex flex-col gap-2">
              <label for="runs-filter-automation" class="font-medium text-sm text-primary">
                {{ $t('automation.sessions.list.columns.automation') }}
              </label>
              <Select
                v-model="filter.automationID"
                input-id="runs-filter-automation"
                :options="automationOptions"
                option-label="label"
                option-value="value"
                :placeholder="$t('automation.sessions.list.filter.anyAutomation')"
                :loading="automationsLoading"
                filter
                show-clear
                size="small"
                class="w-full"
              >
                <template #value="{ value, placeholder }">
                  <span v-if="value" class="inline-flex items-center gap-2">
                    <i
                      v-if="automationKind(value)"
                      :class="[runKindIcon(automationKind(value)), 'text-xs text-muted-color']"
                    />
                    {{ automationOptions.find(o => o.value === value)?.label || value }}
                  </span>
                  <span v-else>{{ placeholder }}</span>
                </template>
                <template #option="{ option }">
                  <span class="inline-flex items-center gap-2 whitespace-normal break-words">
                    <i :class="[runKindIcon(option.kind), 'text-xs text-muted-color']" />
                    {{ option.label }}
                  </span>
                </template>
              </Select>
            </div>
          </div>
        </Popover>
      </template>
    </Card>
  </CViewContainer>
</template>

<script setup>
import { useActors } from '@/sections/admin/components/Dashboard/useActors'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, filters, useResourceList } from '@planetcrust/human-vue'
import {
  RUN_KINDS,
  RUN_STATUSES,
  automationLabel,
  automationRoute,
  runDuration,
  runRoute,
  runKindIcon,
} from './runs'
import RunKindChip from './RunKindChip.vue'
import RunStatusPill from './RunStatusPill.vue'

const { CUserAvatar, CResourceList, CViewContainer } = components
const { locDateTime } = filters

const { t } = useI18n()
const $AutomationAPI = inject('$AutomationAPI')
const actors = useActors(inject('$SystemAPI'))

const filterMenu = ref()

const fields = [
  {
    key: 'automation',
    sortable: false,
    wrap: true,
    header: t('automation.sessions.list.columns.automation'),
  },
  { key: 'kind', sortable: false, header: t('automation.sessions.list.columns.kind') },
  { key: 'status', sortable: false, header: t('automation.sessions.list.columns.status') },
  { key: 'duration', sortable: false, header: t('automation.sessions.list.columns.duration') },
  {
    key: 'trigger',
    sortable: false,
    wrap: true,
    header: t('automation.sessions.list.columns.trigger'),
  },
  { key: 'startedBy', sortable: false, header: t('automation.sessions.list.columns.startedBy') },
  { key: 'startedAt', sortable: false, header: t('automation.sessions.list.columns.startedAt') },
]

const {
  items,
  loading,
  filter,
  filterDefaults,
  sorting,
  pagination,
  handlePageChange,
  filterList,
} = useResourceList(
  // The server takes one kind, so the filter holds at most one
  ({ kind, ...params }) =>
    $AutomationAPI.runListCancellable({
      ...params,
      kind: kind?.length === 1 ? kind[0] : undefined,
    }),
  {
    filter: { kind: [], status: [], automationID: '' },
    // The server lists runs newest first and takes no sort.
    sorting: {},
    pagination: { limit: 50 },
  },
)

// The one kind picked, empty for any
const kindChoice = computed({
  get: () => (filter.kind?.length === 1 ? filter.kind[0] : ''),
  set: kind => (filter.kind = kind ? [kind] : []),
})

watch(items, rr => actors.resolve((rr || []).map(r => r.startedBy)))

watch(
  () => [filter.kind, filter.status, filter.automationID],
  () => filterList(),
  { deep: true },
)

// TAQs and workflows, for the automation filter; read once, when the filter
// first opens
const automationOptions = ref([])
const automationsLoading = ref(false)
let automationsLoaded = false

async function loadAutomations() {
  if (automationsLoaded) return
  automationsLoaded = true
  automationsLoading.value = true
  try {
    const [taqs, workflows] = await Promise.all([
      $AutomationAPI.ngAutomationList({ limit: 500, disabled: 1 }).catch(() => ({ set: [] })),
      $AutomationAPI.workflowList({ limit: 500, disabled: 1 }).catch(() => ({ set: [] })),
    ])
    automationOptions.value = [
      ...(taqs?.set || []).map(a => ({
        value: a.automationID,
        kind: 'taq',
        label: a.meta?.short || a.handle || a.automationID,
      })),
      ...(workflows?.set || []).map(w => ({
        value: w.workflowID,
        kind: 'workflow',
        label: w.meta?.name || w.handle || w.workflowID,
      })),
    ].sort((a, b) => a.label.localeCompare(b.label))
  } finally {
    automationsLoading.value = false
  }
}

function automationKind(id) {
  return automationOptions.value.find(o => o.value === id)?.kind || ''
}

// A filter opened from a link names its automation before the menu is opened
if (filter.automationID) loadAutomations()

const filterLabels = computed(() => ({
  kind: {
    label: t('automation.sessions.list.columns.kind'),
    value: vv =>
      []
        .concat(vv)
        .map(v => t(`automation.sessions.list.kind.${v}`))
        .join(', '),
  },
  status: {
    label: t('automation.sessions.list.columns.status'),
    value: vv =>
      []
        .concat(vv)
        .map(v => t(`automation.sessions.list.status.${v}`))
        .join(', '),
  },
  automationID: {
    label: t('automation.sessions.list.columns.automation'),
    value: v => automationOptions.value.find(o => o.value === v)?.label || v,
  },
}))
</script>
