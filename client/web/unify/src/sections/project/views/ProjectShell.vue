<template>
  <Teleport to="#topbar-title" defer>
    <span v-if="project" class="flex items-center gap-3 min-w-0" data-test-id="topbar-project">
      <TopbarTile :icon="projectIcon(shown)" :hue="projectColor(shown)" />
      <span
        class="break-words"
        :class="nameWraps ? 'min-w-40 whitespace-normal' : 'whitespace-nowrap'"
        data-test-id="topbar-project-name"
      >
        {{ shownName }}
      </span>
      <span v-if="version" hidden data-test-id="topbar-project-version">· {{ version.label }}</span>
      <TopbarActions
        class="ms-2"
        data-title-exclude
        :versions="versions"
        :current="version"
        :start="!!startFrom"
        @versions="goVersions"
        @select-version="selectVersion"
        @start-version="startVersion"
      >
        <MoreMenu :groups="moreGroups" @select="onMore" />
      </TopbarActions>
    </span>
  </Teleport>

  <Teleport to="#topbar-tools" defer>
    <GraphButton
      v-if="project && graphLinked"
      class="self-center"
      compact
      :open="graphOpen"
      :problems="graphProblems"
      @toggle="graphOpen = !graphOpen"
    />
    <OperationsMenu v-if="project" :desk-route="deskRoute" :compliance-route="complianceRoute" />
    <ViewMenu
      v-if="project"
      :namespace-route="namespaceRoute"
      :project-id="String(project.projectID)"
    />
  </Teleport>

  <div
    v-if="project && stage"
    class="h-full flex flex-col bg-emphasis"
    data-test-id="project-shell"
  >
    <StageBar :stages="navStages" :current="stageKey" :can-publish="isDraft" @select="goStage" />

    <!-- A version that cannot be edited, said once for every section under it -->
    <div v-if="locked" class="px-2 lg:px-4 pt-2">
      <VersionLockNotice
        :label="version.label"
        :state="version.state"
        :draft="draftVersion?.label || ''"
        :start="!!startFrom"
        :starting="starting"
        @open-draft="selectVersion(draftVersion)"
        @start-draft="startVersion"
      />
    </div>

    <!-- A page of one section takes the list column of CViewContainer, the
         width the projects list and other registers stop at -->
    <div
      class="flex-1 min-h-0 flex flex-col lg:flex-row lg:gap-4 p-2 lg:p-4"
      :class="{ 'c-view c-view--list': solo }"
    >
      <SectionNav
        v-if="!solo"
        :stage="navStage"
        :current="sectionKey"
        :current-sub="subKey"
        :counts="counts"
        :marks="marks"
        @select="goSection"
        @select-sub="goSub"
        @select-queue="goQueue"
      />

      <div
        class="relative flex-1 min-w-0 min-h-0 flex flex-col gap-3 lg:gap-4"
        data-test-id="section-pane"
      >
        <!-- The dependency graph opens over the section, its header included -->
        <BuildGraphPanel
          v-if="graphOpen && graphLinked"
          v-model:wide="graphWide"
          v-model:width="graphWidth"
          :project="project"
          :section="sectionKey"
          :item="graphItem"
          @close="graphOpen = false"
          @problems="graphProblems = $event"
        />
        <!-- Drawn once the section's code is in, so its header, toolbar and body
             arrive in one frame -->
        <template v-if="bodyReady">
          <!-- The section's header card stays put; the body scrolls -->
          <PaneHeader
            v-if="section && !itemOpen && !restricted"
            class="shrink-0 overflow-hidden"
            :class="solo ? 'rounded-xl' : 'rounded-t-none lg:rounded-t-xl'"
            :icon="look.icon"
            :tint="section.hue"
            :title="$t(look.labelKey)"
            :lead="paneLead?.text || headerLead"
            :named="solo"
          >
            <template v-if="phone || showViews" #actions>
              <!-- A phone's top bar has no tools, so the graph opens from here -->
              <GraphButton
                v-if="phone && graphLinked"
                compact
                :open="graphOpen"
                :problems="graphProblems"
                test-id="dependency-graph-open-phone"
                @toggle="graphOpen = !graphOpen"
              />
              <CSegmented
                v-if="!phone && showViews"
                option-value="key"
                :model-value="view"
                :options="viewOptions"
                test-id="view"
                @update:model-value="setView"
              />
            </template>
            <template #toolbar>
              <!-- The section's own approval gate, signed here -->
              <SectionGate
                v-if="sectionGate && !restricted"
                :project="project"
                :editable="isDraft"
                :gate="sectionGate"
              />
              <!-- A register's toolbar, under the title in the same card -->
              <div id="pane-toolbar" class="empty:hidden" />
            </template>
          </PaneHeader>

          <div class="relative flex-1 min-h-0 flex flex-col">
            <div
              class="flex-1 min-h-0 overflow-auto"
              :class="
                bare && !restricted
                  ? '[--c-card-gap:16px]'
                  : [
                      'border border-surface rounded-xl body-bg',
                      {
                        'rounded-t-none lg:rounded-t-xl':
                          !solo && (!section || itemOpen || restricted),
                      },
                    ]
              "
              data-test-id="pane-body"
            >
              <SectionPlaceholder
                v-if="restricted"
                icon="pi pi-lock"
                tint="slate"
                :title="$t('project.console.restricted.title')"
                :text="$t('project.console.restricted.text')"
                data-test-id="section-restricted"
              />
              <component
                :is="body"
                v-else-if="section && body"
                :key="`${project.projectID}-${stageKey}-${sectionKey}`"
                :project="project"
                :editable="isDraft"
                :members="members"
                :lead="lead"
                :view="phone ? 'cards' : view"
                v-bind="subProps"
              />
              <SectionPlaceholder
                v-else-if="section"
                :icon="look.icon"
                :tint="section.hue"
                :title="$t(look.labelKey)"
                :text="headerLead"
                :note="$t('project.console.placeholder')"
                data-test-id="section-placeholder"
              />
            </div>
          </div>
        </template>
      </div>
    </div>

    <CompanionModal :project="project" />
  </div>

  <CViewContainer v-else>
    <CLoadingState v-if="loading || (project && !stage)" data-test-id="project-loading" />
    <CEmptyState v-else>{{ $t('project.console.notFound') }}</CEmptyState>
  </CViewContainer>
