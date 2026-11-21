<template>
  <span
    v-tooltip.bottom="{ value: tooltip ?? name, showDelay: 500 }"
    :aria-label="name"
    role="img"
    class="relative rounded-full grid place-items-center shrink-0 overflow-hidden border-surface bg-emphasis font-semibold text-color"
    :style="{ color: color || undefined, backgroundColor: bgColor || undefined }"
    :class="[
      size === 'lg'
        ? 'w-10 h-10 text-sm border-2'
        : size === 'md'
          ? 'w-[34px] h-[34px] text-xs border-2'
          : size === 'xs'
            ? 'w-[24px] h-[24px] text-[10px] border'
            : 'w-7 h-7 text-xs border-2',
      lift &&
        'cursor-default transition-transform duration-150 hover:-translate-y-0.5 hover:z-10 hover:shadow-md',
    ]"
    data-avatar-part="person"
  >
    <img
      v-if="src && !failed"
      ref="photo"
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
import { onBeforeUnmount, ref, watch } from 'vue'
import { initialsOf } from '../../utils/avatars'

// One person as a round avatar: their picture from `src`, or their initials
// when there is none or it fails to load, in `color` on `bgColor` or the
// theme's; the name for screen readers and, unless `tooltip` says otherwise, on
// hover. `size` is `xs` (24px, a read receipt or the face in a quote), `sm` (in a stack or a pill), `md` (the height of a topbar
// control) or `lg` (beside a name in a list row); `lift` raises it above its
// neighbours on hover.
defineOptions({ name: 'CAvatar' })

const props = withDefaults(
  defineProps<{
    name: string
    initials?: string
    tooltip?: string
    src?: string
    color?: string
    bgColor?: string
    size?: 'xs' | 'sm' | 'md' | 'lg'
    lift?: boolean
  }>(),
  {
    initials: '',
    tooltip: undefined,
    src: '',
    color: '',
    bgColor: '',
    size: 'sm',
    lift: true,
  },
)

const failed = ref(false)
watch(
  () => props.src,
  () => (failed.value = false),
)

// A picture still loading when the avatar goes away is cancelled; left
// running, it holds one of the browser's few connections to the server and
// the next view's requests wait behind it
const photo = ref<HTMLImageElement>()
onBeforeUnmount(() => {
  if (photo.value && !photo.value.complete) photo.value.removeAttribute('src')
})
</script>
