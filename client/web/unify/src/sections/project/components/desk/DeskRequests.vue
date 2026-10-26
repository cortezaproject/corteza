<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="requests-register">
    <SectionLead :text="lead">
      <span class="text-xs text-muted-color whitespace-nowrap" data-test-id="requests-counts">
        {{ $t(`${T}.count`, { count: items.length }, items.length) }}
      </span>
    </SectionLead>
    <p
      v-if="notCurrentNote"
      class="text-sm text-muted-color whitespace-normal break-words"
      data-test-id="requests-not-current"
    >
      {{ notCurrentNote }}
    </p>
    <RegisterToolbar
      v-model:query="query"
      :search-placeholder="$t(`${T}.search`)"
      test-id="requests"
    >
      <template #actions>
        <Button
          v-if="mayRaise && !isWorkView"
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
        <ScopeSegment v-model="tab" :options="tabs" test-id="requests-tab" />
      </template>
    </RegisterToolbar>
    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />
    <CEmptyState v-else-if="!shown.length" data-test-id="requests-empty">
      {{ emptyText }}
    </CEmptyState>
    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
    >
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
        :value="shown"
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
        <Column :header="$t(`${T}.columns.priority`)">
          <template #body="{ data: r }">
            <CPill :tone="PRIORITY_TONE[r.priority]">{{ priorityLabel(r.priority) }}</CPill>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.ticket`)">
          <template #body="{ data: r }">
            <div class="flex flex-col gap-1 min-w-0" :data-test-id="`requests-row-${r.id}`">
              <span class="text-sm text-color whitespace-normal break-words">
                <span class="font-mono text-xs text-muted-color mr-2">{{ r.ref }}</span>
                <span class="font-semibold">{{ r.title }}</span>
              </span>
              <span
                class="text-xs text-muted-color whitespace-normal break-words"
                :data-test-id="`requests-origin-${r.id}`"
              >
                {{ rowLine(r) }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.status`)">
          <template #body="{ data: r }">
            <CPill :tone="STATUS_TONE[r.status]">{{ statusLabel(r.status) }}</CPill>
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
    </div>
    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="requests-grid"
    >
      <CCard
        v-for="r in shown"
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
          <CPill :tone="PRIORITY_TONE[r.priority]" :data-test-id="`requests-priority-${r.id}`">
            {{ priorityLabel(r.priority) }}
          </CPill>
        </template>
        <span class="whitespace-normal break-words">{{ originLine(r) }}</span>
        <template #chips>
          <CPill :tone="STATUS_TONE[r.status]" :data-test-id="`requests-status-${r.id}`">
            {{ statusLabel(r.status) }}
          </CPill>
        </template>
        <template #meta>{{ whoLine(r) }} · {{ openedLine(r) }}</template>
      </CCard>
    </CCardGrid>
  </div>
  <RequestPanel
    v-else
    :project="project"
    :type="openRequest?.type || raiseType"
    :request="openRequest"
    :loaded="loaded"
    :may-raise="mayRaise"
    :members="members"
    :kind-label="kindLabel(openRequest?.type || raiseType)"
    :version-line="versionLine"
    @saved="onSaved"
    @back="close"
  />
</template>
<script setup>
import { components, resourceKind } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { deskQuery, deskTabs, inTab } from '../../config/desk'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import {
  byNewest,
  PRIORITY_TONE,
  requestFromApi,
  requestMatches,
  SECTION_TYPES,
  STATUS_TONE,
  typeSection,
} from '../../config/requests'
import { userCan } from '../../config/projectRoles'
import { sectionHasViews } from '../../config/sectionBodies'
import { stageByKey } from '../../config/stages'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { currentVersion, liveVersion, useConsoleStore } from '../../stores/console'
import { relativeTime } from '../../utils/time'
import ScopeSegment from '../ScopeSegment.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import RequestPanel from '../requests/RequestPanel.vue'

