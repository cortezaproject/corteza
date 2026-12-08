<template>
  <div
    v-if="!openId"
    class="flex flex-col gap-3 lg:gap-4"
    :class="isBoard ? 'h-full' : ''"
    data-test-id="requests-register"
  >
    <CNotice v-if="bench" tone="attention" data-test-id="requests-test-bench">
      <span class="font-semibold">{{ $t(`${T}.testBenchTitle`) }}:</span>
      {{ $t(`${T}.testBenchLine`) }}
      <template #action>
        <Button
          :label="$t(`${T}.testBenchMore`)"
          size="small"
          text
          data-test-id="requests-test-bench-more"
          @click="benchHelp.toggle($event)"
        />
        <Popover ref="benchHelp">
          <p
            class="m-0 w-72 text-sm whitespace-normal break-words"
            data-test-id="requests-test-bench-help"
          >
            {{ $t(`${T}.testBench`) }}
          </p>
        </Popover>
      </template>
    </CNotice>
    <SectionLead :text="lead">
      <span
        v-if="!benchClosed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="requests-counts"
      >
        {{ $t(`${T}.count`, { count: listed.length }, listed.length) }}
      </span>
    </SectionLead>
    <RegisterToolbar
      v-if="!benchClosed"
      v-model:query="query"
      v-model:filter="filter"
      :filters="filterSpecs"
      :search-placeholder="$t(`${T}.search`)"
      test-id="requests"
    >
      <template #actions>
        <Button
          v-if="mayRaise && !isWorkView && !isBoard"
          :label="$t(`${T}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="requests-new"
          @click="open('new')"
        />
        <template v-else-if="raiseItems.length">
          <Button
            size="small"
            aria-haspopup="true"
            aria-controls="requests-new-menu"
            data-test-id="requests-new"
            @click="newMenu.toggle($event)"
          >
            <i class="pi pi-plus" />
            <span>{{ $t(`${T}.new`) }}</span>
            <i class="pi pi-chevron-down text-xs" />
          </Button>
          <Menu id="requests-new-menu" ref="newMenu" :model="raiseItems" popup>
            <template #item="{ item, props: itemProps }">
              <a
                v-bind="itemProps.action"
                class="flex items-center gap-2"
                :data-test-id="`requests-new-${item.type}`"
              >
                <i :class="item.icon" />
                <span>{{ item.label }}</span>
              </a>
            </template>
          </Menu>
        </template>
        <span v-if="isBoard" class="flex items-center gap-2" data-test-id="board-group">
          <span class="text-sm text-muted-color">{{ $t(`${D}.board.groupBy`) }}</span>
          <CSegmented
            v-model="boardGroup"
            :options="groupOptions"
            option-value="key"
            test-id="board-group"
          />
        </span>
      </template>
    </RegisterToolbar>
    <CEmptyState v-if="benchClosed" data-test-id="requests-in-desk">
      {{ $t(`${T}.liveInDesk`, { kinds: liveKinds }) }}
      <template #detail>{{ $t(`${T}.liveInDeskDetail`) }}</template>
      <template #action>
        <Button
          as="router-link"
          :to="deskRoute"
          :label="$t(`${T}.openDeskAt`, { place: deskPlace })"
          icon="pi pi-inbox"
          size="small"
          target="_blank"
          rel="noopener"
          class="c-new-tab"
          data-test-id="requests-open-desk"
        />
      </template>
    </CEmptyState>
    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else-if="pending"
      loading
    />
    <CEmptyState v-else-if="failed" data-test-id="requests-failed">
      {{ $t('project.console.panel.loadFailed') }}
    </CEmptyState>
    <DeskBoard
      v-else-if="isBoard"
      class="flex-1 min-h-0"
      :requests="shown"
      :warn="store.deskWarn"
      :group="boardGroup"
      :people="boardPeople"
      :name-of="memberName"
      :hidden-of="id => isHidden(id, memberOf)"
      :kind-of="kindOf"
      :project-of="boardProject"
      :options-for="moveOptions"
      :moving="moving"
      @open="open"
      @move="move"
      @change="change"
    />
    <CEmptyState v-else-if="!shown.length" data-test-id="requests-empty">
      {{ emptyText }}
    </CEmptyState>
    <CPanel flush v-else-if="view === 'list'">
      <div
        v-if="selected.length"
        class="flex flex-wrap items-center gap-2 px-3 py-2 bg-highlight border-b border-surface"
        data-test-id="requests-bulk"
      >
        <span class="text-sm font-medium" data-test-id="requests-bulk-count">
          {{ $t(`${D}.bulk.selected`, { count: selected.length }, selected.length) }}
        </span>
        <span class="flex-1" />
        <Button
          v-if="isTriageView && selectedAdvised"
          :label="$t(`${D}.bulk.acceptAdvice`)"
          icon="pi pi-sparkles"
          size="small"
          :loading="confirming === 'accept'"
          :disabled="!!confirming"
          data-test-id="requests-bulk-accept"
          @click="confirmTriage(true)"
        />
        <Button
          v-if="isTriageView"
          :label="$t(`${D}.bulk.confirmTriage`)"
          icon="pi pi-check"
          size="small"
          :severity="selectedAdvised ? 'secondary' : undefined"
          :outlined="selectedAdvised"
          :loading="confirming === 'filed'"
          :disabled="!!confirming"
          data-test-id="requests-bulk-triage"
          @click="confirmTriage(false)"
        />
        <Button
          :label="$t(`${D}.bulk.assignToMe`)"
          icon="pi pi-user"
          size="small"
          :loading="assigning"
          data-test-id="requests-bulk-assign"
          @click="assignToMe"
        />
        <Button
          :label="$t(`${D}.bulk.clear`)"
          severity="secondary"
          text
          size="small"
          data-test-id="requests-bulk-clear"
          @click="selected = []"
        />
      </div>
      <DataTable
        :pt="LIST_PT"
        :value="paged"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="requests-table"
        @row-click="open($event.data.id)"
      >
        <Column v-if="mayBulk" header-style="width: 3rem">
          <template #header>
            <Checkbox
              :model-value="allSelected"
              :indeterminate="!allSelected && selected.length > 0"
              :disabled="!selectable.length"
              binary
              :aria-label="$t(`${D}.bulk.selectAll`)"
              data-test-id="requests-select-all"
              @update:model-value="selectAll"
            />
          </template>
          <template #body="{ data: r }">
            <span class="inline-flex" @click.stop>
              <Checkbox
                v-model="selected"
                :value="r.id"
                :disabled="!isSelectable(r)"
                :aria-label="$t(`${D}.bulk.select`, { ref: r.ref })"
                :data-test-id="`requests-select-${r.id}`"
              />
            </span>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.ticket`)">
          <template #body="{ data: r }">
            <div class="flex flex-col gap-1 min-w-0" :data-test-id="`requests-row-${r.id}`">
              <span class="text-body">
                <span class="font-mono text-xs text-muted-color me-2">{{ r.ref }}</span>
                <span class="font-semibold">{{ r.title }}</span>
              </span>
              <span class="text-caption" :data-test-id="`requests-origin-${r.id}`">
                {{ rowLine(r) }}
              </span>
              <span
                v-if="suggests(r)"
                class="text-caption flex items-center gap-1"
                :class="TRIAGE.text"
                :data-test-id="`requests-suggests-${r.id}`"
              >
                <i class="pi pi-sparkles" aria-hidden="true" />
                {{ suggests(r) }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.priority`)" style="min-width: 8rem">
          <template #body="{ data: r }">
            <CPill :tone="PRIORITY_TONE[r.priority]">
              {{ priorityLabel(r.priority) }}
            </CPill>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.status`)">
          <template #body="{ data: r }">
            <span class="flex flex-wrap gap-1">
              <CPill :tone="STATUS_TONE[r.status]">{{ statusLabel(r.status) }}</CPill>
              <CPill
                v-if="awaitsTriage(r)"
                tone="purple"
                :data-test-id="`requests-untriaged-${r.id}`"
              >
                {{ $t(`${D}.awaitingTriage`) }}
              </CPill>
            </span>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.sla`)">
          <template #body="{ data: r }">
            <RequestSlaClock
              :request="r"
              :now="now"
              :warn="store.deskWarn"
              bar
              :test-id="`requests-sla-${r.id}`"
            />
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.assignee`)">
          <template #body="{ data: r }">
            <span
              class="inline-flex"
              :aria-label="r.assigneeID ? memberName(r.assigneeID) : $t(`${T}.unassigned`)"
              :data-test-id="`requests-assignee-${r.id}`"
            >
              <CUserAvatar
                v-if="r.assigneeID"
                :userID="r.assigneeID"
                :name="memberName(r.assigneeID)"
                :hidden="isHidden(r.assigneeID, memberOf)"
              />
              <span
                v-else
                v-tooltip.top="$t(`${T}.unassigned`)"
                class="w-8 h-8 rounded-full border border-dashed border-surface grid place-items-center text-xs text-muted-color"
              >
                —
              </span>
            </span>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.opened`)">
          <template #body="{ data: r }">
            <span class="text-xs text-muted-color whitespace-nowrap">
              {{ relativeTime(r.createdAt, locale) }}
            </span>
          </template>
        </Column>
      </DataTable>
    </CPanel>
    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="requests-grid"
    >
      <CCard
        v-for="r in paged"
        :key="r.id"
        :title="r.title"
        :subtitle="`${r.ref} · ${kindLabel(r.type)}`"
        :icon="categoryOf(r).icon"
        :hue="categoryOf(r).hue"
        clickable
        :data-test-id="`requests-card-${r.id}`"
        @click="open(r.id)"
      >
        <template #aside>
          <CPill :tone="STATUS_TONE[r.status]" :data-test-id="`requests-status-${r.id}`">
            {{ statusLabel(r.status) }}
          </CPill>
        </template>
        <span class="flex flex-col gap-1">
          <span class="whitespace-normal break-words">{{ originLine(r) }}</span>
          <span
            v-if="suggests(r)"
            class="flex items-center gap-1 whitespace-normal break-words"
            :class="TRIAGE.text"
            :data-test-id="`requests-card-suggests-${r.id}`"
          >
            <i class="pi pi-sparkles" aria-hidden="true" />
            {{ suggests(r) }}
          </span>
        </span>
        <template #chips>
          <CPill :tone="PRIORITY_TONE[r.priority]" :data-test-id="`requests-priority-${r.id}`">
            {{ priorityLabel(r.priority) }}
          </CPill>
          <CPill
            v-if="awaitsTriage(r)"
            tone="purple"
            :data-test-id="`requests-card-untriaged-${r.id}`"
          >
            {{ $t(`${D}.awaitingTriage`) }}
          </CPill>
        </template>
        <template #meta>{{ whoLine(r) }} · {{ openedLine(r) }}</template>
        <template #footer-end>
          <RequestSlaClock
            :request="r"
            :now="now"
            :warn="store.deskWarn"
            plain
            class="shrink-0 max-w-[50%] text-end"
            :test-id="`requests-card-sla-${r.id}`"
          />
        </template>
      </CCard>
    </CCardGrid>
    <RegisterPager v-if="!isBoard && !failed" :pages="pages" test-id="requests" />
  </div>
  <RequestPanel
    v-else-if="panelProject && !reading"
    :project="panelProject"
    :type="openRequest?.type || raiseType"
    :priority="priority"
    :queue="queue"
    :request="openRequest"
    :loaded="loaded"
    :may-raise="mayRaise"
    :members="panelMembers"
    :kind-label="kindLabel(openRequest?.type || raiseType)"
    :version-line="versionLine"
    @saved="onSaved"
    @back="close"
  />
