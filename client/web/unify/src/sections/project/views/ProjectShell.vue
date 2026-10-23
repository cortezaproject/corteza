<template>
  <Teleport to="#topbar-title" defer>
    <span v-if="project" class="flex items-center gap-3 min-w-0" data-test-id="topbar-project">
      <span
        class="w-9 h-9 rounded-lg grid place-items-center shrink-0 text-base"
        :class="projectTile(project)"
      >
        <i :class="projectIcon(project)" />
      </span>
      <span
        class="max-w-2xl break-words text-lg font-semibold leading-tight text-color"
        :class="nameWraps ? 'min-w-40 whitespace-normal' : 'whitespace-nowrap'"
        data-test-id="topbar-project-name"
      >
        {{ project.name }}
      </span>
      <span v-if="version" hidden data-test-id="topbar-project-version">· {{ version.label }}</span>
      <TopbarActions
        class="ml-2"
        data-title-exclude
        :versions="versions"
        :current="version"
        :mode="isOperations ? 'operations' : 'versions'"
        @operations="goOperations"
        @versions="goVersions"
        @select-version="selectVersion"
      />
    </span>
  </Teleport>

  <Teleport to="#topbar-tools" defer>
    <ViewMenu
      v-if="project"
      :namespace-href="namespaceHref"
      :project-id="String(project.projectID)"
    />
  </Teleport>

  <div
    v-if="project && stage"
    class="h-full flex flex-col bg-emphasis"
    data-test-id="project-shell"
  >
    <StageBar
      v-if="!isOperations"
      :stages="navStages"
      :current="stageKey"
      :can-publish="isDraft"
      :signoff="signoff"
      @select="goStage"
    />

    <div class="flex-1 min-h-0 flex flex-col lg:flex-row lg:gap-4 p-2 lg:p-4">
      <SectionNav
        :stage="navStage"
        :current="sectionKey"
        :current-sub="subKey"
        :counts="counts"
        @select="goSection"
        @select-sub="goSub"
      />

      <div class="flex-1 min-w-0 min-h-0 flex flex-col gap-3 lg:gap-4" data-test-id="section-pane">
        <!-- Drawn once the section's code is in, so its header, toolbar and body
             arrive in one frame -->
        <template v-if="bodyReady">
          <!-- The section's header card stays put; the body scrolls -->
          <div
            v-if="section && !itemOpen && !restricted"
            class="shrink-0 bg-surface border border-surface rounded-xl rounded-t-none lg:rounded-t-xl overflow-hidden"
            data-test-id="pane-top"
          >
            <PaneHeader
              :icon="section.icon"
              :tint="section.hue"
              :title="$t(section.labelKey)"
              :lead="paneLead?.text || lead"
            >
              <template v-if="(showViews && !phone) || hasGraph" #actions>
                <Button
                  v-if="hasGraph"
                  :label="$t('project.console.graph.title')"
                  icon="pi pi-sitemap"
                  severity="secondary"
                  outlined
                  size="small"
                  :aria-pressed="graphOpen ? 'true' : 'false'"
                  data-test-id="dependency-graph-open"
                  @click="graphOpen = !graphOpen"
                />
                <ScopeSegment
                  v-if="showViews && !phone"
                  :model-value="view"
                  :options="viewOptions"
                  test-id="view"
                  @update:model-value="setView"
                />
              </template>
            </PaneHeader>

            <!-- A register's toolbar, under the title in the same card -->
            <div id="pane-toolbar" class="empty:hidden" />
          </div>

          <div class="relative flex-1 min-h-0 flex flex-col">
            <BuildGraphPanel
              v-if="graphOpen && hasGraph"
              v-model:wide="graphWide"
              :project="project"
              @close="graphOpen = false"
            />
            <div
              class="flex-1 min-h-0 overflow-auto"
              :class="
                bare && !restricted
                  ? '[--c-card-gap:16px]'
                  : [
                      'border border-surface rounded-xl body-bg',
                      { 'rounded-t-none lg:rounded-t-xl': !section || itemOpen || restricted },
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
                :icon="section.icon"
                :tint="section.hue"
                :title="$t(section.labelKey)"
                :text="lead"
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
    <div
      v-if="loading || (project && !stage)"
      class="flex justify-center py-16"
      data-test-id="project-loading"
    >
      <ProgressSpinner />
    </div>
    <CEmptyState v-else>{{ $t('project.console.notFound') }}</CEmptyState>
  </CViewContainer>
</template>

<script setup>
import { components, useAgentScreen } from '@planetcrust/human-vue'
import { computed, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import BuildGraphPanel from '../components/BuildGraphPanel.vue'
import PaneHeader from '../components/PaneHeader.vue'
import ScopeSegment from '../components/ScopeSegment.vue'
import SectionPlaceholder from '../components/SectionPlaceholder.vue'
import SectionNav from '../components/SectionNav.vue'
import StageBar from '../components/StageBar.vue'
import TopbarActions from '../components/TopbarActions.vue'
import ViewMenu from '../components/ViewMenu.vue'
import CompanionModal from '../companion/CompanionModal.vue'
import { useViewMode } from '../composables/useViewMode'
import {
  itemIsOpen,
  prefetchSectionBodies,
  sectionBody,
  sectionHasGraph,
  sectionHasViews,
  sectionIsBare,
  sectionIsChainWide,
} from '../config/sectionBodies'
import { rolesHeldBy, waitsOn } from '../config/approvals'
import { stageSignoff } from '../config/gates'
import { projectIcon, projectTile } from '../config/projects'
import { userReads } from '../config/projectRoles'
import {
  landingSection,
  readableStage,
  readsSectionOf,
  STAGES,
  stageByKey,
  subOf,
} from '../config/stages'
import {
  landingFor,
  operationsVersion,
  toVersion,
  useConsoleStore,
  workingVersion,
} from '../stores/console'

// The project shell in its two modes. Versions: stage bar across the top,
// the stage's section menu on the left, the selected section in the pane.
// Operations (stage `operations`): the live version's Manage sections with
// no stage bar, or the draft's while nothing is live. `projectId` is one revision of a chain; the version picker
// moves between revisions. Route params carry the stage and section; with no
// stage the project lands per `landingFor`, an unknown stage falls back to
// Setup, a missing section to the stage's first. A section with sub-items
// shows the one the `sub` query names.
const { CViewContainer, CEmptyState } = components

const route = useRoute()
const router = useRouter()
const { t, te } = useI18n()
const store = useConsoleStore()

const loading = ref(false)
const loadedId = ref('')

const projectId = computed(() => String(route.params.projectId || ''))
const project = computed(() => store.projectById(projectId.value))
const stageKey = computed(() => String(route.params.stage || ''))
const stage = computed(() => stageByKey(stageKey.value))
const sectionKey = computed(() => String(route.params.section || ''))
const section = computed(() => stage.value?.sections.find(s => s.key === sectionKey.value) || null)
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
const bare = computed(() => !!body.value && sectionIsBare(stageKey.value, sectionKey.value))
// The section's sub-item, from the `sub` query; its first when none is named.
const subKey = computed(() => subOf(section.value, String(route.query.sub || ''))?.key || '')

// What the viewer's project roles let them read; see userReads.
const roles = computed(() => store.rolesFor(project.value))
const reads = area => userReads(roles.value, store.currentUserID, area)
const navStages = computed(() =>
  STAGES.map(s => readableStage(s, reads)).filter(s => s.sections.length),
)
const navStage = computed(() => readableStage(stage.value, reads))
// A section, or a whole stage, the roles hide: the pane says so in its place.
const restricted = computed(() =>
  section.value
    ? !readsSectionOf(stage.value, section.value, reads)
    : !!stage.value && !navStage.value.sections.length,
)

const versions = computed(() => store.versionsFor(project.value))
// A name longer than the 10rem it may shrink to wraps there in a narrow top
// bar; a shorter one keeps one line at its own width.
const nameWraps = computed(() => (project.value?.name || '').length > 16)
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
    name: p.meta?.name || p.handle || undefined,
    versionState: version.value?.state || undefined,
    stage: stage.value ? t(stage.value.labelKey) : stageKey.value || undefined,
    section: section.value ? t(section.value.labelKey) : sectionKey.value || undefined,
    item: sub ? t(sub.labelKey) : undefined,
  }
})

