<template>
  <div
    class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 cursor-pointer transition-shadow hover:shadow-md"
    :data-test-id="`project-card-${project.projectID}`"
    @click="$emit('open', project)"
  >
    <div class="flex items-start gap-3">
      <span class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg" :class="tile">
        <i class="pi pi-folder" />
      </span>
      <div class="flex-1 min-w-0">
        <div class="text-base font-semibold leading-tight text-color truncate">
          {{ project.name }}
        </div>
        <div class="text-sm text-muted-color">{{ versionLabel(project) }}</div>
      </div>
      <StatusPill :tone="tone" data-test-id="project-card-status">
        {{ $t(`project.console.card.status.${statusKey}`) }}
      </StatusPill>
    </div>

    <p class="text-sm text-muted-color leading-relaxed line-clamp-2">
      {{ project.meta.description || $t('project.console.card.noDescription') }}
    </p>

    <div class="flex items-center gap-3 pt-3 mt-auto border-t border-surface">
      <div v-if="members.length" class="flex gap-1">
        <Avatar
          v-for="m in members.slice(0, 3)"
          :key="m.id"
          v-tooltip.bottom="m.name"
          :label="initials(m.name)"
          shape="circle"
          size="small"
        />
      </div>
      <span class="flex-1 min-w-0 text-xs text-muted-color truncate">
        {{ $t('project.console.landing.memberCount', { count: members.length }, members.length) }}
      </span>
      <span class="text-xs text-muted-color whitespace-nowrap">
        {{ relativeTime(project.updatedAt || project.createdAt, locale) }}
      </span>
      <Button
        v-if="project.canUpdateProject"
        v-tooltip.bottom="$t('project.console.landing.edit')"
        icon="pi pi-pencil"
        size="small"
        severity="secondary"
        variant="text"
        rounded
        :data-test-id="`project-edit-${project.projectID}`"
        @click.stop="$emit('edit', project)"
      />
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { hue } from '../config/palette'
import { versionLabel } from '../stores/console'
import { relativeTime } from '../utils/time'
import StatusPill from './StatusPill.vue'

// One project chain on the landing grid: its head's name, version and status,
// the people on it and when it last changed.
const props = defineProps({
  project: { type: Object, required: true },
  members: { type: Array, default: () => [] },
})

defineEmits(['open', 'edit'])

const { locale } = useI18n()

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

const tile = computed(() => `${hue('blue').bg} ${hue('blue').text}`)

const initials = name =>
  String(name || '')
    .split(/\s+/)
    .map(p => p[0])
    .join('')
    .slice(0, 2)
    .toUpperCase()
</script>
