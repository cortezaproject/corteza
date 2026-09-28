<template>
  <div
    class="flex items-center gap-1.5 flex-wrap min-h-10 px-2 py-1 rounded-md border border-surface"
    :data-test-id="testId"
  >
    <span
      v-for="(tag, i) in modelValue"
      :key="`${tag}-${i}`"
      class="inline-flex items-center gap-1 rounded-full pl-2.5 pr-1 py-0.5 text-sm bg-emphasis text-color"
    >
      {{ tag }}
      <button
        v-if="!disabled"
        type="button"
        class="w-5 h-5 grid place-items-center rounded-full text-muted-color hover:text-color"
        :aria-label="$t('project.console.record.removeTag', { tag })"
        @click="remove(i)"
      >
        <i class="pi pi-times text-xs" />
      </button>
    </span>
    <input
      v-if="!disabled"
      v-model="entry"
      :placeholder="placeholder"
      class="flex-1 min-w-32 bg-transparent outline-none text-sm text-color py-1"
      :data-test-id="`${testId}-input`"
      @keydown.enter.prevent="add"
      @keydown.,.prevent="add"
      @keydown.backspace="entry || remove(modelValue.length - 1)"
      @blur="add"
    />
    <span v-else-if="!modelValue.length" class="text-sm text-muted-color">—</span>
  </div>
</template>

<script setup>
import { ref } from 'vue'

// A list of short free-text values as removable chips; Enter, comma or
// leaving the field adds what was typed.
const props = defineProps({
  modelValue: { type: Array, default: () => [] },
  placeholder: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  testId: { type: String, default: 'tags' },
})

const emit = defineEmits(['update:modelValue'])

const entry = ref('')

const add = () => {
  const value = entry.value.trim()
  entry.value = ''
  if (!value || props.modelValue.includes(value)) return
  emit('update:modelValue', [...props.modelValue, value])
}

const remove = i => {
  if (i < 0) return
  emit(
    'update:modelValue',
    props.modelValue.filter((_, n) => n !== i),
  )
}
</script>
