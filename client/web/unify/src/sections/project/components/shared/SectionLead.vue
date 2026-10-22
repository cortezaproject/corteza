<template>
  <Teleport to="#pane-count" defer>
    <slot />
  </Teleport>
</template>

<script setup>
import { getCurrentInstance, inject, onBeforeUnmount, watchEffect } from 'vue'

// A section's description and count, shown in the section pane's header band:
// the description under the section's name, the count on the right before the
// view toggle. The shell draws the description from the section's own lead,
// so it is there before the body loads; `text` replaces it while this body
// is mounted.
const props = defineProps({
  text: { type: String, default: '' },
})

const paneLead = inject('projectPaneLead', null)
const owner = getCurrentInstance().uid

watchEffect(() => {
  if (paneLead) paneLead.value = props.text ? { owner, text: props.text } : null
})

onBeforeUnmount(() => {
  if (paneLead?.value?.owner === owner) paneLead.value = null
})
</script>
