<template>
  <span
    class="inline-flex items-center max-w-full min-w-0 gap-1 rounded-full ring-1 ring-inset font-medium leading-tight"
    :class="[tint, small ? 'px-2 py-0.5 text-xs' : 'px-2.5 py-1 text-sm']"
    :data-hue="hueName"
    data-label
  >
    <i v-if="icon" :class="[icon, 'shrink-0 text-[0.9em]']" aria-hidden="true" />
    <span class="min-w-0 whitespace-normal break-words">{{ name }}</span>
    <button
      v-if="removable"
      type="button"
      class="shrink-0 -me-0.5 ms-0.5 rounded-full opacity-70 hover:opacity-100 focus-visible:outline-2 focus-visible:outline-offset-1"
      :aria-label="removeLabel || name"
      data-label-remove
      @click.stop="$emit('remove')"
    >
      <i class="pi pi-times text-[0.7em]" aria-hidden="true" />
    </button>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { hue, isHue } from '../../utils/hues'
import { LABEL_HUE_DEFAULT } from './labels'

// A label: a rounded pill tinted in the label's hue, its icon and name in the
// same colour. Labels say what a resource is grouped under; a status is a
// CPill and a kind of thing a square CTypeChip. A long name wraps.
defineOptions({ name: 'CLabel' })

const props = withDefaults(
  defineProps<{
    name: string
    color?: string
    icon?: string
    small?: boolean
    removable?: boolean
    removeLabel?: string
  }>(),
  { color: LABEL_HUE_DEFAULT, icon: '', small: false, removable: false, removeLabel: '' },
)

defineEmits<{ remove: [] }>()

const hueName = computed(() => (isHue(props.color) ? props.color : LABEL_HUE_DEFAULT))
const tint = computed(() => `${hue(hueName.value).pill} ${hue(hueName.value).ring}`)
</script>