</template>
<script setup>
import {
  components,
  hue,
  resourceKind,
  useClientPages,
  useHeldLoading,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import {
  deskQuery,
  deskTabs,
  filterQuery,
  inTab,
  personQuery,
  TEAM_VIEWS,
  viewQuery,
} from '../../config/desk'
import {
  CARD_COLUMNS,
  CARD_MIN_WIDTH,
  LIST_PT,
  projectColor,
  projectIcon,
} from '../../config/projects'
import {
  adviceUsable,
  byNewest,
  OPEN_STATUSES,
  PRIORITY_TONE,
  requestFromApi,
  requestMatches,
  requestPayload,
  isOpen,
  SECTION_TYPES,
  STATUS_TONE,
  typeSection,
} from '../../config/requests'
import { activeClock, bySla, isHot } from '../../config/sla'
import { isHidden, listedName, namedLine } from '../../config/people'
import { userCan } from '../../config/projectRoles'
import { sectionHasViews } from '../../config/sectionBodies'
import { queuesOf, queueValue, stageByKey, subOf } from '../../config/stages'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { liveVersion, useConsoleStore } from '../../stores/console'
import { useDeskSettingsLoad } from '../../composables/useDeskSettingsLoad'
import { relativeTime } from '../../utils/time'
import RequestSlaClock from '../requests/RequestSlaClock.vue'
import { useMinuteNow } from '../requests/useSla'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import DeskBoard from './DeskBoard.vue'
import RequestPanel from '../requests/RequestPanel.vue'

// A service desk view: a work view's requests across categories, a
// category's of its type, or a slice's of its type and priority. Open,
// unassigned and resolved ones apart, as cards or a list; the Team board's
// open ones by who works them. One opens as its ticket. Two sources, one list. In Manage it is
// the draft's test bench: the test requests raised on the draft or filed by
// its rules; a published or archived version points to the Service Desk
// instead. In the Service Desk (`desk`) it is the live requests of every
// project the viewer may see, or of the one `desk.projectID` names.
// Whoever may edit the category by the live version's matrix raises its
// requests; a work view raises any category's.
const props = defineProps({
  project: { type: Object, default: null },
  // The Service Desk's filter: a chain's root ('' for every project), and a
  // version of it ('' for the current ones, 'all' for every one).
  desk: { type: Object, default: null },
  section: { type: String, required: true },
  type: { type: String, default: '' },
  // A slice's priority: Major incidents list the critical ones.
  priority: { type: String, default: '' },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
  // The queue shown, of a category with queues.
  sub: { type: String, default: '' },
})

const emit = defineEmits(['select-sub', 'changed'])

const { CCard, CCardGrid, CEmptyState, CNotice, CPanel, CPill, CSegmented, CUserAvatar } =
  components
const T = 'project.console.requests'
const D = 'project.console.desk'
const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const store = useConsoleStore()
const loadDesk = useDeskSettingsLoad()
const { openId, open, replace, close } = useOpenPanel()

const isDesk = computed(() => !!props.desk)
const projectID = computed(() => String(props.project?.projectID || ''))
const isWorkView = computed(() => !props.type)
const isBoard = computed(() => props.section === 'board')
const isTeamView = computed(() => TEAM_VIEWS.includes(props.section))
const isHotView = computed(() => props.section === 'nearBreach')
const isTriageView = computed(() => props.section === 'triage')
const awaitsTriage = r => r.untriaged && isOpen(r)
const now = useMinuteNow()
const pickedType = ref('')
const raiseType = computed(() => props.type || pickedType.value || 'incident')
const area = computed(() => `manage.${typeSection(raiseType.value)}`)

// The chain the requests raised here belong to: the version's in Manage, the
// one picked in the Service Desk.
const rootID = computed(() =>
  isDesk.value ? String(props.desk.projectID || '') : store.rootOf(props.project),
)
const versionsOf = root => (root ? store.versionsFor({ projectID: root }) : [])
const versions = computed(() => versionsOf(rootID.value))
const live = computed(() => liveVersion(versions.value))

// Manage on the draft is the test bench; on any other version it points to
// the Service Desk.
const shownState = computed(() => versions.value.find(v => v.id === projectID.value)?.state)
const bench = computed(() => !isDesk.value && shownState.value === 'draft')
const benchClosed = computed(() => !isDesk.value && !!shownState.value && !bench.value)
const benchHelp = ref(null)

// Where a version that is not the draft sends you: this section, and its
// queue, in the Service Desk.
const deskSub = computed(() =>
  subOf(
    MANAGE.find(s => s.key === props.section),
    props.sub,
  ),
)
const deskRoute = computed(() => ({
  name: 'desk',
  params: { section: props.section },
  query: { project: rootID.value, ...(deskSub.value ? { sub: deskSub.value.key } : {}) },
}))
const deskPlace = computed(() =>
  t(deskSub.value?.labelKey || `project.console.sections.${props.section}`),
)
const liveKinds = computed(() =>
  isWorkView.value
    ? t(`${T}.liveRequests`)
    : t(`project.console.sections.${props.section}`).toLowerCase(),
)

// The matrix a chain's requests are worked by: the live version's, else the
// root's while nothing is published; someone holding none of its roles edits
// as the server lets them change the shown project.
const chainProject = computed(() => ({
  projectID: live.value?.id || rootID.value,
  canUpdateProject: !!props.project?.canUpdateProject,
}))
const mayEdit = useAreaCapability(chainProject, area, 'edit')
// Requests are raised on the draft, as tests, in Manage, and on one project's
// live version in the Service Desk.
const raisesHere = computed(() => (isDesk.value ? !!live.value : bench.value))
const mayRaise = computed(() => mayEdit.value && raisesHere.value)

// What a work view raises, the board aside: each desk category's type its
// matrix lets this person edit.
const newMenu = ref(null)
const raiseItems = computed(() => {
  if (!isWorkView.value || isBoard.value || !raisesHere.value) return []
  const roles = store.rolesFor(chainProject.value)
  return Object.entries(SECTION_TYPES)
    .filter(([section]) => sectionHasViews('manage', section))
    .filter(([section]) =>
      userCan(roles, store.currentUserID, `manage.${section}`, 'edit', chainProject.value),
    )
    .map(([section, type]) => ({
      type,
      label: kindLabel(type),
      icon:
        MANAGE.find(s => s.key === section)?.icon || resourceKind('system:project-request').icon,
      command: () => {
        pickedType.value = type
        open('new')
      },
    }))
})

// The queue listed, of a category with several; one with a single queue
// lists the whole category.
const queue = computed(() => {
  const section = MANAGE.find(s => s.key === props.section)
  if ((section?.subs?.length || 0) < 2) return ''
  return queueValue(subOf(section, props.sub).key)
})

const kindLabel = type => t(`${T}.kinds.${type}`)
const MANAGE = stageByKey('manage').sections
const categoryOf = r =>
  MANAGE.find(s => s.key === typeSection(r.type)) || resourceKind('system:project-request')

const items = ref([])
const loading = ref(false)
const pending = useHeldLoading(loading)
const loaded = ref(false)
const failed = ref(false)

// The list's API filter: the draft shown in Manage, or the desk's filter.
// The team views are everybody's open work; the other work views what the
// viewer works or watches.
const listQuery = () => {
  const person = isWorkView.value ? personQuery(props.section, store.currentUserID) : {}
  const status = {
    ...(isBoard.value ? { status: OPEN_STATUSES } : {}),
    ...viewQuery(props.section),
  }
  const { type, priority } = props
  const queueShown = queue.value
  if (!isDesk.value)
    return {
      ...deskQuery({ projectID: projectID.value, type, priority, queue: queueShown, person }),
      ...status,
    }
  const { versionID = '' } = props.desk
  return {
    ...(rootID.value ? { projectID: rootID.value } : {}),
    ...(versionID && versionID !== 'all' ? { versionID } : {}),
    ...filterQuery({ type, priority, queue: queueShown }),
    ...person,
    ...status,
  }
}

// The versions of every chain the desk shows, each asked for once.
const chainsAsked = new Set()
function loadChains(roots) {
  for (const root of roots) {
    if (!root || chainsAsked.has(root) || store.hasVersions(root)) continue
    chainsAsked.add(root)
    store.listRevisions(root).catch(() => chainsAsked.delete(root))
  }
}

// Every request is read, DESK_READ at a time, DESK_READS reads at most.
const DESK_READ = 500
const DESK_READS = 20

// Only the latest load lands: an earlier one answering late is dropped.
let loads = 0
async function load() {
  if (benchClosed.value) return
  const asked = ++loads
  loading.value = true
  failed.value = false
  try {
    const set = []
    let cursor = ''
    for (let reads = 0; reads < DESK_READS; reads++) {
      const { set: page = [], filter: paging = {} } = await $SystemAPI.projectRequestDeskList({
        ...listQuery(),
        limit: DESK_READ,
        ...(cursor ? { pageCursor: cursor } : {}),
      })
      if (asked !== loads) return
      set.push(...(page || []))
      cursor = paging?.nextPage || ''
      if (!cursor) break
    }
    const list = set.map(requestFromApi)
    // The desk's current versions: the requests not archived.
    items.value = isDesk.value && !props.desk.versionID ? list.filter(r => !r.archived) : list
    loaded.value = true
    if (isDesk.value) loadChains([rootID.value, ...items.value.map(r => r.projectID)])
  } catch (err) {
    if (asked === loads) failed.value = true
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err)
  } finally {
    if (asked === loads) loading.value = false
  }
}

