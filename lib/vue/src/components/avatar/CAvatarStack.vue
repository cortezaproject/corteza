<template>
  <span class="inline-flex items-center gap-2 min-w-0" data-avatar-stack>
    <span v-if="stack.shown.length" class="flex shrink-0 -space-x-1">
      <CAvatar
        v-for="p in stack.shown"
        :key="p.id"
        :size="size"
        :name="p.name"
        :initials="p.initials"
        :tooltip="p.tooltip || p.name"
        :src="p.src"
        :color="p.color"
        :bg-color="p.bgColor"
        :style="p.opacity == null ? undefined : { opacity: p.opacity }"
        :class="p.highlight && '!border-primary'"
      />
      <CAvatar
        v-if="stack.more"
        :size="size"
        :name="moreTooltip"
        :initials="`+${stack.more}`"
        data-avatar-part="more"
      />
    </span>
    <span v-if="label" class="text-xs text-muted-color whitespace-nowrap" data-avatar-part="label">
      {{ label }}
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { avatarStack, type AvatarPerson } from '../../utils/avatars'
import CAvatar from './CAvatar.vue'

// People as a row of small overlapping avatars: picture or initials, the name on hover,
// the first `max` of them and a count of the rest, then an optional `label`.
// An avatar rises above its neighbours on hover.
defineOptions({ name: 'CAvatarStack' })

const props = withDefaults(
  defineProps<{
    people: AvatarPerson[]
    max?: number
    label?: string
    size?: 'sm' | 'md' | 'lg'
  }>(),
  { max: 3, label: '', size: 'sm' },
)

const stack = computed(() => avatarStack(props.people, props.max))

const moreTooltip = computed(() =>
  props.people
    .slice(stack.value.shown.length)
    .map(p => p.tooltip || p.name)
    .join('\n'),
)
</script>
