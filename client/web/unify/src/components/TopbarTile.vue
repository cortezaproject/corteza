<template>
  <CIconTile
    v-if="icon || image || letter"
    :icon="icon"
    :hue="hue"
    tile="solid"
    size="md"
    class="mr-1"
    data-topbar-part="tile"
  >
    <img v-if="image" :src="image" alt="" class="w-full h-full object-contain p-1" />
    <span v-else-if="!icon" class="font-semibold" data-topbar-part="letter">{{ letter }}</span>
  </CIconTile>
</template>

<script setup>
import { computed } from 'vue'
import { components, initialOf } from '@planetcrust/human-vue'

// The tile of the resource a screen is about, before its name in the topbar:
// solid in its hue, as its row in the drawer is while it is open. Its image,
// else its icon, else the first letter of its name.
const { CIconTile } = components

const props = defineProps({
  icon: { type: String, default: '' },
  image: { type: String, default: '' },
  hue: { type: String, default: 'gray' },
  label: { type: String, default: '' },
})

const letter = computed(() => initialOf(props.label))
</script>
