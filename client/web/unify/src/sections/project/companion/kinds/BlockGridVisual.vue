<template>
  <div class="border border-surface rounded-lg overflow-hidden" data-test-id="companion-block-grid">
    <div class="flex items-center gap-2.5 px-3 py-2.5 border-b border-surface bg-surface">
      <i class="pi pi-objects-column text-xs text-muted-color" />
      <span
        class="flex-1 min-w-0 whitespace-normal break-words text-xs font-bold uppercase tracking-wider text-muted-color"
        data-test-id="companion-block-grid-label"
      >
        {{ label }}
      </span>
      <CPill tone="purple" data-test-id="companion-block-grid-chip">{{ chip }}</CPill>
    </div>
    <div class="p-3 bg-emphasis">
      <ScreenPreview :placed="placed" :highlight="highlight" />
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import ScreenPreview from '../../components/pages/ScreenPreview.vue'

// A step's visual: the page to scale on the 48-column grid with the block
// being set up on it, lit, and what is already there muted.
defineProps({
  label: { type: String, default: '' },
  chip: { type: String, default: '' },
  // [{ blockID, kind, title, x, y, w, h }]
  placed: { type: Array, required: true },
  highlight: { type: [String, Array], default: '' },
})

const { CPill } = components
</script>
