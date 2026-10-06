<template>
  <span class="inline-flex items-center gap-2 min-w-0" data-avatar-stack>
    <span v-if="stack.shown.length" class="flex shrink-0 -space-x-1">
      <span
        v-for="p in stack.shown"
        :key="p.id"
        v-tooltip.bottom="p.tooltip || p.name"
        :aria-label="p.name"
        role="img"
        :class="AVATAR"
        data-avatar-part="person"
      >
        {{ p.initials }}
      </span>
      <span
        v-if="stack.more"
        v-tooltip.bottom="moreTooltip"
        :aria-label="moreTooltip"
        role="img"
        :class="AVATAR"
        data-avatar-part="more"
      >
        +{{ stack.more }}
      </span>
    </span>
    <span v-if="label" class="text-xs text-muted-color whitespace-nowrap" data-avatar-part="label">
      {{ label }}
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { avatarStack, type AvatarPerson } from '../../utils/avatars'

// People as a row of small overlapping avatars: initials, the name on hover,
// the first `max` of them and a count of the rest, then an optional `label`.
// An avatar rises above its neighbours on hover.
defineOptions({ name: 'CAvatarStack' })

const props = withDefaults(
  defineProps<{
    people: AvatarPerson[]
    max?: number
    label?: string
  }>(),
  { max: 3, label: '' },
)

const AVATAR =
  'relative w-7 h-7 rounded-full grid place-items-center shrink-0 border-2 border-surface bg-emphasis text-xs font-semibold text-color cursor-default transition-transform duration-150 hover:-translate-y-0.5 hover:z-10 hover:shadow-md'

const stack = computed(() => avatarStack(props.people, props.max))

const moreTooltip = computed(() =>
  props.people
    .slice(stack.value.shown.length)
    .map(p => p.tooltip || p.name)
    .join('\n'),
)
</script>
