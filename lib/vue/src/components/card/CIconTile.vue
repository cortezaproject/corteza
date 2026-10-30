<template>
  <span class="grid place-items-center shrink-0" :class="[SIZE[size], tileClass]" data-icon-tile>
    <slot><i :class="[icon, GLYPH[size]]" aria-hidden="true" /></slot>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { hue as hueOf } from '../../utils/hues'

// The icon tile that names a thing in its hue: `solid` a filled tile with a
// white icon, `soft` a light tint. `md` beside a card or page heading, `sm`
// in a row or menu, `xs` inline with a line of text, as in a select's value.
// CEntityLabel puts a title beside it.
defineOptions({ name: 'CIconTile' })

export type IconTile = 'solid' | 'soft'

const props = withDefaults(
  defineProps<{ icon?: string; hue?: string; tile?: IconTile; size?: 'xs' | 'sm' | 'md' }>(),
  { icon: '', hue: 'gray', tile: 'solid', size: 'md' },
)

const SIZE = {
  md: 'w-10 h-10 text-lg rounded-lg',
  sm: 'w-8 h-8 text-sm rounded-lg',
  xs: 'w-5 h-5 rounded-md',
}

// The glyph's size where the icon font's own 1rem would crowd the tile; it
// keeps the larger tiles' proportion, about two fifths of the tile.
const GLYPH = { md: '', sm: '', xs: 'text-[0.5rem]' }

const tileClass = computed(() => {
  const h = hueOf(props.hue)
  return props.tile === 'soft' ? `${h.bg} ${h.text}` : h.solid
})
</script>
