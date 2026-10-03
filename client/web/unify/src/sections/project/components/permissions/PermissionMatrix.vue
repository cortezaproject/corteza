<template>
  <div class="p-5 flex flex-col gap-4" data-test-id="perm-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="perm-counts"
      >
        {{ countsLabel }}
      </span>
    </SectionLead>

    <div v-if="loading" class="flex justify-center py-16" data-test-id="perm-loading">
      <ProgressSpinner />
    </div>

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
      class="bg-surface border border-surface rounded-xl overflow-hidden"
      data-test-id="perm-matrix"
    >
      <div class="flex items-center gap-4 flex-wrap px-4 py-3" data-test-id="perm-legend">
        <span
          v-for="s in STATES"
          :key="s"
          class="flex items-center gap-1.5 text-xs text-muted-color"
          :data-test-id="`perm-legend-${s}`"
        >
          <i :class="[STATE_ICON[s], STATE_TONE[s]]" />
          {{ $t(`${BASE}.legend.${s}`) }}
        </span>
        <span v-if="tracing" class="text-xs text-muted-color" data-test-id="perm-tracing">
          <i class="pi pi-spin pi-spinner mr-1" />
          {{ $t(`${BASE}.loading`) }}
        </span>
      </div>

      <div class="overflow-x-auto">
        <div :style="{ minWidth: `${18 + roles.length * 7}rem` }">
          <div
            class="grid items-stretch border-y border-surface bg-emphasis"
            :style="gridStyle"
            data-test-id="perm-header"
          >
            <div class="flex flex-col gap-1 px-3 py-2.5 min-w-0">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="text-xs font-semibold text-muted-color">
                  {{ $t(`${BASE}.switchLabel`) }}
                </span>
                <ScopeSegment
                  :model-value="recordVerb"
                  :options="verbOptions"
                  test-id="perm-verb"
                  @update:model-value="recordVerb = $event"
                />
              </div>
              <span class="text-xs text-muted-color whitespace-normal break-words">
                {{ $t(`${BASE}.switchHint`) }}
              </span>
            </div>
            <div
              v-for="r in roles"
              :key="r.roleID"
              class="flex flex-col items-start gap-1 px-2.5 py-2.5 border-l border-surface min-w-0"
              :data-test-id="`perm-role-${r.roleID}`"
            >
              <span class="w-5 h-5 rounded-md grid place-items-center shrink-0" :class="ROLE_TILE">
                <i class="pi pi-id-card text-xs" />
              </span>
              <span
                class="w-full min-w-0 text-sm font-bold text-color whitespace-normal break-words"
              >
                {{ r.name }}
              </span>
            </div>
          </div>

          <template v-for="g in groups" :key="g.key">
            <button
              type="button"
              class="w-full flex items-center gap-2.5 px-3 py-2.5 bg-emphasis border-b border-surface text-left"
              :aria-expanded="isOpen(g) ? 'true' : 'false'"
              :aria-label="
                $t(`${BASE}.${isOpen(g) ? 'hideGroup' : 'showGroup'}`, { group: groupLabel(g) })
              "
              :data-test-id="`perm-group-${g.key}`"
              @click="toggleGroup(g)"
            >
              <span
                class="w-6 h-6 rounded-md grid place-items-center shrink-0"
                :class="hue(g.hue).solid"
              >
                <i :class="g.icon" class="text-xs" />
              </span>
              <span class="text-sm font-semibold text-color">{{ groupLabel(g) }}</span>
              <span class="text-xs text-muted-color">{{ g.rows.length }}</span>
              <i
                class="pi text-xs text-muted-color"
                :class="isOpen(g) ? 'pi-chevron-down' : 'pi-chevron-right'"
              />
            </button>

            <template v-if="isOpen(g)">
              <div
                v-for="row in g.rows"
                :key="row.key"
                class="grid items-stretch border-b border-surface"
                :style="gridStyle"
                :data-test-id="`perm-row-${row.key}`"
              >
                <div
                  class="flex flex-col gap-0.5 py-2.5 pr-3 min-w-0"
                  :style="{ paddingLeft: `${0.75 + row.depth}rem` }"
                >
                  <div class="flex items-center gap-2 flex-wrap min-w-0">
                    <span
                      class="text-sm font-semibold text-color whitespace-normal break-words"
                      data-test-id="perm-row-name"
                    >
                      {{ rowName(row) }}
                    </span>
                    <CPill v-if="kindLabel(row)" tone="neutral" data-test-id="perm-row-kind">
                      {{ kindLabel(row) }}
                    </CPill>
                    <span
                      class="text-xs font-semibold text-muted-color"
                      data-test-id="perm-row-verb"
                    >
                      {{ $t(`${BASE}.verbs.${verbOf(row)}`) }}
                    </span>
                    <Button
                      v-tooltip.bottom="opsToggleLabel(row)"
                      :icon="opsOpen[row.key] ? 'pi pi-chevron-up' : 'pi pi-chevron-down'"
                      severity="secondary"
                      text
                      size="small"
                      :aria-label="opsToggleLabel(row)"
                      :aria-expanded="opsOpen[row.key] ? 'true' : 'false'"
                      data-test-id="perm-row-ops-toggle"
                      @click="opsOpen[row.key] = !opsOpen[row.key]"
                    />
                  </div>
                  <span
                    class="text-xs text-muted-color whitespace-normal break-words"
                    data-test-id="perm-row-desc"
                  >
                    {{ rowDesc(row) }}
                  </span>
                  <div
                    v-if="opsOpen[row.key]"
                    class="flex flex-col gap-0.5 mt-1 text-xs text-muted-color font-mono whitespace-normal break-all"
                    data-test-id="perm-row-ops"
                  >
                    <span>
                      {{ $t(`${BASE}.ops`, { ops: opsText(row.verbs[verbOf(row)].ops) }) }}
                    </span>
                    <span v-if="row.verbs[verbOf(row)].needs">
                      {{ $t(`${BASE}.needs`, { ops: opsText(row.verbs[verbOf(row)].needs) }) }}
                    </span>
                  </div>
                </div>

                <div v-for="r in roles" :key="r.roleID" class="flex border-l border-surface">
                  <button
                    v-tooltip.bottom="cellTip(row, r)"
                    type="button"
                    role="switch"
                    class="w-full py-3 grid place-items-center text-lg"
                    :class="
                      cellActionable(row, r) ? 'cursor-pointer hover:bg-emphasis' : 'cursor-default'
                    "
                    :aria-checked="cellState(row, r) === 'allow' ? 'true' : 'false'"
                    :aria-disabled="cellActionable(row, r) ? 'false' : 'true'"
                    :aria-label="cellLabel(row, r)"
                    :data-state="cellState(row, r)"
                    :data-test-id="`perm-cell-${row.key}-${r.roleID}`"
                    @click="toggle(row, r)"
                  >
                    <i :class="[cellIcon(row, r), cellTone(row, r)]" />
                  </button>
                </div>
              </div>
            </template>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  ENTRY_APP_URL,
  RECORD_VERBS,
  accessIn,
  buildPermissionGroups,
  rowVerb,
  togglePlan,
  tracePermissions,
  traceResources,
  verbState,
  writePermissions,
} from '../../config/permissions'
import { useConsoleStore } from '../../stores/console'
import ScopeSegment from '../ScopeSegment.vue'
import SectionLead from '../shared/SectionLead.vue'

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
const ROLE_TILE = hue('purple').solid
const STATES = ['allow', 'deny', 'partial', 'unknown']
const STATE_ICON = {
  allow: 'pi pi-check-circle',
  deny: 'pi pi-times-circle',
  partial: 'pi pi-exclamation-circle',
  unknown: 'pi pi-question-circle',
}
const STATE_TONE = {
  allow: hue('green').text,
  deny: hue('red').text,
  partial: hue('amber').text,
  unknown: 'text-muted-color',
}

