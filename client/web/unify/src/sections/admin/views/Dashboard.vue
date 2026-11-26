<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('dashboard.title') }}</span>
  </Teleport>

  <div class="flex flex-col h-full p-3 sm:p-6 gap-4 overflow-y-auto min-w-0">
    <!-- From sm up it stays at the top while the page scrolls; the band in the
         page colour around it hides what scrolls beneath. -->
    <div
      class="sm:sticky sm:-top-6 z-10 shrink-0 body-bg -mt-3 sm:-mt-6 pt-3 sm:pt-6 -mb-4 pb-4"
      data-testid="dashboard-header-band"
    >
      <CPageHeader
        resource="console:dashboard"
        :title="$t('dashboard.title')"
        :description="$t('dashboard.description')"
        data-testid="dashboard-header"
      >
        <template #toolbar>
          <div class="flex items-center justify-between gap-3 px-4 py-3 border-t border-surface">
            <div class="flex flex-1 min-w-0 flex-wrap items-center gap-3">
              <div v-if="groupOptions.length > 2" class="hidden sm:block">
                <CSegmented
                  v-model="group"
                  :options="groupOptions"
                  option-value="key"
                  test-id="dashboard-group"
                />
              </div>
              <CInputSelect
                v-if="groupOptions.length > 2"
                v-model="group"
                :options="groupOptions"
                option-value="key"
                option-label="label"
                :aria-label="$t('dashboard.groups.title')"
                class="sm:hidden min-w-44"
                data-testid="dashboard-group-select"
              />
              <RangeSelect v-model="range" />
            </div>
            <div class="flex flex-wrap items-center justify-end gap-2 self-start">
              <CManualScriptButtons
                resource-type="system"
                ui-page="dashboard"
                ui-slot="toolbar"
                container-class="flex flex-wrap gap-2"
                @click="handleScriptButton"
              />
              <Button
                icon="pi pi-refresh"
                severity="secondary"
                text
                rounded
                size="small"
                :loading="loading"
                :aria-label="$t('dashboard.reload')"
                v-tooltip.top="$t('dashboard.reload')"
                @click="reload"
              />
            </div>
          </div>
        </template>
      </CPageHeader>
    </div>

    <CNotice v-if="error" tone="negative">
      {{ $t('dashboard.loadFailed') }}
      <template #action>
        <Button :label="$t('dashboard.reload')" link size="small" @click="reload" />
      </template>
    </CNotice>

    <CLoadingState v-if="!stats && loading" fill class="flex-1" />

    <!-- Resource first: what exists, in what state, then how it moves. -->
    <div
      v-else-if="stats"
      class="flex flex-col gap-4 min-w-0"
      :class="{ 'opacity-60 transition-opacity': loading }"
    >
      <CCardGrid :max-columns="4" data-testid="dashboard-resources">
        <CCard
          v-for="tile in shownTiles"
          :key="tile.key"
          :title="tile.label"
          :icon="tile.icon"
          :hue="tile.hue"
          clickable
          class="min-w-0"
          :data-testid="`dashboard-tile-${tile.key}`"
          @click="inspect(tile.key)"
        >
          <div class="flex flex-col gap-2">
            <div class="flex items-end justify-between gap-3">
              <div>
                <span class="text-3xl font-semibold leading-none text-color">
                  {{ tile.live.toLocaleString() }}
                </span>
                <span v-if="tile.total !== tile.live" class="text-base text-muted-color ms-1">
                  / {{ tile.total.toLocaleString() }}
                </span>
                <span
                  v-if="tile.created"
                  class="block mt-1 text-sm text-muted-color"
                  data-dashboard-part="created"
                >
                  {{ $t('dashboard.tile.newInRange', { n: tile.created }) }}
                </span>
              </div>
              <Sparkline :values="tile.spark" :color="d.color('created')" class="shrink-0" />
            </div>
            <StatusBar
              compact
              :status="tile.status"
              :order="orderedStatuses(tile.resource, tile.status)"
            />
          </div>
          <template #meta>
            <StatusBar
              legend-only
              :status="tile.status"
              :order="orderedStatuses(tile.resource, tile.status)"
            />
          </template>
        </CCard>
      </CCardGrid>

      <div class="grid grid-cols-1 xl:grid-cols-2 gap-4">
        <CPanel
          v-if="d.activity.value"
          :icon="KINDS.activity.icon"
          :hue="KINDS.activity.hue"
          :title="$t('dashboard.activity.title')"
          :description="
            $t('dashboard.activity.subtitle', {
              entries: counted('dashboard.activity.entryCount', d.activity.value.total),
              errors: counted('dashboard.activity.errorCount', d.activity.value.errors),
            })
          "
        >
          <TrendChart
            :labels="bucketLabels"
            :range-labels="rangeLabels"
            :series="d.activity.value.series"
            :height="180"
            @select="openBucket('activity', $event)"
          />
        </CPanel>
        <CPanel
          v-if="d.signins.value"
          :icon="KINDS.signins.icon"
          :hue="KINDS.signins.hue"
          :title="$t('dashboard.signins.title')"
          :description="
            $t('dashboard.signins.subtitle', {
              users: counted('dashboard.signins.userCount', d.signins.value.users),
              sessions: counted('dashboard.signins.sessionCount', d.signins.value.live),
            })
          "
        >
          <TrendChart
            :labels="bucketLabels"
            :range-labels="rangeLabels"
            :series="d.signins.value.series"
            :height="180"
            @select="openBucket('signins', $event)"
          />
        </CPanel>
      </div>

      <div class="grid grid-cols-1 xl:grid-cols-2 gap-4">
        <CPanel
          v-if="d.workflows.value || d.taqs.value"
          :icon="KINDS.runs.icon"
          :hue="KINDS.runs.hue"
          :title="$t('dashboard.runs.title')"
          :description="runsSubtitle"
        >
          <div class="flex flex-col gap-5">
            <div v-if="d.workflows.value" class="min-w-0">
              <div class="text-sm text-muted-color mb-1">
                {{ $t('dashboard.runs.workflowRuns') }} ·
                {{
                  $t('dashboard.runs.subtitle', {
                    n: d.workflows.value.total,
                    failed: d.workflows.value.failed,
                  })
                }}
              </div>
              <TrendChart
                :labels="bucketLabels"
                :range-labels="rangeLabels"
                :series="d.workflows.value.series"
                stacked
                :height="180"
                @select="openBucket('workflows', $event)"
              />
            </div>
            <div v-if="d.taqs.value" class="min-w-0">
              <div class="text-sm text-muted-color mb-1">
                {{ $t('dashboard.runs.taqRuns') }} ·
                {{
                  $t('dashboard.runs.subtitle', {
                    n: d.taqs.value.total,
                    failed: d.taqs.value.failed,
                  })
                }}
              </div>
              <TrendChart
                :labels="bucketLabels"
                :range-labels="rangeLabels"
                :series="d.taqs.value.series"
                stacked
                :height="180"
                @select="openBucket('taqs', $event)"
              />
            </div>
          </div>
        </CPanel>

        <CPanel
          icon="pi pi-exclamation-circle"
          hue="red"
          :title="$t('dashboard.attention.title')"
          :description="$t('dashboard.attention.subtitle')"
          flush
        >
          <AttentionList
            :items="d.attention.value"
            :empty-text="$t('dashboard.attention.empty')"
            :actor-name="actors.label"
            @select="openEvent"
          />
        </CPanel>
      </div>
    </div>

    <ResourceDialog v-model:visible="dialogOpen" :resource="dialogResource" :range="range" />
    <BucketDialog
      v-model:visible="bucketOpen"
      :kind="bucket.kind"
      :from="bucket.from"
      :to="bucket.to"
      :label="bucket.label"
      @select="openEvent"
    />
    <EventDialog v-model:visible="eventOpen" :item="event" />
  </div>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { system } from '@planetcrust/human-js'