</template>

<script setup>
import {
  components,
  hue,
  useAgentScreen,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
} from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { saveAs } from 'file-saver'
import BuildGraphPanel from '../components/BuildGraphPanel.vue'
import GraphButton from '../components/GraphButton.vue'
import PaneHeader from '../components/PaneHeader.vue'
import SectionPlaceholder from '../components/SectionPlaceholder.vue'
import SectionNav from '../components/SectionNav.vue'
import StageBar from '../components/StageBar.vue'
import TopbarTile from '@/components/TopbarTile.vue'
import TopbarActions from '../components/TopbarActions.vue'
import VersionLockNotice from '../components/VersionLockNotice.vue'
import MoreMenu from '../components/MoreMenu.vue'
import OperationsMenu from '../components/OperationsMenu.vue'
import ViewMenu from '../components/ViewMenu.vue'
import CompanionModal from '../companion/CompanionModal.vue'
import SectionGate from '../components/gates/SectionGate.vue'
import { useViewMode } from '../composables/useViewMode'
import {
  itemIsOpen,
  prefetchSectionBodies,
  sectionBody,
  sectionHasViews,
  sectionIsChainWide,
} from '../config/sectionBodies'
import { rolesHeldBy, waitsOn } from '../config/approvals'
import { dependencyGraph, openNode, problemCount } from '../config/resourceGraph'
import {
  GATE_STATE_ICON,
  gateRoute,
  sectionOfGate,
  stageGateState,
  stageOfGate,
} from '../config/gates'
import { moreMenuItems } from '../config/moreMenu'
import { projectColor, projectIcon, projectName } from '../config/projects'
import { userReads } from '../config/projectRoles'
import {
  landingSection,
  movedSection,
  paneLook,
  readableStage,
  readsSectionOf,
  sectionOf,
  sectionParam,
  soloStage,
  STAGES,
  stageByKey,
  subOf,
  withSignoff,
} from '../config/stages'
import {
  draftSource,
  landingFor,
  toVersion,
  useConsoleStore,
  versionLabel,
  workingVersion,
} from '../stores/console'

