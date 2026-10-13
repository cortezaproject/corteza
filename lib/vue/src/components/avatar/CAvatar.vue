<template>
  <span
    v-tooltip.bottom="tooltip ?? name"
    :aria-label="name"
    role="img"
    class="relative rounded-full grid place-items-center shrink-0 overflow-hidden border-2 border-surface bg-emphasis font-semibold text-color"
    :class="[
      size === 'lg' ? 'w-10 h-10 text-sm' : 'w-7 h-7 text-xs',
      lift &&
        'cursor-default transition-transform duration-150 hover:-translate-y-0.5 hover:z-10 hover:shadow-md',
    ]"
    data-avatar-part="person"
  >
    <img
      v-if="src && !failed"
      :src="src"
      alt=""
      class="w-full h-full object-cover"
      data-avatar-part="photo"
      @error="failed = true"
    />
    <template v-else>{{ initials || initialsOf(name) }}</template>
  </span>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { initialsOf } from '../../utils/avatars'

// One person as a round avatar: their picture from `src`, or their initials
// when there is none or it fails to load; the name for screen readers and,
// unless `tooltip` says otherwise, on hover. `size` is `sm` (in a stack or a
// pill) or `lg` (beside a name in a list row); `lift` raises it above its
// neighbours on hover.
defineOptions({ name: 'CAvatar' })

const props = withDefaults(
  defineProps<{
    name: string
    initials?: string
    tooltip?: string
    src?: string
    size?: 'sm' | 'lg'
    lift?: boolean
  }>(),
  { initials: '', tooltip: undefined, src: '', size: 'sm', lift: true },
)

const failed = ref(false)
watch(
  () => props.src,
  () => (failed.value = false),
)
</script>