const { CEmptyState, CPill } = components
const { t } = useI18n()
const router = useRouter()
const $toast = inject('$toast', null)
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $AutomationAPI = inject('$AutomationAPI')
const apis = { system: $SystemAPI, compose: $ComposeAPI, automation: $AutomationAPI }
const store = useConsoleStore()

const loading = ref(true)
const failed = ref(false)
const tracing = ref(false)
const groups = ref([])
const access = ref({})
const busy = ref({})
const closed = reactive({})
const opsOpen = reactive({})
const recordVerb = ref('view')

const roles = computed(() => store.endUserRolesFor(props.project))
const namespaceID = computed(() => String(props.project?.config?.namespaceID || ''))

const gridStyle = computed(() => ({
  gridTemplateColumns: `minmax(18rem, 1fr) repeat(${roles.value.length}, 8rem)`,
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

const verbOf = row => rowVerb(row, recordVerb.value)

const rowName = row => (row.kind === 'app' ? t(`${BASE}.app.name`) : row.name)

const KIND_LABELS = { recordPage: 'recordPage', taq: 'taq', workflow: 'workflow' }
const kindLabel = row => (KIND_LABELS[row.kind] ? t(`${BASE}.kinds.${row.kind}`) : '')

const rowDesc = row => {
  switch (row.kind) {
    case 'app':
      return t(`${BASE}.app.desc`)
    case 'module':
      return t(`${BASE}.desc.${recordVerb.value}`, { name: row.name })
    default:
      return t(`${BASE}.desc.${row.kind}`, { name: row.name })
  }
}

const opsText = ops =>
  ops.map(o => t(`${BASE}.opOn`, { op: o.op, resource: o.resource })).join(', ')

const opsToggleLabel = row => t(`${BASE}.${opsOpen[row.key] ? 'hideOps' : 'showOps'}`)

// --- cells -----------------------------------------------------------------

const busyKey = (row, r) => `${row.key}|${verbOf(row)}|${r.roleID}`

const cellState = (row, r) => verbState(row.verbs[verbOf(row)], accessIn(access.value, r.roleID))

const cellBusy = (row, r) => !!busy.value[busyKey(row, r)]

const cellActionable = (row, r) =>
  props.editable && !cellBusy(row, r) && cellState(row, r) !== 'unknown'

const cellIcon = (row, r) =>
  cellBusy(row, r) ? 'pi pi-spin pi-spinner' : STATE_ICON[cellState(row, r)]

const cellTone = (row, r) => (cellBusy(row, r) ? 'text-muted-color' : STATE_TONE[cellState(row, r)])

const cellTip = (row, r) => {
  if (cellBusy(row, r)) return t(`${BASE}.cell.busy`)
  const state = cellState(row, r)
  return t(`${BASE}.${props.editable ? 'cell' : 'cellReadOnly'}.${state}`)
}

const cellLabel = (row, r) =>
  t(`${BASE}.cellLabel`, {
    verb: `${t(`${BASE}.verbs.${verbOf(row)}`)} ${rowName(row)}`,
    role: r.name,
    state: t(`${BASE}.cellReadOnly.${cellState(row, r)}`),
  })

// Re-reads one role's access to the resources of one row.
const retrace = async (row, roleID) => {
  const fresh = await tracePermissions(apis, [roleID], traceResources([{ rows: [row] }]))
  access.value = { ...access.value, ...fresh }
}

const toggle = async (row, r) => {
  if (!cellActionable(row, r)) return
  const verb = verbOf(row)
  const key = busyKey(row, r)
  const allow = cellState(row, r) !== 'allow'
  const plan = togglePlan(row, verb, allow, accessIn(access.value, r.roleID))
  busy.value = { ...busy.value, [key]: true }
  try {
    await writePermissions(apis, r.roleID, plan)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.saveFailed`))(err)
  } finally {
    await retrace(row, r.roleID).catch(() => {})
    const { [key]: _, ...rest } = busy.value
    busy.value = rest
  }
}

// --- loading ---------------------------------------------------------------

const entryApplicationID = async () => {
  const { set = [] } = await $SystemAPI.applicationList({ limit: 1000 }).catch(() => ({ set: [] }))
  const app = (set || []).find(a => a?.unify?.url === ENTRY_APP_URL && !a.deletedAt)
  return app ? String(app.applicationID) : ''
}

const traceAll = async () => {
  tracing.value = true
  try {
    access.value = await tracePermissions(
      apis,
      roles.value.map(r => r.roleID),
      traceResources(groups.value),
    )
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
        $ComposeAPI.moduleList(listed),
        $ComposeAPI.pageList(listed),
        $SystemAPI.agentList({ projectID, limit: 1000 }),
        $SystemAPI.chatbotList({ projectID, limit: 1000 }),
        $AutomationAPI.ngAutomationList({ projectID, disabled: 1, limit: 1000 }),
        $AutomationAPI.workflowList({ projectID, disabled: 1, limit: 1000 }),
        entryApplicationID(),
        $SystemAPI.applicationList({ projectID, limit: 1000 }),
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
