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
      {{ items.length ? $t(`${INBOX}.noMatch`) : $t(`${INBOX}.empty`) }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
    >
      <DataTable
        :pt="LIST_PT"
        :value="shown"
        :data-key="rowKey"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="approvals-table"
        @row-click="open(rowKey($event.data))"
      >
        <Column :header="$t(`${INBOX}.columns.gate`)" style="min-width: 10rem">
          <template #body="{ data: r }">
            <span class="flex items-center gap-2 text-sm font-semibold text-color">
              <i :class="stageByKey(r.gate)?.icon" class="text-muted-color" />
              {{ gateTitle(r.gate) }}
            </span>
          </template>
        </Column>
        <Column :header="$t(`${INBOX}.columns.note`)">
          <template #body="{ data: r }">
            <span class="text-sm text-color whitespace-normal break-words">
              {{ firstLine(r.note) }}
            </span>
          </template>
        </Column>
        <Column v-if="allVersions" :header="$t(`${INBOX}.columns.version`)">
          <template #body="{ data: r }">
            <span class="text-sm text-color whitespace-nowrap">{{ versionLabel(r) }}</span>
          </template>
        </Column>
        <Column :header="$t(`${INBOX}.columns.by`)">
          <template #body="{ data: r }">
            <span class="text-sm text-color">{{ userName(r.requestedBy) }}</span>
            <span class="block text-xs text-muted-color">{{ when(r.requestedAt) }}</span>
          </template>
        </Column>
        <Column :header="$t(`${INBOX}.columns.status`)">
          <template #body="{ data: r }">
            <StatusPill :tone="TONE[r.state]" :icon="ICON[r.state]">{{ stateText(r) }}</StatusPill>
          </template>
        </Column>
      </DataTable>
    </div>

    <CCardGrid v-else :min-width="CARD_MIN_WIDTH" :max-columns="2">
      <CCard
        v-for="r in shown"
        :key="rowKey(r)"
        :title="$t(`${BASE}.line.title`, { gate: gateTitle(r.gate) })"
        :subtitle="
          $t(`${BASE}.requests.by`, { name: userName(r.requestedBy), when: when(r.requestedAt) })
        "
        :icon="stageByKey(r.gate)?.icon"
        :hue="stageByKey(r.gate)?.hue || 'gray'"
        tile="soft"
        clickable
        :data-test-id="`approval-card-${r.id}`"
        :data-state="r.state"
        @click="open(rowKey(r))"
      >
        <template #aside>
          <StatusPill :tone="TONE[r.state]" :icon="ICON[r.state]">{{ stateText(r) }}</StatusPill>
        </template>
        <MarkdownText v-if="r.note" class="text-sm text-color" :source="r.note" />
        <template #chips>
          <CTypeChip
            v-for="role in r.signatories"
            :key="role"
            :icon="signedRole(r, role) ? 'pi pi-check' : r.state === 'open' ? 'pi pi-clock' : ''"
          >
            {{ roleName(role) }}
          </CTypeChip>
        </template>
        <template #meta>
          <span>{{ waitsOnMe(r) ? $t(`${INBOX}.waitsOnYou`) : versionLabel(r) }}</span>
        </template>
      </CCard>
    </CCardGrid>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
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
  waitsOn,
  WINDOWS,
} from '../../config/approvals'
import { CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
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
import MarkdownText from '@/components/MarkdownText.vue'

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

const { CCard, CCardGrid, CEmptyState, CTypeChip } = components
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
const filter = ref({ gate: '', version: '', status: '', window: '' })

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

const signedRole = (r, role) => (r.signatures || []).some(s => s.role === role)

const waitsOnMe = r => waitsOn(r, store.currentUserID, me.value)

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
