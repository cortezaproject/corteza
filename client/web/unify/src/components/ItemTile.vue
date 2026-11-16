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
    :hue="hue"
    :tile="hue ? 'soft' : 'bare'"
    :lift="!!hue"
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
// or its image; a resource that picked neither draws none, and an icon picked
// without a colour is drawn bare. `kindFallback` gives that icon its kind's
// colour instead, for a project register, which draws its own. An icon tile
// rests in its tint and fills while its row is hovered.
const { CIconTile } = components

const props = defineProps({
  icon: { type: [String, Object], default: '' },
  color: { type: String, default: '' },
  kind: { type: String, default: '' },
  image: { type: String, default: '' },
  kindFallback: { type: Boolean, default: false },
})

const hue = computed(() => {
  if (isHue(props.color)) return props.color
  return props.kindFallback ? resourceKind(props.kind)?.hue || '' : ''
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