import { components, resourceKind } from '@planetcrust/human-vue'
import AttentionList from '../components/Dashboard/AttentionList.vue'
import BucketDialog from '../components/Dashboard/BucketDialog.vue'
import EventDialog from '../components/Dashboard/EventDialog.vue'
import RangeSelect from '../components/Dashboard/RangeSelect.vue'
import ResourceDialog from '../components/Dashboard/ResourceDialog.vue'
import Sparkline from '../components/Dashboard/Sparkline.vue'
import StatusBar from '../components/Dashboard/StatusBar.vue'
import TrendChart from '../components/Dashboard/TrendChart.vue'
import { useIsDark } from '../components/Dashboard/chartTheme'
import { groupsOf, orderedStatuses, tilesIn, GROUPS } from '../components/Dashboard/resources'
import { useDashboardData } from '../components/Dashboard/useDashboardData'
import { useActors } from '../components/Dashboard/useActors'
import { usePreference, useSystemStats } from '../components/Dashboard/useSystemStats'

const {
  CCard,
  CCardGrid,
  CLoadingState,
  CInputSelect,
  CManualScriptButtons,
  CNotice,
  CPageHeader,
  CPanel,
  CSegmented,
} = components

// Each chart panel's tile: the kind of thing it counts
const KINDS = {
  activity: resourceKind('console:action-log'),
  signins: resourceKind('system:auth'),
  runs: resourceKind('automation:session'),
}
const { t } = useI18n()

