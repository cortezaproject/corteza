<template>
  <div
    class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 cursor-pointer transition-shadow hover:shadow-md"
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
      <div v-if="members.length" class="flex -space-x-1.5">
        <Avatar
          v-for="m in members.slice(0, 3)"
          :key="m.id"
          v-tooltip.bottom="holderLine(m)"
          :label="initials(m.name)"
          shape="circle"
          size="small"
          class="border-2 border-surface"
        />
      </div>
      <span class="flex-1 min-w-0 text-muted-color whitespace-normal break-words">
        {{ $t('project.console.card.members') }}
      </span>
      <span class="text-muted-color whitespace-nowrap">
        {{
          $t('project.console.card.updated', {
            when: relativeTime(project.updatedAt || project.createdAt, locale),
          })
        }}
      </span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../composables/useRoleText'
import { projectIcon, projectTile } from '../config/projects'
import { versionLabel } from '../stores/console'
import { relativeTime } from '../utils/time'
import StatusPill from './StatusPill.vue'

// One project chain on the landing grid: its head's name, version and status
// (a live head names its version), the people on it and when it last changed.
const props = defineProps({
  project: { type: Object, required: true },
  members: { type: Array, default: () => [] },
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

const initials = name =>
  String(name || '')
    .split(/\s+/)
    .map(p => p[0])
    .join('')
    .slice(0, 2)
    .toUpperCase()
</script>
