<template>
  <AutoComplete
    :model-value="modelValue"
    multiple
    fluid
    :typeahead="false"
    :input-id="inputId"
    :placeholder="disabled ? '' : placeholder"
    :disabled="disabled"
    :pt="{ input: { 'data-test-id': `${testId}-input` } }"
    :data-test-id="testId"
    @update:model-value="set"
    @keydown="onKeydown"
    @blur="addFrom($event.target as HTMLInputElement | null)"
  >
    <template #chip="{ value, removeCallback }">
      <Chip
        :label="value"
        :removable="!disabled"
        :pt="{ removeIcon: { 'aria-label': $t('general.label.removeTag', { tag: value }) } }"
        @remove="removeCallback($event)"
      />
    </template>
  </AutoComplete>
</template>

<script setup lang="ts">
import AutoComplete from 'primevue/autocomplete'
import Chip from 'primevue/chip'

// A list of short free-text values as removable chips in an input field;
// Enter, comma or leaving the field adds what was typed, once.
const props = defineProps({
  modelValue: { type: Array as () => string[], default: () => [] },
  placeholder: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  inputId: { type: String, default: undefined },
  testId: { type: String, default: 'tags' },
})

const emit = defineEmits(['update:modelValue'])

const set = (values: string[] | null) => {
  const out: string[] = []
  for (const v of values || []) {
    const tag = String(v).trim()
    if (tag && !out.includes(tag)) out.push(tag)
  }
  emit('update:modelValue', out)
}

const addFrom = (input: HTMLInputElement | null) => {
  const tag = input?.value.trim()
  if (!input || !tag) return
  input.value = ''
  set([...props.modelValue, tag])
}

const onKeydown = (event: KeyboardEvent) => {
  if (event.key !== ',') return
  event.preventDefault()
  addFrom(event.target as HTMLInputElement)
}
</script>
