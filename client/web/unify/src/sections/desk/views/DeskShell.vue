<template>
  <Teleport to="#topbar-title" defer>
    <span class="flex items-center gap-3 min-w-0" data-test-id="topbar-desk">
      <span class="text-lg font-semibold leading-tight text-color whitespace-nowrap">
        {{ $t('project.console.desk.title') }}
      </span>
      <span
        v-if="!isSettings && !isOverview"
        class="ml-2 flex items-center gap-2 leading-normal"
        data-title-exclude
        data-test-id="desk-scope"
      >
        <InputGroup class="w-auto" data-test-id="desk-project-group">
          <CInputSelect
            :model-value="projectFilter || EVERY"
            :options="projectOptions"
            option-label="label"
            option-value="value"
            size="small"
            :hide-search="false"
            auto-filter-focus
            reset-filter-on-hide
            :filter-placeholder="$t(`${D}.filters.searchProjects`)"
            :show-clear="!!projectFilter"
            class="w-auto min-w-48 max-w-[22rem]"
            :aria-label="$t(`${D}.filters.project`)"
            data-test-id="desk-project"
            @update:model-value="setFilter({ project: unpicked($event) || '', version: '' })"
          >
            <template #option="{ option }">
              <span class="flex items-center gap-2 min-w-0">
                <CIconTile :icon="option.icon" :hue="option.hue" :tile="option.tile" size="xs" />
                <span class="text-body">{{ option.label }}</span>
              </span>
            </template>
            <template #value="{ value }">
              <span v-if="optionOf(value)" class="flex items-center gap-2 min-w-0">
                <CIconTile
                  :icon="optionOf(value).icon"
                  :hue="optionOf(value).hue"
                  :tile="optionOf(value).tile"
                  size="xs"
                />
                <span
                  :ref="watchClip"
                  v-tooltip.bottom="pickedClipped ? optionOf(value).label : null"
                  class="text-body min-w-0 overflow-hidden whitespace-nowrap"
                  :class="{ 'desk-project-fade': pickedClipped }"
                  :data-clipped="pickedClipped || undefined"
                  data-test-id="desk-project-label"
                >
                  {{ optionOf(value).label }}
                </span>
              </span>
            </template>
          </CInputSelect>
          <Button
            v-if="openTarget"
            v-tooltip.bottom="openTarget.title"
            as="router-link"
            :to="openTarget.to"
            size="small"
            severity="secondary"
            variant="outlined"
            :aria-label="openTarget.title"
            data-test-id="desk-open-project"
          >
            <i class="pi pi-external-link text-xs" />
          </Button>
        </InputGroup>
        <!-- Below md the version is picked in the Filter popover only -->
        <DeskVersionPicker
          v-if="versionOptions.length > 1"
          :model-value="versionFilter || EVERY"
          :options="versionOptions"
          :label="$t(`${D}.filters.version`)"
          class="hidden md:inline-flex"
          data-test-id="desk-version"
          @update:model-value="setFilter({ version: unpicked($event) })"
        />
      </span>
    </span>
  </Teleport>

  <div class="h-full flex flex-col bg-emphasis" data-test-id="desk-shell">
    <div class="flex-1 min-h-0 flex flex-col lg:flex-row lg:gap-4 p-2 lg:p-4">
      <SectionNav
        :stage="deskStage"
        :current="sectionKey"
        :current-sub="subKey"
        :counts="counts"
        @select="goSection"
        @select-sub="goSub"
        @select-queue="goQueue"
      />

      <div class="flex-1 min-w-0 min-h-0 flex flex-col gap-3 lg:gap-4" data-test-id="section-pane">
        <PaneHeader
          v-if="section && !itemOpen"
          class="shrink-0 rounded-t-none lg:rounded-t-xl overflow-hidden"
          :icon="section.icon"
          :tint="section.hue"
          :title="paneTitle"
          :lead="paneLead?.text || paneText"
        >
          <template v-if="!isSettings && showViews && !phone" #actions>
            <CSegmented
              :model-value="view"
              :options="viewOptions"
              option-value="key"
              test-id="view"
              @update:model-value="setView"
            />
          </template>
          <template #toolbar>
            <div id="pane-toolbar" class="empty:hidden" />
          </template>
        </PaneHeader>

        <div class="relative flex-1 min-h-0 flex flex-col">
          <div
            class="flex-1 min-h-0 overflow-auto"
            :class="
              body || isSettings || isOverview
                ? '[--c-card-gap:16px]'
                : 'border border-surface rounded-xl body-bg'
            "
            data-test-id="pane-body"
          >
            <template v-if="section && body">
              <template v-if="sectionKey === 'eventLog'">
                <EventLogPage
                  v-if="eventLogProject"
                  :key="eventLogProject.projectID"
                  :project="eventLogProject"
                />
                <CEmptyState v-else data-test-id="desk-event-log-pick">
                  {{ $t(`${D}.eventLogPick`) }}
                </CEmptyState>
              </template>
              <template v-else-if="sectionKey === 'approvals'">
                <ApprovalsInbox
                  v-if="!projectFilter || approvalsProject"
                  :key="approvalsProject?.projectID || 'every'"
                  :project="approvalsProject"
                  :view="phone ? 'cards' : view"
                  all-versions
                  :version="versionFilter"
                />
              </template>
              <DeskRequests
                v-else
                :key="sectionKey"
                :desk="{ projectID: projectFilter, versionID: versionFilter }"
                :section="sectionKey"
                v-bind="sectionFilter(sectionKey)"
                :lead="paneText"
                :view="phone ? 'cards' : view"
                :sub="subKey"
                @select-sub="goSub"
                @changed="loadCounts"
              />
            </template>
            <DeskSettings v-else-if="isSettings" />
            <DeskOverview v-else-if="isOverview" />
            <SectionPlaceholder
              v-else-if="section"
              :icon="section.icon"
              :tint="section.hue"
              :title="$t(section.labelKey)"
              :text="placeholderText"
              :note="$t('project.console.placeholder')"
              data-test-id="section-placeholder"
            />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import {
  computed,
  defineAsyncComponent,
  inject,
  onBeforeUnmount,
  onMounted,
  provide,
  ref,
  watch,
} from 'vue'
import { components, useRBACStore } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import DeskVersionPicker from '../components/DeskVersionPicker.vue'
import PaneHeader from '../../project/components/PaneHeader.vue'
import SectionNav from '../../project/components/SectionNav.vue'
import SectionPlaceholder from '../../project/components/SectionPlaceholder.vue'
import { useViewMode } from '../../project/composables/useViewMode'
import {
  filterQuery,
  monthLabel,
  personQuery,
  queueCounts,
  sectionFilter,
  viewQuery,
} from '../../project/config/desk'
import { projectColor, projectIcon } from '../../project/config/projects'
import { OPEN_STATUSES, SECTION_TYPES } from '../../project/config/requests'
import { itemIsOpen, sectionBody, sectionHasViews } from '../../project/config/sectionBodies'
import { DESK, landingSection, queueValue, subOf } from '../../project/config/stages'
import { liveVersion, useConsoleStore, workingVersion } from '../../project/stores/console'

