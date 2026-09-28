<template>
  <Teleport to="#topbar-title" defer>
    <span v-if="project" class="flex items-center gap-2">
      <span>{{ project.name }}</span>
      <StatusPill v-if="version" :tone="versionTone" data-test-id="topbar-version">
        {{ version.label }} · {{ versionState }}
      </StatusPill>
    </span>
  </Teleport>

  <Teleport to="#topbar-tools" defer>
    <TopbarActions
      v-if="project"
      :versions="versions"
      :current="version"
      @select-version="selectVersion"
    />
  </Teleport>

  <div
    v-if="project && stage"
    class="h-full flex flex-col bg-emphasis"
    data-test-id="project-shell"
  >
    <StageBar :stages="STAGES" :current="stageKey" :can-publish="isDraft" @select="goStage" />

    <div class="flex-1 min-h-0 flex gap-3 p-4">
      <SectionNav :stage="stage" :current="sectionKey" :counts="counts" @select="goSection" />

      <div
        class="flex-1 min-w-0 flex flex-col bg-surface border border-surface rounded-xl overflow-hidden"
        data-test-id="section-pane"
      >
        <div
          v-if="!isDraft"
          class="flex items-start gap-2 px-4 py-3 bg-emphasis border-b border-surface text-sm text-muted-color"
          data-test-id="read-only-note"
        >
          <i class="pi pi-lock mt-0.5" />
          <span>
            {{ $t('project.console.readOnly', { version: version.label, state: versionState }) }}
          </span>
        </div>

        <PaneHeader
          v-if="section"
          :icon="section.icon"
          :hue="section.hue"
          :title="$t(section.labelKey)"
          :subtitle="lead"
        />

        <div class="flex-1 overflow-auto">
          <component
            :is="body"
            v-if="section && body"
            :key="`${project.projectID}-${stageKey}-${sectionKey}`"
            :project="project"
            :editable="isDraft"
            :members="members"
          />
          <SectionPlaceholder
            v-else-if="section"
            :icon="section.icon"
            :hue="section.hue"
            :title="$t(section.labelKey)"
            :text="lead"
            :note="$t('project.console.placeholder')"
          />
        </div>
      </div>
    </div>
  </div>

  <CViewContainer v-else>
    <div v-if="loading" class="flex justify-center py-16" data-test-id="project-loading">
      <ProgressSpinner />
    </div>
    <CEmptyState v-else>{{ $t('project.console.notFound') }}</CEmptyState>
  </CViewContainer>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import PaneHeader from '../components/PaneHeader.vue'
import SectionPlaceholder from '../components/SectionPlaceholder.vue'
import SectionNav from '../components/SectionNav.vue'
import StageBar from '../components/StageBar.vue'
import StatusPill from '../components/StatusPill.vue'
import TopbarActions from '../components/TopbarActions.vue'
import { sectionBody } from '../config/sectionBodies'
import { STAGES, stageByKey } from '../config/stages'
import { toVersion, useConsoleStore } from '../stores/console'

// The project shell: stage bar across the top, the stage's section menu on
// the left, the selected section in the pane. `projectId` is one revision of
// a chain; the version picker moves between revisions. Route params carry
// the stage and section; an unknown stage falls back to Setup, a missing
// section to the stage's first.
const { CViewContainer, CEmptyState } = components

const route = useRoute()
const router = useRouter()
const { t, te } = useI18n()
const store = useConsoleStore()

const loading = ref(false)

const projectId = computed(() => String(route.params.projectId || ''))
const project = computed(() => store.projectById(projectId.value))
const stageKey = computed(() => String(route.params.stage || ''))
const stage = computed(() => stageByKey(stageKey.value))
const sectionKey = computed(() => String(route.params.section || ''))
const section = computed(() => stage.value?.sections.find(s => s.key === sectionKey.value) || null)
const body = computed(() => sectionBody(stageKey.value, sectionKey.value))

const versions = computed(() => store.versionsFor(project.value))
const version = computed(() => (project.value ? toVersion(project.value) : null))
const members = computed(() => store.membersFor(project.value))
const isDraft = computed(() => version.value?.state === 'draft')
const versionState = computed(() =>
  version.value?.state === 'active'
    ? t('project.console.version.current')
    : t(`project.console.version.${version.value?.state}`),
)
const versionTone = computed(
  () => ({ active: 'live', draft: 'draft', archive: 'archive' })[version.value?.state] || 'neutral',
)

const counts = computed(() =>
  stageKey.value === 'manage' ? store.manageCounts(project.value) : {},
)

const lead = computed(() =>
  section.value && te(section.value.leadKey) ? t(section.value.leadKey) : '',
)

const go = (stageKey, sectionKey, replace = false, id = projectId.value) => {
  const params = { projectId: id, stage: stageKey }
  if (sectionKey) params.section = sectionKey
  return router[replace ? 'replace' : 'push']({ name: 'project.stage', params })
}

const goStage = key => go(key)
const goSection = key => go(stageKey.value, key)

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
    if (key === 'manage' && p) store.loadManageCounts(p)
  },
  { immediate: true },
)

// Normalise the route: unknown stage → setup, no section → the first one.
watch(
  [stage, section, project],
  () => {
    if (!project.value) return
    if (!stage.value) return go('setup', undefined, true)
    if (!section.value) return go(stage.value.key, stage.value.sections[0].key, true)
  },
  { immediate: true },
)
</script>
