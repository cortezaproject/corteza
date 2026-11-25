<template>
  <CCard
    clickable
    :icon="projectIcon(project)"
    :hue="projectColor(project)"
    :title="projectName(project, $t)"
    :subtitle="project.meta.domain || ''"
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
      <ProjectMenu :project="project" @select="(p, item) => $emit('select', p, item)" />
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
import { useProjectFace } from '../composables/useProjectFace'
import {
  lastChangeOf,
  projectColor,
  projectIcon,
  projectName,
  projectStatus,
} from '../config/projects'
import { relativeTime } from '../utils/time'
import ProjectMenu from './ProjectMenu.vue'
import StatusPill from './StatusPill.vue'

// One project chain on the landing grid: its name over its domain, its
// status (a live one names its version) with its ⋮ menu, the people on it
// (three, then a count) and when it last changed: the latest of its row and
// `lastAction`, the last action recorded on it.
const props = defineProps({
  project: { type: Object, required: true },
  members: { type: Array, default: () => [] },
  lastAction: { type: String, default: '' },
})

defineEmits(['open', 'select'])

const { CAvatarStack, CCard, CLabelList, CMarkdownLine } = components

const { locale } = useI18n()
const face = useProjectFace()

const tone = computed(() => projectStatus(props.project).tone)
const statusLabel = computed(() => face.statusLabel(props.project))

const people = computed(() => face.memberPeople(props.members))

const changedAt = computed(() => lastChangeOf(props.project, props.lastAction))
</script>
