<template>
  <div
    class="bg-surface border border-surface rounded-xl px-4 py-3 flex flex-wrap items-center justify-end gap-2"
    data-editor-toolbar
  >
    <slot />
  </div>
</template>

<script setup lang="ts">
// The card an editor's state and actions sit in, above its sections: pass it
// in the `toolbar` slot of CEditorSections so it stays put while they scroll.
// Its items line up on the right; give one `mr-auto` to hold the left edge.
</script>
