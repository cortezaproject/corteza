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

    <span class="line-clamp-2">
      <CMarkdownLine v-if="project.meta.description" :source="project.meta.description" />
      <template v-else>{{ $t('project.console.card.noDescription') }}</template>
    </span>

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
import {
  lastChangeOf,
  projectColor,
  projectIcon,
  projectName,
  projectStatus,
} from '../config/projects'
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
  draft: { type: Object, default: null },
})

defineEmits(['open'])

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
</script>
