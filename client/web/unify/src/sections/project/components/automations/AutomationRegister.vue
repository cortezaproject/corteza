<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="au-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="au-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly && !failed" data-test-id="au-read-only">
      {{ $t('project.console.automations.readOnly') }}
    </ReadOnlyNotice>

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
      v-if="!failed"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${BASE}.search`)"
      test-id="au"
    >
      <template v-if="editable && KINDS.some(k => editorOpen[k])" #actions>
        <Button
          size="small"
          aria-haspopup="true"
          aria-controls="au-new-menu"
          data-test-id="au-new"
          @click="newMenu.toggle($event)"
        >
          <i class="pi pi-plus" />
          <span>{{ $t(`${BASE}.new`) }}</span>
          <i class="pi pi-chevron-down text-xs" />
        </Button>
        <Menu id="au-new-menu" ref="newMenu" :model="newItems" popup>
          <template #item="{ item, props: itemProps }">
            <a
              v-bind="itemProps.action"
              class="flex items-center gap-2"
              :data-test-id="`au-new-${item.kind}`"
            >
              <i :class="item.icon" />
              <span>{{ item.label }}</span>
            </a>
          </template>
        </Menu>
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

    <CPanel flush v-if="view === 'list' && !failed">
      <DataTable
        :pt="LIST_PT"
        :value="pending ? [] : paged"
        data-key="id"
        row-hover
        :row-class="a => (editorOpen[a.kind] ? 'cursor-pointer' : '')"
        data-test-id="au-table"
        @row-click="openEditor($event.data)"
      >
        <Column :header="$t(`${BASE}.columns.automation`)">
          <template #body="{ data: a }">
            <CEntityLabel
              lift
              size="sm"
              :hue="a.tile.hue"
              :subtitle="excerptOf(a)"
              :data-test-id="`au-row-${a.id}`"
            >
              <template v-if="a.facts.description" #subtitle>
                <CMarkdownLine :source="a.facts.description" />
              </template>
              <template #icon>
                <span
                  v-tooltip.top="$t(`${BASE}.types.${a.kind}`)"
                  class="w-full h-full grid place-items-center"
                  :aria-label="$t(`${BASE}.types.${a.kind}`)"
                  :data-test-id="`au-row-icon-${a.kind}`"
                >
                  <img
                    v-if="a.tile.image"
                    :src="a.tile.image"
                    alt=""
                    class="w-full h-full object-contain p-1 bg-white"
                  />
                  <i v-else :class="a.tile.icon" />
                </span>
              </template>
              <template #title>
                <span class="inline-flex flex-wrap items-center gap-1.5">
                  {{ nameOf(a) }}
                  <CLabelList :labels="a.facts.labels" :projectID="project.projectID" small />
                  <CPill
                    v-if="a.facts.subWorkflow"
                    variant="outline"
                    :data-test-id="`au-row-sub-${a.id}`"
                  >
                    {{ $t(`${BASE}.subWorkflow`) }}
                  </CPill>
                </span>
              </template>
            </CEntityLabel>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.status`)">
          <template #body="{ data: a }">
            <CPill :tone="a.facts.enabled ? 'positive' : 'neutral'">{{ statusOf(a.facts) }}</CPill>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.start`)">
          <template #body="{ data: a }">
            <span class="text-body">
              {{ startOf(a.facts) }}
            </span>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.runsAs`)">
          <template #body="{ data: a }">
            <span class="text-body">
              {{ runsAsOf(a.facts) }}
            </span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: a }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(a)"
                :label="menuLabel(a)"
                :test-id="`au-row-menu-${a.id}`"
              />
            </span>
          </template>
        </Column>
        <template #empty>
          <CTableSkeleton v-if="pending" />
          <CEmptyState v-else-if="emptyState" bare :data-test-id="emptyState.id">
            {{ emptyState.text }}
          </CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="pending"
      loading
    />

    <CEmptyState v-else-if="failed" data-test-id="au-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="emptyState" :data-test-id="emptyState.id">
      {{ emptyState.text }}
    </CEmptyState>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="au-grid"
    >
      <CCard
        v-for="a in paged"
        :key="a.id"
        :items="menuOf(a)"
        :menu-label="menuLabel(a)"
        :menu-test-id="`au-menu-${a.id}`"
        :icon="a.tile.icon"
        :hue="a.tile.hue"
        :clickable="editorOpen[a.kind]"
        :data-test-id="`au-card-${a.id}`"
        @click="openEditor(a)"
      >
        <template #icon>
          <span
            v-tooltip.top="$t(`${BASE}.types.${a.kind}`)"
            class="w-full h-full grid place-items-center"
            :aria-label="$t(`${BASE}.types.${a.kind}`)"
            :data-test-id="`au-card-type-${a.kind}`"
          >
            <img
              v-if="a.tile.image"
              :src="a.tile.image"
              alt=""
              class="w-full h-full object-contain p-1 bg-white"
            />
            <i v-else :class="a.tile.icon" />
          </span>
        </template>
        <template #title>
          <span class="inline-flex flex-wrap items-center gap-1.5">
            <span data-test-id="au-card-name">{{ nameOf(a) }}</span>
            <CLabelList :labels="a.facts.labels" :projectID="project.projectID" small />
          </span>
        </template>
        <template #subtitle>
          <span data-test-id="au-card-kind">{{ startOf(a.facts) }}</span>
        </template>
        <template #aside>
          <CPill :tone="a.facts.enabled ? 'positive' : 'neutral'" data-test-id="au-card-status">
            {{ statusOf(a.facts) }}
          </CPill>
        </template>
        <span data-test-id="au-card-excerpt">
          <CMarkdownLine v-if="a.facts.description" :source="a.facts.description" />
          <template v-else>{{ excerptOf(a) }}</template>
        </span>
        <template v-if="a.facts.subWorkflow" #chips>
          <CPill variant="outline" data-test-id="au-card-sub">
            {{ $t(`${BASE}.subWorkflow`) }}
          </CPill>
        </template>
        <template #meta>
          <span data-test-id="au-card-meta">{{ runsAsOf(a.facts) }}</span>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="au" />

    <NewItemDialog
      v-model:visible="dialogOpen"
      :title="$t(`${BASE}.newTypes.${newKind}`)"
      :default-name="defaultName"
      :kind="ADAPTERS[newKind].kind"
      :creating="creating"
      test-id="au-new-dialog"
      @create="createItem"
    />
  </div>