onMounted(() => {
  load()
  // The desk's warning share; the Service Desk shell loads it for the desk.
  if (!isDesk.value) loadDesk({ fresh: true })
})
watch([projectID, () => JSON.stringify(props.desk), benchClosed, queue], load)

// What the view lists: a request saved out of its slice, or resolved off the
// board, leaves it.
const inView = r =>
  (!props.priority || r.priority === props.priority) &&
  (!queue.value || r.queue === queue.value) &&
  (!isBoard.value || isOpen(r)) &&
  (!isHotView.value || isHot(r, now.value, store.deskWarn)) &&
  (!isTriageView.value || awaitsTriage(r))
const listed = computed(() => items.value.filter(inView))

const byId = id => items.value.find(r => r.id === String(id)) || null
const openRequest = computed(() => (openId.value === 'new' ? null : byId(openId.value)))

// A request opened by its link that the list does not hold, as one in a
// queue other than the one shown, is read on its own; the panel waits for it.
const reading = ref(false)
watch([openId, loaded, items], async ([id, ready]) => {
  const chain = isDesk.value ? rootID.value : projectID.value
  if (!ready || !id || id === 'new' || byId(id) || !chain) return
  reading.value = true
  try {
    const raw = await $SystemAPI.projectRequestRead({ projectID: chain, requestID: id })
    if (!byId(raw.requestID)) items.value.push(requestFromApi(raw))
  } catch {
    // Not one of the chain's: the panel opens as it would without it.
  } finally {
    reading.value = false
  }
})

