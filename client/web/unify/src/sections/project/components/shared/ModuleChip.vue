<template>
  <ResourceChip :icon="identity.icon" :hue="identity.hue" :label="module.name || module.handle" />
</template>

<script setup>
import { isHue } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { moduleIdentity } from '../../config/dataLayer'
import ResourceChip from './ResourceChip.vue'

// A module named on its own, as a square chip with the icon and hue it has in
// Build › Data Layer.
const props = defineProps({
  module: { type: Object, required: true },
})

const identity = computed(() => moduleIdentity(props.module, isHue))
</script>
