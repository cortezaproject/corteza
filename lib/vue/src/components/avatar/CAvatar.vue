<template>
  <span
    v-tooltip.bottom="{ value: tip, showDelay: 500 }"
    :aria-label="said"
    role="img"
    class="relative rounded-full grid place-items-center shrink-0 border-surface bg-emphasis font-semibold text-color"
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
      class="w-full h-full rounded-full object-cover"
      data-avatar-part="photo"
      @error="failed = true"
    />
    <template v-else>{{ initials || initialsOf(name) }}</template>
    <span
      v-if="status"
      class="c-avatar-status"
      :class="[`is-${status}`, size === 'lg' ? 'is-lg' : size === 'md' ? 'is-md' : '']"
      aria-hidden="true"
      data-avatar-part="status"
      :data-status="status"
    />
  </span>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { initialsOf } from '../../utils/avatars'

// One person as a round avatar: their picture from `src`, or their initials
// when there is none or it fails to load, in `color` on `bgColor` or the
// theme's; the name for screen readers and, unless `tooltip` says otherwise, on
// hover. `size` is `xs` (24px, a read receipt or the face in a quote), `sm` (in a stack or a pill), `md` (the height of a topbar
// control) or `lg` (beside a name in a list row); `lift` raises it above its
// neighbours on hover. `status` puts a soft dot on its rim, lower right, for a
// person online (filled) or away (an outline), and says it in the name read
// out and shown on hover.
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
    status?: 'online' | 'away' | ''
  }>(),
  {
    initials: '',
    tooltip: undefined,
    src: '',
    color: '',
    bgColor: '',
    size: 'sm',
    lift: true,
    status: '',
  },
)

const { t } = useI18n()

// The name, and the status after it when there is one.
const said = computed(() =>
  props.status ? t(`general.status.withName.${props.status}`, { name: props.name }) : props.name,
)
const tip = computed(() => {
  const own = props.tooltip ?? props.name
  return own && props.status ? t(`general.status.withName.${props.status}`, { name: own }) : own
})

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

<style scoped>
/* The dot's centre sits on the circle at 45 degrees, lower right (lower left
   right to left); its edge is cut out of the avatar in the colour behind it
   (--avatar-ring). */
.c-avatar-status {
  --d: 6px;
  position: absolute;
  inset-inline-start: calc(85.36% - var(--d) / 2);
  inset-block-start: calc(85.36% - var(--d) / 2);
  width: var(--d);
  height: var(--d);
  border-radius: 9999px;
  box-shadow: 0 0 0 1px var(--avatar-ring, var(--p-content-background));
  pointer-events: none;
}
.c-avatar-status.is-md {
  --d: 7px;
}
.c-avatar-status.is-lg {
  --d: 8px;
}
.c-avatar-status.is-online {
  background: #a3d4ba;
}
.c-avatar-status.is-away {
  background: var(--avatar-ring, var(--p-content-background));
  box-shadow:
    0 0 0 1px var(--avatar-ring, var(--p-content-background)),
    inset 0 0 0 1px #d9c08f;
}
:global(.dark) .c-avatar-status.is-online {
  background: #5f9c7d;
}
:global(.dark) .c-avatar-status.is-away {
  box-shadow:
    0 0 0 1px var(--avatar-ring, var(--p-content-background)),
    inset 0 0 0 1px #a88b52;
}
</style>
