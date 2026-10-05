<template>
  <div
    class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 cursor-pointer transition hover:shadow-md hover:border-surface-hover"
    :data-test-id="`project-card-${project.projectID}`"
    @click="$emit('open', project)"
  >
    <div class="flex items-start gap-3">
      <span class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg" :class="tile">
        <i :class="projectIcon(project)" />
      </span>
      <div class="flex-1 min-w-0">
        <div class="text-base font-semibold leading-tight text-color whitespace-normal break-words">
          {{ project.name }}
        </div>
        <div class="text-sm text-muted-color">{{ versionLabel(project) }}</div>
      </div>
      <StatusPill :tone="tone" data-test-id="project-card-status">{{ statusLabel }}</StatusPill>
    </div>

    <p class="text-sm text-muted-color leading-relaxed line-clamp-2">
      {{ project.meta.description || $t('project.console.card.noDescription') }}
    </p>

    <div v-if="project.canUpdateProject" class="flex justify-end">
      <Button
        :label="$t('project.console.card.edit')"
        icon="pi pi-pencil"
        size="small"
        severity="secondary"
        variant="outlined"
        :data-test-id="`project-edit-${project.projectID}`"
        @click.stop="$emit('edit', project)"
      />
    </div>

    <div class="flex items-center gap-3 pt-3 mt-auto border-t border-surface text-xs">
      <div
        v-if="avatars.shown.length"
        class="flex shrink-0 -space-x-1.5"
        data-test-id="project-card-avatars"
      >
        <Avatar
          v-for="m in avatars.shown"
          :key="m.id"
          v-tooltip.bottom="holderLine(m)"
          :label="m.initials"
          shape="circle"
          size="small"
          class="border-2 border-surface"
        />
        <Avatar
          v-if="avatars.more"
          v-tooltip.bottom="moreLine"
          :label="`+${avatars.more}`"
          shape="circle"
          size="small"
          class="border-2 border-surface"
          data-test-id="project-card-more"
        />
      </div>
      <span class="shrink-0 text-muted-color whitespace-nowrap">
        {{ $t('project.console.card.members') }}
      </span>
      <span
        class="flex-1 min-w-0 text-right text-muted-color whitespace-normal"
        data-test-id="project-card-updated"
      >
        {{ $t('project.console.card.updated', { when: relativeTime(changedAt, locale) }) }}
      </span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../composables/useRoleText'
import { avatarStack, lastChangeOf, projectIcon, projectTile } from '../config/projects'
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

const { t, locale } = useI18n()

const STATUS_TONE = {
  draft: 'draft',
  active: 'live',
  published: 'live',
  suspended: 'suspended',
}

const STATUS_KEYS = ['draft', 'active', 'published', 'archived', 'deprecated', 'suspended']

const statusKey = computed(() =>
  STATUS_KEYS.includes(props.project.status) ? props.project.status : 'archived',
)
const tone = computed(() => STATUS_TONE[props.project.status] || 'archive')

const statusLabel = computed(() => {
  const label = t(`project.console.card.status.${statusKey.value}`)
  return tone.value === 'live' ? `${label} ${versionLabel(props.project)}` : label
})

const tile = computed(() => projectTile(props.project))

const { roleName } = useRoleText()

// "Kai Tan · Builder, Project Owner".
const holderLine = m =>
  m.roles?.length ? `${m.name} · ${m.roles.map(roleName).join(', ')}` : m.name

const avatars = computed(() => avatarStack(props.members))

const moreLine = computed(() =>
  props.members.slice(avatars.value.shown.length).map(holderLine).join('\n'),
)

const changedAt = computed(() => lastChangeOf(props.project, props.lastAction))
</script>
