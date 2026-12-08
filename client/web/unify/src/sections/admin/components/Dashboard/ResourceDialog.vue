<template>
  <CDialog
    :visible="visible"
    :title="title"
    data-testid="dashboard-resource-dialog"
    @update:visible="$emit('update:visible', $event)"
    size="lg"
  >
    <div v-if="error" class="flex flex-col gap-1">
      <span class="text-base text-red-500">{{ $t('dashboard.loadFailed') }}</span>
      <span class="text-sm text-muted-color break-words">{{ error.message || String(error) }}</span>
    </div>

    <CLoadingState v-else-if="!detail" size="sm" />

    <div v-else class="flex flex-col gap-5">
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <div v-for="f in figures" :key="f.key" class="flex flex-col gap-0.5">
          <span class="text-sm text-muted-color">{{ f.label }}</span>
          <span class="text-2xl font-semibold leading-none text-color">
            {{ f.value.toLocaleString() }}
          </span>
        </div>
      </div>

      <StatusBar :status="detail.status" :order="order" />

      <section class="flex flex-col gap-2">
        <h3 class="text-base font-semibold text-color">{{ $t('dashboard.dialog.movement') }}</h3>
        <TrendChart
          :labels="bucketLabels"
          :range-labels="rangeLabels"
          :series="series"
          :height="180"
        />
      </section>

      <section class="flex flex-col gap-2">
        <h3 class="text-base font-semibold text-color">{{ $t('dashboard.dialog.recent') }}</h3>
        <div v-if="!detail.recent.length" class="text-base text-muted-color">
          {{ $t('dashboard.empty') }}
        </div>
        <ul
          v-else
          class="m-0 p-0 list-none flex flex-col divide-y divide-surface border border-surface rounded-xl overflow-hidden"
        >
          <li v-for="it in detail.recent" :key="it.id">
            <EventRow
              :icon="config?.icon"
              :hue="hue"
              :detail="it.handle && it.handle !== it.label ? it.handle : ''"
              :at="it.createdAt"
            >
              <template #title>
                <component
                  :is="linkTo(it) ? CNewTabLink : 'span'"
                  :to="linkTo(it)"
                  :class="linkTo(it) ? 'hover:underline' : ''"
                >
                  {{ it.label || it.handle || it.id }}
                </component>
              </template>
              <template #aside>
                <CPill :tone="statusTone(it.status)" data-dashboard-part="row-status">
                  {{ statusPill(it.status) }}
                </CPill>
              </template>
            </EventRow>
          </li>
        </ul>
      </section>
    </div>

    <template #footer>
      <Button
        size="small"
        :label="$t('dashboard.dialog.openList')"
        severity="secondary"
        @click="openList"
      />
      <Button
        size="small"
        :label="$t('general.label.close')"
        @click="$emit('update:visible', false)"
      />
    </template>
  </CDialog>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { components } from '@planetcrust/human-vue'
import StatusBar from './StatusBar.vue'
import TrendChart from './TrendChart.vue'
import EventRow from './EventRow.vue'
import { SERIES, seriesColor, useIsDark } from './chartTheme'
import { statusTone } from './eventRow'
import { RESOURCES, orderedStatuses, tileHue } from './resources'
import { bucketLabelsFor, rangeParams } from './useSystemStats'

const { CLoadingState, CNewTabLink, CPill } = components

const props = defineProps({
  visible: { type: Boolean, default: false },
  // inventory resource key (users, roles, ...)
  resource: { type: String, default: '' },
  // active range preset key, so the dialog shows the same window as the page
  range: { type: String, default: '30d' },
})
const emit = defineEmits(['update:visible'])

const { t, te } = useI18n()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const isDark = useIsDark()

const detail = ref(null)
const error = ref(null)

const config = computed(() => RESOURCES.find(r => r.key === props.resource))
const hue = computed(() => (config.value ? tileHue(config.value) : 'gray'))
const title = computed(() => (props.resource ? t(`dashboard.resources.${props.resource}`) : ''))

