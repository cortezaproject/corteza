<template>
  <div class="flex flex-col gap-4" data-test-id="perm-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="perm-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <ReadOnlyNotice
      v-if="editable && !loading && !failed && roles.length && !mayChangeAny"
      data-test-id="perm-read-only"
    >
      {{ $t(`${BASE}.readOnly`) }}
    </ReadOnlyNotice>

    <CLoadingState v-if="loading" data-test-id="perm-loading" />

    <CEmptyState v-else-if="failed" data-test-id="perm-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!roles.length" data-test-id="perm-empty">
      <div class="flex flex-col items-center gap-3">
        <span class="max-w-md whitespace-normal break-words">{{ $t(`${BASE}.empty`) }}</span>
        <Button
          :label="$t(`${BASE}.goRoles`)"
          icon="pi pi-id-card"
          size="small"
          severity="secondary"
          data-test-id="perm-go-roles"
          @click="goRoles"
        />
      </div>
    </CEmptyState>

    <div
      v-else
      class="min-w-min bg-surface border border-surface rounded-xl overflow-clip shadow-sm"
      data-test-id="perm-matrix"
    >
      <div class="grid" :style="gridStyle">
        <div ref="head" class="sticky top-0 z-20 grid grid-cols-subgrid col-span-full bg-surface">
          <div
            class="col-span-full flex items-center gap-4 flex-wrap px-4 py-3"
            data-test-id="perm-legend"
          >
            <span
              v-for="s in STATES"
              :key="s"
              class="col-span-full flex items-center gap-1.5 text-xs text-muted-color"
              :data-test-id="`perm-legend-${s}`"
            >
              <i :class="[STATE_ICON[s], STATE_TONE[s]]" />
              {{ $t(`${BASE}.legend.${s}`) }}
            </span>
            <span v-if="tracing" class="text-xs text-muted-color" data-test-id="perm-tracing">
              <i class="pi pi-spin pi-spinner me-1" />
              {{ $t(`${BASE}.loading`) }}
            </span>
          </div>
          <div
            class="grid grid-cols-subgrid col-span-full items-stretch border-y border-surface"
            data-test-id="perm-header"
          >
            <div class="flex flex-col gap-1 px-3 py-2.5 min-w-0">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="text-xs font-semibold text-muted-color">
                  {{ $t(`${BASE}.switchLabel`) }}
                </span>
                <CSegmented
                  option-value="key"
                  :model-value="recordVerb"
                  :options="verbOptions"
                  test-id="perm-verb"
                  @update:model-value="recordVerb = $event"
                />
              </div>
              <span class="text-caption">
                {{ $t(`${BASE}.switchHint`) }}
              </span>
            </div>
            <div
              v-for="r in roles"
              :key="r.roleID"
              class="flex items-center gap-2 px-2.5 py-2.5 border-s border-surface"
              :data-test-id="`perm-role-${r.roleID}`"
            >
              <span class="w-5 h-5 rounded-md grid place-items-center shrink-0" :class="ROLE_TILE">
                <i :class="ROLE.icon" class="text-xs" />
              </span>
              <span class="text-sm font-bold text-color whitespace-nowrap">
                {{ r.name }}
              </span>
            </div>
          </div>
        </div>

        <div
          v-for="g in groups"
          :key="g.key"
          class="grid grid-cols-subgrid col-span-full"
          :data-test-id="`perm-section-${g.key}`"
        >
          <button
            type="button"
            class="group sticky z-10 col-span-full flex items-center gap-2.5 px-3 py-2.5 bg-emphasis border-b border-surface text-start"
            :style="{ top: `${headHeight}px` }"
            :aria-expanded="isOpen(g) ? 'true' : 'false'"
            :aria-label="
              $t(`${BASE}.${isOpen(g) ? 'hideGroup' : 'showGroup'}`, { group: groupLabel(g) })
            "
            :data-test-id="`perm-group-${g.key}`"
            @click="toggleGroup(g)"
          >
            <CEntityLabel lift size="sm" :icon="g.icon" :hue="g.hue" :title="groupLabel(g)" />
            <span class="text-xs text-muted-color">{{ g.rows.length }}</span>
            <i
              class="pi text-xs text-muted-color"
              :class="isOpen(g) ? 'pi-chevron-down' : 'pi-chevron-right'"
            />
          </button>

          <template v-if="isOpen(g)">
            <div
              v-for="row in visibleRows(g)"
              :key="row.key"
              class="grid grid-cols-subgrid col-span-full items-stretch border-b border-surface hover:shadow-[inset_0_0_0_100vmax_rgb(0_0_0/0.04)] dark:hover:shadow-[inset_0_0_0_100vmax_rgb(255_255_255/0.05)]"
              :class="row.kind === 'field' ? hue(g.hue).bg : ''"
              :data-test-id="`perm-row-${row.key}`"
            >
              <div
                class="flex flex-col gap-0.5 py-2.5 pe-3 min-w-0"
                :class="[
                  row.kind === 'field' ? ['border-s-2', hue(g.hue).border] : '',
                  { 'cursor-pointer': hasFields(row) },
                ]"
                :style="{ paddingInlineStart: `${0.75 + row.depth}rem` }"
                data-test-id="perm-row-head"
                @click="hasFields(row) && toggleFields(row)"
              >
                <div class="flex items-center gap-2 flex-wrap min-w-0">
                  <span
                    v-if="row.icon"
                    class="w-5 h-5 rounded-md grid place-items-center shrink-0"
                    :class="tile(row.hue)"
                    data-test-id="perm-row-tile"
                  >
                    <i :class="row.icon" class="text-xs" />
                  </span>
                  <span class="text-item-title" data-test-id="perm-row-name">
                    {{ rowName(row) }}
                  </span>
                  <CTypeChip v-if="kindLabel(row)" data-test-id="perm-row-kind">
                    {{ kindLabel(row) }}
                  </CTypeChip>
                  <KindChip v-if="row.fieldKind" :kind="row.fieldKind" />
                  <CPill v-if="row.state" tone="neutral" data-test-id="perm-row-state">
                    {{ $t(`${BASE}.states.${row.state}`) }}
                  </CPill>
                  <Button
                    v-if="hasFields(row)"
                    v-tooltip.bottom="{ value: fieldsToggleLabel(row), showDelay: TIP_DELAY }"
                    :icon="fieldsOpen[row.key] ? 'pi pi-chevron-down' : 'pi pi-chevron-right'"
                    severity="secondary"
                    text
                    size="small"
                    class="!w-6 !h-6 !p-0 -my-0.5"
                    :aria-label="fieldsToggleLabel(row)"
                    :aria-expanded="fieldsOpen[row.key] ? 'true' : 'false'"
                    data-test-id="perm-row-fields-toggle"
                    @click.stop="toggleFields(row)"
                  />
                </div>
                <span class="text-caption" data-test-id="perm-row-desc">
                  {{ rowDesc(row) }}
                </span>
              </div>

              <div
                v-for="r in roles"
                :key="r.roleID"
                class="flex flex-col items-stretch justify-center border-s border-surface"
              >
                <button
                  v-tooltip.bottom="{ value: cellTip(row, r), showDelay: TIP_DELAY }"
                  type="button"
                  role="switch"
                  class="w-full grid place-items-center text-lg"
                  :class="[
                    scoped(row) ? 'pt-2 pb-1' : 'py-3 flex-1',
                    cellActionable(row, r) ? 'cursor-pointer' : 'cursor-default',
                  ]"
                  :aria-checked="cellState(row, r) === 'allow' ? 'true' : 'false'"
                  :aria-disabled="cellActionable(row, r) ? 'false' : 'true'"
                  :aria-label="cellLabel(row, r)"
                  :data-state="cellState(row, r)"
                  :data-test-id="`perm-cell-${row.key}-${r.roleID}`"
                  @click="toggle(row, r)"
                >
                  <i :class="[cellIcon(row, r), cellTone(row, r)]" />
                </button>
                <div
                  v-if="scoped(row)"
                  class="flex justify-center gap-1.5 px-1 pb-2"
                  role="group"
                  :aria-label="$t(`${BASE}.scope.label`)"
                  :data-test-id="`perm-scope-${row.key}-${r.roleID}`"
                >
                  <button
                    v-for="s in SCOPES"
                    :key="s"
                    v-tooltip.bottom="{ value: scopeTip(row, r, s), showDelay: TIP_DELAY }"
                    type="button"
                    class="px-2.5 py-0.5 rounded-md text-sm whitespace-normal break-words transition-colors enabled:cursor-pointer disabled:cursor-default"
                    :class="
                      scopeActive(row, r, s)
                        ? 'bg-surface border border-surface font-semibold text-color'
                        : 'border border-transparent text-muted-color enabled:hover:bg-[var(--p-content-background)] enabled:hover:border-surface enabled:hover:text-color enabled:hover:shadow-sm'
                    "
                    :disabled="!scopeActionable(row, r, s)"
                    :aria-pressed="scopeActive(row, r, s) ? 'true' : 'false'"
                    :data-active="scopeActive(row, r, s) ? 'true' : 'false'"
                    :data-test-id="`perm-scope-${row.key}-${r.roleID}-${s}`"
                    @click="setScope(row, r, s)"
                  >
                    {{ $t(`${BASE}.scope.${s}`) }}
                  </button>
                </div>
              </div>
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { components, hue, resourceKind, tile, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  ENTRY_APP_URL,
  RECORD_VERBS,
  accessIn,
  buildPermissionGroups,
  componentOf,
  fieldVerbFor,
  ownerResources,
  readOwnerRules,
  rowVerb,
  togglePlan,
  tracePermissions,
  traceResources,
  verbScope,
  verbState,
  writePermissions,
} from '../../config/permissions'
import { useConsoleStore } from '../../stores/console'
import KindChip from '../dataLayer/KindChip.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import SectionLead from '../shared/SectionLead.vue'
import { listAll } from '@/utils/listAll'