</template>

<script setup>
import { cardTile } from '@/utils/itemNav'
import { openInNewTab } from '../../utils/newTab'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { NoID } from '@planetcrust/human-js'
import {
  components,
  resourceKind,
  useApplicationsStore,
  useConfirmDelete,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import { useItemMenu } from '../../composables/useItemMenu'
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
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import NewItemDialog from '../shared/NewItemDialog.vue'
import SectionLead from '../shared/SectionLead.vue'
import { listAll } from '@/utils/listAll'

// Build › Automations: the TAQs and the workflows of the shown version in one
// register, as cards or a list, each marked with its type and showing its
// labels, what starts it, whether it is enabled and who it runs as; filtered
// by type and status. One opens in its own editor in a new tab; New asks which
// type, then opens the editor on a new one of this project; deleting is the
// editor's. The register is read again when the window regains focus.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const mayEdit = useAreaCapability(() => props.project, 'build.automations', 'edit')
const editable = computed(() => props.editable && mayEdit.value)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.automations'

const {
  CCard,
  CCardGrid,
  CEmptyState,
  CEntityLabel,
  CItemMenu,
  CLabelList,
  CMarkdownLine,
  CPanel,
  CPill,
  CTableSkeleton,
} = components
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const store = useConsoleStore()
const $AutomationAPI = inject('$AutomationAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)

const KINDS = ['taq', 'workflow']

// Per type: where its own wording lives, its kind's icon and colour, how its
// rows are read, worded and opened.
const ADAPTERS = {
  taq: {
    keys: BASE,
    kind: 'automation:ng-automation',
    ...resourceKind('automation:ng-automation'),
    idKey: 'automationID',
    async list(projectID) {
      const res = await listAll($AutomationAPI, 'ngAutomationList', {
        projectID,
        disabled: 1,
        limit: 1000,
      })
      return { set: sortAutomations(res?.set || []), triggers: [] }
    },
    facts: (a, { modules }) => automationFacts(a, modules),
    newRoute: projectID => ({ name: 'taq.builder', query: { projectID } }),
    editRoute: id => ({ name: 'taq.builder-edit', params: { id } }),
    nameOf: taqName,
    create: args => $AutomationAPI.ngAutomationCreate(newTaqPayload({ ...args, taqs: args.items })),
    remove: automationID => $AutomationAPI.ngAutomationDelete({ automationID }),
    canDelete: x => !!x.canDeleteNgAutomation,
  },
  workflow: {
    keys: `${BASE}.workflows`,
    kind: 'automation:workflow',
    ...resourceKind('automation:workflow'),
    idKey: 'workflowID',
    async list(projectID) {
      const [wfs, trs] = await Promise.all([
        listAll($AutomationAPI, 'workflowList', {
          projectID,
          disabled: 1,
          subWorkflow: 1,
          limit: 1000,
        }),
        listAll($AutomationAPI, 'triggerList', { projectID, disabled: 1, limit: 1000 }),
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
    remove: workflowID => $AutomationAPI.workflowDelete({ workflowID }),
    canDelete: x => !!x.canDeleteWorkflow,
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
const pending = useHeldLoading(loading)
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
      canGrant: !!x.canGrant,
      canDelete: ADAPTERS[kind].canDelete(x),
      facts: ADAPTERS[kind].facts(x, { triggers: triggers.value, modules: modules.value }),
      tile: cardTile({
        icon: x.meta?.icon,
        color: x.meta?.color,
        kind: ADAPTERS[kind].kind,
        active: kind === 'taq' ? x.enabled !== false : !!x.enabled,
      }),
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
    quick: true,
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

const pages = useClientPages(rows, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

// What an empty register says, in the list's table or in place of the cards
const emptyState = computed(() => {
  if (!rows.value.length)
    return {
      id: 'au-empty',
      text: all.value.length ? t('project.console.register.none') : t(`${BASE}.empty`),
    }
  return null
})

const countsLabel = computed(() => {
  const n = all.value.length
  const enabled = all.value.filter(r => r.facts.enabled).length
  return [t(`${BASE}.count`, { count: n }, n), t(`${BASE}.enabledCount`, { count: enabled })].join(
    ' · ',
  )
})

const nameOf = r => r.facts.name || t(own(r.kind, 'untitled'))

// Deletes an automation or workflow once confirmed.
const { confirmDelete } = useConfirmDelete()
const removeOf = a =>
  confirmDelete({
    message: t(`${BASE}.deleteConfirm`, { name: nameOf(a) }),
    onConfirm: async () => {
      try {
        await ADAPTERS[a.kind].remove(a.rawID)
        const key = ADAPTERS[a.kind].idKey
        items.value = {
          ...items.value,
          [a.kind]: items.value[a.kind].filter(x => String(x[key]) !== a.rawID),
        }
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(err)
      }
    },
  })

// An automation's ⋮: Permissions and Delete. The card itself opens the editor.
const itemMenu = useItemMenu()
const menuLabel = a => itemMenu.label(nameOf(a))
const menuOf = a =>
  itemMenu.tail({
    resource: `corteza::${ADAPTERS[a.kind].kind}/${a.rawID}`,
    name: nameOf(a),
    canGrant: a.canGrant,
    onDelete: editable.value && a.canDelete ? () => removeOf(a) : null,
  })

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
      ? listAll($ComposeAPI, 'moduleList', { namespaceID: namespaceID.value, limit: 1000 }).catch(
          () => ({ set: [] }),
        )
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

// New: the menu picks the type, the dialog names it, then it is made,
// disabled and empty, and its editor opens in a new tab. A type whose editor
// is switched off is offered but cannot be picked.
const dialogOpen = ref(false)
const creating = ref(false)
const newKind = ref('taq')
const newMenu = ref(null)

const newItems = computed(() =>
  KINDS.map(kind => ({
    kind,
    label: t(`${BASE}.newTypes.${kind}`),
    icon: ADAPTERS[kind].icon,
    disabled: !editorOpen.value[kind],
    command: () => {
      newKind.value = kind
      dialogOpen.value = true
    },
  })),
)

const defaultName = computed(() => {
  const kind = newKind.value
  const names = new Set(items.value[kind].map(x => ADAPTERS[kind].nameOf(x).toLowerCase()))
  let n = 1
  while (names.has(t(own(kind, 'newName'), { n }).toLowerCase())) n++
  return t(own(kind, 'newName'), { n })
})

const createItem = async ({ name, description, icon, color }) => {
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
        icon,
        color,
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