// The version a ticket is worked on, and the members who may be assigned it:
// in the Service Desk, those of the ticket's own project.
const openRoot = computed(() =>
  isDesk.value ? openRequest.value?.projectID || rootID.value : rootID.value,
)
const panelProject = computed(() => {
  if (!isDesk.value) return props.project
  const id = liveVersion(versionsOf(openRoot.value))?.id || openRequest.value?.revisionID
  return id ? store.projectById(id) || { projectID: id, rootProjectID: openRoot.value } : null
})
const panelMembers = computed(() =>
  isDesk.value ? store.membersFor({ projectID: openRoot.value }) : props.members,
)

const onSaved = (saved, created) => {
  const at = items.value.findIndex(r => r.id === saved.id)
  if (at < 0) items.value.push(saved)
  else items.value.splice(at, 1, saved)
  if (created) replace(saved.id)
  if (isDesk.value) emit('changed')
  else store.loadManageCounts(props.project)
}

// --- list ---------------------------------------------------------------------

const query = ref('')
const tabs = computed(() =>
  deskTabs(isWorkView.value && !isTeamView.value, isHotView.value || isTriageView.value).map(
    key => ({
      value: key,
      label: t(`${T}.tabs.${key}`),
      count: listed.value.filter(r => inTab(key, r)).length,
    }),
  ),
)
// The tab switch beside Filter, off on the board; the Filter popover: where a
// request's running clock stands.
const SLA_STATES = ['near', 'breached', 'paused']
const filter = ref({ tab: 'open', sla: '' })
const tab = computed(() => filter.value.tab)
const filterSpecs = computed(() =>
  [
    !isBoard.value && { key: 'tab', quick: true, options: tabs.value },
    {
      key: 'sla',
      label: t(`${D}.slaFilter.label`),
      all: t(`${D}.slaFilter.all`),
      options: SLA_STATES.map(value => ({ value, label: t(`${D}.slaFilter.${value}`) })),
    },
  ].filter(Boolean),
)
const slaMatches = r =>
  !filter.value.sla || activeClock(r, now.value, store.deskWarn)?.state === filter.value.sla