// The project shell: stage bar across the top, the stage's section menu on
// the left, the selected section in the pane. Live requests are worked in the
// Service Desk, which the top bar links to. `projectId` is one revision of a chain; the version picker
// moves between revisions. Route params carry the stage and section; with no
// stage the project lands per `landingFor`, an unknown stage falls back to
// Setup, a missing or unknown section to the stage's first. A page of one
// section (Publish, the change log) has no section in its route. A section
// with sub-items shows the one the `sub` query names.
const { CViewContainer, CEmptyState, CLoadingState, CSegmented } = components

const route = useRoute()
const router = useRouter()
const { t, te } = useI18n()
const store = useConsoleStore()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)

const loading = ref(false)
const loadedId = ref('')

const projectId = computed(() => String(route.params.projectId || ''))
const project = computed(() => store.projectById(projectId.value))
const stageKey = computed(() => String(route.params.stage || ''))
const stage = computed(() => stageByKey(stageKey.value))
const routeSection = computed(() => String(route.params.section || ''))
const section = computed(() => sectionOf(stage.value, routeSection.value))
// The section shown, by key; the route's when it names none of the stage's.
const sectionKey = computed(() => section.value?.key || routeSection.value)
const body = computed(() => sectionBody(stageKey.value, sectionKey.value))
// Whether the section body's code has loaded; see prefetchSectionBodies.
const bodyReady = ref(false)
watch(
  body,
  b => {
    bodyReady.value = !b?.__asyncLoader || !!b.__asyncResolved
    if (bodyReady.value) return
    const done = () => body.value === b && (bodyReady.value = true)
    b.__asyncLoader().then(done, done)
  },
  { immediate: true },
)
// An item open in the pane brings its own header card in place of the
// section's, naming the section under the item; see PanelHeader.
const itemOpen = computed(() => itemIsOpen(route.query))
// A built section lays its cards on the page with no frame round them; only
// a placeholder sits in the pane's frame.
const bare = computed(() => !!body.value)
// The section's sub-item, from the `sub` query; its first when none is named.
const subKey = computed(() => subOf(section.value, String(route.query.sub || ''))?.key || '')

// What the viewer's project roles let them read; see userReads.
const roles = computed(() => store.rolesFor(project.value))
const reads = area => userReads(roles.value, store.currentUserID, area)
const navStages = computed(() =>
  STAGES.map(s => readableStage(s, reads)).filter(s => s.sections.length),
)

// The project's stages, offered in the search while the project is open.
const $search = inject('$search', null)
watch(
  () => [navStages.value, project.value],
  () => {
    $search?.setPlaces?.(
      'project',
      project.value
        ? navStages.value.map(s => ({
            name: `${projectName(project.value, t)} › ${t(s.labelKey)}`,
            link: router.resolve({
              name: 'project.stage',
              params: { projectId: projectId.value, stage: s.key },
            }).fullPath,
            icon: s.icon,
            hue: s.hue,
          }))
        : [],
    )
  },
  { immediate: true },
)
onBeforeUnmount(() => $search?.setPlaces?.('project', []))
// The stage's approval-gate standing, its own gate's and its sections'; see
// stageGateState. 'none' while it carries no gate, or the gates are not in.
const signoffState = computed(() =>
  stageGateState(store.gatesFor(project.value)?.gates, stageKey.value),
)
const navStage = computed(() =>
  withSignoff(readableStage(stage.value, reads), signoffState.value !== 'none'),
)
// A page of one section has no menu and sits in a centred column.
const solo = computed(() => soloStage(stage.value))
// A section, or a whole stage, the roles hide: the pane says so in its place.
const restricted = computed(() =>
  section.value
    ? !readsSectionOf(stage.value, section.value, reads)
    : !!stage.value && !navStage.value.sections.length,
)

