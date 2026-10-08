<template>
  <form class="flex items-center gap-2 flex-wrap" @submit.prevent="submit">
    <InputText
      v-model="entry"
      size="small"
      class="flex-1 min-w-48 border-dashed"
      :placeholder="placeholder"
      :aria-label="placeholder"
      :data-test-id="`${testId}-input`"
    />
    <button
      type="submit"
      class="shrink-0 inline-flex items-center gap-2 h-8 px-3 rounded-lg text-sm font-semibold"
      :class="accent ? ACCENT : PLAIN"
      :data-test-id="testId"
    >
      <i class="pi pi-plus text-xs" />
      {{ label }}
    </button>
  </form>
</template>

<script setup>
import { ref } from 'vue'
import { hue } from '@planetcrust/human-vue'

// A dashed input and a button that hand its text on, then clear it. An
// `accent` button is tinted.
defineProps({
  placeholder: { type: String, default: '' },
  label: { type: String, required: true },
  testId: { type: String, required: true },
  accent: { type: Boolean, default: false },
})

const ACCENT = [hue('purple').bg, hue('purple').text, 'ring-1 ring-inset', hue('purple').ring].join(
  ' ',
)
const PLAIN = 'bg-surface border border-surface text-color hover:bg-emphasis'

const emit = defineEmits(['add'])

const entry = ref('')

const submit = () => {
  const text = entry.value.trim()
  if (!text) return
  emit('add', text)
  entry.value = ''
}
</script>
