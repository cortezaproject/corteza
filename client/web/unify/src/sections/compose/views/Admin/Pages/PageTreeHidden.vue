<template>
  <section class="page-tree-hidden flex flex-col gap-3" data-test-id="page-tree-hidden">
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
      <span v-if="hint || showDropHint" class="text-xs text-muted-color">
        {{ hint }}
        <template v-if="showDropHint">
          <template v-if="hint">·</template>
          {{ dropHint }}
        </template>
      </span>
    </div>
    <div
      v-if="nodes.length || boxedEmpty || carrying"
      class="page-tree-hidden-body transition-colors"
      :class="{
        'page-tree-hidden-droppable': carrying,
        'page-tree-hidden-empty': boxedEmpty,
        'page-tree-hidden-target': target,
      }"
      data-test-id="page-tree-hidden-body"
    >
      <PageTreeBranch
        v-if="nodes.length"
        :nodes="nodes"
        :parent-id="HIDDEN_PARENT"
        :depth="0"
        flat
      />
      <p v-else-if="boxedEmpty" class="m-0 text-sm text-center text-muted-color">
        {{ emptyHint }}
      </p>
    </div>
  </section>
</template>

<script setup>
import { computed, inject } from 'vue'
import PageTreeBranch from './PageTreeBranch.vue'
import { HIDDEN_PARENT } from './usePageTreeDrag'

// The hidden section under a page tree: a heading with the hidden pages'
// count and the hints the host gives it, then the hidden pages flat.
// `carrying` while a page is carried anywhere, `target` while it is over this
// section. With no hidden page and an `emptyHint`, the list's place stays
// boxed as the place to drop one and says so inside the box.
const props = defineProps({
  nodes: { type: Array, required: true },
  carrying: { type: Boolean, default: false },
  target: { type: Boolean, default: false },
  // What hidden means here, and what a drop here does
  hint: { type: String, default: '' },
  dropHint: { type: String, default: '' },
  emptyHint: { type: String, default: '' },
})

const tree = inject('pageTree')

const boxedEmpty = computed(() => !props.nodes.length && !!props.emptyHint && tree.canDrag.value)
const showDropHint = computed(() => tree.canDrag.value && !!props.dropHint && !boxedEmpty.value)
</script>

<style scoped>
/* The section sits under a rule below the tree, its heading above the list.
 * While a page is carried the list is boxed as a place to drop it, the box
 * standing out past the rows' edge as far as the empty boxes do, its margin
 * and padding cancelling so none of the rows moves, and it lights up like a
 * target row when the page is over it. */
.page-tree-hidden {
  margin-top: 1.25rem;
  padding-top: 1rem;
  border-top: 1px solid var(--p-content-border-color);
}

.page-tree-hidden-droppable {
  margin: -0.5rem -0.375rem;
  padding: calc(0.5rem - 1px) calc(0.375rem - 1px);
  border: 1px dashed var(--page-tree-guide);
  border-radius: 0.375rem;
}

/* Empty, the list's place is a box at all times, shaped like the empty tree
 * box, and keeps that shape while a page is carried */
.page-tree-hidden-empty,
.page-tree-hidden-droppable.page-tree-hidden-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 5rem;
  margin: 0 -0.375rem;
  padding: 1rem 0.75rem;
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
