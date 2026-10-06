<template>
  <span
    v-tooltip.bottom="tooltip ?? name"
    :aria-label="name"
    role="img"
    class="relative w-7 h-7 rounded-full grid place-items-center shrink-0 border-2 border-surface bg-emphasis text-xs font-semibold text-color cursor-default transition-transform duration-150 hover:-translate-y-0.5 hover:z-10 hover:shadow-md"
    data-avatar-part="person"
  >
    {{ initials || initialsOf(name) }}
  </span>
</template>

<script setup lang="ts">
import { initialsOf } from '../../utils/avatars'

// One person as a small round avatar: their initials, the name for screen
// readers and, unless `tooltip` says otherwise, on hover. It rises above its
// neighbours on hover.
defineOptions({ name: 'CAvatar' })

withDefaults(
  defineProps<{
    name: string
    initials?: string
    tooltip?: string
  }>(),
  { initials: '', tooltip: undefined },
)
</script>
