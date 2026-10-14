<template>
  <section
    class="page-tree-hidden flex flex-col gap-3 transition-colors"
    :class="{ 'page-tree-hidden-droppable': carrying, 'page-tree-hidden-target': target }"
    data-test-id="page-tree-hidden"
  >
    <!-- The one root, so the host's ref is this element: the pages the
         navigation leaves out, apart from the tree, and while a page is
         carried the place to drop it to hide it -->
    <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
      <h3
        class="m-0 text-xs font-semibold uppercase tracking-wide text-muted-color flex items-center gap-2"
      >
        <span class="pi pi-eye-slash text-xs" aria-hidden="true" />
        {{ $t('page.list.hiddenPages') }}
        <span v-if="nodes.length" class="font-normal">{{ nodes.length }}</span>
      </h3>
      <span v-if="hint || (tree.canDrag.value && dropHint)" class="text-xs text-muted-color">
        {{ hint }}
        <template v-if="tree.canDrag.value && dropHint">
          <template v-if="hint">·</template>
          {{ dropHint }}
        </template>
      </span>
    </div>
    <PageTreeBranch v-if="nodes.length" :nodes="nodes" :parent-id="HIDDEN_PARENT" :depth="0" flat />
  </section>
</template>

<script setup>
import { inject } from 'vue'
import PageTreeBranch from './PageTreeBranch.vue'
import { HIDDEN_PARENT } from './usePageTreeDrag'

// The hidden section under a page tree: the hidden pages flat, a heading
// with their count, and the hints the host gives it. `carrying` while a page
// is carried anywhere, `target` while it is over this section.
defineProps({
  nodes: { type: Array, required: true },
  carrying: { type: Boolean, default: false },
  target: { type: Boolean, default: false },
  // What hidden means here, and what a drop here does
  hint: { type: String, default: '' },
  dropHint: { type: String, default: '' },
})

const tree = inject('pageTree')
</script>

<style scoped>
/* The section sits under a rule below the tree. While a page is carried it
 * is boxed as a place to drop it, the box drawn out into the host's padding
 * so nothing inside moves, and it lights up like a target row when the page
 * is over it. */
.page-tree-hidden {
  margin-top: 1.25rem;
  padding-top: 1rem;
  border-top: 1px solid var(--p-content-border-color);
}

.page-tree-hidden-droppable {
  margin: 1.25rem -0.75rem 0;
  padding: 1rem 0.75rem 0.75rem;
  border: 1px dashed var(--page-tree-guide);
  border-radius: 0.375rem;
}

.page-tree-hidden-target {
  border-style: solid;
  border-color: var(--p-primary-color);
  box-shadow: inset 0 0 0 1px var(--p-primary-color);
  background: color-mix(in srgb, var(--p-primary-color) 8%, var(--p-content-background));
}
</style>