// Build › Permissions: what each end-user role of the shown version may do in
// the running application, one row per capability on the version's own
// resources and one column per role. Cells are toggled on the draft only.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.permissions'
// Milliseconds a pointer rests on a cell before its tooltip shows.
const TIP_DELAY = 500
const ROLE = resourceKind('system:role')
const ROLE_TILE = tile(ROLE.hue)
const STATES = ['allow', 'deny', 'partial', 'hidden', 'unknown']
const SCOPES = ['all', 'own']
const STATE_ICON = {
  allow: 'pi pi-check-circle',
  deny: 'pi pi-times-circle',
  partial: 'pi pi-exclamation-circle',
  hidden: 'pi pi-eye-slash',
  unknown: 'pi pi-question-circle',
}
const STATE_TONE = {
  allow: hue('green').text,
  deny: hue('red').text,
  partial: hue('amber').text,
  hidden: hue('purple').text,
  unknown: 'text-muted-color',
}

const { CEmptyState, CEntityLabel, CPill, CTypeChip, CLoadingState, CSegmented } = components
const { t } = useI18n()
const router = useRouter()
const $toast = inject('$toast', null)
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $AutomationAPI = inject('$AutomationAPI')
const apis = { system: $SystemAPI, compose: $ComposeAPI, automation: $AutomationAPI }
const store = useConsoleStore()
const rbac = useRBACStore()