const { CEmptyState, CIconTile, CInputSelect, CSegmented } = components

const ApprovalsInbox = defineAsyncComponent(
  () => import('../../project/components/approvals/ApprovalsInbox.vue'),
)
const DeskSettings = defineAsyncComponent(
  () => import('../../project/components/desk/DeskSettings.vue'),
)
const DeskOverview = defineAsyncComponent(
  () => import('../../project/components/desk/DeskOverview.vue'),
)
const DeskRequests = defineAsyncComponent(
  () => import('../../project/components/desk/DeskRequests.vue'),
)
const EventLogPage = defineAsyncComponent(
  () => import('../../project/components/eventLog/EventLogPage.vue'),
)

// The Service Desk: Manage's sidebar and request list over the live requests
// of every project the viewer may see, filtered to one project (`project`,
// a chain's root) and to its current versions or one of them (`version`).
// A section with no body shows its placeholder.
const D = 'project.console.desk'

const route = useRoute()
const router = useRouter()
const { t, te, locale } = useI18n()
const store = useConsoleStore()
const $SystemAPI = inject('$SystemAPI')

const sectionKey = computed(() => String(route.params.section || ''))
const section = computed(() => DESK.sections.find(s => s.key === sectionKey.value) || null)
const body = computed(() => sectionBody('manage', sectionKey.value))
const subKey = computed(() => subOf(section.value, String(route.query.sub || ''))?.key || '')
const itemOpen = computed(() => itemIsOpen(route.query))

