<template>
  <div class="border border-surface rounded-lg overflow-hidden" data-test-id="companion-page-tree">
    <div class="flex items-center gap-2.5 px-3 py-2.5 border-b border-surface bg-surface">
      <i class="pi pi-sitemap text-xs text-muted-color" />
      <span
        class="flex-1 min-w-0 whitespace-normal break-words text-xs font-bold uppercase tracking-wider text-muted-color"
        data-test-id="companion-page-tree-label"
      >
        {{ label }}
      </span>
      <CPill tone="purple" data-test-id="companion-page-tree-chip">{{ chip }}</CPill>
    </div>
    <div class="flex flex-col gap-1.5 p-3 bg-emphasis">
      <p
        v-if="!rows.length"
        class="text-xs text-muted-color"
        data-test-id="companion-page-tree-empty"
      >
        {{ empty }}
      </p>
      <div
        v-for="r in rows"
        :key="r.key"
        class="flex items-center gap-2.5 px-3 py-1.5 rounded-lg ring-1 ring-inset"
        :class="[r.isNew ? NEW : 'bg-surface ring-surface', r.depth ? 'ml-6' : '']"
        :data-test-id="`companion-page-tree-row-${r.key}`"
      >
        <span
          class="shrink min-w-0 whitespace-normal break-words text-sm text-color"
          :class="r.depth ? 'font-medium' : 'font-semibold'"
          data-test-id="companion-page-tree-name"
        >
          {{ r.name }}
        </span>
        <CPill :tone="r.tone" class="shrink-0" data-test-id="companion-page-tree-tag">
          {{ r.tag }}
        </CPill>
        <span
          class="flex-1 min-w-0 whitespace-normal break-words text-right text-xs text-muted-color"
        >
          {{ r.note }}
        </span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'

// A step's visual: the page tree a flow will leave, each row a page tagged
// as new, hidden or already there, a record page indented under its list.
defineProps({
  label: { type: String, default: '' },
  chip: { type: String, default: '' },
  // [{ key, name, tag, tone, note, depth, isNew }]
  rows: { type: Array, required: true },
  empty: { type: String, default: '' },
})

const { CPill } = components

const NEW = [hue('purple').bg, hue('purple').ring].join(' ')
</script>
