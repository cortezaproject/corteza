<template>
  <div v-if="scroll" class="flex-1 min-h-0 min-w-0 overflow-y-auto">
    <div :class="[column, 'flex flex-col', gapClass]" v-bind="$attrs">
      <slot />
    </div>
  </div>
  <div v-else :class="[column, 'h-full overflow-hidden']" v-bind="$attrs">
    <slot />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

// Top-level page wrapper shared by section views: a full-width column with
// the page padding that centres its children at a capped width. Two shapes:
// the default is fixed-height and its content scrolls internally (a
// CResourceList that scrolls itself); the `scroll` shape grows to fill the
// page and scrolls as a whole (edit forms stacked in a column), so a wheel
// over the gutters still scrolls. `width` picks the cap: `form` 976px for a
// single form; `list` for tables and grids, sharing the card column of a
// CEditorSections editor so a list and its editor line up (1392px, or up to
// 1296px centred with room for the rail once the column is 1549px wide);
// `sections` leaves the width to the CEditorSections inside. It defaults by
// shape. `gap` only applies to the `scroll` shape. The caps are px because
// the root font-size is 15px, which shrinks rem scales.
defineOptions({ inheritAttrs: false })

const props = defineProps({
  scroll: { type: Boolean, default: false },
  gap: { type: [Number, String], default: 4 },
  width: {
    type: String as () => 'list' | 'form' | 'sections' | undefined,
    default: undefined,
  },
})

const column = computed(() => {
  const width = props.width ?? (props.scroll ? 'form' : 'list')
  return `c-view c-view--${width} w-full p-4 md:p-6 min-w-0`
})

const gapClass = computed(() => (String(props.gap) === '5' ? 'gap-5' : 'gap-4'))
</script>

<style>
/* Children take the cap through :where(), so a child's own width utility
   still wins. The list rule is the card column rule in CEditorSections. */
.c-view {
  container-type: inline-size;
}
:where(.c-view--list, .c-view--form) > * {
  width: 100%;
  margin-inline: auto;
}
:where(.c-view--form) > * {
  max-width: 976px;
}
:where(.c-view--list) > * {
  max-width: 1392px;
}
@container (min-width: 1549px) {
  :where(.c-view--list) > * {
    max-width: min(1296px, 100% - 525px);
  }
}
</style>