// My work and About to breach put the nearest service level first; the rest
// the newest.
const bySlaFirst = computed(() => ['my', 'nearBreach'].includes(props.section))
const shown = computed(() =>
  listed.value
    .filter(r => inTab(tab.value, r))
    .filter(r => requestMatches(r, query.value))
    .filter(slaMatches)
    .sort(bySlaFirst.value ? bySla(now.value) : byNewest),
)
// The list and cards a page at a time; the board shows every request.
const pages = useClientPages(shown, {
  resetOn: () => [tab.value, query.value, filter.value.sla, props.section, props.view],
})
const paged = pages.rows

const emptyText = computed(() => {
  if (query.value.trim() || filter.value.sla) return t('project.console.register.none')
  if (tab.value === 'resolved') return t(isDesk.value ? `${D}.emptyResolved` : `${T}.emptyResolved`)
  if (tab.value === 'unassigned') return t(`${D}.emptyUnassigned`)
  if (props.section === 'watching') return t(`${D}.emptyWatching`)
  if (isHotView.value) return t(`${D}.emptyNearBreach`)
  if (isTriageView.value) return t(`${D}.emptyTriage`)
  if (isWorkView.value) return t(`${D}.emptyMine`)
  const kinds = t(`project.console.sections.${props.section}`).toLowerCase()
  return t(isDesk.value ? `${D}.empty` : `${T}.empty`, { kinds })
})

