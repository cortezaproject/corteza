<template>
  <!-- Where the carried page will land; sits in the tree's relative host -->
  <div
    v-if="drag?.lineStyle"
    class="page-drop-line"
    :style="drag.lineStyle"
    data-test-id="page-drop-line"
  />

  <!-- The carried page, at the pointer -->
  <Teleport to="body">
    <Transition name="page-carry">
      <div
        v-if="drag"
        class="page-carry fixed flex flex-col gap-1 border rounded-md bg-[var(--p-content-background)] ps-3 pe-3 py-2"
        :class="{ 'page-carry-landing': drag.landing }"
        :style="{
          left: `${drag.x - drag.offsetX}px`,
          top: `${drag.y - drag.offsetY}px`,
          width: `${drag.width}px`,
        }"
        data-test-id="page-carry"
      >
        <div class="flex items-center gap-2 min-w-0">
          <span class="truncate">{{ drag.node.label }}</span>
          <CPill
            v-if="drag.node.children.length && !drag.spot?.hide"
            tone="neutral"
            class="shrink-0"
          >
            {{ $t('page.list.subPages', drag.node.children.length) }}
          </CPill>
        </div>
        <!-- What travels with it: the subtree, in brief. Over the hidden
             section nothing does: the sub-pages stay in the tree. -->
        <ul v-if="carriedRows.length && !drag.spot?.hide" class="page-carry-kids">
          <li
            v-for="kid in carriedRows"
            :key="kid.key"
            class="truncate text-xs text-muted-color"
            :style="{ paddingInlineStart: `${kid.depth * 12}px` }"
          >
            {{ kid.label }}
          </li>
          <li v-if="carriedMore" class="text-xs text-muted-color">
            {{ $t('page.list.andMore', carriedMore) }}
          </li>
        </ul>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { computed } from 'vue'
import { components } from '@planetcrust/human-vue'

const { CPill } = components

// The drop line and the carried card of a page tree drag; `drag` is
// usePageTreeDrag's.
const props = defineProps({
  drag: { type: Object, default: null },
})

// The carried subtree, a few rows of it, in tree order
const CARRIED_ROWS = 4
const carriedAll = computed(() => {
  const out = []
  const walk = (nodes, depth) => {
    for (const node of nodes) {
      out.push({ key: node.key, label: node.label, depth })
      walk(node.children, depth + 1)
    }
  }
  if (props.drag) walk(props.drag.node.children, 1)
  return out
})
const carriedRows = computed(() => carriedAll.value.slice(0, CARRIED_ROWS))
const carriedMore = computed(() => Math.max(0, carriedAll.value.length - CARRIED_ROWS))
</script>

<style scoped>
/* The line where the carried page will land: at the depth the card's left
 * edge asks for, with a ring at its start */
.page-drop-line {
  position: absolute;
  height: 2px;
  transition:
    top 120ms ease,
    left 120ms ease,
    width 120ms ease;
  margin-top: -1px;
  border-radius: 1px;
  background: var(--p-primary-color);
  pointer-events: none;
  z-index: 1;
}

.page-drop-line::before {
  content: '';
  position: absolute;
  inset-inline-start: -4px;
  top: -3px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  border: 2px solid var(--p-primary-color);
  background: var(--p-content-background);
}

.page-carry {
  z-index: 1100;
  pointer-events: none;
  cursor: grabbing;
  opacity: 0.95;
  box-shadow: var(--p-overlay-popover-shadow, 0 8px 24px rgb(0 0 0 / 25%));
}

.page-carry-kids {
  margin: 0;
  padding: 0.125rem 0 0 0.25rem;
  list-style: none;
  border-inline-start: 1px solid var(--page-tree-guide, var(--p-surface-300));
}

.page-carry-enter-active {
  transition:
    opacity 120ms ease,
    transform 120ms ease;
}

.page-carry-enter-from {
  opacity: 0;
  transform: scale(0.97);
}

.page-carry-landing {
  transition:
    left 180ms ease,
    top 180ms ease;
}

.page-carry-leave-active {
  transition: opacity 120ms ease;
}

.page-carry-leave-to {
  opacity: 0;
}
</style>
