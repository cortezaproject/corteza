<template>
  <CRichTextInput
    v-if="field.options?.useRichTextEditor"
    :model-value="modelValue"
    :hide-toolbar="disabled"
    :min-body-height="richTextMinHeight || undefined"
    class="w-full"
    @update:model-value="$emit('update:modelValue', $event)"
  />
  <Textarea
    v-else-if="field.options?.multiLine"
    :model-value="modelValue"
    :disabled="disabled"
    rows="3"
    class="w-full"
    @update:model-value="$emit('update:modelValue', $event)"
  />
  <InputText
    v-else
    :model-value="modelValue"
    :disabled="disabled"
    class="w-full"
    @update:model-value="$emit('update:modelValue', $event)"
  />
</template>

<script setup>
import { CRichTextInput } from '../../input'

defineProps({
  field: {
    type: Object,
    required: true,
  },
  modelValue: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  // The rich text body's starting height, for a form with room to give it;
  // left empty, the editor keeps its compact default.
  richTextMinHeight: {
    type: String,
    default: '',
  },
})

defineEmits(['update:modelValue'])
</script>
