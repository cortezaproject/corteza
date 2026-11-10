<template>
  <CPageHeader :description="lead" data-test-id="pane-header">
    <template #tile>
      <span class="shrink-0" :class="named ? 'block' : 'hidden lg:block'">
        <CIconTile :icon="icon" :hue="tint" />
      </span>
    </template>
    <template #title>
      <span :class="{ 'sr-only lg:not-sr-only': !named }">{{ title }}</span>
    </template>
    <template #actions>
      <div id="pane-count" class="pane-count flex items-center" data-test-id="pane-count" />
      <ReadOnlyPill />
      <slot name="actions" />
      <div
        id="pane-actions"
        class="flex items-center gap-2 empty:hidden"
        data-test-id="pane-actions"
      />
    </template>
    <template #toolbar>
      <slot name="toolbar" />
    </template>
  </CPageHeader>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import ReadOnlyPill from './shared/ReadOnlyPill.vue'

const { CIconTile, CPageHeader } = components

// A pane's header card: CPageHeader with the section's hue tile, its title
// and description, then its count, a read-only pill on a version that cannot
// be edited, and its actions on the right, an editor's Save last
// (`#pane-actions`, filled by the section body); `#toolbar` holds the bands under
// it, a register's toolbar among them, each drawing its own top border. The
// shell passes the description; the section body fills the count (see
// SectionLead). Below lg the section menu row above names the section, so the
// tile and title step aside and the description takes the line, unless
// `named` says there is no such row.
defineProps({
  icon: { type: String, default: 'pi pi-circle' },
  tint: { type: String, default: 'gray' },
  title: { type: String, required: true },
  lead: { type: String, default: '' },
  // Shows the tile and title at every size, on a page with no section menu.
  named: { type: Boolean, default: false },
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