const loading = ref(true)
const failed = ref(false)
const tracing = ref(false)
const groups = ref([])
const access = ref({})
const busy = ref({})
const closed = reactive({})
const fieldsOpen = reactive({})
const fieldsTraced = reactive({})
const recordVerb = ref('view')

const roles = computed(() => store.endUserRolesFor(props.project))
const namespaceID = computed(() => String(props.project?.config?.namespaceID || ''))

// The legend and role header stick to the top of the pane and each group's bar under
// it, so the bar of the group being scrolled through stays in view.
const head = ref(null)
const headHeight = ref(0)
const headSize = new ResizeObserver(([entry]) => {
  headHeight.value = entry.target.offsetHeight
})
watch(head, (el, old) => {
  if (old) headSize.unobserve(old)
  if (el) headSize.observe(el)
})
onBeforeUnmount(() => headSize.disconnect())

const gridStyle = computed(() => ({
  gridTemplateColumns: `minmax(18rem, 1fr) repeat(${roles.value.length}, minmax(8rem, max-content))`,
}))

const verbOptions = computed(() =>
  RECORD_VERBS.map(key => ({ key, label: t(`${BASE}.verbs.${key}`) })),
)

const resourceCount = computed(() =>
  groups.value.reduce((n, g) => n + (g.key === 'app' ? 0 : g.rows.length), 0),
)

const countsLabel = computed(() => {
  const n = roles.value.length
  const m = resourceCount.value
  return t(`${BASE}.counts`, {
    roles: t(`${BASE}.roleCount`, { count: n }, n),
    resources: t(`${BASE}.resourceCount`, { count: m }, m),
  })
})

const groupLabel = g => t(`${BASE}.groups.${g.key}`)
const isOpen = g => !closed[g.key]
const toggleGroup = g => {
  closed[g.key] = !closed[g.key]
}

const verbOf = row =>
  row.kind === 'field' ? fieldVerbFor(recordVerb.value) : rowVerb(row, recordVerb.value)

const hasFields = row => row.kind === 'module' && !!row.fields?.length

