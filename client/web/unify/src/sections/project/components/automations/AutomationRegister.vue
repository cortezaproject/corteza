<template>
  <div class="p-5 flex flex-col gap-4" data-test-id="au-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="au-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <div v-if="!loading && !failed" class="flex items-center gap-2" data-test-id="au-toolbar">
      <Button
        v-if="editable && automations.length"
        :label="$t(`${BASE}.new`)"
        icon="pi pi-plus"
        size="small"
        data-test-id="au-new"
        @click="openNew"
      />
      <Button
        v-tooltip.bottom="$t(`${BASE}.refresh`)"
        class="ml-auto"
        icon="pi pi-refresh"
        severity="secondary"
        text
        size="small"
        :loading="refreshing"
        :aria-label="$t(`${BASE}.refresh`)"
        data-test-id="au-refresh"
        @click="refresh"
      />
    </div>

    <CCardGrid v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="au-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!automations.length" data-test-id="au-empty">
      <div class="flex flex-col items-center gap-3">
        <span>{{ $t(`${BASE}.empty`) }}</span>
        <Button
          v-if="editable"
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="au-new"
          @click="openNew"
        />
      </div>
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
        :value="rows"
        data-key="automationID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="au-table"
        @row-click="openBuilder($event.data)"
      >
        <Column :header="$t(`${BASE}.columns.automation`)">
          <template #body="{ data: a }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`au-row-${a.automationID}`">
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="tileOf(a.facts)"
              >
                <i :class="ICON" />
              </span>
              <div class="min-w-0">
                <div class="text-sm font-semibold text-color whitespace-normal break-words">
                  {{ nameOf(a.facts) }}
                </div>
                <div class="text-xs text-muted-color whitespace-normal break-words">
                  {{ excerptOf(a.facts) }}
                </div>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.status`)">
          <template #body="{ data: a }">
            <CPill :tone="a.facts.enabled ? 'green' : 'neutral'">{{ statusOf(a.facts) }}</CPill>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.start`)">
          <template #body="{ data: a }">
            <span class="text-sm text-color whitespace-normal break-words">
              {{ startOf(a.facts) }}
            </span>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.runsAs`)">
          <template #body="{ data: a }">
            <span class="text-sm text-color whitespace-normal break-words">
              {{ runsAsOf(a.facts) }}
            </span>
          </template>
        </Column>
        <Column v-if="editable">
          <template #body="{ data: a }">
            <Button
              v-tooltip.bottom="$t(`${BASE}.delete`)"
              icon="pi pi-trash"
              severity="danger"
              text
              size="small"
              :aria-label="$t(`${BASE}.delete`)"
              :data-test-id="`au-row-delete-${a.automationID}`"
              @click.stop="remove(a)"
            />
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid v-else data-test-id="au-grid">
      <CCard
        v-for="a in rows"
        :key="a.automationID"
        :icon="ICON"
        :hue="a.facts.enabled ? 'orange' : 'gray'"
        clickable
        :data-test-id="`au-card-${a.automationID}`"
        @click="openBuilder(a)"
      >
        <template #title>
          <span data-test-id="au-card-name">{{ nameOf(a.facts) }}</span>
        </template>
        <template #subtitle>
          <span data-test-id="au-card-kind">{{ kindOf(a.facts) }}</span>
        </template>
        <template #aside>
          <CPill :tone="a.facts.enabled ? 'green' : 'neutral'" data-test-id="au-card-status">
            {{ statusOf(a.facts) }}
          </CPill>
        </template>
        <span data-test-id="au-card-excerpt">{{ excerptOf(a.facts) }}</span>
        <template #chips>
          <CPill variant="outline" data-test-id="au-card-version">{{ versionChip }}</CPill>
        </template>
        <template #meta>
          <span data-test-id="au-card-meta">{{ runsAsOf(a.facts) }}</span>
        </template>
        <template #actions>
          <Button
            v-tooltip.bottom="$t(`${BASE}.openEditor`)"
            icon="pi pi-external-link"
            severity="secondary"
            text
            size="small"
            :aria-label="$t(`${BASE}.openEditor`)"
            data-test-id="au-card-open"
            @click="openBuilder(a)"
          />
          <Button
            v-if="editable"
            v-tooltip.bottom="$t(`${BASE}.delete`)"
            icon="pi pi-trash"
            severity="danger"
            text
            size="small"
            :aria-label="$t(`${BASE}.delete`)"
            data-test-id="au-card-delete"
            @click="remove(a)"
          />
        </template>
      </CCard>
    </CCardGrid>
  </div>
</template>

<script setup>
import { NoID } from '@planetcrust/human-js'
import { components, hue, useConfirmDelete } from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { automationFacts, runAsID, sortAutomations } from '../../config/automations'
import { toVersion, useConsoleStore } from '../../stores/console'
import SectionLead from '../shared/SectionLead.vue'

// Build › Automations › TAQ automations: the TAQs of the shown version as
// cards or a list, each with what starts it, whether it is enabled and who
// it runs as. One opens in the TAQ builder in a new tab; New automation opens
// the builder on a new TAQ of this project. On the draft, a TAQ can be
// deleted. The list is read again when the window regains focus.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const ICON = 'pi pi-bolt'
const BASE = 'project.console.automations'

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t } = useI18n()
const router = useRouter()
const store = useConsoleStore()
const { confirmDelete } = useConfirmDelete()
const $AutomationAPI = inject('$AutomationAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)

const automations = ref([])
const modules = ref([])
const loading = ref(true)
const failed = ref(false)
const refreshing = ref(false)

const projectID = computed(() => String(props.project.projectID))
const namespaceID = computed(() => String(props.project.config?.namespaceID || ''))
const hasNamespace = computed(() => !!namespaceID.value && namespaceID.value !== NoID)

const rows = computed(() =>
  automations.value.map(a => ({
    automationID: String(a.automationID),
    facts: automationFacts(a, modules.value),
  })),
)

const versionChip = computed(() => {
  const v = toVersion(props.project)
  const state =
    v.state === 'active'
      ? t('project.console.version.current')
      : t(`project.console.version.${v.state}`)
  return `${v.label} · ${state}`
})

const countsLabel = computed(() => {
  const n = automations.value.length
  const enabled = rows.value.filter(r => r.facts.enabled).length
  return [t(`${BASE}.count`, { count: n }, n), t(`${BASE}.enabledCount`, { count: enabled })].join(
    ' · ',
  )
})

const tileOf = facts => hue(facts.enabled ? 'orange' : 'gray').solid

const nameOf = facts => facts.name || t(`${BASE}.untitled`)

const statusOf = facts => t(`${BASE}.status.${facts.enabled ? 'enabled' : 'disabled'}`)

// A start summary in words; a lifecycle verb is translated on its own.
const startOf = ({ start }) => {
  const params = { ...start.params }
  if (params.verb) params.verb = t(`${BASE}.verbs.${params.verb}`)
  const key = `${BASE}.triggers.${start.key}`
  return start.key === 'several' ? t(key, params, params.count) : t(key, params)
}

const kindOf = facts => t(`${BASE}.kind`, { start: startOf(facts) })

const excerptOf = facts => facts.description || t(`${BASE}.excerpt.${facts.excerpt}`)

const runsAsOf = facts =>
  facts.runAs
    ? t(`${BASE}.runsAs`, { name: store.userById(facts.runAs)?.name || facts.runAs })
    : t(`${BASE}.runsAsStarter`)

// Reads that finish out of order apply only when they are the latest.
let seq = 0

const fetchAll = async () => {
  const [list, mods] = await Promise.all([
    $AutomationAPI.ngAutomationList({ projectID: projectID.value, disabled: 1, limit: 1000 }),
    hasNamespace.value
      ? $ComposeAPI
          .moduleList({ namespaceID: namespaceID.value, limit: 1000 })
          .catch(() => ({ set: [] }))
      : { set: [] },
  ])
  const set = list?.set || []
  await store.ensureUsers(set.map(runAsID).filter(Boolean)).catch(() => {})
  return { set, mods: mods?.set || [] }
}

const load = async () => {
  const mine = ++seq
  loading.value = true
  failed.value = false
  try {
    const { set, mods } = await fetchAll()
    if (mine !== seq) return
    automations.value = sortAutomations(set)
    modules.value = mods
  } catch (err) {
    if (mine !== seq) return
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    if (mine === seq) loading.value = false
  }
}

// A read that keeps what is shown until the answer is in.
const refresh = async () => {
  if (loading.value || refreshing.value) return
  if (failed.value) return load()
  const mine = ++seq
  refreshing.value = true
  try {
    const { set, mods } = await fetchAll()
    if (mine !== seq) return
    automations.value = sortAutomations(set)
    modules.value = mods
  } catch (err) {
    if (mine === seq) $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    refreshing.value = false
  }
}

const onVisible = () => {
  if (document.visibilityState === 'visible') refresh()
}

onMounted(() => {
  load()
  window.addEventListener('focus', refresh)
  document.addEventListener('visibilitychange', onVisible)
})

onBeforeUnmount(() => {
  window.removeEventListener('focus', refresh)
  document.removeEventListener('visibilitychange', onVisible)
})

const openTab = to => window.open(router.resolve(to).href, '_blank')

const openNew = () => openTab({ name: 'taq.builder', query: { projectID: projectID.value } })

const openBuilder = a => openTab({ name: 'taq.builder-edit', params: { id: a.automationID } })

const remove = a =>
  confirmDelete({
    header: t(`${BASE}.deleteHeader`),
    message: t(`${BASE}.deleteConfirm`, { name: nameOf(a.facts) }),
    acceptProps: { 'data-test-id': 'au-delete-confirm' },
    onConfirm: async () => {
      try {
        await $AutomationAPI.ngAutomationDelete({ automationID: a.automationID })
        automations.value = automations.value.filter(x => String(x.automationID) !== a.automationID)
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(err)
      }
    },
  })
</script>
