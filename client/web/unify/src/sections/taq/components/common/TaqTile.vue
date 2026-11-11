<template>
  <CIconTile
    v-if="logo"
    :size="size"
    class="!bg-white ring-1 ring-inset ring-slate-300 dark:ring-slate-600"
    data-taq-tile="logo"
  >
    <TaqIcon :icon="icon" :fallback="fallback" :class="LOGO[size]" />
  </CIconTile>
  <CIconTile
    v-else
    :icon="'pi pi-' + glyph"
    :hue="hue"
    :tile="solid ? 'solid' : 'soft'"
    :lift="lift && !solid"
    :size="size"
    :data-taq-tile="solid ? 'solid' : 'soft'"
  />
</template>

<script setup>
import CIconTile from '@planetcrust/human-vue/src/components/card/CIconTile.vue'
import { computed } from 'vue'
import TaqIcon from './TaqIcon.vue'

// A TAQ step, trigger or category as an icon tile in its category's hue: soft
// at rest, solid while it is the one picked or selected, lifting to solid on
// a `group` hover when `lift` is set. A connector's logo sits on a white tile
// instead, the same whether picked or not.

const props = defineProps({
  icon: { type: Object, default: undefined },
  fallback: { type: Object, default: undefined },
  hue: { type: String, default: 'orange' },
  solid: { type: Boolean, default: false },
  lift: { type: Boolean, default: false },
  size: { type: String, default: 'md' },
})

const LOGO = { md: 'text-xl', sm: 'text-base', xs: 'text-[0.7rem]' }

const resolved = computed(() => props.icon ?? props.fallback)
const logo = computed(() => !!resolved.value && resolved.value.type !== 'name')
const glyph = computed(() => resolved.value?.value || 'cog')
</script>
