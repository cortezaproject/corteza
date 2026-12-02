<template>
  <CPanel flush class="chat-view text-sm" data-test-id="chat-view">
    <template v-if="title || $slots.kind" #title>
      <span class="inline-flex flex-wrap items-center gap-2 text-sm">
        <span v-if="title" class="whitespace-normal break-words">{{ title }}</span>
        <slot name="kind" />
      </span>
    </template>
    <template v-if="title && $slots.aside" #actions>
      <slot name="aside" />
    </template>

    <slot />

    <footer
      v-if="$slots.footer"
      class="flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2 border-t border-surface text-xs text-muted-color"
      data-section-part="footer"
    >
      <slot name="footer" />
    </footer>
  </CPanel>
</template>

<script setup lang="ts">
import CPanel from '../card/CPanel.vue'

// The frame every chat view sits in: a flush panel headed by what it shows,
// its kind beside the title and its count or status on the right, and a
// footer saying where the figures come from and where they open. Without a
// title or a kind it has no header.
defineOptions({ name: 'CChatViewPanel' })

defineProps<{ title: string }>()
</script>

<style scoped>
/* A table's outer columns line up with the panel's title and footer. */
.chat-view :deep(.p-datatable th:first-child),
.chat-view :deep(.p-datatable td:first-child) {
  padding-inline-start: 1rem;
}
.chat-view :deep(.p-datatable th:last-child),
.chat-view :deep(.p-datatable td:last-child) {
  padding-inline-end: 1rem;
}
</style>
