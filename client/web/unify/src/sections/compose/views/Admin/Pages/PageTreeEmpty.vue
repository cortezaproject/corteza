<template>
  <div
    class="page-tree-empty flex flex-col items-center justify-center gap-1 text-center transition-colors"
    :class="{ 'page-tree-empty-target': target }"
    data-test-id="page-tree-empty"
  >
    <span class="text-sm font-medium">{{ label }}</span>
    <span v-if="hint" class="text-xs text-muted-color">{{ hint }}</span>
  </div>
</template>

<script setup>
// The page tree with no page in the navigation: a box to drop a hidden page
// into, lit up like a target row while a carried page would land in it.
defineProps({
  label: { type: String, required: true },
  hint: { type: String, default: '' },
  target: { type: Boolean, default: false },
})
</script>

<style scoped>
/* Drawn like the hidden section's box below it, both standing a little out
 * past the rows' edge so the two line up */
.page-tree-empty {
  min-height: 5rem;
  margin: 0 -0.375rem;
  padding: 1rem 0.75rem;
  border: 1px dashed var(--page-tree-guide);
  border-radius: 0.375rem;
}

.page-tree-empty-target {
  border-style: solid;
  border-color: var(--p-primary-color);
  box-shadow: inset 0 0 0 1px var(--p-primary-color);
  background: color-mix(in srgb, var(--p-primary-color) 8%, var(--p-content-background));
}
</style>
