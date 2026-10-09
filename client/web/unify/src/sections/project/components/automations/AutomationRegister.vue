<template>
  <div class="p-5 flex flex-col gap-4" data-test-id="au-register" :data-kind="kind">
    <SectionLead :text="leadText">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="au-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <p
      v-if="!editorOpen"
      class="flex items-center gap-2 text-sm text-muted-color"
      data-test-id="au-app-off"
    >
      <i class="pi pi-info-circle" />
      {{ $t(`${BASE}.appOff`, { app: editorAppName }) }}
    </p>

    <RegisterToolbar
      v-if="!loading && !failed"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${BASE}.search`)"
      :shown="$t('project.console.register.shown', { shown: rows.length, total: items.length })"
      test-id="au"
    >
      <template v-if="editable && editorOpen" #actions>
        <Button
          :label="$t(own('new'))"
          icon="pi pi-plus"
          size="small"
          data-test-id="au-new"
          @click="openNew"
        />
      </template>
      <template #tools>
        <Button
          v-tooltip.bottom="$t(own('refresh'))"
          icon="pi pi-refresh"
          severity="secondary"
          outlined
          size="small"
          :loading="refreshing"
          :aria-label="$t(own('refresh'))"
          data-test-id="au-refresh"
          @click="refresh"
        />
      </template>
    </RegisterToolbar>

    <CCardGrid :card-width="CARD_WIDTH" v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="au-failed">
      {{ $t(own('loadFailed')) }}
    </CEmptyState>

    <CEmptyState v-else-if="!rows.length" data-test-id="au-empty">
      {{ items.length ? $t('project.console.register.none') : $t(own('empty')) }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
        :pt="LIST_PT"
        :value="rows"
        data-key="id"
        :row-hover="editorOpen"
        :row-class="() => (editorOpen ? 'cursor-pointer' : '')"
        data-test-id="au-table"
        @row-click="openEditor($event.data)"
      >
        <Column :header="$t(own('columns.automation'))">
          <template #body="{ data: a }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`au-row-${a.id}`">
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="tileOf(a.facts)"
              >
                <i :class="adapter.icon" />
              </span>
              <div class="min-w-0">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="text-sm font-semibold text-color whitespace-normal break-words">
                    {{ nameOf(a.facts) }}
                  </span>
                  <CPill
                    v-if="a.facts.subWorkflow"
                    variant="outline"
                    :data-test-id="`au-row-sub-${a.id}`"
                  >
                    {{ $t(`${BASE}.subWorkflow`) }}
                  </CPill>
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
      </DataTable>
    </div>

    <CCardGrid :card-width="CARD_WIDTH" v-else data-test-id="au-grid">
      <CCard
        v-for="a in rows"
        :key="a.id"
        :icon="adapter.icon"
        :hue="a.facts.enabled ? 'orange' : 'gray'"
        :clickable="editorOpen"
        :data-test-id="`au-card-${a.id}`"
        @click="openEditor(a)"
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
          <CPill v-if="a.facts.subWorkflow" variant="outline" data-test-id="au-card-sub">
            {{ $t(`${BASE}.subWorkflow`) }}
          </CPill>
        </template>
        <template #meta>
          <span data-test-id="au-card-meta">{{ runsAsOf(a.facts) }}</span>
        </template>
        <template #actions>
          <Button
            v-if="editorOpen"
            v-tooltip.bottom="$t(own('openEditor'))"
            icon="pi pi-external-link"
            severity="secondary"
            text
            size="small"
            :aria-label="$t(own('openEditor'))"
            data-test-id="au-card-open"
            @click="openEditor(a)"
          />
        </template>
      </CCard>
    </CCardGrid>

    <NewItemDialog
      v-model:visible="dialogOpen"
      :title="$t(own('newTitle'))"
      :default-name="defaultName"
      :creating="creating"
      test-id="au-new-dialog"
      @create="createItem"
    />
  </div>
</template>

<script setup>
import { openInNewTab } from '../../utils/newTab'
import { CARD_WIDTH, LIST_PT } from '../../config/projects'
import { NoID } from '@planetcrust/human-js'
import { components, hue, useApplicationsStore } from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  automationFacts,
  newTaqPayload,
  newWorkflowPayload,
  runAsID,
  sortAutomations,
  sortWorkflows,
  taqName,
  workflowFacts,
  workflowName,
} from '../../config/automations'
import { statusFilter, textMatches } from '../../config/registerFilters'
import { useConsoleStore } from '../../stores/console'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import NewItemDialog from '../shared/NewItemDialog.vue'
import SectionLead from '../shared/SectionLead.vue'

// Build › Automations: the TAQs (sub-item `taq`) or the workflows (`workflow`)
// of the shown version as cards or a list, each with what starts it, whether
// it is enabled and who it runs as. One opens in its editor in a new tab; New
// opens the editor on a new one of this project; deleting is the editor's.
// The list is read again when the window regains focus.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
  sub: { type: String, default: 'taq' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.automations'

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t } = useI18n()
const router = useRouter()
const store = useConsoleStore()
const $AutomationAPI = inject('$AutomationAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)

// Per kind: where its own wording lives, its icon, how its rows are read,
// worded and opened.
const ADAPTERS = {
  taq: {
    keys: BASE,
    icon: 'pi pi-bolt',
    idKey: 'automationID',
    async list(projectID) {
      const res = await $AutomationAPI.ngAutomationList({ projectID, disabled: 1, limit: 1000 })
      return { set: sortAutomations(res?.set || []), triggers: [] }
    },
    facts: (a, { modules }) => automationFacts(a, modules),
    newRoute: projectID => ({ name: 'taq.builder', query: { projectID } }),
    editRoute: id => ({ name: 'taq.builder-edit', params: { id } }),
    nameOf: taqName,
    create: args => $AutomationAPI.ngAutomationCreate(newTaqPayload({ ...args, taqs: args.items })),
  },
  workflow: {
    keys: `${BASE}.workflows`,
    icon: 'pi pi-sitemap',
    idKey: 'workflowID',
    async list(projectID) {
      const [wfs, trs] = await Promise.all([
        $AutomationAPI.workflowList({ projectID, disabled: 1, subWorkflow: 1, limit: 1000 }),
        $AutomationAPI.triggerList({ projectID, disabled: 1, limit: 1000 }),
      ])
      return { set: sortWorkflows(wfs?.set || []), triggers: trs?.set || [] }
    },
    facts: (w, { triggers, modules }) => workflowFacts(w, triggers, modules),
    newRoute: projectID => ({ name: 'workflow.create', query: { projectID } }),
    editRoute: workflowID => ({ name: 'workflow.edit', params: { workflowID } }),
    nameOf: workflowName,
    create: args =>
      $AutomationAPI.workflowCreate(
        newWorkflowPayload({ ...args, ownedBy: store.currentUserID, workflows: args.items }),
      ),
  },
}

const kind = computed(() => (props.sub === 'workflow' ? 'workflow' : 'taq'))
const adapter = computed(() => ADAPTERS[kind.value])

// A key under the kind's own wording.
const own = key => `${adapter.value.keys}.${key}`

const items = ref([])
const triggers = ref([])
const modules = ref([])
const loading = ref(true)
const failed = ref(false)
const refreshing = ref(false)

const projectID = computed(() => String(props.project.projectID))
const namespaceID = computed(() => String(props.project.config?.namespaceID || ''))
const hasNamespace = computed(() => !!namespaceID.value && namespaceID.value !== NoID)

const leadText = computed(() => (kind.value === 'taq' ? props.lead : t(own('lead'))))

const all = computed(() =>
  items.value.map(x => ({
    id: String(x[adapter.value.idKey]),
    facts: adapter.value.facts(x, { triggers: triggers.value, modules: modules.value }),
  })),
)

const query = ref('')
const filter = ref({ status: '' })

const statusKey = facts => (facts.enabled ? 'enabled' : 'disabled')

const filters = computed(() => [
  statusFilter({
    label: t(`${BASE}.columns.status`),
    all: t('project.console.register.allStatuses'),
    items: all.value,
    statusOf: r => statusKey(r.facts),
    labelOf: key => t(`${BASE}.status.${key}`),
    order: ['enabled', 'disabled'],
  }),
])

const rows = computed(() =>
  all.value.filter(
    r =>
      (!filter.value.status || statusKey(r.facts) === filter.value.status) &&
      textMatches(query.value, nameOf(r.facts), excerptOf(r.facts)),
  ),
)

const countsLabel = computed(() => {
  const n = items.value.length
  const enabled = all.value.filter(r => r.facts.enabled).length
  return [t(own('count'), { count: n }, n), t(`${BASE}.enabledCount`, { count: enabled })].join(
    ' · ',
  )
})

const tileOf = facts => hue(facts.enabled ? 'orange' : 'gray').solid

const nameOf = facts => facts.name || t(own('untitled'))

const statusOf = facts => t(`${BASE}.status.${facts.enabled ? 'enabled' : 'disabled'}`)

// A start summary in words; a lifecycle verb is translated on its own.
const startOf = ({ start }) => {
  const params = { ...start.params }
  if (params.verb) params.verb = t(`${BASE}.verbs.${params.verb}`)
  const key = `${BASE}.triggers.${start.key}`
  return start.key === 'several' ? t(key, params, params.count) : t(key, params)
}

const kindOf = facts => t(own('kind'), { start: startOf(facts) })

const excerptOf = facts => facts.description || t(own(`excerpt.${facts.excerpt}`))

const runsAsOf = facts =>
  facts.runAs
    ? t(`${BASE}.runsAs`, { name: store.userById(facts.runAs)?.name || facts.runAs })
    : t(`${BASE}.runsAsStarter`)

// Reads that finish out of order apply only when they are the latest.
let seq = 0

const fetchAll = async () => {
  const [list, mods] = await Promise.all([
    adapter.value.list(projectID.value),
    hasNamespace.value
      ? $ComposeAPI
          .moduleList({ namespaceID: namespaceID.value, limit: 1000 })
          .catch(() => ({ set: [] }))
      : { set: [] },
  ])
  await store.ensureUsers(list.set.map(runAsID).filter(Boolean)).catch(() => {})
  return { ...list, mods: mods?.set || [] }
}

const apply = ({ set, triggers: trs, mods }) => {
  items.value = set
  triggers.value = trs
  modules.value = mods
}

const load = async () => {
  const mine = ++seq
  loading.value = true
  failed.value = false
  try {
    const got = await fetchAll()
    if (mine !== seq) return
    apply(got)
  } catch (err) {
    if (mine !== seq) return
    failed.value = true
    $toast?.toastErrorHandler(t(own('loadFailed')))(err)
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
    const got = await fetchAll()
    if (mine !== seq) return
    apply(got)
  } catch (err) {
    if (mine === seq) $toast?.toastErrorHandler(t(own('loadFailed')))(err)
  } finally {
    refreshing.value = false
  }
}

const onVisible = () => {
  if (document.visibilityState === 'visible') refresh()
}

watch(kind, () => {
  apply({ set: [], triggers: [], mods: [] })
  refreshing.value = false
  load()
})

onMounted(() => {
  load()
  window.addEventListener('focus', refresh)
  document.addEventListener('visibilitychange', onVisible)
})

onBeforeUnmount(() => {
  window.removeEventListener('focus', refresh)
  document.removeEventListener('visibilitychange', onVisible)
})

// Whether the application the kind's editor lives in is switched on; when
// it is off, nothing here opens the editor.
const applications = useApplicationsStore()
applications.ready?.()

const editorPath = computed(() => router.resolve(adapter.value.newRoute(projectID.value)).path)
const editorOpen = computed(() => applications.isPathEnabled(editorPath.value))
const editorAppName = computed(
  () => applications.appForPath(editorPath.value)?.name || t(own('appName')),
)

const openTab = to => window.open(router.resolve(to).href, '_blank')

// New TAQ or workflow: the dialog names it, then it is made, disabled and
// empty, and its editor opens in a new tab.
const dialogOpen = ref(false)
const creating = ref(false)

const openNew = () => editorOpen.value && (dialogOpen.value = true)

const defaultName = computed(() => {
  const names = new Set(items.value.map(x => adapter.value.nameOf(x).toLowerCase()))
  let n = 1
  while (names.has(t(own('newName'), { n }).toLowerCase())) n++
  return t(own('newName'), { n })
})

const createItem = async ({ name, description }) => {
  if (creating.value) return
  creating.value = true
  const kindAdapter = adapter.value
  try {
    await openInNewTab(async () => {
      const made = await kindAdapter.create({
        projectID: projectID.value,
        name,
        description,
        items: items.value,
      })
      items.value = [...items.value, made]
      dialogOpen.value = false
      return router.resolve(kindAdapter.editRoute(String(made[kindAdapter.idKey]))).href
    })
  } catch (err) {
    $toast?.toastErrorHandler(t(own('createFailed')))(err)
  } finally {
    creating.value = false
  }
}

const openEditor = a => editorOpen.value && openTab(adapter.value.editRoute(a.id))
</script>
