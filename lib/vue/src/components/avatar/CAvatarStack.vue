<template>
  <span class="inline-flex items-center gap-2 min-w-0" data-avatar-stack>
    <span
      v-if="stack.shown.length"
      class="flex shrink-0"
      :class="size === 'sm' || size === 'xs' ? '[&>*+*]:-ms-1' : '[&>*+*]:-ms-2'"
    >
      <CAvatar
        v-for="p in stack.shown"
        :key="p.id"
        :size="size"
        :name="p.name"
        :initials="p.initials"
        :tooltip="plain ? '' : p.tooltip || p.name"
        :lift="!plain"
        :src="p.src"
        :color="p.color"
        :bg-color="p.bgColor"
      />
      <CAvatar
        v-if="stack.more"
        :size="size"
        :name="moreTooltip"
        :tooltip="plain ? '' : undefined"
        :lift="!plain"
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

// People as a row of overlapping avatars, a larger one overlapping its
// neighbour further: picture or initials, the name on hover,
// the first `max` of them and a count of the rest, then an optional `label`.
// An avatar rises above its neighbours on hover. `plain` leaves the tooltips
// and the rise out, for a stack its parent names as one.
defineOptions({ name: 'CAvatarStack' })

const props = withDefaults(
  defineProps<{
    people: AvatarPerson[]
    max?: number
    label?: string
    size?: 'xs' | 'sm' | 'md' | 'lg'
    plain?: boolean
  }>(),
  { max: 3, label: '', size: 'sm', plain: false },
)

const stack = computed(() => avatarStack(props.people, props.max))

const moreTooltip = computed(() =>
  props.people
    .slice(stack.value.shown.length)
    .map(p => p.tooltip || p.name)
    .join('\n'),
)
</script>
