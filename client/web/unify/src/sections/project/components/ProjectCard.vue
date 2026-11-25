<template>
  <CCard
    clickable
    :icon="projectIcon(project)"
    :hue="projectColor(project)"
    :title="projectName(project, $t)"
    :subtitle="versionLine"
    :data-test-id="`project-card-${project.projectID}`"
    @click="$emit('open', project)"
  >
    <template #title>
      <span class="flex flex-col gap-1">
        {{ projectName(project, $t) }}
        <CLabelList :labels="project.labels" />
      </span>
    </template>
    <template #aside>
      <StatusPill :tone="tone" data-test-id="project-card-status">{{ statusLabel }}</StatusPill>
    </template>
    <template #menu>
      <MoreMenu
        card
        :groups="menuGroups"
        :prepare="prepareMenu"
        :label="$t('project.console.card.actions', { name: projectName(project, $t) })"
        :test-id="`project-menu-${project.projectID}`"
        @select="onMenu"
      />
    </template>

    <span v-if="project.meta.description" class="line-clamp-2">
      <CMarkdownLine :source="project.meta.description" />
    </span>

    <template #footer>
      <CAvatarStack
        :people="people"
        :label="$t('project.console.card.members', { count: people.length }, people.length)"
        class="shrink-0"
        data-test-id="project-card-avatars"
      />
      <span class="flex-1 min-w-0 text-end whitespace-normal" data-test-id="project-card-updated">
        {{ $t('project.console.card.updated', { when: relativeTime(changedAt, locale) }) }}
      </span>
    </template>
  </CCard>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useProjectActions } from '../composables/useProjectActions'
import { useProjectFace } from '../composables/useProjectFace'
import {
  lastChangeOf,
  projectColor,
  projectIcon,
  projectName,
  projectStatus,
} from '../config/projects'
import { moreMenuItems } from '../config/moreMenu'
import { userReads } from '../config/projectRoles'
import { toVersion, useConsoleStore, versionLabel } from '../stores/console'
import { relativeTime } from '../utils/time'
import MoreMenu from './MoreMenu.vue'
import StatusPill from './StatusPill.vue'

// One project chain on the landing grid: its head's name, version and status
// (a live head names its version), the people on it (three, then a count)
// and when it last changed: the latest of its row and `lastAction`, the last
// action recorded on it.
const props = defineProps({
  project: { type: Object, required: true },
  members: { type: Array, default: () => [] },
  lastAction: { type: String, default: '' },
  draft: { type: Object, default: null },
})

const emit = defineEmits(['open', 'select'])

const { CAvatarStack, CCard, CLabelList, CMarkdownLine } = components

const { locale, t } = useI18n()
const face = useProjectFace()

const tone = computed(() => projectStatus(props.project).tone)
const statusLabel = computed(() => face.statusLabel(props.project))

const people = computed(() => face.memberPeople(props.members))

const changedAt = computed(() => lastChangeOf(props.project, props.lastAction))

// The version shown, and the draft being worked on beside it.
const versionLine = computed(() =>
  props.draft
    ? t('project.console.card.withDraft', {
        version: versionLabel(props.project),
        draft: versionLabel(props.draft),
      })
    : versionLabel(props.project),
)

// The ⋮ menu of the version shown, as the project's top bar has it. Opening
// it lists the chain's versions and the version's roles, once, since Delete
// and the logs read them.
const store = useConsoleStore()
const actions = useProjectActions()
const menuGroups = computed(() =>
  moreMenuItems({
    version: toVersion(props.project).label,
    canGrant: actions.canGrant.value,
    reads: area => userReads(store.rolesFor(props.project), store.currentUserID, area),
    deletes: actions.deletesOf(props.project),
  }),
)
const prepareMenu = async () => {
  const p = props.project
  try {
    await Promise.all([
      store.hasVersions(store.rootOf(p)) ? null : store.listRevisions(String(p.projectID)),
      store.rolesFor(p).length ? null : store.loadRoles(p),
    ])
  } catch (err) {
    console.error('Failed to load the project menu', err)
  }
}
// Export, Permissions and Delete run here; a log is opened by the landing.
const onMenu = item => {
  const p = props.project
  if (item.key === 'export') return actions.exportVersion(p)
  if (item.key === 'permissions') return actions.permissionsOf(p)
  if (item.key === 'delete') return actions.deleteVersion(p)
  emit('select', p, item)
}
</script>
