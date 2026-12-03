<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('project.console.landing.title') }}</span>
  </Teleport>

  <Teleport to="#topbar-tools" defer>
    <Button
      :label="$t('project.console.landing.globalAdmin')"
      icon="pi pi-cog"
      size="small"
      data-test-id="landing-global-admin"
      @click="router.push('/admin')"
    />
  </Teleport>

  <CViewContainer width="list">
    <div
      class="w-full max-w-7xl mx-auto h-full min-h-0 flex flex-col gap-3 lg:gap-4"
      data-test-id="landing"
    >
      <template v-if="tab === 'projects'">
        <!-- The header card stays put; the body scrolls -->
        <PaneHeader
          class="shrink-0 overflow-hidden"
          :icon="projectKind.icon"
          :tint="projectKind.hue"
          :title="$t('project.console.landing.title')"
          :lead="$t(`project.console.landing.blurb.${tab}`)"
        >
          <template #actions>
            <CSegmented
              option-value="key"
              v-if="!phone"
              :model-value="view"
              :options="viewOptions"
              test-id="landing-view"
              @update:model-value="setView"
            />
          </template>
          <template #toolbar>
            <div id="landing-toolbar" class="empty:hidden" />
          </template>
        </PaneHeader>

        <SectionLead>
          <span
            v-if="!loading"
            class="text-xs text-muted-color whitespace-nowrap"
            data-test-id="landing-count"
          >
            {{ $t('project.console.landing.showing', { count: projects.length }, projects.length) }}
          </span>
        </SectionLead>

        <RegisterToolbar
          v-model:filter="filter"
          v-model:query="query"
          :filters="filters"
          :search-placeholder="$t('project.list.searchPlaceholder')"
          test-id="landing"
        >
          <template #actions>
            <Button
              v-if="canCreateProject"
              :label="$t('project.console.landing.add')"
              icon="pi pi-plus"
              size="small"
              data-test-id="landing-add"
              :loading="creating"
              @click="openCreate"
            />
            <Button
              v-if="canImportProject"
              :label="$t('project.console.landing.install')"
              icon="pi pi-upload"
              severity="secondary"
              size="small"
              data-test-id="landing-install"
              @click="installing = true"
            />
          </template>
        </RegisterToolbar>

        <InstallPackageDialog
          v-model:visible="installing"
          :projects="installTargets"
          @installed="onInstalled"
        />

        <div class="flex-1 min-h-0 overflow-y-auto" data-test-id="landing-scroll">
          <CPanel v-if="shownView === 'list'" flush>
            <DataTable
              :pt="LIST_PT"
              :value="pending ? [] : projects"
              data-key="projectID"
              row-hover
              :row-class="() => 'cursor-pointer'"
              data-test-id="project-table"
              @row-click="openProject($event.data)"
            >
              <Column :header="$t('project.console.landing.columns.project')">
                <template #body="{ data: p }">
                  <CEntityLabel
                    lift
                    size="sm"
                    :icon="projectIcon(p)"
                    :hue="projectColor(p)"
                    :title="projectName(p, $t)"
                    :data-test-id="`project-row-${p.projectID}`"
                  >
                    <template #title>
                      <span class="flex flex-col gap-1">
                        {{ projectName(p, $t) }}
                        <CLabelList :labels="p.labels" />
                      </span>
                    </template>
                    <template v-if="p.meta.description" #subtitle>
                      <CMarkdownLine :source="p.meta.description" />
                    </template>
                  </CEntityLabel>
                </template>
              </Column>
              <Column :header="$t('project.console.landing.columns.status')">
                <template #body="{ data: p }">
                  <div class="flex flex-col items-start gap-1">
                    <StatusPill :tone="projectStatus(p).tone">{{ statusLabel(p) }}</StatusPill>
                    <span
                      v-if="store.draftFor(p)"
                      class="text-caption whitespace-nowrap"
                      :data-test-id="`project-draft-${p.projectID}`"
                    >
                      {{
                        $t('project.console.card.draftInProgress', {
                          draft: versionLabel(store.draftFor(p)),
                        })
                      }}
                    </span>
                  </div>
                </template>
              </Column>
              <Column :header="$t('project.console.landing.columns.members')">
                <template #body="{ data: p }">
                  <CAvatarStack
                    :people="people(p)"
                    :label="
                      $t(
                        'project.console.card.members',
                        { count: people(p).length },
                        people(p).length,
                      )
                    "
                  />
                </template>
              </Column>
              <Column :header="$t('project.console.landing.columns.updated')">
                <template #body="{ data: p }">
                  <span class="text-sm text-muted-color whitespace-nowrap">
                    {{ relativeTime(lastChangeOf(p, store.lastActionOf(p)), locale) }}
                  </span>
                </template>
              </Column>
              <Column class="w-px">
                <template #header>
                  <span class="sr-only">{{ $t('project.console.landing.columns.actions') }}</span>
                </template>
                <template #body="{ data: p }">
                  <span class="flex justify-end" @click.stop @keydown.stop>
                    <ProjectMenu :project="p" @select="openLog" />
                  </span>
                </template>
              </Column>
              <template #empty>
                <CTableSkeleton v-if="pending" />
                <CEmptyState v-else bare data-test-id="landing-empty">
                  {{ emptyText }}
                  <template v-if="canCreateProject && !store.scopeCounts.all" #action>
                    <Button
                      :label="$t('project.console.landing.add')"
                      icon="pi pi-plus"
                      size="small"
                      data-test-id="landing-empty-add"
                      :loading="creating"
                      @click="openCreate"
                    />
                  </template>
                </CEmptyState>
              </template>
            </DataTable>
          </CPanel>

          <CCardGrid
            v-else-if="pending"
            :min-width="CARD_MIN_WIDTH"
            :max-columns="CARD_COLUMNS"
            loading
          />

          <CEmptyState v-else-if="!projects.length" data-test-id="landing-empty">
            {{ emptyText }}
            <template v-if="canCreateProject && !store.scopeCounts.all" #action>
              <Button
                :label="$t('project.console.landing.add')"
                icon="pi pi-plus"
                size="small"
                data-test-id="landing-empty-add"
                :loading="creating"
                @click="openCreate"
              />
            </template>
          </CEmptyState>

          <CCardGrid
            v-else
            :min-width="CARD_MIN_WIDTH"
            :max-columns="CARD_COLUMNS"
            data-test-id="project-grid"
          >
            <ProjectCard
              v-for="p in projects"
              :key="p.projectID"
              :project="p"
              :members="store.membersFor(p)"
              :last-action="store.lastActionOf(p)"
              @open="openProject"
              @select="openLog"
            />
          </CCardGrid>
        </div>
      </template>

      <!-- All members; nothing opens it -->
      <CPanel
        v-else
        :title="$t('project.console.members.title')"
        flush
        class="flex-1 min-h-0 overflow-auto"
      >
        <DataTable :pt="LIST_PT" :value="orgPeople" data-test-id="members-table">
          <Column :header="$t('project.console.members.columns.name')">
            <template #body="{ data }">
              <div class="flex items-center gap-3">
                <CUserAvatar
                  :userID="data.id"
                  :name="data.name"
                  :hidden="data.hidden"
                  size="lg"
                  tooltip=""
                />
                <div class="min-w-0">
                  <div class="text-sm font-medium text-color">
                    {{ data.name }}
                    <span v-if="data.id === store.currentUserID" class="text-muted-color">
                      · {{ $t('project.console.members.you') }}
                    </span>
                  </div>
                  <div class="text-xs text-muted-color">{{ data.email }}</div>
                </div>
              </div>
            </template>
          </Column>
          <Column :header="$t('project.console.members.columns.role')">
            <template #body="{ data }">
              {{ data.roles.map(roleName).join(', ') }}
            </template>
          </Column>
          <Column :header="$t('project.console.members.columns.projects')">
            <template #body="{ data }">{{ data.projects }}</template>
          </Column>
          <Column :header="$t('project.console.members.columns.status')">
            <template #body="{ data }">
              <StatusPill :tone="data.suspended ? 'suspended' : 'live'">
                {{
                  $t(`project.console.members.status.${data.suspended ? 'suspended' : 'active'}`)
                }}
              </StatusPill>
            </template>
          </Column>
        </DataTable>
      </CPanel>
    </div>
  </CViewContainer>
