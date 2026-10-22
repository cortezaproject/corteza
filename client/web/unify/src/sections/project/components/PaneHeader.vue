<template>
  <div
    class="flex flex-wrap items-start gap-3 px-3 py-3 lg:px-5 lg:py-4"
    data-test-id="pane-header"
  >
    <span
      class="w-10 h-10 rounded-lg hidden lg:grid place-items-center shrink-0 text-lg"
      :class="hue(tint).solid"
    >
      <i :class="icon" />
    </span>
    <div class="flex-1 basis-full lg:basis-48 min-w-0 flex flex-col gap-0.5">
      <h2
        class="sr-only lg:not-sr-only text-lg font-semibold leading-tight whitespace-normal break-words text-color"
      >
        {{ title }}
      </h2>
      <p v-if="lead" class="text-sm text-muted-color" data-test-id="section-lead">{{ lead }}</p>
    </div>
    <div class="shrink-0 flex flex-wrap items-center gap-3 lg:min-h-10">
      <div id="pane-count" class="pane-count flex items-center" data-test-id="pane-count" />
      <ReadOnlyPill />
      <slot name="actions" />
    </div>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import ReadOnlyPill from './shared/ReadOnlyPill.vue'

// Main-pane header band, the first band of the pane's header card (the bands
// under it draw their own top border): the section's solid hue tile, its title with its
// description under it, then its count, a read-only pill on a version that
// cannot be edited, and its actions on the right. The shell passes the
// description; the section body fills the count (see SectionLead). The row is
// top-aligned and the count, pill and actions sit level with the tile, so a
// wrapping description grows downward without moving them. When the title
// would get narrower than its basis, the count and actions wrap below it.
// Below lg the section menu row above names the section, so the tile and
// title step aside and the description takes its own line.
defineProps({
  icon: { type: String, default: 'pi pi-circle' },
  tint: { type: String, default: 'gray' },
  title: { type: String, required: true },
  lead: { type: String, default: '' },
})
</script>

<style scoped>
.pane-count > :deep(*) {
  animation: pane-count-in 0.2s ease-out;
}

@keyframes pane-count-in {
  from {
    opacity: 0;
  }
}

@media (prefers-reduced-motion: reduce) {
  .pane-count > :deep(*) {
    animation: none;
  }
}
</style>
