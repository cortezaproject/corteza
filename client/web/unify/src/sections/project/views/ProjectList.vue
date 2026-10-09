<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('project.console.landing.title') }}</span>
  </Teleport>

  <CViewContainer width="list">
    <div class="w-full max-w-7xl mx-auto h-full min-h-0 flex flex-col gap-4" data-test-id="landing">
      <div class="shrink-0 flex items-end gap-4 flex-wrap border-b border-surface">
        <div class="flex items-end gap-5 flex-1 min-w-64" role="tablist">
          <button
            v-for="item in tabs"
            :key="item.key"
            type="button"
            role="tab"
            :aria-selected="tab === item.key"
            class="flex items-center gap-2 pb-3 -mb-px border-b-2 text-base font-semibold transition-colors"
            :class="
              tab === item.key
                ? 'border-primary text-color'
                : 'border-transparent text-muted-color hover:text-color'
            "
            :data-test-id="`landing-tab-${item.key}`"
            @click="tab = item.key"
          >
            {{ item.label }}
            <span
              class="text-xs font-semibold rounded-full px-2 py-0.5 bg-emphasis text-muted-color"
            >
              {{ item.count }}
            </span>
          </button>
        </div>

        <Button
          :label="$t('project.console.landing.globalAdmin')"
          icon="pi pi-cog"
          size="small"
          severity="secondary"
          variant="text"
          class="mb-2"
          data-test-id="landing-global-admin"
          @click="router.push('/admin')"
        />
      </div>

      <p class="shrink-0 text-sm text-muted-color max-w-2xl">
        {{ $t(`project.console.landing.blurb.${tab}`) }}
      </p>

      <template v-if="tab === 'projects'">
        <div class="shrink-0 flex flex-col gap-2">
          <div
            class="flex flex-wrap items-center justify-between gap-3"
            data-test-id="landing-toolbar"
          >
            <Button
              :label="$t('project.console.landing.add')"
              icon="pi pi-plus"
              size="small"
              data-test-id="landing-add"
              @click="openCreate"
            />
            <div class="flex-1 flex items-center justify-end gap-2 min-w-0">
              <ScopeSegment v-model="scope" :options="scopeOptions" />
              <CInputSearch
                v-model="query"
                :placeholder="$t('project.list.searchPlaceholder')"
                size="small"
                class="flex-1 min-w-0 max-w-xl"
                data-test-id="landing-search"
              />
            </div>
          </div>
          <div class="text-xs text-muted-color text-right">
            {{ $t('project.console.landing.showing', { count: projects.length }, projects.length) }}
          </div>
        </div>

        <!-- Only the cards scroll; the tabs, lead and toolbar stay. -->
        <div class="flex-1 min-h-0 overflow-y-auto" data-test-id="landing-scroll">
          <CCardGrid
            :min-width="CARD_MIN_WIDTH"
            :max-columns="CARD_COLUMNS"
            v-if="loading"
            loading
          />

          <CEmptyState v-else-if="!projects.length" data-test-id="landing-empty">
            {{ $t('project.console.landing.empty') }}
          </CEmptyState>

          <CCardGrid
            :min-width="CARD_MIN_WIDTH"
            :max-columns="CARD_COLUMNS"
            v-if="!loading"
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
                <Avatar :label="initials(data.name)" shape="circle" size="small" />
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
      <CFormGroup :label="$t('project.console.newProject.icon')">
        <IconPicker
          v-model="dialog.icon"
          :icons="PROJECT_ICONS"
          :color="dialog.color"
          test-id="project-icon"
        />
      </CFormGroup>
      <CFormGroup :label="$t('project.console.newProject.color')">
        <ColorPicker v-model="dialog.color" :allow-none="false" test-id="project-color" />
      </CFormGroup>
    </div>
    <template #footer>
      <Button
        :label="$t('project.console.newProject.cancel')"
        severity="secondary"
        variant="text"
        @click="dialog.visible = false"
      />
      <Button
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
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import ProjectCard from '../components/ProjectCard.vue'
import ColorPicker from '../components/shared/ColorPicker.vue'
import IconPicker from '../components/shared/IconPicker.vue'
import ScopeSegment from '../components/ScopeSegment.vue'
import { useRoleText } from '../composables/useRoleText'
import StatusPill from '../components/StatusPill.vue'
import {
  CARD_COLUMNS,
  CARD_MIN_WIDTH,
  DEFAULT_PROJECT_COLOR,
  DEFAULT_PROJECT_ICON,
  LIST_PT,
  PROJECT_ICONS,
  projectColor,
  projectIcon,
} from '../config/projects'
import { useConsoleStore } from '../stores/console'

// The landing: every project chain the user can reach, as cards scoped to
// mine / all, and everyone holding a role on one. Opening a card enters the
// shell on that chain's head; a new project starts empty on Setup.
const { CViewContainer, CCardGrid, CEmptyState, CInputSearch } = components

const router = useRouter()
const { t } = useI18n()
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

const tabs = computed(() => [
  {
    key: 'projects',
    label: t('project.console.landing.tabs.projects'),
    count: store.heads.length,
  },
  {
    key: 'members',
    label: t('project.console.landing.tabs.members'),
    count: store.orgMembers.length,
  },
])

const scope = computed({
  get: () => store.scope,
  set: value => store.setScope(value),
})

const scopeOptions = computed(() =>
  [
    ['mine', 'pi pi-user'],
    ['all', 'pi pi-th-large'],
  ].map(([key, icon]) => ({
    key,
    icon,
    label: t(`project.console.landing.scopes.${key}`),
    count: store.scopeCounts[key],
  })),
)

const query = ref('')

// The scoped projects whose name or description holds the search text.
const projects = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return store.scopedProjects
  return store.scopedProjects.filter(p =>
    `${p.name || ''} ${p.meta?.description || ''}`.toLowerCase().includes(q),
  )
})

const initials = name =>
  String(name || '')
    .split(/\s+/)
    .map(p => p[0])
    .join('')
    .slice(0, 2)
    .toUpperCase()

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