// --- bulk ---------------------------------------------------------------------

// A member who may edit the section ticks the rows they may change, and
// assigns them all to themselves at once; in the Service Desk, within one
// project.
const me = computed(() => String(store.currentUserID || ''))
const bulkMembers = computed(() =>
  isDesk.value ? store.membersFor({ projectID: rootID.value }) : props.members,
)
const mayBulk = computed(
  () =>
    mayEdit.value &&
    (!isDesk.value || !!live.value) &&
    bulkMembers.value.some(m => m.id === me.value),
)
const isSelectable = r => r.canUpdate && !r.archived
const selectable = computed(() => paged.value.filter(isSelectable).map(r => r.id))
const selected = ref([])
const allSelected = computed(
  () => !!selectable.value.length && selectable.value.every(id => selected.value.includes(id)),
)
const selectAll = on => (selected.value = on ? [...selectable.value] : [])

watch(
  [
    tab,
    query,
    () => filter.value.sla,
    projectID,
    () => props.section,
    () => props.view,
    () => JSON.stringify(props.desk),
  ],
  () => (selected.value = []),
)

const assigning = ref(false)
async function assignToMe() {
  assigning.value = true
  try {
    const { set = [] } = await $SystemAPI.projectRequestAssign({
      projectID: isDesk.value ? live.value.id : projectID.value,
      requestID: [...selected.value],
      triaged: true,
    })
    for (const raw of set || []) onSaved(requestFromApi(raw), false)
    selected.value = []
  } catch (err) {
    $toast?.toastErrorHandler(t(`${D}.bulk.assignFailed`))(err)
  } finally {
    assigning.value = false
  }
}