const versions = computed(() => store.versionsFor(project.value))
// A name longer than the 10rem it may shrink to wraps there in a narrow top
// bar; a shorter one keeps one line at its own width.
// The name, icon and colour the Project Summary holds while they are edited,
// shown in the top bar before they are saved; null while it is closed.
const summaryPreview = ref(null)
provide('projectSummaryPreview', summaryPreview)
watch(projectId, () => (summaryPreview.value = null))

// What the top bar shows: the project, with the Summary's unsaved look over it.
const shown = computed(() => {
  const p = project.value
  const edit = summaryPreview.value
  if (!p || !edit) return p
  return { meta: { ...p.meta, short: edit.name, icon: edit.icon, color: edit.color } }
})
const shownName = computed(() => projectName(shown.value, t))
const nameWraps = computed(() => shownName.value.length > 16)
const version = computed(() => (project.value ? toVersion(project.value) : null))
const members = computed(() => store.membersFor(project.value))
const isDraft = computed(() => version.value?.state === 'draft')

// What the Assistant sees of the project open here: which one, which version,
// and where in it the person is, by the names the screen shows.
useAgentScreen(() => {
  const p = project.value
  if (!p) return null
  const sub = subOf(section.value, subKey.value)
  return {
    kind: 'project',
    projectID: p.projectID,
    name: p.meta?.short || p.handle || undefined,
    versionState: version.value?.state || undefined,
    stage: stage.value ? t(stage.value.labelKey) : stageKey.value || undefined,
    section: section.value ? t(section.value.labelKey) : sectionKey.value || undefined,
    item: sub ? t(sub.labelKey) : undefined,
  }
})

// The gates are read again on every section switch, so an edit elsewhere
// that lapsed a sign-off shows; the roles say what the viewer may do on one.
watch(
  () => [project.value?.projectID, stageKey.value, sectionKey.value],
  ([id]) => {
    if (!id) return
    store.loadRoles(project.value).catch(() => {})
    if (stageKey.value === 'manage') store.loadApprovals(project.value, true).catch(() => {})
    store.loadGates(project.value).catch(() => {})
  },
  { immediate: true },
)

provide(
  'projectPaneSection',
  computed(() =>
    section.value
      ? { label: t(section.value.labelKey), icon: section.value.icon, hue: section.value.hue }
      : null,
  ),
)

// The description a mounted section body sets in place of its lead; see SectionLead.
const paneLead = ref(null)
provide('projectPaneLead', paneLead)

// A register's toolbar renders in the header card, held while the list scrolls.
provide('projectPaneToolbar', '#pane-toolbar')
provide('projectPaneActions', '#pane-actions')

// Off while the section body shows something with no list view of its own.
const paneViews = ref(true)
provide('projectPaneViews', paneViews)

// Cards or list, per register; the toggle hides while an item is open.
const { mode: view, setMode: setView } = useViewMode(sectionKey)
const chainWide = computed(() => sectionIsChainWide(stageKey.value, sectionKey.value))

// The shown version cannot be edited, outside the chain-wide sections; the
// lock band names it and opens the chain's draft, when there is one.
const locked = computed(() => !!version.value && !isDraft.value && !chainWide.value)
const draftVersion = computed(() => versions.value.find(v => v.state === 'draft') || null)

// The live version the chain's next draft starts from: there while the chain
// has no draft and the viewer may revise it.
const startFrom = computed(() => draftSource(versions.value, store.projectById))

// Below sm a register always shows cards; the remembered mode is kept for wider screens.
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