// A group's rows, each module followed by its fields when they are open and
// the records capability has a field one.
const visibleRows = g =>
  g.rows.flatMap(row =>
    hasFields(row) && fieldsOpen[row.key] && fieldVerbFor(recordVerb.value)
      ? [row, ...row.fields]
      : [row],
  )

const fieldsToggleLabel = row =>
  t(`${BASE}.${fieldsOpen[row.key] ? 'hideFields' : 'showFields'}`, { name: row.name })

const toggleFields = async row => {
  fieldsOpen[row.key] = !fieldsOpen[row.key]
  if (!fieldsOpen[row.key] || fieldsTraced[row.key] || !roles.value.length) return
  fieldsTraced[row.key] = true
  const fresh = await tracePermissions(
    apis,
    roles.value.map(r => r.roleID),
    traceResources([{ rows: row.fields }]),
  )
  access.value = { ...access.value, ...fresh }
}

const rowName = row => (row.kind === 'app' ? t(`${BASE}.app.name`) : row.name)

const KIND_LABELS = { recordPage: 'recordPage', taq: 'taq', workflow: 'workflow' }
const kindLabel = row => (KIND_LABELS[row.kind] ? t(`${BASE}.kinds.${row.kind}`) : '')

const rowDesc = row => {
  switch (row.kind) {
    case 'app':
      return t(`${BASE}.app.desc`)
    case 'module':
      return t(`${BASE}.desc.${recordVerb.value}`, { name: row.name })
    case 'field':
      return t(`${BASE}.desc.${verbOf(row) === 'view' ? 'fieldView' : 'fieldEdit'}`, {
        name: row.name,
      })
    default:
      return t(`${BASE}.desc.${row.kind}`, { name: row.name })
  }
}

// --- cells -----------------------------------------------------------------

const busyKey = (row, r) => `${row.key}|${verbOf(row)}|${r.roleID}`

const accessOf = r => accessIn(access.value, r.roleID)

const cellState = (row, r) => verbState(row.verbs[verbOf(row)], accessOf(r))

const cellBusy = (row, r) => !!busy.value[busyKey(row, r)]

// A row changes only on a draft and for someone who may grant permissions on
// every component its rules are written to, as the server asks.
const rowComponents = row =>
  new Set(
    Object.values(row.verbs || {})
      .flatMap(v => [...(v.ops || []), ...(v.needs || []), ...(v.shares || [])])
      .map(o => componentOf(o.resource))
      .filter(Boolean),
  )
const rowEditable = row =>
  props.editable && [...rowComponents(row)].every(c => rbac.can(`${c}/`, 'grant'))

const mayChangeAny = computed(() => groups.value.some(g => g.rows.some(rowEditable)))

// A field can be hidden while its module shows it, and shown again; with
// the module not granting it there is nothing to change.
const cellActionable = (row, r) => {
  if (!rowEditable(row) || cellBusy(row, r)) return false
  const state = cellState(row, r)
  if (row.kind === 'field') return state === 'allow' || state === 'hidden'
  return state !== 'unknown'
}

// --- scope: every record or only the person's own ---------------------------

const scoped = row => row.kind === 'module' && !!row.verbs[verbOf(row)]?.scoped

const cellScope = (row, r) => verbScope(row.verbs[verbOf(row)], accessOf(r))

const scopeActive = (row, r, s) =>
  cellState(row, r) !== 'deny' && cellState(row, r) !== 'unknown' && cellScope(row, r) === s

const scopeActionable = (row, r, s) =>
  rowEditable(row) &&
  !cellBusy(row, r) &&
  cellState(row, r) !== 'unknown' &&
  !(scopeActive(row, r, s) && cellState(row, r) === 'allow')

const scopeTip = (row, r, s) =>
  rowEditable(row) && !scopeActive(row, r, s)
    ? t(`${BASE}.scope.${s === 'own' ? 'allowOwn' : 'allowAll'}`)
    : t(`${BASE}.scope.${s}Tip`)

const setScope = (row, r, s) => {
  if (!scopeActionable(row, r, s)) return
  return write(row, r, togglePlan(row, verbOf(row), true, accessOf(r), s))
}

const cellIcon = (row, r) =>
  cellBusy(row, r) ? 'pi pi-spin pi-spinner' : STATE_ICON[cellState(row, r)]

const cellTone = (row, r) => (cellBusy(row, r) ? 'text-muted-color' : STATE_TONE[cellState(row, r)])