// Triage confirms the selected requests as they are filed, or with accept,
// as the triage advisor recommended; one without a recommendation is
// confirmed as filed either way.
const confirming = ref('')
async function confirmTriage(accept) {
  confirming.value = accept ? 'accept' : 'filed'
  try {
    const { set = [] } = await $SystemAPI.projectRequestTriage({
      projectID: isDesk.value ? live.value.id : projectID.value,
      requestID: [...selected.value],
      accept,
    })
    for (const raw of set || []) onSaved(requestFromApi(raw), false)
    selected.value = []
  } catch (err) {
    $toast?.toastErrorHandler(t(`${D}.bulk.${accept ? 'acceptFailed' : 'triageFailed'}`))(err)
  } finally {
    confirming.value = ''
  }
}

// --- board --------------------------------------------------------------------

// Everyone who may be given the requests shown a column: the members of the
// chain the view is narrowed to; across every project, only those working
// something.
const boardPeople = computed(() =>
  rootID.value || !isDesk.value ? bulkMembers.value.map(m => ({ id: m.id, name: m.name })) : [],
)

// A request moves to another member of its own project, or back to nobody,
// when the viewer may change it.
const UNASSIGN = 'unassign'
const moveOptions = r => {
  if (!r.canUpdate || r.archived) return []
  const list = isDesk.value ? store.membersFor({ projectID: r.projectID }) : props.members
  return [
    ...(r.assigneeID ? [{ id: UNASSIGN, name: t(`${T}.unassigned`) }] : []),
    ...list.map(m => ({ id: m.id, name: m.name })),
  ]
}

// The version a desk request is worked through: its chain's live one.
const workedOn = r =>
  isDesk.value ? liveVersion(versionsOf(r.projectID))?.id || r.projectID : projectID.value

// Back to nobody is a save of the request as listed, refused when it changed
// since; it goes back to New.
const unassign = async r => {
  const raw = await $SystemAPI.projectRequestUpdate({
    projectID: workedOn(r),
    requestID: r.id,
    ...requestPayload({ ...r, assigneeID: '', status: 'new' }),
    updatedAt: r.updatedAt || r.createdAt,
  })
  onSaved(requestFromApi(raw), false)
}

const moving = ref('')
async function move(r, assigneeID) {
  if (!assigneeID || assigneeID === r.assigneeID) return
  moving.value = r.id
  try {
    if (assigneeID === UNASSIGN) return await unassign(r)
    const { set = [] } = await $SystemAPI.projectRequestAssign({
      projectID: workedOn(r),
      requestID: [r.id],
      assigneeID,
    })
    for (const raw of set || []) onSaved(requestFromApi(raw), false)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${D}.board.moveFailed`))(err)
  } finally {
    moving.value = ''
  }
}

// A status or priority set by dropping a card on its column: a save of the
// request as listed, refused when it changed since.
async function change(r, patch) {
  moving.value = r.id
  try {
    const raw = await $SystemAPI.projectRequestUpdate({
      projectID: workedOn(r),
      requestID: r.id,
      ...requestPayload({ ...r, ...patch }),
      updatedAt: r.updatedAt || r.createdAt,
    })
    onSaved(requestFromApi(raw), false)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${D}.board.moveFailed`))(err)
  } finally {
    moving.value = ''
  }
}

