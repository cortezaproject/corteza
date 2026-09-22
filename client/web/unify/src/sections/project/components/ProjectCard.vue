<template>
  <div
    class="bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 cursor-pointer transition-shadow hover:shadow-md"
    :data-test-id="`project-card-${project.id}`"
    @click="$emit('open', project)"
  >
    <div class="flex items-start gap-3">
      <span class="w-10 h-10 rounded-lg grid place-items-center shrink-0 text-lg" :class="tile">
        <i :class="project.icon" />
      </span>
      <div class="flex-1 min-w-0">
        <div class="text-base font-semibold leading-tight text-color">{{ project.name }}</div>
        <div class="text-sm text-muted-color">{{ project.domain || '—' }}</div>
      </div>
      <StatusPill :tone="project.stage">{{ stageLabel }}</StatusPill>
    </div>

    <p class="text-sm text-muted-color leading-relaxed line-clamp-2">
      {{ project.description || $t('project.console.card.noDescription') }}
    </p>

    <div class="flex items-center gap-2 flex-wrap">
      <StatusPill v-if="project.risk" :tone="project.risk">
        {{ $t(`project.console.card.risk.${project.risk}`) }}
      </StatusPill>
      <StatusPill v-if="project.blocked" tone="blocked" icon="pi pi-lock">
        {{ project.blocked }}
      </StatusPill>
      <span class="flex-1" />
      <Button
        :label="$t('project.console.landing.edit')"
        icon="pi pi-pencil"
        size="small"
        severity="secondary"
        variant="outlined"
        @click.stop="$emit('edit', project)"
      />
    </div>

    <div class="flex items-center gap-3 pt-3 border-t border-surface">
      <AvatarGroup v-if="members.length">
        <Avatar
          v-for="m in members.slice(0, 3)"
          :key="m.id"
          :label="initials(m.name)"
          shape="circle"
          size="small"
        />
      </AvatarGroup>
      <span class="flex-1 min-w-0 text-xs text-muted-color truncate">
        {{ teamLabel }}
      </span>
      <span class="text-xs text-muted-color whitespace-nowrap">
        {{ relativeTime(project.updatedAt, locale) }}
      </span>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { hue } from '../config/palette'
import { relativeTime } from '../utils/time'
import StatusPill from './StatusPill.vue'

// One project on the landing grid: identity, lifecycle, risk class, the
// people on it and when it last changed.
const props = defineProps({
  project: { type: Object, required: true },
  members: { type: Array, default: () => [] },
})

defineEmits(['open', 'edit'])

const { t, locale } = useI18n()

const tile = computed(() => `${hue(props.project.hue).bg} ${hue(props.project.hue).text}`)

const initials = name =>
  name
    .split(/\s+/)
    .map(p => p[0])
    .join('')
    .slice(0, 2)
    .toUpperCase()

// A live project names the version that is live.
const stageLabel = computed(() => {
  const active = props.project.versions.find(v => v.state === 'active')
  const label = t(`project.console.card.stage.${props.project.stage}`)
  return props.project.stage === 'live' && active ? `${label} ${active.label}` : label
})

const teamLabel = computed(() =>
  props.project.team
    ? t(
        'project.console.landing.teamLabel',
        { team: props.project.team, count: props.members.length },
        props.members.length,
      )
    : t(
        'project.console.landing.memberCount',
        { count: props.members.length },
        props.members.length,
      ),
)
</script>