const cellTip = (row, r) => {
  if (cellBusy(row, r)) return t(`${BASE}.cell.busy`)
  const state = cellState(row, r)
  if (rowEditable(row) && row.kind === 'field' && state !== 'hidden' && state !== 'unknown') {
    return t(`${BASE}.cell.${state === 'allow' ? 'fieldAllow' : 'fieldDeny'}`)
  }
  return t(`${BASE}.${rowEditable(row) ? 'cell' : 'cellReadOnly'}.${state}`)
}

const cellLabel = (row, r) =>
  t(`${BASE}.cellLabel`, {
    verb: `${t(`${BASE}.verbs.${verbOf(row)}`)} ${rowName(row)}`,
    role: r.name,
    state: t(`${BASE}.cellReadOnly.${cellState(row, r)}`),
  })

// The owner role of each role, '' for one without.
const ownersOf = roleIDs => {
  const known = store.ownerRolesFor(props.project)
  return Object.fromEntries(roleIDs.map(id => [id, known[id] || '']))
}

// Re-reads one role's access to the resources of one row, and its owner
// role's rules.
const retrace = async (row, roleID) => {
  const fresh = await tracePermissions(apis, [roleID], traceResources([{ rows: [row] }]))
  if (row.kind === 'module') {
    await readOwnerRules(apis, ownersOf([roleID]), ownerResources([{ rows: [row] }]), fresh)
  }
  access.value = { ...access.value, ...fresh }
}

const write = async (row, r, plan) => {
  const key = busyKey(row, r)
  busy.value = { ...busy.value, [key]: true }
  try {
    await writePermissions(apis, r.roleID, plan, allows =>
      store.ownerRoleOf(props.project, r, allows),
    )
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.saveFailed`))(err)
  } finally {
    await retrace(row, r.roleID).catch(() => {})
    const { [key]: _, ...rest } = busy.value
    busy.value = rest
  }
}

const toggle = (row, r) => {
  if (!cellActionable(row, r)) return
  const verb = verbOf(row)
  const state = cellState(row, r)
  const allow = row.kind === 'field' ? state === 'hidden' : state !== 'allow'
  return write(row, r, togglePlan(row, verb, allow, accessOf(r), cellScope(row, r)))
}

// --- loading ---------------------------------------------------------------

const entryApplicationID = async () => {
  const { set = [] } = await listAll($SystemAPI, 'applicationList', { limit: 1000 }).catch(() => ({
    set: [],
  }))
  const app = (set || []).find(a => a?.unify?.url === ENTRY_APP_URL && !a.deletedAt)
  return app ? String(app.applicationID) : ''
}

const traceAll = async () => {
  tracing.value = true
  try {
    const roleIDs = roles.value.map(r => r.roleID)
    const traced = await tracePermissions(apis, roleIDs, traceResources(groups.value))
    access.value = await readOwnerRules(
      apis,
      ownersOf(roleIDs),
      ownerResources(groups.value),
      traced,
    )
    for (const k of Object.keys(fieldsTraced)) delete fieldsTraced[k]
  } finally {
    tracing.value = false
  }
}

const load = async () => {
  loading.value = true
  failed.value = false
  const projectID = String(props.project.projectID)
  const listed = { namespaceID: namespaceID.value, limit: 1000 }
  try {
    const [, modules, pages, agents, chatbots, taqs, workflows, applicationID, customApps] =
      await Promise.all([
        store.loadEndUserRoles(props.project),
        listAll($ComposeAPI, 'moduleList', listed),
        listAll($ComposeAPI, 'pageList', listed),
        listAll($SystemAPI, 'agentList', { projectID, limit: 1000 }),
        listAll($SystemAPI, 'chatbotList', { projectID, limit: 1000 }),
        listAll($AutomationAPI, 'ngAutomationList', { projectID, disabled: 1, limit: 1000 }),
        listAll($AutomationAPI, 'workflowList', { projectID, disabled: 1, limit: 1000 }),
        entryApplicationID(),
        listAll($SystemAPI, 'applicationList', { projectID, limit: 1000 }),
      ])
    groups.value = buildPermissionGroups({
      namespaceID: namespaceID.value,
      applicationID,
      modules: modules?.set || [],
      pages: pages?.set || [],
      agents: agents?.set || [],
      chatbots: chatbots?.set || [],
      taqs: taqs?.set || [],
      workflows: workflows?.set || [],
      customApps: customApps?.set || [],
    })
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
    return
  } finally {
    loading.value = false
  }
  if (roles.value.length) await traceAll()
}

onMounted(load)

const goRoles = () =>
  router.push({
    name: 'project.stage',
    params: { projectId: String(props.project.projectID), stage: 'build', section: 'roles' },
  })
</script>