// The other sections' code, fetched once the browser is idle.
onMounted(() => {
  const idle = window.requestIdleCallback?.bind(window) || (fn => setTimeout(fn, 200))
  idle(() => prefetchSectionBodies())
})

// The dependency graph, opened from the top bar on every screen of a
// version with links, and kept open, as wide and at the width it was dragged
// to, across sections; its problems counted on the button, fetched again on
// each section.
const graphOpen = ref(false)
const graphProblems = ref(0)
// Whether the version has any links to draw; the graph is offered only then.
const graphLinked = ref(false)
const graphWide = ref(false)
const graphWidth = ref(null)
const graphItem = computed(() => openNode(sectionKey.value, route.query))
watch(graphOpen, open => open || (graphWide.value = false))
watch(graphLinked, linked => linked || (graphOpen.value = false))
watch(
  () => [project.value?.projectID, sectionKey.value],
  async ([id]) => {
    if (!id) {
      graphProblems.value = 0
      graphLinked.value = false
      return
    }
    try {
      const graph = await $SystemAPI.projectGraph({ projectID: String(id) })
      if (String(project.value?.projectID) !== String(id)) return
      const drawn = dependencyGraph(graph)
      graphProblems.value = problemCount(drawn)
      graphLinked.value = drawn.edges.length > 0
    } catch {
      graphProblems.value = 0
      graphLinked.value = true
    }
  },
  { immediate: true },
)

// A published or archived version's requests are worked in the Service Desk,
// so its Manage has no list to show as cards or rows.
const showViews = computed(
  () =>
    sectionHasViews(stageKey.value, sectionKey.value) &&
    paneViews.value &&
    !itemOpen.value &&
    !(stageKey.value === 'manage' && !isDraft.value),
)
const viewOptions = computed(() => [
  { key: 'cards', label: t('project.console.views.cards'), icon: 'pi pi-th-large' },
  { key: 'list', label: t('project.console.views.list'), icon: 'pi pi-list' },
])

const hasManageNav = key => key === 'manage'

// Manage's badges: what My work and each category hold of the draft's test
// requests, and how many gate requests wait on this person on the version
// shown.
const approvalsWaiting = computed(() => {
  const items = store.approvalsFor(project.value, true)
  if (!items) return 0
  const version = String(project.value?.projectID || '')
  const me = rolesHeldBy(store.rolesFor(project.value), store.currentUserID)
  return items.filter(
    r => (!version || String(r.versionID) === version) && waitsOn(r, store.currentUserID, me),
  ).length
})

// The section's own approval gate, signed in its header.
const sectionGate = computed(
  () =>
    store
      .gatesFor(project.value)
      ?.gates.find(g => g.key === `${stageKey.value}.${sectionKey.value}`) || null,
)

// The marks at the end of a section's row: the Sign-off's the stage's gate
// standing, a gated section's its own gate's.
const MARK_TONE = {
  signed: hue('teal').text,
  awaiting: hue('amber').text,
  'sent-back': hue('rose').text,
  lapsed: hue('rose').text,
  'not-requested': 'text-muted-color',
}
const markOf = state => ({
  state,
  icon: GATE_STATE_ICON[state],
  tone: MARK_TONE[state],
  label: t(`project.console.gates.states.${state}`),
})
const marks = computed(() => {
  if (signoffState.value === 'none') return {}
  const gates = (store.gatesFor(project.value)?.gates || []).filter(
    g => stageOfGate(g.key) === stageKey.value && sectionOfGate(g.key),
  )
  return {
    ...Object.fromEntries(gates.map(g => [sectionOfGate(g.key), markOf(g.state)])),
    signoff: markOf(signoffState.value),
  }
})

const counts = computed(() =>
  hasManageNav(stageKey.value)
    ? {
        ...(isDraft.value ? store.manageCounts(project.value) : {}),
        ...(approvalsWaiting.value ? { approvals: approvalsWaiting.value } : {}),
      }
    : {},
)

