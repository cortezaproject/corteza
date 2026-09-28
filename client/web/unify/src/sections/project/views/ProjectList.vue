<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('project.console.landing.title') }}</span>
  </Teleport>

  <CViewContainer scroll>
    <div class="flex items-end gap-4 flex-wrap border-b border-surface">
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
          <span class="text-xs font-semibold rounded-full px-2 py-0.5 bg-emphasis text-muted-color">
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
      <Button
        v-if="tab === 'projects'"
        :label="$t('project.console.landing.add')"
        icon="pi pi-plus"
        size="small"
        severity="contrast"
        class="mb-2"
        data-test-id="landing-add"
        @click="openCreate"
      />
    </div>

    <p class="text-sm text-muted-color max-w-2xl">
      {{ $t(`project.console.landing.blurb.${tab}`) }}
    </p>

    <template v-if="tab === 'projects'">
      <div class="flex items-center gap-3 flex-wrap">
        <ScopeSegment v-model="scope" :options="scopeOptions" />
        <span class="flex-1" />
        <span class="text-xs text-muted-color">
          {{ $t('project.console.landing.showing', { count: projects.length }) }}
        </span>
      </div>

      <div v-if="loading" class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        <div v-for="n in 3" :key="n" class="h-44 rounded-xl bg-emphasis animate-pulse" />
      </div>

      <CEmptyState v-else-if="!projects.length" data-test-id="landing-empty">
        {{ $t('project.console.landing.empty') }}
      </CEmptyState>

      <div
        v-if="!loading"
        class="grid gap-4 md:grid-cols-2 xl:grid-cols-3"
        data-test-id="project-grid"
      >
        <ProjectCard
          v-for="p in projects"
          :key="p.projectID"
          :project="p"
          :members="store.membersFor(p)"
          @open="openProject"
          @edit="openEdit"
        />

        <button
          type="button"
          class="min-h-44 flex flex-col items-start justify-center gap-2 p-4 rounded-xl border border-dashed border-surface text-left hover:bg-surface transition-colors"
          data-test-id="landing-add-card"
          @click="openCreate"
        >
          <span class="w-8 h-8 rounded-lg grid place-items-center bg-emphasis text-color">
            <i class="pi pi-plus" />
          </span>
          <span class="text-base font-semibold text-color">
            {{ $t('project.console.landing.add') }}
          </span>
          <span class="text-sm text-muted-color max-w-60">
            {{ $t('project.console.landing.addHint') }}
          </span>
        </button>
      </div>
    </template>

    <div v-else class="bg-surface border border-surface rounded-xl overflow-hidden">
      <div class="flex items-center gap-3 px-4 py-3 border-b border-surface bg-emphasis">
        <span class="flex-1 text-sm font-semibold text-color">
          {{ $t('project.console.members.title') }}
        </span>
      </div>
      <DataTable :value="store.orgMembers" data-test-id="members-table">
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
            {{ data.roles.map(roleLabel).join(', ') }}
          </template>
        </Column>
        <Column :header="$t('project.console.members.columns.projects')">
          <template #body="{ data }">{{ data.projects }}</template>
        </Column>
        <Column :header="$t('project.console.members.columns.status')">
          <template #body="{ data }">
            <StatusPill :tone="data.suspended ? 'suspended' : 'live'">
              {{ $t(`project.console.members.status.${data.suspended ? 'suspended' : 'active'}`) }}
            </StatusPill>
          </template>
        </Column>
      </DataTable>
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
    :style="{ width: '32rem' }"
    data-test-id="project-dialog"
  >
    <div class="flex flex-col gap-4">
      <div class="flex flex-col gap-1">
        <label for="project-name" class="text-sm font-medium">
          {{ $t('project.console.newProject.name') }}
        </label>
        <InputText
          id="project-name"
          v-model.trim="dialog.name"
          autofocus
          data-test-id="project-name"
        />
      </div>
      <div class="flex flex-col gap-1">
        <label for="project-description" class="text-sm font-medium">
          {{ $t('project.console.newProject.description') }}
        </label>
        <Textarea
          id="project-description"
          v-model.trim="dialog.description"
          rows="3"
          auto-resize
          data-test-id="project-description"
        />
      </div>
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
import ScopeSegment from '../components/ScopeSegment.vue'
import StatusPill from '../components/StatusPill.vue'
import { useConsoleStore } from '../stores/console'

// The landing: every project chain the user can reach, as cards scoped to
// mine / all, and everyone holding a role on one. Opening a card enters the
// shell on that chain's head; a new project starts empty on Setup.
const { CViewContainer, CEmptyState } = components

const router = useRouter()
const { t, te } = useI18n()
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

const projects = computed(() => store.scopedProjects)

const initials = name =>
  String(name || '')
    .split(/\s+/)
    .map(p => p[0])
    .join('')
    .slice(0, 2)
    .toUpperCase()

const roleLabel = preset =>
  te(`project.roles.${preset}.label`)
    ? t(`project.roles.${preset}.label`)
    : t('project.roles.fallback.label')

const openProject = project =>
  router.push({ name: 'project.open', params: { projectId: project.projectID } })

const dialog = reactive({ visible: false, id: null, name: '', description: '', saving: false })

const openCreate = () => {
  Object.assign(dialog, { visible: true, id: null, name: '', description: '', saving: false })
}

const openEdit = project => {
  Object.assign(dialog, {
    visible: true,
    id: project.projectID,
    name: project.name,
    description: project.meta.description || '',
    saving: false,
  })
}

const submit = async () => {
  if (!dialog.name || dialog.saving) return
  dialog.saving = true
  const payload = { name: dialog.name, description: dialog.description }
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
