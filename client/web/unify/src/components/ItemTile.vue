<template>
  <CIconTile
    v-if="tile?.image"
    hue="gray"
    tile="soft"
    size="sm"
    class="overflow-hidden"
    data-test-id="item-tile"
    data-item-tile="image"
  >
    <img :src="tile.image" alt="" class="w-full h-full object-contain p-0.5" />
  </CIconTile>
  <CIconTile
    v-else-if="tile"
    :icon="tile.icon"
    :hue="isHue(color) ? color : resourceKind(kind)?.hue || 'gray'"
    tile="solid"
    size="sm"
    data-test-id="item-tile"
    data-item-tile="icon"
  />
</template>

<script setup>
import { components, isHue, resourceKind } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { itemTile } from '@/utils/itemNav'

// The tile before a resource's name in a list: its own icon in its own colour,
// or its image; a resource that picked neither draws none. An icon picked
// without a colour takes its kind's.
const { CIconTile } = components

const props = defineProps({
  icon: { type: [String, Object], default: '' },
  color: { type: String, default: '' },
  kind: { type: String, default: '' },
  image: { type: String, default: '' },
})

const tile = computed(() => {
  if (props.image) return { image: props.image }
  const own = itemTile(props.icon, '')
  if (own.image) return { image: own.image }
  return own.icon ? { icon: own.icon } : null
})
</script>