// The project's compose namespace, opened by ID.
const namespaceRoute = computed(() => {
  const id = String(project.value?.config?.namespaceID || '')
  return id && id !== '0' ? `/compose/namespace/${id}` : ''
})

const lead = computed(() =>
  section.value && te(section.value.leadKey)
    ? t(section.value.leadKey, { project: projectName(project.value, t) })
    : '',
)

// The pane header's icon, title and lead, as the section's menu row names it.
const look = computed(() => paneLook(section.value, subKey.value))
const headerLead = computed(() =>
  look.value.leadKey !== section.value?.leadKey && te(look.value.leadKey)
    ? t(look.value.leadKey, { project: projectName(project.value, t) })
    : lead.value,
)

const go = (stageKey, sectionKey, replace = false, id = projectId.value, query = undefined) => {
  const params = { projectId: id, stage: stageKey }
  const section = sectionParam(stageKey, sectionKey)
  if (section) params.section = section
  return router[replace ? 'replace' : 'push']({ name: 'project.stage', params, query })
}

const goStage = key => go(key)
const goSection = key => go(stageKey.value, key)

// What a section with sub-items is told: the one shown, and how to show another.
const subProps = computed(() => (subKey.value ? { sub: subKey.value, onSelectSub: goSub } : {}))

const goSub = key => go(stageKey.value, sectionKey.value, false, projectId.value, { sub: key })

// A queue row: its category, showing that queue.
const goQueue = (key, queue) => go(stageKey.value, key, false, projectId.value, { sub: queue })

// The Service Desk, showing this project's live requests.
const deskRoute = computed(() => ({
  name: 'desk',
  query: { project: store.rootOf(project.value) },
}))

// Compliance, showing what this project owes its regulators.
const complianceRoute = computed(() => ({
  name: 'compliance',
  params: { section: 'overview' },
  query: { project: store.rootOf(project.value) },
}))

const goVersions = () => {
  const working = workingVersion(versions.value)
  if (working) go('setup', undefined, false, working.id)
}

const selectVersion = v => {
  if (v.id !== projectId.value) go(stageKey.value, sectionKey.value, false, v.id)
}

// Deletes the open draft, or the project when it is its only version, once
// confirmed; then opens the version the draft was made from, or the list.
const { confirmDelete } = useConfirmDelete()
const deleteVersion = () => {
  const p = project.value
  if (!p || !deletes.value) return
  const whole = deletes.value === 'project'
  const label = versionLabel(p)
  const name = projectName(p, t)
  const parent = store.projectById(p.parentRevisionID)
  confirmDelete({
    header: whole
      ? t('project.console.version.deleteProject')
      : t('project.console.version.deleteHeader', { version: label }),
    message: whole
      ? t('project.console.version.deleteProjectConfirm', { version: label, name })
      : t('project.console.version.deleteConfirm', {
          version: label,
          name,
          next: parent ? versionLabel(parent) : t('project.console.version.current'),
        }),
    onConfirm: async () => {
      try {
        const next = await store.deleteVersion(p)
        if (!next) {
          $toast?.toastSuccess?.(t('project.console.version.projectDeleted', { name }))
          return router.push({ name: 'project.list' })
        }
        $toast?.toastSuccess?.(t('project.console.version.deleted', { version: label }))
        await go(stageKey.value, sectionKey.value, false, String(next.projectID))
      } catch (err) {
        $toast?.toastErrorHandler(t('project.console.version.deleteFailed'))(err)
      }
    },
  })
}

// Starts the chain's next draft and opens it on the section shown.
const starting = ref(false)
const startVersion = async () => {
  const live = startFrom.value
  if (!live || starting.value) return
  starting.value = true
  try {
    const draft = await store.startVersion(live)
    $toast?.toastSuccess?.(t('project.console.version.started', { version: versionLabel(draft) }))
    await go(stageKey.value, sectionKey.value, false, String(draft.projectID))
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.version.startFailed'))(err)
  } finally {
    starting.value = false
  }
}

