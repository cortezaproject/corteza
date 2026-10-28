<template>
  <CCard
    clickable
    :icon="projectIcon(project)"
    :hue="projectColor(project)"
    :title="project.name"
    :subtitle="versionLabel(project)"
    :data-test-id="`project-card-${project.projectID}`"
    @click="$emit('open', project)"
  >
    <template #aside>
      <StatusPill :tone="tone" data-test-id="project-card-status">{{ statusLabel }}</StatusPill>
    </template>

    <span class="line-clamp-2">
      {{ project.meta.description || $t('project.console.card.noDescription') }}
    </span>

    <template v-if="project.canUpdateProject" #buttons>
      <Button
        :label="$t('project.console.card.edit')"
        icon="pi pi-pencil"
        size="small"
        severity="secondary"
        variant="outlined"
        :data-test-id="`project-edit-${project.projectID}`"
        @click.stop="$emit('edit', project)"
      />
    </template>

    <template #footer>
      <CAvatarStack
        :people="people"
        :label="$t('project.console.card.members', { count: people.length }, people.length)"
        class="shrink-0"
        data-test-id="project-card-avatars"
      />
      <span class="flex-1 min-w-0 text-right whitespace-normal" data-test-id="project-card-updated">
        {{ $t('project.console.card.updated', { when: relativeTime(changedAt, locale) }) }}
      </span>
    </template>
  </CCard>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useProjectFace } from '../composables/useProjectFace'
import { lastChangeOf, projectColor, projectIcon, projectStatus } from '../config/projects'
import { versionLabel } from '../stores/console'
import { relativeTime } from '../utils/time'
import StatusPill from './StatusPill.vue'

// One project chain on the landing grid: its head's name, version and status
// (a live head names its version), the people on it (three, then a count)
// and when it last changed: the latest of its row and `lastAction`, the last
// action recorded on it.
const props = defineProps({
  project: { type: Object, required: true },
  members: { type: Array, default: () => [] },
  lastAction: { type: String, default: '' },
})

defineEmits(['open', 'edit'])

const { CAvatarStack, CCard } = components

const { locale } = useI18n()
const face = useProjectFace()

const tone = computed(() => projectStatus(props.project).tone)
const statusLabel = computed(() => face.statusLabel(props.project))

const people = computed(() => face.memberPeople(props.members))

const changedAt = computed(() => lastChangeOf(props.project, props.lastAction))
</script>