// Each opening fetches afresh; a stale answer for a previous resource is dropped.
let pending = null
async function load() {
  detail.value = null
  error.value = null
  if (!props.resource) return

  const req = $SystemAPI.statsDetailCancellable({
    resource: props.resource,
    ...rangeParams(props.range),
  })
  pending?.cancel()
  pending = req

  try {
    const result = await req.response()
    if (pending === req) detail.value = result
  } catch (e) {
    if (pending === req && !e?.__CANCEL__) error.value = e
  }
}

watch(
  () => [props.visible, props.resource],
  ([visible]) => {
    if (visible) load()
  },
  { immediate: true },
)

const order = computed(() =>
  config.value && detail.value ? orderedStatuses(config.value, detail.value.status) : [],
)

const figures = computed(() => {
  if (!detail.value) return []
  const d = detail.value
  return [
    { key: 'total', label: t('dashboard.inventory.total'), value: d.total },
    { key: 'created', label: t('dashboard.dialog.created'), value: d.inRange.created },
    { key: 'updated', label: t('dashboard.dialog.updated'), value: d.inRange.updated },
    { key: 'deleted', label: t('dashboard.dialog.deleted'), value: d.inRange.deleted },
  ]
})

const bucketLabels = computed(() => (detail.value ? bucketLabelsFor(detail.value.range).short : []))
const rangeLabels = computed(() => (detail.value ? bucketLabelsFor(detail.value.range).long : []))

const series = computed(() =>
  detail.value
    ? [
        {
          key: 'created',
          name: t('dashboard.dialog.created'),
          color: seriesColor('created', isDark.value),
          data: detail.value.series.created,
        },
        {
          key: 'updated',
          name: t('dashboard.dialog.updated'),
          color: SERIES.running,
          data: detail.value.series.updated,
        },
        {
          key: 'deleted',
          name: t('dashboard.dialog.deleted'),
          color: SERIES.canceled,
          data: detail.value.series.deleted,
        },
      ]
    : [],
)

function statusLabel(key) {
  return te(`dashboard.status.${key}`) ? t(`dashboard.status.${key}`) : key
}

// A status on its own pill starts with a capital, as every status pill does.
function statusPill(key) {
  const label = statusLabel(key)
  return label.charAt(0).toLocaleUpperCase() + label.slice(1)
}

// Editor routes per resource; resources without a direct editor route link nowhere.
const EDIT_ROUTES = {
  users: id => ({ name: 'system.users.edit', params: { userID: id } }),
  roles: id => ({ name: 'system.roles.edit', params: { roleID: id } }),
  applications: id => ({ name: 'system.applications.edit', params: { applicationID: id } }),
  authClients: id => ({ name: 'system.authClients.edit', params: { authClientID: id } }),
  workflows: id => ({ name: 'automation.workflows.edit', params: { workflowID: id } }),
  taqs: id => ({ name: 'automation.taq.edit', params: { automationID: id } }),
  agents: id => ({ name: 'agentic.edit', params: { agentID: id } }),
  chatbots: id => ({ name: 'chatbot.edit', params: { chatbotID: id } }),
  projects: id => ({ name: 'project.open', params: { projectId: id } }),
  connections: id => ({ name: 'system.connections.edit', params: { connectionID: id } }),
  dataSources: id => ({ name: 'system.dataSources.edit', params: { connectionID: id } }),
  userGroups: id => ({ name: 'system.userGroups.edit', params: { userGroupID: id } }),
  templates: id => ({ name: 'system.templates.edit', params: { templateID: id } }),
  llmProviders: id => ({ name: 'system.llmProviders.edit', params: { llmProviderID: id } }),
}

function linkTo(it) {
  const f = EDIT_ROUTES[props.resource]
  return f && !it.deletedAt ? f(it.id) : null
}

function openList() {
  emit('update:visible', false)
  if (config.value) router.push(config.value.route)
}
</script>
