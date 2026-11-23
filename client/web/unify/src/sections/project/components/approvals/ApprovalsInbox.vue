<template>
  <ApprovalPanel
    v-if="openItem"
    :project="project || { projectID: openItem.versionID }"
    :item="openItem"
    @close="close"
    @changed="load"
  />
  <div v-else class="flex flex-col gap-3 lg:gap-4" data-test-id="approvals-inbox">
    <SectionLead :text="$t(`${INBOX}.lead.${!project ? 'every' : allVersions ? 'all' : 'one'}`)">
      <span v-if="items" class="text-xs text-muted-color whitespace-nowrap">
        {{ $t(`${INBOX}.count`, { count: items.length }, items.length) }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-model:query="query"
      v-model:filter="filter"
      :filters="filterSpecs"
      :search-placeholder="$t(`${INBOX}.search`)"
      test-id="approvals"
    />

    <div
      v-if="project"
      class="flex flex-wrap items-center gap-2 px-3 py-2 rounded-xl border border-surface bg-surface-50 dark:bg-surface-900"
      data-test-id="approvals-roles"
    >
      <span class="text-xs font-semibold uppercase tracking-wider text-muted-color">
        {{ $t(`${INBOX}.yourRoles`) }}
      </span>
      <CTypeChip v-for="role in approverRoles" :key="role" :data-test-id="`approvals-role-${role}`">
        {{ roleName(role) }}
      </CTypeChip>
      <span v-if="!approverRoles.length" class="text-description">
        {{ $t(`${INBOX}.noRoles`) }}
      </span>
    </div>

    <CCardGrid v-if="pending" :min-width="CARD_MIN_WIDTH" :max-columns="2" loading :skeletons="2" />

    <CEmptyState v-else-if="failed" data-test-id="approvals-failed">
      {{ $t(`${INBOX}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!shown.length" data-test-id="approvals-empty">
      <span v-if="items.length" class="flex flex-col items-center gap-1">
        <i
          v-if="filter.scope === 'wait'"
          :class="['pi pi-check-circle text-lg', hue('green').text]"
        />
        <span class="font-semibold text-color">{{ emptyText.title }}</span>
        <span class="whitespace-normal break-words">{{ emptyText.sub }}</span>
      </span>
      <template v-else>{{ $t(`${INBOX}.empty`) }}</template>
    </CEmptyState>

    <CPanel flush v-else-if="view === 'list'" data-test-id="approvals-table">
      <div class="divide-y divide-surface">
        <button
          v-for="r in rows"
          :key="r.key"
          type="button"
          class="group w-full flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3 text-start cursor-pointer hover:bg-emphasis"
          :data-test-id="`approval-row-${r.id}`"
          :data-state="r.state"
          @click="open(r.key)"
        >
          <CEntityLabel
            lift
            size="sm"
            :icon="r.stage?.icon"
            :hue="r.stage?.hue || 'gray'"
            style="flex: 1 1 16rem"
          >
            <template #title>
              {{ r.title }}
              <span v-if="r.waitsOnMe || r.emergency" class="flex flex-wrap gap-1.5 mt-1">
                <CPill
                  v-if="r.waitsOnMe"
                  tone="orange"
                  icon="pi pi-exclamation-circle"
                  :data-test-id="`approval-decision-${r.id}`"
                >
                  {{ $t(`${INBOX}.decisionNeeded`) }}
                </CPill>
                <CTypeChip
                  v-if="r.emergency"
                  hue="red"
                  filled
                  icon="pi pi-bolt"
                  :data-test-id="`approval-emergency-${r.id}`"
                >
                  {{ $t(`${INBOX}.emergency`) }}
                </CTypeChip>
              </span>
            </template>
            <template #subtitle>
              <span class="whitespace-normal break-words">
                {{ r.sub }}
                <template v-if="r.clock">
                  ·
                  <span
                    class="font-semibold"
                    :class="SLA_TEXT[r.clock.state]"
                    :data-test-id="`approval-clock-${r.id}`"
                    :data-state="r.clock.state"
                  >
                    {{ r.clock.text }}
                  </span>
                </template>
              </span>
            </template>
          </CEntityLabel>
          <span class="flex flex-col gap-1 min-w-0" style="flex: 2 1 18rem">
            <span
              v-for="l in r.lines"
              :key="l.role"
              class="flex flex-wrap items-baseline gap-x-2 min-w-0"
              :data-test-id="`approval-row-${r.id}-role-${l.role}`"
            >
              <span class="w-2 h-2 rounded-full shrink-0" :class="l.dot" />
              <span class="text-xs font-bold uppercase tracking-wider text-muted-color shrink-0">
                {{ roleName(l.role) }}
              </span>
              <span class="text-xs font-semibold whitespace-normal break-words" :class="l.tone">
                {{ l.text }}
              </span>
            </span>
          </span>
          <span class="flex flex-col items-end gap-1 shrink-0">
            <StatusPill :tone="TONE[r.state]" :icon="ICON[r.state]">{{ r.status }}</StatusPill>
            <span class="text-xs text-muted-color whitespace-nowrap">{{ r.when }}</span>
          </span>
          <i class="pi pi-chevron-right text-xs text-muted-color shrink-0" />
        </button>
      </div>
    </CPanel>

    <CCardGrid v-else :min-width="CARD_MIN_WIDTH" :max-columns="2">
      <CCard
        v-for="r in rows"
        :key="r.key"
        :title="r.title"
        :subtitle="r.clock ? `${r.sub} · ${r.clock.text}` : r.sub"
        :icon="r.stage?.icon"
        :hue="r.stage?.hue || 'gray'"
        clickable
        :data-test-id="`approval-card-${r.id}`"
        :data-state="r.state"
        @click="open(r.key)"
      >
        <template #aside>
          <StatusPill :tone="TONE[r.state]" :icon="ICON[r.state]">{{ r.status }}</StatusPill>
        </template>
        <div class="flex flex-col gap-1">
          <span
            v-for="l in r.lines"
            :key="l.role"
            class="flex flex-wrap items-baseline gap-x-2 min-w-0"
            :data-test-id="`approval-card-${r.id}-role-${l.role}`"
          >
            <span class="w-2 h-2 rounded-full shrink-0" :class="l.dot" />
            <span class="text-xs font-bold uppercase tracking-wider text-muted-color shrink-0">
              {{ roleName(l.role) }}
            </span>
            <span class="text-xs font-semibold whitespace-normal break-words" :class="l.tone">
              {{ l.text }}
            </span>
          </span>
        </div>
        <template v-if="r.waitsOnMe || r.emergency" #chips>
          <CPill
            v-if="r.waitsOnMe"
            tone="orange"
            icon="pi pi-exclamation-circle"
            :data-test-id="`approval-decision-${r.id}`"
          >
            {{ $t(`${INBOX}.decisionNeeded`) }}
          </CPill>
          <CTypeChip
            v-if="r.emergency"
            hue="red"
            filled
            icon="pi pi-bolt"
            :data-test-id="`approval-emergency-${r.id}`"
          >
            {{ $t(`${INBOX}.emergency`) }}
          </CTypeChip>
        </template>
        <template #meta>
          <span>{{ r.when }}</span>
        </template>
      </CCard>
    </CCardGrid>
  </div>
</template>

<script setup>
import { markdownLine } from '@planetcrust/human-js'
import { components, hue, useHeldLoading } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useApprovalLines } from '../../composables/useApprovalLines'
import { useChangeTypes } from '../../composables/useChangeTypes'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useRoleText } from '../../composables/useRoleText'
import {
  approverRolesOf,
  changeTypeOf,
  decisionClock,
  inScope,
  passes,
  rolesHeldBy,
  SCOPES,
  sentBy,
  waitsOn,
  WINDOWS,
} from '../../config/approvals'
import { stageOfGate } from '../../config/gates'
import { CARD_MIN_WIDTH, projectName } from '../../config/projects'
import { textMatches } from '../../config/registerFilters'
import { SLA_TEXT } from '../../config/sla'
import { stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import { useDeskSettingsLoad } from '../../composables/useDeskSettingsLoad'
import { formatDate } from '../../utils/time'
import { useMinuteNow } from '../requests/useSla'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import ApprovalPanel from './ApprovalPanel.vue'

// Manage › Approvals: the gate requests this person may see — those they
// raised and those addressed to a role they hold — scoped to what waits on
// them, and opened to sign or send back. In the desk it lists the requests of
// the version the console shows; under Operations, every version's; in the
// Service Desk with no project, those of every project.
const props = defineProps({
  // The version read through; none for every project's requests.
  project: { type: Object, default: null },
  view: { type: String, default: 'cards' },
  // Every version's gate requests, as the Service Desk shows them.
  allVersions: { type: Boolean, default: false },
  // With allVersions, only this version's ('' for every one).
  version: { type: String, default: '' },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.gates'
const INBOX = 'project.console.approvals'

const TONE = {
  open: 'governance',
  signed: 'live',
  'sent-back': 'blocked',
  lapsed: 'blocked',
  closed: 'neutral',
}
const ICON = {
  open: 'pi pi-clock',
  signed: 'pi pi-check-circle',
  'sent-back': 'pi pi-reply',
  lapsed: 'pi pi-history',
  closed: 'pi pi-minus-circle',
}

const { CCard, CCardGrid, CEmptyState, CEntityLabel, CPanel, CPill, CTypeChip } = components
const { t, locale } = useI18n()
const store = useConsoleStore()
const loadDesk = useDeskSettingsLoad()
const { roleName, gateName } = useRoleText()
const { openId, open, close } = useOpenPanel()

const deskVersion = computed(() =>
  props.allVersions || !props.project ? props.version : String(props.project.projectID),
)

const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)

const items = computed(() =>
  ((props.project ? store.approvalsFor(props.project, true) : store.deskApprovals) || []).filter(
    r => !deskVersion.value || String(r.versionID) === deskVersion.value,
  ),
)
// The roles of the project a request is on, and those this person holds there.
const rolesOf = r => store.rolesFor(props.project || { projectID: r.projectID })
const meOf = r => rolesHeldBy(rolesOf(r), store.currentUserID)
const approverRoles = computed(() =>
  approverRolesOf(store.rolesFor(props.project), store.currentUserID),
)

const loadEvery = async () => {
  const set = await store.loadDeskApprovals()
  const roots = uniq(set.map(r => String(r.projectID)))
  await Promise.all(roots.map(projectID => store.loadRoles({ projectID })))
}

const load = async () => {
  failed.value = false
  try {
    await (props.project
      ? Promise.all([store.loadApprovals(props.project, true), store.loadRoles(props.project)])
      : loadEvery())
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  loadDesk()
})

const rowKey = r => `${r.versionID}-${r.id}`

const openItem = computed(() => items.value.find(r => rowKey(r) === openId.value) || null)

const counts = computed(() =>
  Object.fromEntries(
    SCOPES.map(s => [
      s,
      items.value.filter(r => inScope(r, s, store.currentUserID, meOf(r))).length,
    ]),
  ),
)

// The search, and the filters: the scope switch first, then the popover's.
const query = ref('')
const filter = ref({
  scope: 'all',
  gate: '',
  version: '',
  status: '',
  window: '',
  from: '',
  to: '',
})

// Opening on what waits on this person, when anything does, once loaded.
let scopePicked = false
watch(
  () => [loading.value, counts.value.wait],
  ([busy, waiting]) => {
    if (busy || scopePicked) return
    scopePicked = true
    if (waiting) filter.value = { ...filter.value, scope: 'wait' }
  },
  { immediate: true },
)

const scopeOptions = computed(() =>
  SCOPES.map(key => ({
    value: key,
    label: t(`${INBOX}.scopes.${key}`),
    count: counts.value[key],
  })),
)

const uniq = list => list.filter((v, i) => list.indexOf(v) === i)

// The Service Desk picks the version in its own top bar.
const deskPicksVersion = inject('deskPicksVersion', false)

const filterSpecs = computed(() =>
  [
    { key: 'scope', quick: true, options: scopeOptions.value },
    {
      key: 'gate',
      label: t(`${INBOX}.columns.gate`),
      all: t(`${INBOX}.any.gate`),
      options: uniq(items.value.map(r => r.gate)).map(value => ({
        value,
        label: gateName(value),
      })),
    },
    props.allVersions &&
      props.project &&
      !deskPicksVersion && {
        key: 'version',
        label: t(`${INBOX}.columns.version`),
        all: t(`${INBOX}.any.version`),
        options: uniq(items.value.map(r => String(r.versionID))).map(value => ({
          value,
          label: versionLabel(items.value.find(r => String(r.versionID) === value)),
        })),
      },
    {
      key: 'status',
      label: t(`${INBOX}.columns.status`),
      all: t(`${INBOX}.any.status`),
      options: uniq(items.value.map(r => r.state)).map(value => ({
        value,
        label: t(`${INBOX}.states.${value}`),
      })),
    },
    {
      key: 'window',
      label: t(`${INBOX}.columns.at`),
      all: t(`${INBOX}.any.window`),
      options: Object.keys(WINDOWS).map(value => ({
        value,
        label: t(`${INBOX}.windows.${value}`),
      })),
    },
    ...['from', 'to'].map(key => ({
      key,
      label: t(`${INBOX}.sent.${key}`),
      all: t(`${INBOX}.sent.any`),
      date: true,
      format: when,
    })),
  ].filter(Boolean),
)

const scoped = computed(() =>
  items.value.filter(r => inScope(r, filter.value.scope, store.currentUserID, meOf(r))),
)

const shown = computed(() =>
  scoped.value.filter(
    r =>
      passes(r, filter.value) &&
      textMatches(query.value, r.note, gateName(r.gate), userName(r.requestedBy)),
  ),
)

const userName = id => store.userById(id)?.name || t(`${INBOX}.anotherMember`)
const when = iso => formatDate(iso, locale.value)
const gateTitle = key => gateName(key)

const holders = (role, item) => rolesOf(item).find(r => r.role === role)?.userIDs || []
const { linesOf } = useApprovalLines(holders)

// A request as a row: its note's first line, else the gate's name; the gate
// (when the title is the note), version and sender; where each named role
// stands, and whether it waits on this person.
const rows = computed(() =>
  shown.value.map(r => ({
    key: rowKey(r),
    id: r.id,
    state: r.state,
    stage: stageByKey(stageOfGate(r.gate)),
    title: markdownLine(r.note) || t(`${BASE}.line.title`, { gate: gateTitle(r.gate) }),
    sub: subOf(r),
    waitsOnMe: waitsOn(r, store.currentUserID, meOf(r)),
    lines: linesOf(r),
    status: stateText(r),
    when: when(r.requestedAt),
    emergency: changeTypeOf(r) === 'emergency',
    clock: clockOf(r),
  })),
)

// Where the request's decision stands against its target, in words.
const minuteNow = useMinuteNow()
const { clockText } = useChangeTypes()
const clockOf = r => {
  const c = decisionClock(r, minuteNow.value, store.deskWarn)
  return c && { state: c.state, text: clockText(c) }
}

// Every project's chain name, by its root.
const chainNames = computed(() =>
  Object.fromEntries(store.heads.map(p => [store.rootOf(p), projectName(p, t)])),
)

const subOf = r => {
  const sub = t(`${INBOX}.sub.${markdownLine(r.note) ? 'gate' : 'plain'}`, {
    gate: t(`${BASE}.line.title`, { gate: gateTitle(r.gate) }),
    version: versionLabel(r),
    name: sentBy(r, store.currentUserID) ? t(`${INBOX}.you`) : userName(r.requestedBy),
  })
  if (props.project) return sub
  return t(`${INBOX}.sub.inProject`, {
    project: chainNames.value[String(r.projectID)] || String(r.projectID),
    sub,
  })
}

const emptyText = computed(() => {
  const key = filter.value.scope === 'wait' ? 'wait' : 'other'
  return { title: t(`${INBOX}.none.${key}.title`), sub: t(`${INBOX}.none.${key}.sub`) }
})

const versionLabel = r =>
  r
    ? t(
        `${INBOX}.version.${r.versionStatus === 'draft' ? 'draft' : r.versionStatus === 'active' ? 'live' : 'archive'}`,
        { n: (Number(r.revision) || 0) + 1 },
      )
    : ''

const stateText = r =>
  r.state === 'open'
    ? t(`${BASE}.requests.progress`, { n: (r.signatures || []).length, of: r.needed })
    : t(`${BASE}.requests.status.${r.state}`)
</script>