</template>

<script setup>
import { components, resourceKind, useHeldLoading, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, provide, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import PaneHeader from '../components/PaneHeader.vue'
import ProjectCard from '../components/ProjectCard.vue'
import ProjectMenu from '../components/ProjectMenu.vue'
import InstallPackageDialog from '../components/packages/InstallPackageDialog.vue'
import RegisterToolbar from '../components/shared/RegisterToolbar.vue'
import SectionLead from '../components/shared/SectionLead.vue'
import { useProjectFace } from '../composables/useProjectFace'
import { useRoleText } from '../composables/useRoleText'
import { useViewMode } from '../composables/useViewMode'
import StatusPill from '../components/StatusPill.vue'
import {
  CARD_COLUMNS,
  CARD_MIN_WIDTH,
  LIST_PT,
  lastChangeOf,
  projectColor,
  projectIcon,
  projectName,
  projectStatus,
} from '../config/projects'
import { withNames } from '../config/people'
import { textMatches } from '../config/registerFilters'
import { sectionParam } from '../config/stages'
import { useConsoleStore, versionLabel } from '../stores/console'
import { relativeTime } from '../utils/time'

const projectKind = resourceKind('system:project')

// The landing: every project chain the user can reach, as cards or a list,
// filtered to mine or all, under a header card in the project sections' idiom.
// Opening one enters the shell on that chain's head; a new project starts
// empty on Setup. The All members table is kept but has no way in.
const {
  CAvatarStack,
  CUserAvatar,
  CViewContainer,
  CCardGrid,
  CEmptyState,
  CEntityLabel,
  CLabelList,
  CMarkdownLine,
  CPanel,
  CTableSkeleton,
  CSegmented,
} = components

const router = useRouter()
const { t, locale } = useI18n()
const { roleName } = useRoleText()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const rbac = useRBACStore()
const canCreateProject = computed(() => rbac.can('system/', 'project.create'))
const canImportProject = computed(() => rbac.can('system/', 'projects.import'))
// The empty list's text; it offers to start a project only to who may.
const emptyText = computed(() => {
  if (store.scopeCounts.all) {
    return canCreateProject.value
      ? t('project.console.landing.empty')
      : t('project.console.landing.emptyCannotCreate')
  }
  return canCreateProject.value
    ? t('project.console.landing.none')
    : t('project.console.landing.noneCannotCreate')
})

const tab = ref('projects')
const loading = ref(!store.loaded)
const pending = useHeldLoading(loading)

onMounted(() =>
  store
    .load()
    .then(() => {
      // Someone on no project yet still lands on something to open.
      if (store.scope === 'mine' && !store.scopeCounts.mine) store.setScope('all')
    })
    .catch(err => $toast?.toastErrorHandler(t('project.console.landing.loadFailed'))(err))
    .finally(() => {
      loading.value = false
    }),
)

// The register toolbar renders in the header card, as in the project shell.
provide('projectPaneToolbar', '#landing-toolbar')

const { mode: view, setMode: setView } = useViewMode('landing')

const viewOptions = computed(() => [
  { key: 'cards', label: t('project.console.views.cards'), icon: 'pi pi-th-large' },
  { key: 'list', label: t('project.console.views.list'), icon: 'pi pi-list' },
])

// Below sm the landing always shows cards; the remembered mode is kept for wider screens.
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

const shownView = computed(() => (phone.value ? 'cards' : view.value))

// Mine or all as the toolbar's one filter: set is mine, unset is all.
const filters = computed(() => [
  {
    key: 'scope',
    label: t('project.console.landing.filter.scope'),
    radio: true,
    all: t('project.console.landing.scopes.all'),
    allIcon: 'pi pi-th-large',
    allCount: store.scopeCounts.all,
    options: [
      {
        value: 'mine',
        label: t('project.console.landing.scopes.mine'),
        icon: 'pi pi-user',
        count: store.scopeCounts.mine,
      },
    ],
  },
])

const filter = computed({
  get: () => ({ scope: store.scope === 'mine' ? 'mine' : '' }),
  set: value => store.setScope(value.scope || 'all'),
})

const query = ref('')

// The scoped projects whose name or description holds the search text.
const projects = computed(() =>
  store.scopedProjects.filter(p =>
    textMatches(query.value, projectName(p, t), p.meta?.description),
  ),
)

const { statusLabel, memberPeople } = useProjectFace()
const people = project => memberPeople(store.membersFor(project))
const orgPeople = computed(() => withNames(store.orgMembers, t('project.console.people.hidden')))

const openProject = project =>
  router.push({ name: 'project.open', params: { projectId: project.projectID } })

// A log picked from a card's ⋮ menu, opened in that version's shell.
const openLog = (project, { stage, section }) => {
  const params = { projectId: project.projectID, stage }
  const param = sectionParam(stage, section)
  if (param) params.section = param
  router.push({ name: 'project.stage', params })
}

const creating = ref(false)
const installing = ref(false)

// The live projects with no draft open, which a package may become the next version of.
const installTargets = computed(() =>
  store.heads.filter(p => p.status === 'active' && !store.draftFor(p)),
)

// An installed package opens on its Summary, as a new project does.
const onInstalled = async (project, missing = []) => {
  if (!project?.projectID) return
  $toast?.toastSuccess?.(
    t('project.console.packages.install.installed', { name: projectName(project, t) }),
  )
  if (missing.length) $toast?.toastWarning?.(missing.join('\n'))
  await store
    .load()
    .catch(err => $toast?.toastErrorHandler(t('project.console.landing.loadFailed'))(err))
  router.push({
    name: 'project.stage',
    params: { projectId: String(project.projectID), stage: 'setup', section: 'summary' },
  })
}

// A new project starts unnamed and without an icon, and opens on its Summary,
// where it is named.
const openCreate = async () => {
  if (creating.value) return
  creating.value = true
  try {
    const project = await store.create({})
    router.push({
      name: 'project.stage',
      params: { projectId: project.projectID, stage: 'setup', section: 'summary' },
    })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.newProject.failed'))(err)
  } finally {
    creating.value = false
  }
}
</script>
