<template>
  <form class="flex items-center gap-2 flex-wrap" @submit.prevent="submit">
    <InputText
      v-model="entry"
      size="small"
      class="flex-1 min-w-48 border-dashed"
      :placeholder="placeholder"
      :aria-label="placeholder"
      :list="suggestions.length ? listID : undefined"
      :disabled="disabled"
      :data-test-id="`${testId}-input`"
    />
    <datalist v-if="suggestions.length" :id="listID">
      <option v-for="s in suggestions" :key="s" :value="s" />
    </datalist>
    <button
      type="submit"
      class="shrink-0 inline-flex items-center gap-2 h-8 px-3 rounded-lg text-sm font-semibold disabled:opacity-50 disabled:cursor-default"
      :class="accent ? ACCENT : PLAIN"
      :disabled="disabled || !accepted"
      :data-test-id="testId"
    >
      <i class="pi pi-plus text-xs" />
      {{ label }}
    </button>
  </form>
</template>

<script setup>
import { computed, ref } from 'vue'
import { hue } from '@planetcrust/human-vue'

// A dashed input and a button that hand its text on, then clear it. An
// `accent` button is tinted. `suggestions` are names offered while typing;
// text `valid` refuses is not handed on.
const props = defineProps({
  placeholder: { type: String, default: '' },
  label: { type: String, required: true },
  testId: { type: String, required: true },
  accent: { type: Boolean, default: false },
  suggestions: { type: Array, default: () => [] },
  valid: { type: Function, default: null },
  disabled: { type: Boolean, default: false },
})

const ACCENT = [hue('purple').bg, hue('purple').text, 'ring-1 ring-inset', hue('purple').ring].join(
  ' ',
)
const PLAIN = 'bg-surface border border-surface text-color hover:bg-emphasis'

const emit = defineEmits(['add'])

const entry = ref('')

const listID = computed(() => `${props.testId}-suggestions`)

const accepted = computed(() => {
  const text = entry.value.trim()
  return !!text && (!props.valid || props.valid(text))
})

const submit = () => {
  const text = entry.value.trim()
  if (!accepted.value || props.disabled) return
  emit('add', text)
  entry.value = ''
}
</script>
