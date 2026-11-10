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
    <img
      :src="tile.image"
      alt=""
      class="w-full h-full object-contain p-0.5"
      @error="failed = tile.image"
    />
  </CIconTile>
  <CIconTile
    v-else-if="tile"
    :icon="tile.icon"
    :hue="isHue(color) ? color : resourceKind(kind)?.hue || 'gray'"
    tile="soft"
    lift
    size="sm"
    data-test-id="item-tile"
    data-item-tile="icon"
  />
</template>

<script setup>
import { components, isHue, resourceKind } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { itemTile } from '@/utils/itemNav'

// The tile before a resource's name in a list: its own icon in its own colour,
// or its image; a resource that picked neither draws none. An icon picked
// without a colour takes its kind's. An icon tile rests in its tint and fills
// while its row is hovered.
const { CIconTile } = components

const props = defineProps({
  icon: { type: [String, Object], default: '' },
  color: { type: String, default: '' },
  kind: { type: String, default: '' },
  image: { type: String, default: '' },
})

// An image that would not load; the tile falls back to its kind's icon.
const failed = ref('')

const tile = computed(() => {
  if (props.image && props.image !== failed.value) return { image: props.image }
  if (props.image) return { icon: resourceKind(props.kind)?.icon || '' }
  const own = itemTile(props.icon, '')
  if (own.image) return { image: own.image }
  return own.icon ? { icon: own.icon } : null
})
</script>
