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

    <p
      v-for="k in KINDS.filter(k => !editorOpen[k])"
      :key="k"
      class="flex items-center gap-2 text-sm text-muted-color"
      :data-test-id="`au-app-off-${k}`"
    >
      <i class="pi pi-info-circle" />
      {{ $t(`${BASE}.appOff`, { app: editorAppName[k] }) }}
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
      <template v-if="editable && KINDS.some(k => editorOpen[k])" #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="au-new"
          @click="openNew"
        />
      </template>
      <template #tools>
        <Button
          v-tooltip.bottom="$t(`${BASE}.refresh`)"
          icon="pi pi-refresh"
          severity="secondary"
          outlined
          size="small"
          :loading="refreshing"
          :aria-label="$t(`${BASE}.refresh`)"
          data-test-id="au-refresh"
          @click="refresh"
        />
      </template>
    </RegisterToolbar>

    <CCardGrid :card-width="CARD_WIDTH" v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="au-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!rows.length" data-test-id="au-empty">
      {{ all.length ? $t('project.console.register.none') : $t(`${BASE}.empty`) }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden"
    >
      <DataTable
        :pt="LIST_PT"
        :value="rows"
        data-key="id"
        row-hover
        :row-class="a => (editorOpen[a.kind] ? 'cursor-pointer' : '')"
        data-test-id="au-table"
        @row-click="openEditor($event.data)"
      >
        <Column :header="$t(`${BASE}.columns.automation`)">
          <template #body="{ data: a }">
            <div class="flex items-center gap-3 min-w-0" :data-test-id="`au-row-${a.id}`">
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="tileOf(a.facts)"
                :data-test-id="`au-row-icon-${a.kind}`"
              >
                <i :class="ADAPTERS[a.kind].icon" />
              </span>
              <div class="min-w-0">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="text-sm font-semibold text-color whitespace-normal break-words">
                    {{ nameOf(a) }}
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
                  {{ excerptOf(a) }}
                </div>
              </div>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.type`)">
          <template #body="{ data: a }">
            <TypeChip :kind="a.kind" :data-test-id="`au-row-type-${a.id}`" />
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
        :icon="ADAPTERS[a.kind].icon"
        :hue="a.facts.enabled ? 'orange' : 'gray'"
        :clickable="editorOpen[a.kind]"
        :data-test-id="`au-card-${a.id}`"
        @click="openEditor(a)"
      >
        <template #title>
          <span data-test-id="au-card-name">{{ nameOf(a) }}</span>
        </template>
        <template #subtitle>
          <span data-test-id="au-card-kind">{{ startOf(a.facts) }}</span>
        </template>
        <template #aside>
          <CPill :tone="a.facts.enabled ? 'green' : 'neutral'" data-test-id="au-card-status">
            {{ statusOf(a.facts) }}
          </CPill>
        </template>
        <span data-test-id="au-card-excerpt">{{ excerptOf(a) }}</span>
        <template #chips>
          <TypeChip :kind="a.kind" data-test-id="au-card-type" />
          <CPill v-if="a.facts.subWorkflow" variant="outline" data-test-id="au-card-sub">
            {{ $t(`${BASE}.subWorkflow`) }}
          </CPill>
        </template>
        <template #meta>
          <span data-test-id="au-card-meta">{{ runsAsOf(a.facts) }}</span>
        </template>
        <template #actions>
          <Button
            v-if="editorOpen[a.kind]"
            v-tooltip.bottom="$t(own(a.kind, 'openEditor'))"
            icon="pi pi-external-link"
            severity="secondary"
            text
            size="small"
            :aria-label="$t(own(a.kind, 'openEditor'))"
            data-test-id="au-card-open"
            @click="openEditor(a)"
          />
        </template>
      </CCard>
    </CCardGrid>

    <NewItemDialog
      v-model:visible="dialogOpen"
      :title="$t(`${BASE}.newTitle`)"
      :default-name="defaultName"
      :creating="creating"
      test-id="au-new-dialog"
      @create="createItem"
    >
      <div class="flex flex-col gap-1">
        <span class="text-xs font-bold tracking-wide uppercase text-muted-color">
          {{ $t(`${BASE}.columns.type`) }}
        </span>
        <div class="grid gap-2 sm:grid-cols-2" role="radiogroup" data-test-id="au-new-type">
          <button
            v-for="k in KINDS"
            :key="k"
            type="button"
            role="radio"
            :aria-checked="newKind === k"
            :disabled="!editorOpen[k]"
            class="flex items-start gap-3 rounded-lg border p-3 text-left transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
            :class="
              newKind === k ? 'border-primary bg-emphasis' : 'border-surface hover:bg-emphasis'
            "
            :data-test-id="`au-new-type-${k}`"
            @click="newKind = k"
          >
            <span
              class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
              :class="hue('orange').solid"
            >
              <i :class="ADAPTERS[k].icon" />
            </span>
            <span class="flex flex-col min-w-0">
              <span class="text-sm font-semibold text-color">
                {{ $t(`${BASE}.types.${k}`) }}
              </span>
              <span class="text-xs text-muted-color whitespace-normal break-words">
                {{ editorOpen[k] ? $t(`${BASE}.typeHints.${k}`) : $t(`${BASE}.typeOff`) }}
              </span>
            </span>
          </button>
        </div>
      </div>
    </NewItemDialog>
  </div>
</template>

<script setup>
import { openInNewTab } from '../../utils/newTab'
import { CARD_WIDTH, LIST_PT } from '../../config/projects'
import { NoID } from '@planetcrust/human-js'
import { components, hue, useApplicationsStore } from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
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
import TypeChip from './TypeChip.vue'

// Build › Automations: the TAQs and the workflows of the shown version in one
// register, as cards or a list, each marked with its type and showing what
// starts it, whether it is enabled and who it runs as; filtered by type and
// status. One opens in its own editor in a new tab; New asks which type, then
// opens the editor on a new one of this project; deleting is the editor's.
// The register is read again when the window regains focus.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.automations'

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const store = useConsoleStore()
const $AutomationAPI = inject('$AutomationAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)

const KINDS = ['taq', 'workflow']

// Per type: where its own wording lives, its icon, how its rows are read,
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

// A key under a type's own wording.
const own = (kind, key) => `${ADAPTERS[kind].keys}.${key}`

// The raw items of each type, the workflows' triggers and the namespace's
// modules, as last read.
const items = ref({ taq: [], workflow: [] })
const triggers = ref([])
const modules = ref([])
const loading = ref(true)
const failed = ref(false)
const refreshing = ref(false)

const projectID = computed(() => String(props.project.projectID))
const namespaceID = computed(() => String(props.project.config?.namespaceID || ''))
const hasNamespace = computed(() => !!namespaceID.value && namespaceID.value !== NoID)

const all = computed(() =>
  KINDS.flatMap(kind =>
    items.value[kind].map(x => ({
      id: `${kind}-${x[ADAPTERS[kind].idKey]}`,
      kind,
      rawID: String(x[ADAPTERS[kind].idKey]),
      facts: ADAPTERS[kind].facts(x, { triggers: triggers.value, modules: modules.value }),
    })),
  ),
)

const query = ref('')

// An old link to one type (`?sub=taq` or `?sub=workflow`) opens on that type.
const linkedType = KINDS.includes(String(route.query.sub)) ? String(route.query.sub) : ''
const filter = ref({ type: linkedType, status: '' })

const statusKey = facts => (facts.enabled ? 'enabled' : 'disabled')

const filters = computed(() => [
  {
    ...statusFilter({
      label: t(`${BASE}.columns.type`),
      all: t(`${BASE}.allTypes`),
      items: all.value,
      statusOf: r => r.kind,
      labelOf: key => t(`${BASE}.types.${key}`),
      order: KINDS,
    }),
    key: 'type',
  },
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
      (!filter.value.type || r.kind === filter.value.type) &&
      (!filter.value.status || statusKey(r.facts) === filter.value.status) &&
      textMatches(query.value, nameOf(r), excerptOf(r), t(`${BASE}.types.${r.kind}`)),
  ),
)

const countsLabel = computed(() => {
  const n = all.value.length
  const enabled = all.value.filter(r => r.facts.enabled).length
  return [t(`${BASE}.count`, { count: n }, n), t(`${BASE}.enabledCount`, { count: enabled })].join(
    ' · ',
  )
})

const tileOf = facts => hue(facts.enabled ? 'orange' : 'gray').solid

const nameOf = r => r.facts.name || t(own(r.kind, 'untitled'))

const statusOf = facts => t(`${BASE}.status.${facts.enabled ? 'enabled' : 'disabled'}`)

// A start summary in words; a lifecycle verb is translated on its own.
const startOf = ({ start }) => {
  const params = { ...start.params }
  if (params.verb) params.verb = t(`${BASE}.verbs.${params.verb}`)
  const key = `${BASE}.triggers.${start.key}`
  return start.key === 'several' ? t(key, params, params.count) : t(key, params)
}

const excerptOf = r => r.facts.description || t(own(r.kind, `excerpt.${r.facts.excerpt}`))

const runsAsOf = facts =>
  facts.runAs
    ? t(`${BASE}.runsAs`, { name: store.userById(facts.runAs)?.name || facts.runAs })
    : t(`${BASE}.runsAsStarter`)

// Reads that finish out of order apply only when they are the latest.
let seq = 0

const fetchAll = async () => {
  const [taq, workflow, mods] = await Promise.all([
    ADAPTERS.taq.list(projectID.value),
    ADAPTERS.workflow.list(projectID.value),
    hasNamespace.value
      ? $ComposeAPI
          .moduleList({ namespaceID: namespaceID.value, limit: 1000 })
          .catch(() => ({ set: [] }))
      : { set: [] },
  ])
  const runAs = [...taq.set, ...workflow.set].map(runAsID).filter(Boolean)
  await store.ensureUsers(runAs).catch(() => {})
  return {
    taq: taq.set,
    workflow: workflow.set,
    triggers: workflow.triggers,
    mods: mods?.set || [],
  }
}

const apply = got => {
  items.value = { taq: got.taq, workflow: got.workflow }
  triggers.value = got.triggers
  modules.value = got.mods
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
    const got = await fetchAll()
    if (mine !== seq) return
    apply(got)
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

// Whether the application each type's editor lives in is switched on; when it
// is off, nothing here opens that editor or makes one of that type.
const applications = useApplicationsStore()
applications.ready?.()

const editorPathOf = kind => router.resolve(ADAPTERS[kind].newRoute(projectID.value)).path
const editorOpen = computed(() =>
  Object.fromEntries(KINDS.map(k => [k, applications.isPathEnabled(editorPathOf(k))])),
)
const editorAppName = computed(() =>
  Object.fromEntries(
    KINDS.map(k => [k, applications.appForPath(editorPathOf(k))?.name || t(own(k, 'appName'))]),
  ),
)

const openTab = to => window.open(router.resolve(to).href, '_blank')

// New: the dialog picks the type and names it, then it is made, disabled and
// empty, and its editor opens in a new tab.
const dialogOpen = ref(false)
const creating = ref(false)
const newKind = ref('taq')

const openNew = () => {
  const open = KINDS.filter(k => editorOpen.value[k])
  if (!open.length) return
  const preferred = filter.value.type || newKind.value
  newKind.value = open.includes(preferred) ? preferred : open[0]
  dialogOpen.value = true
}

const defaultName = computed(() => {
  const kind = newKind.value
  const names = new Set(items.value[kind].map(x => ADAPTERS[kind].nameOf(x).toLowerCase()))
  let n = 1
  while (names.has(t(own(kind, 'newName'), { n }).toLowerCase())) n++
  return t(own(kind, 'newName'), { n })
})

const createItem = async ({ name, description }) => {
  if (creating.value) return
  creating.value = true
  const kind = newKind.value
  const kindAdapter = ADAPTERS[kind]
  try {
    await openInNewTab(async () => {
      const made = await kindAdapter.create({
        projectID: projectID.value,
        name,
        description,
        items: items.value[kind],
      })
      items.value = { ...items.value, [kind]: [...items.value[kind], made] }
      dialogOpen.value = false
      return router.resolve(kindAdapter.editRoute(String(made[kindAdapter.idKey]))).href
    })
  } catch (err) {
    $toast?.toastErrorHandler(t(own(kind, 'createFailed')))(err)
  } finally {
    creating.value = false
  }
}

const openEditor = a => editorOpen.value[a.kind] && openTab(ADAPTERS[a.kind].editRoute(a.rawID))
</script>
