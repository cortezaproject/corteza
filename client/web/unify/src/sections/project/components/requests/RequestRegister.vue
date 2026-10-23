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
          v-if="mayRaise"
          :label="$t(`${T}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="requests-new"
          @click="open('new')"
        />
      </template>
    </RegisterToolbar>

    <PanelTabs v-model="tab" :tabs="tabs" test-id="requests" />

    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />

    <CEmptyState v-else-if="!shown.length" data-test-id="requests-empty">
      {{ emptyText }}
    </CEmptyState>

    <div
      v-else-if="view === 'list'"
      class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
    >
      <DataTable
        :pt="LIST_PT"
        :value="shown"
        data-key="id"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="requests-table"
        @row-click="open($event.data.id)"
      >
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
              <span class="text-xs text-muted-color whitespace-normal break-words">
                {{ originLine(r) }}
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
            <CUserAvatar
              v-if="r.assigneeID"
              :userID="r.assigneeID"
              :name="memberName(r.assigneeID)"
              with-name
            />
            <span v-else class="text-xs text-muted-color">{{ $t(`${T}.unassigned`) }}</span>
          </template>
        </Column>
        <Column :header="$t(`${T}.columns.opened`)">
          <template #body="{ data: r }">
            <span class="text-xs text-muted-color">{{ openedLine(r) }}</span>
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
        :subtitle="`${r.ref} · ${kindLabel}`"
        :icon="sectionIcon"
        :hue="sectionHue"
        :meta="openedLine(r)"
        clickable
        :data-test-id="`requests-card-${r.id}`"
        @click="open(r.id)"
      >
        <span class="whitespace-normal break-words">{{ originLine(r) }}</span>
        <template #chips>
          <CPill :tone="PRIORITY_TONE[r.priority]" :data-test-id="`requests-priority-${r.id}`">
            {{ priorityLabel(r.priority) }}
          </CPill>
          <CPill :tone="STATUS_TONE[r.status]" :data-test-id="`requests-status-${r.id}`">
            {{ statusLabel(r.status) }}
          </CPill>
          <CPill tone="plain" icon="pi pi-user">{{ whoLine(r) }}</CPill>
        </template>
      </CCard>
    </CCardGrid>
  </div>

  <RequestPanel
    v-else
    :project="project"
    :type="type"
    :request="openId === 'new' ? null : byId(openId)"
    :loaded="loaded"
    :may-raise="mayRaise"
    :members="members"
    :kind-label="kindLabel"
    :version-line="versionLine"
    @saved="onSaved"
    @back="close"
  />
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, toRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import {
  byNewest,
  isOpen,
  PRIORITY_TONE,
  requestFromApi,
  requestMatches,
  STATUS_TONE,
} from '../../config/requests'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { currentVersion, liveVersion, useConsoleStore } from '../../stores/console'
import { relativeTime } from '../../utils/time'
import PanelTabs from '../shared/PanelTabs.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import RequestPanel from './RequestPanel.vue'

// A Manage section's requests of one type tagged with the selected version:
// raised on it, or carried over to it when it went live. Open and resolved
// ones apart, as cards or a list; one opens as its ticket. Whoever may edit
// the section by the live version's matrix raises them, on the Current
// version only.
const props = defineProps({
  project: { type: Object, required: true },
  type: { type: String, required: true },
  section: { type: String, required: true },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const { CCard, CCardGrid, CEmptyState, CPill, CUserAvatar } = components

const T = 'project.console.requests'
const { t, locale } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { openId, open, replace, close } = useOpenPanel()

const project = toRef(props, 'project')
const projectID = computed(() => String(props.project?.projectID || ''))
const area = computed(() => `manage.${props.section}`)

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

const notCurrentNote = computed(() => {
  if (onCurrent.value) return ''
  const here = versions.value.find(v => v.id === projectID.value)
  return t(`${T}.${here?.state === 'draft' ? 'notCurrentDraft' : 'notCurrentArchived'}`, {
    version: current.value.label,
  })
})

const kindLabel = computed(() => t(`${T}.kinds.${props.type}`))
const paneSection = inject('projectPaneSection', null)
const sectionIcon = computed(() => paneSection?.value?.icon || 'pi pi-inbox')
const sectionHue = computed(() => paneSection?.value?.hue || 'gray')

const items = ref([])
const loading = ref(false)
const loaded = ref(false)

async function load() {
  loading.value = true
  try {
    const { set = [] } = await $SystemAPI.projectRequestList({
      projectID: projectID.value,
      versionID: projectID.value,
      type: props.type,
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

const open_ = computed(() => items.value.filter(isOpen))
const resolved = computed(() => items.value.filter(r => !isOpen(r)))

const tabs = computed(() => [
  { key: 'open', label: t(`${T}.tabs.open`), count: open_.value.length },
  { key: 'resolved', label: t(`${T}.tabs.resolved`), count: resolved.value.length },
])

const shown = computed(() =>
  (tab.value === 'open' ? open_.value : resolved.value)
    .filter(r => requestMatches(r, query.value))
    .sort(byNewest),
)

const emptyText = computed(() => {
  if (query.value.trim()) return t('project.console.register.none')
  if (tab.value === 'resolved') return t(`${T}.emptyResolved`)
  return t(`${T}.empty`, { kinds: t(`project.console.sections.${props.section}`).toLowerCase() })
})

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

const openedLine = r => t(`${T}.opened`, { when: relativeTime(r.createdAt, locale.value) })
</script>