// Each stage's approval-gate standing on the open version, read again on
// every section switch so an edit elsewhere that lapsed a sign-off shows;
// the roles say what the viewer may do on a gate.
const signoff = computed(() => stageSignoff(store.gatesFor(project.value)?.gates))

watch(
  () => [project.value?.projectID, stageKey.value, sectionKey.value],
  ([id]) => {
    if (!id) return
    store.loadRoles(project.value).catch(() => {})
    if (['manage', 'operations'].includes(stageKey.value))
      store.loadApprovals(project.value, true).catch(() => {})
    if (stageKey.value !== 'operations') store.loadGates(project.value).catch(() => {})
  },
  { immediate: true },
)

const isOperations = computed(() => stageKey.value === 'operations')
const versionState = computed(() =>
  version.value?.state === 'active'
    ? t('project.console.version.current')
    : t(`project.console.version.${version.value?.state}`),
)
// An item open in the pane brings its own header band in place of the
// section's, naming the section under the item; see PanelHeader.
const itemOpen = computed(() => itemIsOpen(route.query))
provide(
  'projectPaneSection',
  computed(() =>
    section.value
      ? { label: t(section.value.labelKey), icon: section.value.icon, hue: section.value.hue }
      : null,
  ),
)

// A bare section's open item draws its own cards; see PanelHeader and PanelBody.
provide('projectPaneBare', bare)