// A service desk view of one project's chain: a work view's requests across
// categories, or a category's of its type, on the version the console
// shows. Open, unassigned and resolved ones apart, as cards or a list; one
// opens as its ticket.
// Whoever may edit the category by the live version's matrix raises its
// requests, on the Current version only; a work view raises any category's.
const props = defineProps({
  project: { type: Object, required: true },
  section: { type: String, required: true },
  type: { type: String, default: '' },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const { CCard, CCardGrid, CEmptyState, CPill, CUserAvatar } = components
const T = 'project.console.requests'
const D = 'project.console.desk'
const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { openId, open, replace, close } = useOpenPanel()

const project = toRef(props, 'project')
const projectID = computed(() => String(props.project?.projectID || ''))
const isWorkView = computed(() => !props.type)
const pickedType = ref('')
const raiseType = computed(() => props.type || pickedType.value || 'incident')
const area = computed(() => `manage.${typeSection(raiseType.value)}`)

// The matrix a chain's requests are worked by: the live version's, else the
// root's while nothing is published.
const versions = computed(() => store.versionsFor(props.project))
const chainProject = computed(() => {
  const live = liveVersion(versions.value)
  return { projectID: live?.id || String(props.project?.rootProjectID || projectID.value) }
})
const mayEdit = useAreaCapability(chainProject, area, 'edit')
const current = computed(() => currentVersion(versions.value))
const onCurrent = computed(() => !current.value || current.value.id === projectID.value)
const mayRaise = computed(() => mayEdit.value && onCurrent.value)

// What a work view raises: each desk category's type its matrix lets this
// person edit, on the Current version only.
const newMenu = ref(null)
const raiseItems = computed(() => {
  if (!isWorkView.value || !onCurrent.value) return []
  const roles = store.rolesFor(chainProject.value)
  return Object.entries(SECTION_TYPES)
    .filter(([section]) => sectionHasViews('manage', section))
    .filter(([section]) => userCan(roles, store.currentUserID, `manage.${section}`, 'edit'))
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
const notCurrentNote = computed(() => {
  if (onCurrent.value) return ''
  const here = versions.value.find(v => v.id === projectID.value)
  return t(`${T}.${here?.state === 'draft' ? 'notCurrentDraft' : 'notCurrentArchived'}`, {
    version: current.value.label,
  })
})

const kindLabel = type => t(`${T}.kinds.${type}`)
const MANAGE = stageByKey('manage').sections
const categoryOf = r =>
  MANAGE.find(s => s.key === typeSection(r.type)) || {
    icon: resourceKind('system:project-request').icon,
    hue: 'gray',
  }

const items = ref([])
const loading = ref(false)
const loaded = ref(false)

async function load() {
  loading.value = true
  try {
    const { set = [] } = await $SystemAPI.projectRequestDeskList({
      ...deskQuery({
        projectID: projectID.value,
        type: props.type,
        assigneeID: isWorkView.value ? store.currentUserID : '',
      }),
      limit: 500,
    })
    items.value = (set || []).map(requestFromApi)
    loaded.value = true
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(projectID, load)

const byId = id => items.value.find(r => r.id === String(id)) || null
const openRequest = computed(() => (openId.value === 'new' ? null : byId(openId.value)))

const onSaved = (saved, created) => {
  const at = items.value.findIndex(r => r.id === saved.id)
  if (at < 0) items.value.push(saved)
  else items.value.splice(at, 1, saved)
  if (created) replace(saved.id)
  store.loadManageCounts(props.project)
}

// --- list ---------------------------------------------------------------------

const query = ref('')
const tab = ref('open')
const tabs = computed(() =>
  deskTabs(isWorkView.value).map(key => ({
    key,
    label: t(`${T}.tabs.${key}`),
    count: items.value.filter(r => inTab(key, r)).length,
  })),
)
const shown = computed(() =>
  items.value
    .filter(r => inTab(tab.value, r))
    .filter(r => requestMatches(r, query.value))
    .sort(byNewest),
)
const emptyText = computed(() => {
  if (query.value.trim()) return t('project.console.register.none')
  if (tab.value === 'resolved') return t(`${T}.emptyResolved`)
  if (tab.value === 'unassigned') return t(`${D}.emptyUnassigned`)
  if (isWorkView.value) return t(`${D}.emptyMine`)
  return t(`${T}.empty`, { kinds: t(`project.console.sections.${props.section}`).toLowerCase() })
})

// --- bulk ---------------------------------------------------------------------

// A member who may edit the section ticks the rows they may change, and
// assigns them all to themselves at once.
const me = computed(() => String(store.currentUserID || ''))
const mayBulk = computed(() => mayEdit.value && props.members.some(m => m.id === me.value))
const isSelectable = r => r.canUpdate && !r.archived
const selectable = computed(() => shown.value.filter(isSelectable).map(r => r.id))
const selected = ref([])
const allSelected = computed(
  () => !!selectable.value.length && selectable.value.every(id => selected.value.includes(id)),
)
const selectAll = on => (selected.value = on ? [...selectable.value] : [])

watch([tab, query, projectID, () => props.section, () => props.view], () => (selected.value = []))

const assigning = ref(false)
async function assignToMe() {
  assigning.value = true
  try {
    const { set = [] } = await $SystemAPI.projectRequestAssign({
      projectID: projectID.value,
      requestID: [...selected.value],
    })
    for (const raw of set || []) onSaved(requestFromApi(raw), false)
    selected.value = []
  } catch (err) {
    $toast?.toastErrorHandler(t(`${D}.bulk.assignFailed`))(err)
  } finally {
    assigning.value = false
  }
}

const priorityLabel = p => t(`${T}.priorities.${p}`)
const statusLabel = s => t(`${T}.statuses.${s}`)
const memberName = id => props.members.find(m => m.id === id)?.name || id
const versionLabel = id => versions.value.find(v => v.id === String(id))?.label || ''

// The versions a request is tagged with, each as Current or Archived.
const versionLine = r =>
  (r.versions.length ? r.versions : [r.revisionID])
    .map(id =>
      t(`${T}.versionTag`, {
        version: versionLabel(id) || id,
        state: t(`${T}.versionStates.${id === current.value?.id ? 'current' : 'archived'}`),
      }),
    )
    .join(' + ')

const originLine = r =>
  t(`${T}.origin`, {
    version: versionLabel(r.revisionID),
    source: t(r.ruleID ? `${T}.fromRule` : `${T}.sources.${r.source}`),
  })
const whoLine = r =>
  r.assigneeID ? t(`${T}.assignedTo`, { name: memberName(r.assigneeID) }) : t(`${T}.unassigned`)
// A list row's line under its title: where it came from, and in a work view,
// which category it is in.
const rowLine = r => (isWorkView.value ? `${originLine(r)} · ${kindLabel(r.type)}` : originLine(r))
const openedLine = r => t(`${T}.opened`, { when: relativeTime(r.createdAt, locale.value) })
</script>
