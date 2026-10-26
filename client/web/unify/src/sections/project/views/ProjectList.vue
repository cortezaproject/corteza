<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('project.console.landing.title') }}</span>
  </Teleport>

  <CViewContainer width="list">
    <div
      class="w-full max-w-7xl mx-auto h-full min-h-0 flex flex-col gap-3 lg:gap-4"
      data-test-id="landing"
    >
      <template v-if="tab === 'projects'">
        <!-- The header card stays put; the body scrolls -->
        <div
          class="shrink-0 bg-surface border border-surface rounded-xl overflow-hidden"
          data-test-id="landing-top"
        >
          <PaneHeader
            :icon="projectKind.icon"
            :tint="projectKind.hue"
            :title="$t('project.console.landing.title')"
            :lead="$t(`project.console.landing.blurb.${tab}`)"
          >
            <template #actions>
              <Button
                :label="$t('project.console.landing.globalAdmin')"
                icon="pi pi-cog"
                size="small"
                severity="secondary"
                outlined
                data-test-id="landing-global-admin"
                @click="router.push('/admin')"
              />
              <ScopeSegment
                v-if="!phone"
                :model-value="view"
                :options="viewOptions"
                test-id="landing-view"
                @update:model-value="setView"
              />
            </template>
          </PaneHeader>

          <div id="landing-toolbar" class="empty:hidden" />
        </div>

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
              :label="$t('project.console.landing.add')"
              icon="pi pi-plus"
              size="small"
              data-test-id="landing-add"
              @click="openCreate"
            />
          </template>
        </RegisterToolbar>

        <div class="flex-1 min-h-0 overflow-y-auto" data-test-id="landing-scroll">
          <CCardGrid
            v-if="loading"
            :min-width="CARD_MIN_WIDTH"
            :max-columns="CARD_COLUMNS"
            loading
          />

          <CEmptyState v-else-if="!projects.length" data-test-id="landing-empty">
            <div v-if="!store.scopeCounts.all" class="flex flex-col items-center gap-3">
              <span class="max-w-md whitespace-normal break-words">
                {{ $t('project.console.landing.none') }}
              </span>
              <Button
                :label="$t('project.console.landing.add')"
                icon="pi pi-plus"
                size="small"
                data-test-id="landing-empty-add"
                @click="openCreate"
              />
            </div>
            <template v-else>{{ $t('project.console.landing.empty') }}</template>
          </CEmptyState>

          <div
            v-else-if="shownView === 'list'"
            class="bg-surface border border-surface rounded-xl overflow-hidden shadow-sm"
          >
            <DataTable
              :pt="LIST_PT"
              :value="projects"
              data-key="projectID"
              row-hover
              :row-class="() => 'cursor-pointer'"
              data-test-id="project-table"
              @row-click="openProject($event.data)"
            >
              <Column :header="$t('project.console.landing.columns.project')">
                <template #body="{ data: p }">
                  <div
                    class="flex items-center gap-3 min-w-0"
                    :data-test-id="`project-row-${p.projectID}`"
                  >
                    <span
                      class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                      :class="projectTile(p)"
                    >
                      <i :class="projectIcon(p)" />
                    </span>
                    <div class="min-w-0">
                      <div class="text-sm font-semibold text-color whitespace-normal break-words">
                        {{ p.name }}
                      </div>
                      <div class="text-xs text-muted-color whitespace-normal break-words">
                        {{ p.meta.description || $t('project.console.card.noDescription') }}
                      </div>
                    </div>
                  </div>
                </template>
              </Column>
              <Column :header="$t('project.console.landing.columns.status')">
                <template #body="{ data: p }">
                  <StatusPill :tone="projectStatus(p).tone">{{ statusLabel(p) }}</StatusPill>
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
              <Column style="width: 1%">
                <template #body="{ data: p }">
                  <Button
                    v-if="p.canUpdateProject"
                    v-tooltip.left="$t('project.console.card.edit')"
                    icon="pi pi-pencil"
                    size="small"
                    severity="secondary"
                    text
                    :aria-label="$t('project.console.card.edit')"
                    :data-test-id="`project-edit-${p.projectID}`"
                    @click.stop="openEdit(p)"
                  />
                </template>
              </Column>
            </DataTable>
          </div>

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
              @edit="openEdit"
            />
          </CCardGrid>
        </div>
      </template>

      <!-- All members; nothing opens it -->
      <div v-else class="flex-1 min-h-0 overflow-auto bg-surface border border-surface rounded-xl">
        <div class="flex items-center gap-3 px-4 py-3 border-b border-surface bg-emphasis">
          <span class="flex-1 text-sm font-semibold text-color">
            {{ $t('project.console.members.title') }}
          </span>
        </div>
        <DataTable :pt="LIST_PT" :value="store.orgMembers" data-test-id="members-table">
          <Column :header="$t('project.console.members.columns.name')">
            <template #body="{ data }">
              <div class="flex items-center gap-3">
                <CUserAvatar :userID="data.id" :name="data.name" size="lg" tooltip="" />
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
      </div>
    </div>
  </CViewContainer>

  <Dialog
    v-model:visible="dialog.visible"
    modal
    :header="
      dialog.id
        ? $t('project.console.newProject.editTitle')
        : $t('project.console.newProject.title')
    "
    :style="{ width: '36rem' }"
    data-test-id="project-dialog"
  >
    <div class="flex flex-col gap-4">
      <CFormGroup input-id="project-name" :label="$t('project.console.newProject.name')">
        <InputText
          id="project-name"
          v-model.trim="dialog.name"
          autofocus
          data-test-id="project-name"
        />
      </CFormGroup>
      <CFormGroup
        input-id="project-description"
        :label="$t('project.console.newProject.description')"
      >
        <Textarea
          id="project-description"
          v-model.trim="dialog.description"
          rows="3"
          auto-resize
          data-test-id="project-description"
        />
      </CFormGroup>
      <CInputIconColor
        v-model:icon="dialog.icon"
        v-model:color="dialog.color"
        :icons="PROJECT_ICONS"
        :icon-label="$t('project.console.newProject.icon')"
        :color-label="$t('project.console.newProject.color')"
        :allow-none-color="false"
        icon-test-id="project-icon"
        color-test-id="project-color"
      />
    </div>
    <template #footer>
      <Button
        size="small"
        :label="$t('project.console.newProject.cancel')"
        severity="secondary"
        variant="text"
        @click="dialog.visible = false"
      />
      <Button
        size="small"
        :label="
          dialog.id
            ? $t('project.console.newProject.save')
            : $t('project.console.newProject.create')
        "
        :disabled="!dialog.name"
        :loading="dialog.saving"
        data-test-id="project-submit"
        @click="submit"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { components, resourceKind } from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, provide, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import PaneHeader from '../components/PaneHeader.vue'