// The description a mounted section body sets in place of its lead; see SectionLead.
const paneLead = ref(null)
provide('projectPaneLead', paneLead)

// A register's toolbar renders in the header card, held while the list scrolls.
provide('projectPaneToolbar', '#pane-toolbar')

// Cards or list, per register; the toggle hides while an item is open.
const { mode: view, setMode: setView } = useViewMode(sectionKey)
const chainWide = computed(() => sectionIsChainWide(stageKey.value, sectionKey.value))

// Why the shown version cannot be edited, for the pane and item headers'
// read-only pill; empty on a draft, in Operations and in chain-wide sections.
provide(
  'projectReadOnly',
  computed(() =>
    !isDraft.value && !isOperations.value && !chainWide.value
      ? t('project.console.readOnly', { version: version.value.label, state: versionState.value })
      : '',
  ),
)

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

// The dependency graph, opened from the section header and kept open, and
// as wide, across the sections that offer it.
const hasGraph = computed(() => sectionHasGraph(stageKey.value, sectionKey.value))
const graphOpen = ref(false)
const graphWide = ref(false)
watch(graphOpen, open => open || (graphWide.value = false))

const showViews = computed(
  () => sectionHasViews(stageKey.value, sectionKey.value) && !itemOpen.value,
)
const viewOptions = computed(() => [
  { key: 'cards', label: t('project.console.views.cards'), icon: 'pi pi-th-large' },
  { key: 'list', label: t('project.console.views.list'), icon: 'pi pi-list' },
])

const hasManageNav = key => key === 'manage' || key === 'operations'

// Manage's badges: what My work and each category hold on the version shown,
// and how many gate requests wait on this person — on that version, or under
// Operations in every version.
const approvalsWaiting = computed(() => {
  const items = store.approvalsFor(project.value, true)
  if (!items) return 0
  const version = isOperations.value ? '' : String(project.value?.projectID || '')
  const me = rolesHeldBy(store.rolesFor(project.value), store.currentUserID)
  return items.filter(
    r => (!version || String(r.versionID) === version) && waitsOn(r, store.currentUserID, me),
  ).length
})

// The desk's count badges, on the sections built so far.
const counts = computed(() =>
  hasManageNav(stageKey.value)
    ? Object.fromEntries(
        Object.entries({
          ...store.manageCounts(project.value),
          ...(approvalsWaiting.value ? { approvals: approvalsWaiting.value } : {}),
        }).filter(([key]) => sectionBody(stageKey.value, key)),
      )
    : {},
)

// The project's compose namespace, opened by ID.
const namespaceHref = computed(() => {
  const id = String(project.value?.config?.namespaceID || '')
  return id && id !== '0' ? router.resolve(`/compose/namespace/${id}`).href : ''
})

const lead = computed(() =>
  section.value && te(section.value.leadKey)
    ? t(section.value.leadKey, { project: project.value?.name })
    : '',
)

const go = (stageKey, sectionKey, replace = false, id = projectId.value) => {
  const params = { projectId: id, stage: stageKey }
  if (sectionKey) params.section = sectionKey
  return router[replace ? 'replace' : 'push']({ name: 'project.stage', params })
}

const goStage = key => go(key)
const goSection = key => go(stageKey.value, key)

// What a section with sub-items is told: the one shown, and how to show another.
const subProps = computed(() => (subKey.value ? { sub: subKey.value, onSelectSub: goSub } : {}))

const goSub = key =>
  router.push({
    name: 'project.stage',
    params: { projectId: projectId.value, stage: stageKey.value, section: sectionKey.value },
    query: { sub: key },
  })

const goOperations = () => {
  const target = operationsVersion(versions.value)
  if (target) go('operations', undefined, false, target.id)
}

const goVersions = () => {
  const working = workingVersion(versions.value)
  if (working) go('setup', undefined, false, working.id)
}

const selectVersion = v => {
  if (v.id !== projectId.value) go(stageKey.value, sectionKey.value, false, v.id)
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
// known; unknown stage → setup; no section → the first one, and a section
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
    if (!stage.value) return go('setup', undefined, true)
    if (!section.value) {
      const landing = landingSection(navStage.value, sectionKey.value)
      if (landing) return go(stage.value.key, landing, true)
    }
  },
  { immediate: true },
)
</script>
