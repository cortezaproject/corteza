<template>
  <div class="c-list-detail border border-surface rounded-lg overflow-hidden min-w-0">
    <div class="c-list-detail__grid">
      <div class="c-list-detail__list p-3 min-w-0" data-list-detail-part="list">
        <CFormItemList
          :items="items"
          :item-key="keyOf"
          :selected-key="selectedKeyValue"
          :empty-message="emptyMessage"
          :remove-label="removeLabel"
          :hide-remove="hideRemove"
          :draggable="draggable"
          :disabled="disabled"
          @select="(_item, index) => (selected = index)"
          @reorder="onReorder"
          @remove="(_item, index) => onRemove(index)"
        >
          <template #default="{ item, index }">
            <slot name="item" :item="item" :index="index" :selected="index === selected" />
          </template>
        </CFormItemList>
      </div>

      <div
        class="c-list-detail__detail flex flex-col gap-3 p-3 min-w-0"
        data-list-detail-part="detail"
      >
        <slot v-if="current" name="detail" :item="current" :index="selected" />
        <div v-else class="text-sm text-muted-color p-4 text-center">
          <slot name="empty" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, watch } from 'vue'
import CFormItemList from './CFormItemList.vue'

// A list of items beside the editor of the one selected: the list picks,
// reorders and removes, the detail pane edits. Selection is an index the host
// may bind with v-model:selected; it follows the selected item through a
// reorder and moves to a neighbour when that item is removed. Changes to the
// list are emitted as a new array. Below a narrow container width the editor
// stacks under the list.
const items = defineModel<any[]>({ required: true })
const selected = defineModel<number>('selected', { default: 0 })

defineProps({
  emptyMessage: { type: String, default: '' },
  removeLabel: { type: String, default: '' },
  hideRemove: { type: Boolean, default: false },
  draggable: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits<{ remove: [item: any, index: number] }>()

const current = computed(() => items.value[selected.value] ?? null)

// Items are keyed by position: hosts replace an item's object on every edit,
// so neither identity nor a field is stable across one keystroke.
const keyOf = (item: any) => items.value.indexOf(item)
const selectedKeyValue = computed(() => (current.value ? selected.value : null))

watch(
  () => items.value.length,
  length => {
    if (selected.value >= length) selected.value = length - 1
    if (selected.value < 0 && length) selected.value = 0
  },
  { immediate: true },
)

function onReorder(next: any[]) {
  const was = current.value
  items.value = next
  if (was) selected.value = next.indexOf(was)
}

function onRemove(index: number) {
  const removed = items.value[index]
  const next = items.value.filter((_, i) => i !== index)
  if (index < selected.value || selected.value >= next.length) selected.value -= 1
  items.value = next
  if (selected.value < 0 && next.length) selected.value = 0
  emit('remove', removed, index)
}
</script>

<style scoped>
.c-list-detail {
  container-type: inline-size;
}

.c-list-detail__grid {
  display: grid;
  grid-template-columns: minmax(11rem, 1fr) 2fr;
}

.c-list-detail__detail {
  border-inline-start: 1px solid var(--p-content-border-color);
}

@container (max-width: 34rem) {
  .c-list-detail__grid {
    grid-template-columns: 1fr;
  }

  .c-list-detail__detail {
    border-inline-start: 0;
    border-top: 1px solid var(--p-content-border-color);
  }
}
</style>
