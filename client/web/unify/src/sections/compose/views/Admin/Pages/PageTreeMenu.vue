<template>
  <section :class="PAGE_TREE_CARD" data-test-id="page-tree-menu">
    <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
      <h3
        class="m-0 text-xs font-semibold uppercase tracking-wide text-muted-color flex items-center gap-2"
      >
        <span class="pi pi-bars text-xs" aria-hidden="true" />
        {{ title }}
      </h3>
      <span v-if="hint" class="text-xs text-muted-color" data-test-id="page-tree-menu-hint">
        {{ hint }}
      </span>
    </div>
    <PageTreeBranch
      v-if="nodes.length"
      :nodes="nodes"
      parent-id="0"
      :depth="0"
      root
      class="page-tree"
    />
    <PageTreeEmpty
      v-else-if="tree.canDrag.value && emptyLabel"
      :label="emptyLabel"
      :hint="emptyHint"
      :target="target"
    />
    <p v-else class="m-0 text-sm text-muted-color" data-test-id="page-tree-menu-none">
      {{ noneLabel }}
    </p>
  </section>
</template>

<script setup>
import { inject } from 'vue'
import PageTreeBranch from './PageTreeBranch.vue'
import PageTreeEmpty from './PageTreeEmpty.vue'
import { PAGE_TREE_CARD } from './usePageTreeDrag'

// The card of the pages in the menu, as a page tree: a heading, the hint the
// host gives it, and the tree. With no page in it, a box to drop a hidden page
// into while pages can be dragged (`target` while one would land there), and
// `noneLabel` otherwise.
defineProps({
  nodes: { type: Array, required: true },
  title: { type: String, required: true },
  hint: { type: String, default: '' },
  emptyLabel: { type: String, default: '' },
  emptyHint: { type: String, default: '' },
  noneLabel: { type: String, default: '' },
  target: { type: Boolean, default: false },
})

const tree = inject('pageTree')
</script>