const projectFilter = computed(() => String(route.query.project || ''))
// A filter left unpicked, as the selects show it: an empty value shows blank.
const EVERY = '*'
const unpicked = value => (value === EVERY ? '' : value)
const versionFilter = computed(() => String(route.query.version || ''))

const setFilter = ({ project = projectFilter.value, version = versionFilter.value }) => {
  const { panel: _panel, project: _p, version: _v, ...query } = route.query
  router.push({
    name: 'desk',
    params: route.params,
    query: { ...query, ...(project ? { project } : {}), ...(version ? { version } : {}) },
  })
}

onMounted(() => {
  if (!store.loaded) store.load().catch(() => {})
  store.loadDeskSettings().catch(() => {})
})

// Each project the viewer may see, by its chain's root, A–Z by name.
const chains = computed(() =>
  store.heads
    .map(p => ({
      root: store.rootOf(p),
      id: String(p.projectID),
      name: p.name || p.handle || '',
      icon: projectIcon(p),
      hue: projectColor(p),
    }))
    .sort((a, b) =>
      a.name.localeCompare(b.name, locale.value, { sensitivity: 'base', numeric: true }),
    ),
)
// Each project in its own icon and colour, as its console's top bar shows it.
const projectOptions = computed(() => [
  {
    value: EVERY,
    label: t(`${D}.filters.allProjects`),
    icon: 'pi pi-folder',
    hue: 'gray',
    tile: 'soft',
  },
  ...chains.value.map(c => ({ value: c.root, label: c.name, icon: c.icon, hue: c.hue })),
])
const optionOf = value => projectOptions.value.find(o => o.value === value)
// Whether the picked name is cut off by the picker's width: one line, its end
// fading out and the whole name in a tooltip.
const pickedClipped = ref(false)
let clipObserver = null
let clipEl = null
const measureClip = () => {
  pickedClipped.value = !!clipEl && clipEl.scrollWidth > clipEl.clientWidth + 1
}
const watchClip = el => {
  if (el === clipEl) return
  clipObserver?.disconnect()
  clipEl = el || null
  if (!clipEl) return (pickedClipped.value = false)
  clipObserver = typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(measureClip)
  clipObserver?.observe(clipEl)
  measureClip()
}
onBeforeUnmount(() => clipObserver?.disconnect())
// The project picked.
const picked = computed(() => chains.value.find(c => c.root === projectFilter.value) || null)

const versions = computed(() =>
  projectFilter.value ? store.versionsFor({ projectID: projectFilter.value }) : [],
)
watch(
  projectFilter,
  root => {
    if (root && !store.hasVersions(root)) store.listRevisions(root).catch(() => {})
  },
  { immediate: true },
)

// Gate requests are raised on drafts, so Gate approvals offers every version
// of the picked project, drafts first.
const STATE_ORDER = ['draft', 'active', 'archive']
const STATE_LABEL = { draft: 'draft', active: 'live', archive: 'archive' }
const approvalVersions = computed(() => [
  { value: EVERY, label: t(`${D}.filters.everyVersion`) },
  ...[...versions.value]
    .sort((a, b) => STATE_ORDER.indexOf(a.state) - STATE_ORDER.indexOf(b.state))
    .map(v => ({
      value: v.id,
      label: t(`project.console.approvals.version.${STATE_LABEL[v.state]}`, {
        n: v.revision + 1,
      }),
      name: `v${v.revision + 1}`,
      state: v.state,
    })),
])

// The event log reads one version: the current one, or any picked.
const eventLogVersions = computed(() => [
  { value: EVERY, label: t(`${D}.filters.currentVersion`) },
  ...approvalVersions.value.slice(1),
])

