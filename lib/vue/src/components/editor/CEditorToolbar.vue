<template>
  <div
    class="bg-surface border border-surface rounded-xl px-4 py-3 flex flex-wrap items-center justify-end gap-2"
    data-editor-toolbar
  >
    <div
      v-if="createTo || $slots.start"
      class="mr-auto flex flex-wrap items-center gap-3 min-w-0"
      data-toolbar-part="start"
    >
      <CRouterLinkButton
        v-if="createTo"
        :to="createTo"
        :label="createLabel"
        icon="pi pi-plus"
        severity="secondary"
        text
        size="small"
        data-test-id="editor-toolbar-create"
      />
      <slot name="start" />
    </div>
    <slot />
  </div>
</template>

<script setup lang="ts">
import type { RouteLocationRaw } from 'vue-router'
import CRouterLinkButton from '../navigation/CRouterLinkButton.vue'

// The card an editor's state and actions sit in, above its sections: pass it
// in the `toolbar` slot of CEditorSections so it stays put while they scroll.
// The left edge holds the New button for the resource's create screen
// (`createTo`, given only where creating is allowed) — a plain text button,
// so the editor's own Save stays its one primary action — and the `start` slot,
// such as a state tag; the default slot's actions line up on the right.
defineProps<{
  createTo?: RouteLocationRaw | null
  createLabel?: string
}>()
</script>
