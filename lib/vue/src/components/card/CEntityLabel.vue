<template>
  <div
    class="flex items-start min-w-0"
    :class="size === 'sm' ? 'gap-2' : 'gap-3'"
    data-entity-label
  >
    <span
      v-if="icon || $slots.icon"
      class="rounded-lg grid place-items-center shrink-0"
      :class="[SIZE[size].tile, tileClass]"
      data-entity-part="tile"
    >
      <slot name="icon"><i :class="icon" aria-hidden="true" /></slot>
    </span>
    <div class="flex-1 min-w-0" :class="{ 'self-center': !hasSubtitle }">
      <div
        class="font-semibold leading-tight text-color whitespace-normal break-words"
        :class="SIZE[size].title"
        data-entity-part="title"
      >
        <slot name="title">{{ title }}</slot>
      </div>
      <div
        v-if="hasSubtitle"
        class="text-xs text-muted-color mt-0.5 whitespace-normal break-words"
        data-entity-part="subtitle"
      >
        <slot name="subtitle">{{ subtitle }}</slot>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, useSlots } from 'vue'
import { hue as hueOf } from '../../utils/hues'

// How a thing is named in a row, card, banner or menu: an icon tile in its hue,
// the title and an optional caption beneath. `solid` is a filled tile with a
// white icon, `soft` a light tint. `md` is a card's header, `sm` a table cell
// or a list row.
defineOptions({ name: 'CEntityLabel' })

export type EntityTile = 'solid' | 'soft'

const props = withDefaults(
  defineProps<{
    title?: string
    subtitle?: string
    icon?: string
    hue?: string
    tile?: EntityTile
    size?: 'sm' | 'md'
  }>(),
  { title: '', subtitle: '', icon: '', hue: 'gray', tile: 'solid', size: 'md' },
)

const slots = useSlots()

const SIZE = {
  md: { tile: 'w-10 h-10 text-lg', title: 'text-base' },
  sm: { tile: 'w-8 h-8 text-sm', title: 'text-sm' },
}

const hasSubtitle = computed(() => !!(props.subtitle || slots.subtitle))

const tileClass = computed(() => {
  const h = hueOf(props.hue)
  return props.tile === 'soft' ? `${h.bg} ${h.text}` : h.solid
})
</script>