// Live versions, live and archived ones, or, of one project, one archived
// version; on Gate approvals and the event log, any version.
const versionOptions = computed(() =>
  sectionKey.value === 'approvals'
    ? approvalVersions.value
    : sectionKey.value === 'eventLog'
      ? eventLogVersions.value
      : requestVersions.value,
)
const requestVersions = computed(() => [
  { value: EVERY, label: t(`${D}.filters.current`) },
  { value: 'all', label: t(`${D}.filters.allVersions`) },
  ...versions.value
    .filter(v => v.state === 'archive')
    .map(v => ({
      value: v.id,
      label: t(`${D}.filters.archived`, { version: v.label }),
      name: v.label,
      state: v.state,
    })),
])

// The picked project opens on the version picked; with none, on its live
// version, else its working one.
const openTarget = computed(() => {
  if (!picked.value) return null
  const id = versionFilter.value !== 'all' ? versionFilter.value : ''
  const v =
    versions.value.find(x => x.id === id) ||
    liveVersion(versions.value) ||
    workingVersion(versions.value)
  if (!v) return null
  return {
    to: { name: 'project.stage', params: { projectId: v.id, stage: 'setup' } },
    title: t(`${D}.openVersion`, {
      name: picked.value.name,
      version: t(`project.console.approvals.version.${STATE_LABEL[v.state]}`, {
        n: v.revision + 1,
      }),
    }),
  }
})

// The version a picked project's gate approvals are read through; with none
// picked, Gate approvals lists every project's.
const approvalsProject = computed(() => {
  if (!projectFilter.value) return null
  const v = liveVersion(versions.value) || workingVersion(versions.value)
  return v ? store.projectById(v.id) : null
})

// The version the event log reads: the one picked, else the picked project's
// live version, else its working one; none without a project.
const eventLogProject = computed(() => {
  if (!projectFilter.value) return null
  const v =
    versions.value.find(x => x.id === versionFilter.value) ||
    liveVersion(versions.value) ||
    workingVersion(versions.value)
  return v ? store.projectById(v.id) : null
})

// --- counts -------------------------------------------------------------------

const counts = ref({})
let countsAsked = 0
async function loadCounts() {
  const asked = ++countsAsked
  const base = {
    ...(projectFilter.value ? { projectID: projectFilter.value } : {}),
    ...(versionFilter.value && versionFilter.value !== 'all'
      ? { versionID: versionFilter.value }
      : {}),
    status: OPEN_STATUSES,
    limit: 1,
    incTotal: true,
  }
  const views = [
    ['my', personQuery('my', store.currentUserID)],
    ['watching', personQuery('watching', store.currentUserID)],
    ['major', filterQuery(sectionFilter('major'))],
    ['nearBreach', viewQuery('nearBreach')],
    ...Object.entries(SECTION_TYPES).map(([key, type]) => [key, { type }]),
    ...queueCounts(),
  ]
  const entries = await Promise.all(
    views.map(([key, params]) =>
      Promise.resolve()
        .then(() => $SystemAPI.projectRequestDeskList({ ...base, ...params }))
        .then(({ filter = {} } = {}) => [key, Number(filter.total) || 0])
        .catch(() => [key, null]),
    ),
  )
  if (asked === countsAsked) counts.value = Object.fromEntries(entries.filter(([, n]) => n != null))
}
watch([projectFilter, versionFilter], loadCounts, { immediate: true })

// --- pane ---------------------------------------------------------------------

// The queue in view: a category always lists one of its queues.
const queueShown = computed(() => (itemOpen.value ? null : subOf(section.value, subKey.value)))
const paneTitle = computed(() => t(queueShown.value?.labelKey || section.value?.labelKey || ''))

const lead = computed(() => {
  const queueLead = queueShown.value?.leadKey
  if (queueLead && te(queueLead)) return t(queueLead)
  const key = `${D}.leads.${sectionKey.value}`
  if (te(key)) return t(key)
  const own = section.value?.leadKey
  return own && te(own) ? t(own, { project: '' }) : ''
})
const placeholderText = computed(() => lead.value)

const isSettings = computed(() => sectionKey.value === 'deskSettings')
const isOverview = computed(() => sectionKey.value === 'overview')

