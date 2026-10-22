<template>
  <div
    class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 cursor-pointer transition hover:shadow-md hover:border-surface-hover shadow-sm"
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
      <CAvatarStack
        :people="people"
        :label="$t('project.console.card.members', { count: people.length }, people.length)"
        class="shrink-0"
        data-test-id="project-card-avatars"
      />
      <span
        class="flex-1 min-w-0 text-right text-muted-color whitespace-normal"
        data-test-id="project-card-updated"
      >
        {{ $t('project.console.card.updated', { when: relativeTime(changedAt, locale) }) }}
      </span>
      <i
        class="pi pi-chevron-right text-xs text-muted-color shrink-0"
        data-test-id="project-card-chevron"
      />
    </div>
  </div>
</template>

<script setup>
import { components, userAvatarPerson } from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../composables/useRoleText'
import { lastChangeOf, projectIcon, projectTile } from '../config/projects'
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

const { CAvatarStack } = components
const $SystemAPI = inject('$SystemAPI', null)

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

const people = computed(() =>
  props.members.map(m => ({
    ...userAvatarPerson($SystemAPI?.baseURL || '', { userID: m.id, name: m.name, meta: m.meta }),
    tooltip: holderLine(m),
  })),
)

const changedAt = computed(() => lastChangeOf(props.project, props.lastAction))
</script>
