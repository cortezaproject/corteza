<template>
  <div
    class="flex items-start min-w-0"
    :class="size === 'sm' ? 'gap-2' : 'gap-3'"
    data-entity-label
  >
    <CIconTile
      v-if="icon || $slots.icon"
      :icon="icon"
      :hue="hue"
      :tile="tile"
      :size="size"
      :lift="lift"
      data-entity-part="tile"
    >
      <slot name="icon"><i :class="icon" aria-hidden="true" /></slot>
    </CIconTile>
    <div class="flex-1 min-w-0" :class="{ 'self-center': !hasSubtitle() }">
      <div
        class="font-semibold leading-tight text-color whitespace-normal break-words"
        :class="SIZE[size].title"
        data-entity-part="title"
      >
        <slot name="title">{{ title }}</slot>
      </div>
      <div v-if="hasSubtitle()" class="text-caption mt-0.5" data-entity-part="subtitle">
        <slot name="subtitle">{{ subtitle }}</slot>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useSlots } from 'vue'
import CIconTile, { type IconTile } from './CIconTile.vue'

// How a thing is named in a row, card, banner or menu: an icon tile in its hue,
// the title and an optional caption beneath. `solid` is a filled tile with a
// white icon, `soft` a light tint. `md` is a card's header, `sm` a table cell
// or a list row. `lift` fades a soft tile to solid while a `group` ancestor
// is hovered.
defineOptions({ name: 'CEntityLabel' })

export type EntityTile = IconTile

const props = withDefaults(
  defineProps<{
    title?: string
    subtitle?: string
    icon?: string
    hue?: string
    tile?: EntityTile
    size?: 'sm' | 'md'
    lift?: boolean
  }>(),
  { title: '', subtitle: '', icon: '', hue: 'gray', tile: 'solid', size: 'md', lift: false },
)

const slots = useSlots()

const SIZE = {
  md: { title: 'text-base' },
  sm: { title: 'text-sm' },
}

// Whether there is a caption, read at each render: slots are not reactive.
const hasSubtitle = () => !!(props.subtitle || slots.subtitle)
</script>