import ProjectCard from '../components/ProjectCard.vue'
import RegisterToolbar from '../components/shared/RegisterToolbar.vue'
import SectionLead from '../components/shared/SectionLead.vue'
import ScopeSegment from '../components/ScopeSegment.vue'
import { useProjectFace } from '../composables/useProjectFace'
import { useRoleText } from '../composables/useRoleText'
import { useViewMode } from '../composables/useViewMode'
import StatusPill from '../components/StatusPill.vue'
import {
  CARD_COLUMNS,
  CARD_MIN_WIDTH,
  DEFAULT_PROJECT_COLOR,
  DEFAULT_PROJECT_ICON,
  LIST_PT,
  PROJECT_ICONS,
  lastChangeOf,
  projectColor,
  projectIcon,
  projectStatus,
  projectTile,
} from '../config/projects'
import { textMatches } from '../config/registerFilters'
import { useConsoleStore } from '../stores/console'
import { relativeTime } from '../utils/time'

const projectKind = resourceKind('system:project')

// The landing: every project chain the user can reach, as cards or a list,
// filtered to mine or all, under a header card in the project sections' idiom.
// Opening one enters the shell on that chain's head; a new project starts
// empty on Setup. The All members table is kept but has no way in.
const { CAvatarStack, CUserAvatar, CViewContainer, CCardGrid, CEmptyState, CInputIconColor } =
  components

const router = useRouter()
const { t, locale } = useI18n()
const { roleName } = useRoleText()
const $toast = inject('$toast', null)
const store = useConsoleStore()

const tab = ref('projects')
const loading = ref(!store.loaded)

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
  store.scopedProjects.filter(p => textMatches(query.value, p.name, p.meta?.description)),
)

const { statusLabel, memberPeople } = useProjectFace()
const people = project => memberPeople(store.membersFor(project))

const openProject = project =>
  router.push({ name: 'project.open', params: { projectId: project.projectID } })

const dialog = reactive({
  visible: false,
  id: null,
  name: '',
  description: '',
  icon: DEFAULT_PROJECT_ICON,
  color: DEFAULT_PROJECT_COLOR,
  saving: false,
})

const openCreate = () => {
  Object.assign(dialog, {
    visible: true,
    id: null,
    name: '',
    description: '',
    icon: DEFAULT_PROJECT_ICON,
    color: DEFAULT_PROJECT_COLOR,
    saving: false,
  })
}

const openEdit = project => {
  Object.assign(dialog, {
    visible: true,
    id: project.projectID,
    name: project.name,
    description: project.meta.description || '',
    icon: projectIcon(project),
    color: projectColor(project),
    saving: false,
  })
}

const submit = async () => {
  if (!dialog.name || dialog.saving) return
  dialog.saving = true
  const payload = {
    name: dialog.name,
    description: dialog.description,
    icon: dialog.icon,
    color: dialog.color,
  }
  try {
    if (dialog.id) {
      await store.update(dialog.id, payload)
      dialog.visible = false
      return
    }
    const project = await store.create(payload)
    dialog.visible = false
    openProject(project)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.newProject.failed'))(err)
  } finally {
    dialog.saving = false
  }
}
</script>