// What the board's columns are, kept in the `group` query param so a grouped
// board can be linked to; by owner unless it names another.
const GROUPS = ['owner', 'status', 'priority']
const route = useRoute()
const router = useRouter()
const boardGroup = computed({
  get: () => (GROUPS.includes(route.query.group) ? route.query.group : GROUPS[0]),
  set: group => {
    const { group: _group, ...query } = route.query
    router.replace({ query: group === GROUPS[0] ? query : { ...query, group } })
  },
})
const groupOptions = computed(() =>
  GROUPS.map(key => ({ key, label: t(`${D}.board.groups.${key}`) })),
)

const kindOf = r => ({ label: kindLabel(r.type), icon: categoryOf(r).icon, hue: categoryOf(r).hue })
// A card names its project, in its own icon and colour, when the desk shows
// every project's requests.
const boardProject = r => {
  if (!isDesk.value || rootID.value) return null
  const head = store.heads.find(p => store.rootOf(p) === String(r.projectID))
  const name = chainName(r.projectID)
  return name ? { name, icon: projectIcon(head), hue: projectColor(head) } : null
}

const priorityLabel = p => t(`${T}.priorities.${p}`)
const statusLabel = s => t(`${T}.statuses.${s}`)
const names = computed(() => (isDesk.value ? store.orgMembers : props.members))
const memberOf = id => names.value.find(m => m.id === id)
const memberName = id => listedName(id, memberOf, t('project.console.people.hidden'))
const versionLabel = (r, id) =>
  versionsOf(r.projectID || rootID.value).find(v => v.id === String(id))?.label || ''
const chainName = root =>
  store.heads.find(p => store.rootOf(p) === String(root))?.name ||
  store.projectById(root)?.name ||
  ''

// The versions a request is tagged with: Current while the version its kind
// is worked on is among them, else Archived; a test request is the draft's.
const versionLine = r => {
  const worked = r.test
    ? versionsOf(r.projectID).find(v => v.state === 'draft')?.id
    : liveVersion(versionsOf(r.projectID || rootID.value))?.id
  return (r.versions.length ? r.versions : [r.revisionID])
    .map(id =>
      t(`${T}.versionTag`, {
        version: versionLabel(r, id) || id,
        state: t(`${T}.versionStates.${r.test ? 'test' : id === worked ? 'current' : 'archived'}`),
      }),
    )
    .join(' + ')
}

const originLine = r => {
  const line = t(`${T}.origin`, {
    version: versionLabel(r, r.revisionID),
    source: t(r.ruleID ? `${T}.fromRule` : `${T}.sources.${r.source}`),
  })
  return isDesk.value && chainName(r.projectID) ? `${chainName(r.projectID)} · ${line}` : line
}
const whoLine = r => {
  if (!r.assigneeID) return t(`${T}.unassigned`)
  const { key, name } = namedLine('assignedTo', 'assignedNameless', r.assigneeID, memberOf)
  return t(`${T}.${key}`, { name })
}
// A list row's line under its title: where it came from, and in a work view,
// which category it is in.
const rowLine = r => (isWorkView.value ? `${originLine(r)} · ${kindLabel(r.type)}` : originLine(r))
// A request awaiting triage, with the triage advisor's recommendation in
// short: "Suggests High → First line".
const TRIAGE = hue('purple')
const queueNames = computed(() =>
  Object.fromEntries(
    stageByKey('manage')
      .sections.filter(c => c.group === 'categories')
      .flatMap(c => queuesOf(c.key).map(q => [q.value, t(q.labelKey)])),
  ),
)
const suggests = r =>
  awaitsTriage(r) && adviceUsable(r.advice)
    ? t(`${D}.suggests`, {
        priority: priorityLabel(r.advice.priority),
        queue: queueNames.value[r.advice.queue] || r.advice.queue,
      })
    : ''
const selectedAdvised = computed(() =>
  selected.value.some(id => adviceUsable(shown.value.find(r => r.id === id)?.advice)),
)
const openedLine = r => t(`${T}.opened`, { when: relativeTime(r.createdAt, locale.value) })
</script>
