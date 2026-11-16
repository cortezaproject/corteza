<template>
  <span class="grid place-items-center shrink-0" :class="[SIZE[size], tileClass]" data-icon-tile>
    <slot><i :class="[icon, GLYPH[size]]" aria-hidden="true" /></slot>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { hue as hueOf } from '../../utils/hues'

// The icon tile that names a thing in its hue: `solid` a filled tile with a
// white icon, `soft` a tint with the glyph in the hue, `bare` the glyph alone
// in the tile's place, for a thing that picked no colour. `md` beside a card or
// page heading, `sm` in a row or menu, `xs` inline with a line of text, as in
// a select's value. CEntityLabel puts a title beside it. A `lift` tile is
// soft and fades to solid while a `group` ancestor is hovered.
defineOptions({ name: 'CIconTile' })

export type IconTile = 'solid' | 'soft' | 'bare'

const props = withDefaults(
  defineProps<{
    icon?: string
    hue?: string
    tile?: IconTile
    size?: 'xs' | 'sm' | 'md'
    lift?: boolean
  }>(),
  { icon: '', hue: 'gray', tile: 'solid', size: 'md', lift: false },
)

const SIZE = {
  md: 'w-10 h-10 text-lg rounded-lg',
  sm: 'w-8 h-8 text-sm rounded-lg',
  xs: 'w-5 h-5 rounded-md',
}

// The glyph's size where the icon font's own 1rem would crowd the tile, about
// half of it.
const GLYPH = { md: '', sm: '', xs: 'text-[0.6rem]' }

const tileClass = computed(() => {
  if (props.tile === 'bare') return 'text-color'
  const h = hueOf(props.hue)
  if (props.lift) return `${h.tint} ${h.lift} transition-colors duration-150`
  return props.tile === 'soft' ? h.tint : h.solid
})
</script>
