<template>
  <span
    class="inline-flex items-center gap-1.5 max-w-full rounded-md border border-surface bg-surface py-0.5 pl-0.5 pr-2 text-xs font-medium text-color"
    data-entity-tag
  >
    <CIconTile :icon="icon" :hue="hue" :tile="tile" size="xs" />
    <span class="min-w-0 whitespace-normal break-words">
      {{ name }}
      <span v-if="detail" class="text-muted-color" data-entity-tag-detail>· {{ detail }}</span>
    </span>
  </span>
</template>

<script setup lang="ts">
import CIconTile, { type IconTile } from './CIconTile.vue'

// A thing referred to inline, as on another thing's card or row: its icon tile
// in its hue and its name, with an optional muted detail after it, such as the
// version of the project a resource belongs to.
defineOptions({ name: 'CEntityTag' })

withDefaults(
  defineProps<{
    name: string
    icon?: string
    hue?: string
    tile?: IconTile
    detail?: string
  }>(),
  { icon: '', hue: 'gray', tile: 'solid', detail: '' },
)
</script>
