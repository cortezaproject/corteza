<template>
  <span
    class="rounded-lg grid place-items-center shrink-0"
    :class="[SIZE[size], tileClass]"
    data-icon-tile
  >
    <slot><i :class="icon" aria-hidden="true" /></slot>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { hue as hueOf } from '../../utils/hues'

// The icon tile that names a thing in its hue: `solid` a filled tile with a
// white icon, `soft` a light tint. `md` beside a card or page heading, `sm`
// in a row or menu. CEntityLabel puts a title beside it.
defineOptions({ name: 'CIconTile' })

export type IconTile = 'solid' | 'soft'

const props = withDefaults(
  defineProps<{ icon?: string; hue?: string; tile?: IconTile; size?: 'sm' | 'md' }>(),
  { icon: '', hue: 'gray', tile: 'solid', size: 'md' },
)

const SIZE = {
  md: 'w-10 h-10 text-lg',
  sm: 'w-8 h-8 text-sm',
}

const tileClass = computed(() => {
  const h = hueOf(props.hue)
  return props.tile === 'soft' ? `${h.bg} ${h.text}` : h.solid
})
</script>