const $ScriptBus = inject('$ScriptBus', null)
const $toast = inject('$toast', null)

const { range, stats, loading, error, reload, bucketLabels, rangeLabels } = useSystemStats()
const isDark = useIsDark()
const d = useDashboardData(stats, isDark, bucketLabels, rangeLabels)

// Which resources the tiles show: All, or one of the groups some visible tile
// falls in. A remembered group with no tile left shows All.
const storedGroup = usePreference('admin.dashboard.group', 'all', ['all', ...GROUPS])
const groupOptions = computed(() =>
  ['all', ...groupsOf(d.tiles.value)].map(key => ({ key, label: t(`dashboard.groups.${key}`) })),
)
const group = computed({
  get: () =>
    groupOptions.value.some(o => o.key === storedGroup.value) ? storedGroup.value : 'all',
  set: v => (storedGroup.value = v),
})
const shownTiles = computed(() => tilesIn(d.tiles.value, group.value))

// Who acted in the attention list, by name, while the avatars look them up
const actors = useActors(inject('$SystemAPI'))
watch(
  () => d.attention.value,
  items => actors.resolve(items.map(i => String(i.raw?.actorID || i.raw?.createdBy || ''))),
  { immediate: true },
)

// A message counting `n`, with the number written in the locale's digits.
const counted = (key, n) => t(key, { count: n.toLocaleString() }, n)

const runsSubtitle = computed(() => {
  const total = (d.workflows.value?.total || 0) + (d.taqs.value?.total || 0)
  const failed = (d.workflows.value?.failed || 0) + (d.taqs.value?.failed || 0)
  return t('dashboard.runs.subtitle', { n: total, failed })
})

// A tile opens its resource in depth; the dialog fetches for the page's range.
const dialogOpen = ref(false)
const dialogResource = ref('')

function inspect(key) {
  dialogResource.value = key
  dialogOpen.value = true
}

// A clicked bar opens the events behind that bucket: from its start to the
// next bucket's start, or the range end for the last one.
const bucketOpen = ref(false)
const bucket = ref({ kind: '', from: '', to: '', label: '' })

function openBucket(kind, index) {
  const buckets = stats.value?.range?.buckets || []
  const day = buckets[index]
  if (!day) return

  const from = localDay(day)
  const to = buckets[index + 1] ? localDay(buckets[index + 1]) : new Date(stats.value.range.to)
  bucket.value = {
    kind,
    from: from.toISOString(),
    to: to.toISOString(),
    label: rangeLabels.value[index] || day,
  }
  bucketOpen.value = true
}

function localDay(s) {
  const [y, m, d] = s.split('-').map(Number)
  return new Date(y, m - 1, d)
}

// Any listed event opens in depth
const eventOpen = ref(false)
const event = ref(null)

function openEvent(item) {
  event.value = item
  eventOpen.value = true
}

async function handleScriptButton(button) {
  if (!$ScriptBus) return

  try {
    await $ScriptBus.Dispatch(
      { ...system.SystemEvent(), resourceType: button.resourceType, args: {} },
      button.script,
    )
  } catch (e) {
    console.error('Automation script failed:', e)
    $toast?.toastErrorHandler?.(t('notification.automation.scriptFailed'))(e)
  }
}
</script>
