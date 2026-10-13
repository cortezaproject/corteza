<template>
  <div v-show="items.length" class="mention-dropdown" role="listbox">
    <button
      v-for="(item, index) in items"
      :key="item.id"
      type="button"
      role="option"
      :aria-selected="index === selectedIndex"
      :class="['mention-option', { 'mention-option--highlighted': index === selectedIndex }]"
      @mousedown.prevent
      @click="selectItem(index)"
      @mouseenter="selectedIndex = index"
    >
      <span class="mention-option-label">{{ item.label }}</span>
      <span v-if="item.hint" class="mention-option-hint">{{ item.hint }}</span>
    </button>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  items: {
    type: Array,
    required: true,
  },
  command: {
    type: Function,
    required: true,
  },
})

const selectedIndex = ref(0)

watch(
  () => props.items,
  () => {
    selectedIndex.value = 0
  },
)

function selectItem(index) {
  const item = props.items[index]
  if (item) {
    props.command({ id: item.id, label: item.label })
  }
}

function onKeyDown({ event }) {
  if (!props.items.length) return false

  if (event.key === 'ArrowUp') {
    selectedIndex.value = (selectedIndex.value + props.items.length - 1) % props.items.length
    return true
  }

  if (event.key === 'ArrowDown') {
    selectedIndex.value = (selectedIndex.value + 1) % props.items.length
    return true
  }

  if (event.key === 'Enter' || event.key === 'Tab') {
    selectItem(selectedIndex.value)
    return true
  }

  return false
}

defineExpose({ onKeyDown })
</script>

<style scoped>
.mention-dropdown {
  background: var(--p-content-background);
  border: 1px solid var(--p-content-border-color);
  border-radius: 0.25rem;
  box-shadow: 0 0.125rem 0.25rem rgba(0, 0, 0, 0.075);
  max-height: 240px;
  max-width: 20rem;
  overflow-y: auto;
  font-size: 0.9rem;
}

.mention-option {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  width: 100%;
  background: var(--p-content-background);
  color: var(--p-text-color);
  padding: 0.35rem 0.75rem;
  border: none;
  text-align: left;
  cursor: pointer;
  white-space: normal;
  overflow-wrap: break-word;
  word-break: break-word;
}

.mention-option:hover,
.mention-option.mention-option--highlighted {
  background: var(--p-content-hover-background);
  color: var(--p-text-color);
}

.mention-option-hint {
  color: var(--p-text-muted-color);
  font-size: 0.85em;
}
</style>
