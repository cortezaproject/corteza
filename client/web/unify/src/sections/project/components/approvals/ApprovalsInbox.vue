<template>
  <ApprovalPanel
    v-if="openItem"
    :project="project"
    :item="openItem"
    @close="close"
    @changed="load"
  />
  <div v-else class="flex flex-col gap-3 lg:gap-4" data-test-id="approvals-inbox">
    <SectionLead :text="$t(`${INBOX}.lead.${allVersions ? 'all' : 'one'}`)">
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
    >
      <template #actions>
        <ScopeSegment v-model="scope" :options="scopeOptions" test-id="approvals-scope" />
        <DeskScope v-if="inDesk" :project="project" />
      </template>
    </RegisterToolbar>

    <div
      class="flex flex-wrap items-center gap-2 px-3 py-2 rounded-xl border border-surface bg-surface-50 dark:bg-surface-900"
      data-test-id="approvals-roles"
    >
      <span class="text-xs font-semibold uppercase tracking-wider text-muted-color">
        {{ $t(`${INBOX}.yourRoles`) }}
      </span>
      <CTypeChip v-for="role in approverRoles" :key="role" :data-test-id="`approvals-role-${role}`">
        {{ roleName(role) }}
      </CTypeChip>
      <span
        v-if="!approverRoles.length"
        class="text-sm text-muted-color whitespace-normal break-words"
      >
        {{ $t(`${INBOX}.noRoles`) }}
      </span>
    </div>

    <CCardGrid v-if="loading" :min-width="CARD_MIN_WIDTH" :max-columns="2" loading :skeletons="2" />

    <CEmptyState v-else-if="failed" data-test-id="approvals-failed">
      {{ $t(`${INBOX}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!shown.length" data-test-id="approvals-empty">
      <span v-if="items.length" class="flex flex-col items-center gap-1">
        <i v-if="scope === 'wait'" :class="['pi pi-check-circle text-lg', hue('green').text]" />
        <span class="font-semibold text-color">{{ emptyText.title }}</span>
        <span class="whitespace-normal break-words">{{ emptyText.sub }}</span>
      </span>
      <template v-else>{{ $t(`${INBOX}.empty`) }}</template>
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm divide-y divide-surface"
      data-test-id="approvals-table"
    >
      <button
        v-for="r in rows"
        :key="r.key"
        type="button"
        class="w-full flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3 text-left cursor-pointer hover:bg-emphasis"
        :data-test-id="`approval-row-${r.id}`"
        :data-state="r.state"
        @click="open(r.key)"
      >
        <span
          class="w-9 h-9 rounded-lg grid place-items-center shrink-0"
          :class="tile(r.stage?.hue || 'gray')"
        >
          <i :class="r.stage?.icon" />
        </span>
        <span class="flex flex-col gap-1 min-w-0" style="flex: 1 1 16rem">
          <span class="text-sm font-semibold text-color whitespace-normal break-words">
            {{ r.title }}
          </span>
          <span v-if="r.waitsOnMe" class="flex">
            <CPill
              tone="orange"
              icon="pi pi-exclamation-circle"
              :data-test-id="`approval-decision-${r.id}`"
            >
              {{ $t(`${INBOX}.decisionNeeded`) }}
            </CPill>
          </span>
          <span class="text-xs text-muted-color whitespace-normal break-words">{{ r.sub }}</span>
        </span>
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

    <CCardGrid v-else :min-width="CARD_MIN_WIDTH" :max-columns="2">
      <CCard
        v-for="r in rows"
        :key="r.key"
        :title="r.title"
        :subtitle="r.sub"
        :icon="r.stage?.icon"
        :hue="r.stage?.hue || 'gray'"
        tile="soft"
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
        <template v-if="r.waitsOnMe" #chips>
          <CPill
            tone="orange"
            icon="pi pi-exclamation-circle"
            :data-test-id="`approval-decision-${r.id}`"
          >
            {{ $t(`${INBOX}.decisionNeeded`) }}
          </CPill>
        </template>
        <template #meta>
          <span>{{ r.when }}</span>
        </template>
      </CCard>
    </CCardGrid>
  </div>
</template>

<script setup>
import { components, hue, tile } from '@planetcrust/human-vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useApprovalLines } from '../../composables/useApprovalLines'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useRoleText } from '../../composables/useRoleText'
import { versionFilter } from '../../config/desk'
import {
  approverRolesOf,
  inScope,
  passes,
  rolesHeldBy,
  SCOPES,
  scopeCounts,
  sentBy,
  waitsOn,
  WINDOWS,
} from '../../config/approvals'
import { CARD_MIN_WIDTH } from '../../config/projects'
import { textMatches } from '../../config/registerFilters'
import { stageByKey } from '../../config/stages'
import { useConsoleStore } from '../../stores/console'
import { formatDate } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import ScopeSegment from '../ScopeSegment.vue'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import ApprovalPanel from './ApprovalPanel.vue'
import DeskScope from '../desk/DeskScope.vue'

// Manage › Approvals: the gate requests this person may see — those they
// raised and those addressed to a role they hold — scoped to what waits on
// them, and opened to sign or send back. In the desk it lists the requests of
// the desk's version filter; under Operations, every version's.
const props = defineProps({
  project: { type: Object, required: true },
  view: { type: String, default: 'cards' },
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

const { CCard, CCardGrid, CEmptyState, CPill, CTypeChip } = components
const { t, locale } = useI18n()
const route = useRoute()
const store = useConsoleStore()
const { roleName, stageName } = useRoleText()
const { openId, open, close } = useOpenPanel()

const inDesk = computed(() => route.params.stage !== 'operations')
const deskVersion = computed(() =>
  inDesk.value ? versionFilter(store.deskVersion(props.project)) : '',
)
const allVersions = computed(() => !deskVersion.value)

const loading = ref(true)
const failed = ref(false)

const items = computed(() =>
  (store.approvalsFor(props.project, true) || []).filter(
    r => !deskVersion.value || String(r.versionID) === deskVersion.value,
  ),
)
const roles = computed(() => store.rolesFor(props.project))
const me = computed(() => rolesHeldBy(roles.value, store.currentUserID))
const approverRoles = computed(() => approverRolesOf(roles.value, store.currentUserID))

const load = async () => {
  failed.value = false
  try {
    await Promise.all([store.loadApprovals(props.project, true), store.loadRoles(props.project)])
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)

const rowKey = r => `${r.versionID}-${r.id}`

const openItem = computed(() => items.value.find(r => rowKey(r) === openId.value) || null)

const counts = computed(() => scopeCounts(items.value, store.currentUserID, me.value))

// Opening on what waits on this person, when anything does, once loaded.
const scope = ref('all')
let scopePicked = false
watch(
  () => [loading.value, counts.value.wait],
  ([busy, waiting]) => {
    if (busy || scopePicked) return
    scopePicked = true
    if (waiting) scope.value = 'wait'
  },
  { immediate: true },
)

const scopeOptions = computed(() =>
  SCOPES.map(key => ({
    key,
    label: t(`${INBOX}.scopes.${key}`),
    count: counts.value[key],
  })),
)

const query = ref('')
const filter = ref({ gate: '', version: '', status: '', window: '', from: '', to: '' })

const uniq = list => list.filter((v, i) => list.indexOf(v) === i)

const filterSpecs = computed(() =>
  [
    {
      key: 'gate',
      label: t(`${INBOX}.columns.gate`),
      all: t(`${INBOX}.any.gate`),
      options: uniq(items.value.map(r => r.gate)).map(value => ({
        value,
        label: stageName(value),
      })),
    },
    !inDesk.value && {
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
  items.value.filter(r => inScope(r, scope.value, store.currentUserID, me.value)),
)

const shown = computed(() =>
  scoped.value.filter(
    r =>
      passes(r, filter.value) &&
      textMatches(query.value, r.note, stageName(r.gate), userName(r.requestedBy)),
  ),
)

const userName = id => store.userById(id)?.name || String(id)
const when = iso => formatDate(iso, locale.value)
const gateTitle = key => stageName(key)

const firstLine = note =>
  String(note || '')
    .split('\n')
    .find(Boolean) || ''

const holders = role => roles.value.find(r => r.role === role)?.userIDs || []
const { linesOf } = useApprovalLines(holders)

// A request as a row: its note's first line, else the gate's name; the gate
// (when the title is the note), version and sender; where each named role
// stands, and whether it waits on this person.
const rows = computed(() =>
  shown.value.map(r => ({
    key: rowKey(r),
    id: r.id,
    state: r.state,
    stage: stageByKey(r.gate),
    title: firstLine(r.note) || t(`${BASE}.line.title`, { gate: gateTitle(r.gate) }),
    sub: t(`${INBOX}.sub.${firstLine(r.note) ? 'gate' : 'plain'}`, {
      gate: t(`${BASE}.line.title`, { gate: gateTitle(r.gate) }),
      version: versionLabel(r),
      name: sentBy(r, store.currentUserID) ? t(`${INBOX}.you`) : userName(r.requestedBy),
    }),
    waitsOnMe: waitsOn(r, store.currentUserID, me.value),
    lines: linesOf(r),
    status: stateText(r),
    when: when(r.requestedAt),
  })),
)

const emptyText = computed(() => {
  const key = scope.value === 'wait' ? 'wait' : 'other'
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
