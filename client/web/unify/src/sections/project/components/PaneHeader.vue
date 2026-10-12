<template>
  <div
    class="flex flex-wrap items-center gap-3 px-3 py-3 lg:px-5 lg:py-4 bg-emphasis"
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
      <div id="pane-lead" />
    </div>
    <div id="pane-count" class="shrink-0 flex items-center" data-test-id="pane-count" />
    <ReadOnlyPill />
    <slot name="actions" />
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import ReadOnlyPill from './shared/ReadOnlyPill.vue'

// Main-pane header band, the first band of the pane's header card (the bands
// under it draw their own top border): the section's solid hue tile, its title with its
// description under it, then its count, a read-only pill on a version that
// cannot be edited, and its actions on the right. The section
// body fills the description and count (see SectionLead). When the title
// would get narrower than its basis, the count and actions wrap below it.
// Below lg the section menu row above names the section, so the tile and
// title step aside and the description takes its own line.
defineProps({
  icon: { type: String, default: 'pi pi-circle' },
  tint: { type: String, default: 'gray' },
  title: { type: String, required: true },
})
</script>
