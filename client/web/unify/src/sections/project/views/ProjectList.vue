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
        <PaneHeader
          class="shrink-0 overflow-hidden"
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
              :label="$t('project.console.landing.add')"
              icon="pi pi-plus"
              size="small"
              data-test-id="landing-add"
              @click="openCreate"
            />
          </template>
        </RegisterToolbar>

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
                    size="sm"
                    :icon="projectIcon(p)"
                    :hue="projectColor(p)"
                    :title="p.name"
                    :subtitle="$t('project.console.card.noDescription')"
                    :data-test-id="`project-row-${p.projectID}`"
                  >
                    <template #title>
                      <span class="flex flex-col gap-1">
                        {{ p.name }}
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
              <template #empty>
                <CTableSkeleton v-if="pending" />
                <CEmptyState v-else bare data-test-id="landing-empty">
                  {{
                    store.scopeCounts.all
                      ? $t('project.console.landing.empty')
                      : $t('project.console.landing.none')
                  }}
                  <template v-if="!store.scopeCounts.all" #action>
                    <Button
                      :label="$t('project.console.landing.add')"
                      icon="pi pi-plus"
                      size="small"
                      data-test-id="landing-empty-add"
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
            {{
              store.scopeCounts.all
                ? $t('project.console.landing.empty')
                : $t('project.console.landing.none')
            }}
            <template v-if="!store.scopeCounts.all" #action>
              <Button
                :label="$t('project.console.landing.add')"
                icon="pi pi-plus"
                size="small"
                data-test-id="landing-empty-add"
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
              @edit="openEdit"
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
      </CPanel>
    </div>
  </CViewContainer>

  <CDialog
    v-model:visible="dialog.visible"
    :title="
      dialog.id
        ? $t('project.console.newProject.editTitle')
        : $t('project.console.newProject.title')
    "
    data-test-id="project-dialog"
    size="sm"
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
        <MarkdownTextarea
          id="project-description"
          :html="false"
          v-model.trim="dialog.description"
          :rows="3"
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
      <CFormGroup
        :label="$t('general.resourceLabels.field.label')"
        :description="$t('general.resourceLabels.field.help')"
      >
        <CInputLabel v-model="dialog.labels" data-test-id="project-labels" />
      </CFormGroup>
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
  </CDialog>
</template>

<script setup>
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { components, resourceKind, useHeldLoading } from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, provide, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import PaneHeader from '../components/PaneHeader.vue'
import ProjectCard from '../components/ProjectCard.vue'
import RegisterToolbar from '../components/shared/RegisterToolbar.vue'
import SectionLead from '../components/shared/SectionLead.vue'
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
} from '../config/projects'
import { textMatches } from '../config/registerFilters'
import { useConsoleStore } from '../stores/console'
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
  CInputIconColor,
  CInputLabel,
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
  labels: {},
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
    labels: {},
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
    labels: { ...(project.labels || {}) },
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
    labels: dialog.labels,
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
