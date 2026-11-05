<template>
  <CIconTile
    v-if="icon || image"
    :icon="icon"
    :hue="hue"
    tile="solid"
    size="md"
    class="mr-1"
    data-topbar-part="tile"
    data-title-exclude
  >
    <img v-if="image" :src="image" alt="" class="w-full h-full object-contain p-1" />
  </CIconTile>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'

// The tile of the resource a screen is about, before its name in the topbar:
// solid in its hue, as its row in the drawer is while it is open. No icon and
// no image, no tile. It stays out of the tab title the topbar text gives.
const { CIconTile } = components

defineProps({
  icon: { type: String, default: '' },
  image: { type: String, default: '' },
  hue: { type: String, default: 'gray' },
})
</script>