// The desk's sections this viewer is shown: the Service overview only to
// whoever may change the desk settings.
const rbac = useRBACStore()
const deskStage = computed(() =>
  rbac.can('system/', 'settings.manage')
    ? DESK
    : { ...DESK, sections: DESK.sections.filter(s => !s.settingsOnly) },
)

// A queue's owner and next review, as Desk settings sets them.
const queueFacts = computed(() => {
  if (!section.value?.subs?.length || itemOpen.value) return ''
  const sub = subOf(section.value, subKey.value)
  const { ownerID = '', reviewOn = '' } = store.deskQueues[queueValue(sub.key)] || {}
  const owner = ownerID ? store.userById(ownerID)?.name || ownerID : ''
  const review = monthLabel(reviewOn, locale.value)
  const key = owner && review ? 'both' : owner ? 'owner' : review ? 'review' : ''
  return key ? t(`${D}.queueFacts.${key}`, { owner, review }) : ''
})

const paneText = computed(() => [lead.value, queueFacts.value].filter(Boolean).join(' '))

provide(
  'projectPaneSection',
  computed(() =>
    section.value
      ? { label: t(section.value.labelKey), icon: section.value.icon, hue: section.value.hue }
      : null,
  ),
)
const paneLead = ref(null)
provide('projectPaneLead', paneLead)
provide('projectPaneToolbar', '#pane-toolbar')

// The top bar's project and version, offered again first in each register's
// Filter popover and chips; the first option of each is its unset value.
provide(
  'registerScope',
  computed(() => {
    if (isSettings.value || isOverview.value) return null
    const spec = (key, options, extra = {}) => ({
      key,
      label: t(`${D}.filters.${key}`),
      all: options[0].label,
      options: options.slice(1),
      ...extra,
    })
    return {
      specs: [
        spec('project', projectOptions.value, { filter: true }),
        ...(versionOptions.value.length > 1 ? [spec('version', versionOptions.value)] : []),
      ],
      filter: { project: projectFilter.value, version: versionFilter.value },
      set: patch => setFilter('project' in patch ? { project: patch.project, version: '' } : patch),
    }
  }),
)
provide(
  'projectReadOnly',
  computed(() => ''),
)

const { mode: view, setMode: setView } = useViewMode(sectionKey)
const showViews = computed(() => sectionHasViews('manage', sectionKey.value) && !itemOpen.value)
const viewOptions = computed(() => [
  { key: 'cards', label: t('project.console.views.cards'), icon: 'pi pi-th-large' },
  { key: 'list', label: t('project.console.views.list'), icon: 'pi pi-list' },
])

const PHONE = '(max-width: 639.98px)'
const phone = ref(false)
let phoneQuery = null
const onPhone = e => (phone.value = e.matches)
onMounted(() => {
  phoneQuery = window.matchMedia?.(PHONE) || null
  phone.value = !!phoneQuery?.matches
  phoneQuery?.addEventListener('change', onPhone)
})
onBeforeUnmount(() => phoneQuery?.removeEventListener('change', onPhone))

// --- navigation ---------------------------------------------------------------

const filters = () => {
  const { project, version } = route.query
  return { ...(project ? { project } : {}), ...(version ? { version } : {}) }
}
// A version picked on Gate approvals is not one the request lists offer, nor
// the other way round, so crossing between them drops it.
const filtersFor = key => {
  const { version: _version, ...kept } = filters()
  return (key === 'approvals') === (sectionKey.value === 'approvals') ? filters() : kept
}
const goSection = key =>
  router.push({ name: 'desk', params: { section: key }, query: filtersFor(key) })
const goSub = key =>
  router.push({ name: 'desk', params: route.params, query: { ...filters(), sub: key } })
const goQueue = (key, queue) =>
  router.push({ name: 'desk', params: { section: key }, query: { ...filtersFor(key), sub: queue } })

// No section, or an unknown one: the first, keeping the filters and any
// ticket the link opens.
watch(
  section,
  s => {
    if (s) return
    const key = landingSection(DESK, sectionKey.value)
    if (key) router.replace({ name: 'desk', params: { section: key }, query: route.query })
  },
  { immediate: true },
)
</script>

<style scoped>
.desk-project-fade {
  mask-image: linear-gradient(to right, #000 calc(100% - 2.5rem), transparent);
}
</style>