// The open version, saved as a bundle (.zip) named by handle and version: the
// project package and the files it reads. A failed export comes back as JSON.
const exportVersion = async () => {
  const p = project.value
  if (!p) return
  try {
    const res = await $SystemAPI.api().request({
      method: 'get',
      responseType: 'blob',
      url: $SystemAPI.projectExportPackageBundleEndpoint({ projectID: String(p.projectID) }),
    })
    const blob = res.data
    if ((blob.type || '').includes('json')) {
      const body = JSON.parse(await blob.text())
      throw new Error(body?.error?.message || t('project.console.version.exportFailed'))
    }
    const base = `${p.handle || 'project'}-v${(Number(p.revision) || 0) + 1}`
    saveAs(blob, `${base.replace(/[/\\?%*:|"<>]/g, '')}.zip`)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.version.exportFailed'))(err)
  }
}

// The topbar's More options: the open version's export, its permissions for
// whoever may grant them, and the project pages the viewer's roles read.
const rbac = useRBACStore()
const { open: openPermissions } = usePermissions()
// What the open version's Delete takes, for whoever may delete the project:
// the project when the version is its chain's only one, else a draft (the
// chain's first version is never one once there are more).
const deletes = computed(() => {
  const p = project.value
  if (!p?.canDeleteProject || !store.hasVersions(store.rootOf(p))) return ''
  if (versions.value.length <= 1) return 'project'
  return isDraft.value ? 'version' : ''
})

const moreGroups = computed(() =>
  moreMenuItems({
    version: version.value?.label || '',
    canGrant: rbac.can('system/', 'grant'),
    reads,
    deletes: deletes.value,
  }),
)
const onMore = item => {
  if (item.key === 'export') return exportVersion()
  if (item.key === 'delete') return deleteVersion()
  if (item.key === 'permissions') {
    const name = projectName(project.value, t)
    return openPermissions({
      resource: `corteza::system:project/${projectId.value}`,
      title: name,
      target: name,
    })
  }
  return go(item.stage, item.section)
}

watch(
  projectId,
  async id => {
    if (!id) return
    loading.value = true
    try {
      await store.fetchProject(id)
      loadedId.value = id
    } catch (err) {
      console.error('Failed to load project', err)
    } finally {
      loading.value = false
    }
  },
  { immediate: true },
)

watch(
  [stageKey, project],
  ([key, p]) => {
    if (hasManageNav(key) && p) store.loadManageCounts(p)
  },
  { immediate: true },
)

// Normalise the route: no stage → the landing, once the chain's versions are
// known; unknown stage → setup; a gate named in Setup › Approval Gates'
// `panel` → where it is signed; no section → the first one, and a section
// that moved → the one that holds it now.
watch(
  [stageKey, stage, section, project, loadedId],
  () => {
    if (!project.value) return
    if (!stageKey.value) {
      if (loadedId.value !== projectId.value) return
      const landing = landingFor(versions.value)
      return landing && go(landing.stage, undefined, true, landing.id)
    }
    if (section.value?.deskOnly)
      return router.replace({
        name: 'desk',
        params: { section: sectionKey.value },
        query: { ...deskRoute.value.query, version: projectId.value },
      })
    if (stageKey.value === 'operations')
      return router.replace({
        ...deskRoute.value,
        params: { section: sectionKey.value || undefined },
      })
    if (!stage.value) return go('setup', undefined, true)
    if (stageKey.value === 'setup' && sectionKey.value === 'gates' && route.query.panel)
      return router.replace(gateRoute(projectId.value, String(route.query.panel)))
    const moved = !section.value && movedSection(stage.value.key, sectionKey.value)
    if (moved) return go(moved[0], moved[1], true, projectId.value, route.query)
    if (!section.value) {
      const landing = landingSection(navStage.value, sectionKey.value)
      if (landing) return go(stage.value.key, landing, true, projectId.value, route.query)
    }
  },
  { immediate: true },
)
</script>
