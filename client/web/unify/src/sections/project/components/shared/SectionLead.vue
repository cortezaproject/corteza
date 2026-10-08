<template>
  <Teleport to="#pane-lead" defer>
    <p v-if="text" class="text-sm text-muted-color" data-test-id="section-lead">{{ text }}</p>
  </Teleport>
  <Teleport to="#pane-count" defer>
    <slot />
  </Teleport>
</template>

<script setup>
// A section's description and count, shown in the section pane's header band:
// the description under the section's name, the count on the right before the
// view toggle.
defineProps({
  text: { type: String, default: '' },
})
</script>
