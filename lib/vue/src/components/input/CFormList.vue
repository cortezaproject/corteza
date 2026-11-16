<template>
  <div :class="rootClass">
    <div
      v-if="!items.length && !$slots.footer && emptyMessage"
      class="text-muted-color text-sm p-3 border border-surface rounded-border bg-emphasis text-center"
    >
      {{ emptyMessage }}
    </div>

    <!-- Bounded table: header bar + divided rows inside a single border. The
         header and footer live inside the sortable too, and stay put: only
         [data-drag-item] rows are addressed. -->
    <CDraggableList
      v-else
      v-model="items"
      :class="listClass"
      handle=".c-drag-handle"
      :disabled="!draggable || disabled"
      @update="() => emit('reorder', items)"
    >
      <!-- Column headers (the `cform-list-header` class is a stable hook for
           consumers that restyle the list). -->
      <div
        v-if="hasHeaders && (items.length || $slots.footer)"
        :style="gridStyle"
        class="cform-list-header grid gap-3 py-2 px-3 bg-emphasis border-b border-surface"
        :class="{ 'sticky top-0 z-10': stickyHeader }"
      >
        <span v-if="draggable" class="w-10" />
        <span
          v-for="(col, i) in columns"
          :key="i"
          class="text-sm font-semibold text-muted-color uppercase"
          :class="col.headerClass"
        >
          <!-- Same required marker as CFormGroup labels -->
          <span v-if="col.label">
            {{ col.label }}
            <span v-if="col.required" class="text-red-500">*</span>
          </span>
          <i
            v-if="col.tooltip"
            v-tooltip.top="col.tooltip"
            class="pi pi-info-circle text-sm cursor-help ms-1"
          />
        </span>
        <span v-if="!hideRemove" class="w-10" />
      </div>

      <!-- Item rows -->
      <div
        v-for="(item, index) in items"
        :key="index"
        data-drag-item
        class="border-t border-surface first:border-t-0 p-3 flex flex-col gap-2 hover:bg-emphasis transition-colors"
      >
        <div :style="gridStyle" class="grid gap-3 items-center">
          <span v-if="draggable && !disabled" class="c-drag-handle c-grip justify-self-center" />
          <slot name="row" :item="item" :index="index" />
          <div v-if="!hideRemove && !disabled" class="w-10 flex justify-end">
            <CInputDelete
              v-if="items.length > minItems && removeMessage(item)"
              icon="pi pi-trash"
              text
              size="small"
              :message="removeMessage(item)"
              @confirm="remove(index)"
            />
            <Button
              v-else-if="items.length > minItems"
              icon="pi pi-trash"
              severity="danger"
              text
              size="small"
              :aria-label="removeLabel || undefined"
              @click="remove(index)"
            />
          </div>
        </div>
        <slot name="extra" :item="item" :index="index" />
      </div>

      <slot
        name="footer"
        :grid-style="gridStyle"
        :draggable="draggable"
        :hide-remove="hideRemove"
      />
    </CDraggableList>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import CInputDelete from './CInputDelete.vue'
import CDraggableList from '../drag/CDraggableList.vue'

const items = defineModel({ type: Array, required: true })

const props = defineProps({
  columns: { type: Array, default: () => [] },
  emptyMessage: { type: String, default: '' },
  minItems: { type: Number, default: 0 },
  hideRemove: { type: Boolean, default: false },
  draggable: { type: Boolean, default: false },
  // Read-only: no reordering, no remove. Rows still render, and the `row`
  // slot's own inputs are the caller's to disable.
  disabled: { type: Boolean, default: false },
  // When set, removing a row asks for confirmation with this message; a
  // function of the row asks only for the rows it returns a message for
  confirmRemove: { type: [String, Function], default: '' },
  // The plain remove button's accessible name, which an icon-only button otherwise lacks
  removeLabel: { type: String, default: '' },
  // Makes the list its own scroll region with the column headers pinned to its
  // top. The caller supplies the height (`flex-1 min-h-0`, a max-height, …);
  // without one the list is as tall as its rows and nothing ever scrolls.
  stickyHeader: { type: Boolean, default: false },
  // Lets the columns share the width the list is given rather than each taking
  // the width of its content. A row of inputs has no meaningful content width —
  // an `<input>` reports the browser's default `size` — so by default a list of
  // them is wider than its container and scrolls sideways from the first row.
  // Column `width` minimums still hold, and the list still scrolls under them.
  fitWidth: { type: Boolean, default: false },
})

const removeMessage = item =>
  typeof props.confirmRemove === 'function' ? props.confirmRemove(item) : props.confirmRemove

const emit = defineEmits(['change', 'reorder'])

const hasHeaders = computed(() => props.columns.some(c => c.label || c.tooltip))

// Sticky resolves against the nearest scrolling ancestor, so the frame and the
// scrolling have to sit on the same element for a pinned header: the border and
// rounding move out to the root, which then clips its own corners. Otherwise
// the bordered list stays the scroll-less box it has always been.
const rootClass = computed(() =>
  props.stickyHeader
    ? 'overflow-auto rounded-border border border-surface bg-surface'
    : 'overflow-x-auto',
)

const listClass = computed(() => [
  'flex flex-col',
  props.fitWidth ? '' : 'min-w-max',
  props.stickyHeader ? '' : 'rounded-border border border-surface bg-surface overflow-hidden',
])

const gridStyle = computed(() => {
  const cols = props.columns.length ? props.columns.map(c => c.width || '1fr') : ['1fr']
  return {
    gridTemplateColumns: [
      ...(props.draggable ? ['2.5rem'] : []),
      ...cols,
      ...(props.hideRemove ? [] : ['2.5rem']),
    ].join(' '),
  }
})

function remove(index) {
  items.value.splice(index, 1)
  emit('change')
}
</script>

<style scoped>
.c-grip {
  width: 10px;
  height: 16px;
  color: var(--p-text-muted-color);
  background-image: radial-gradient(circle, currentColor 1.2px, transparent 1.7px);
  background-size: 5px 5.5px;
  cursor: grab;
  opacity: 0.6;
}
</style>
