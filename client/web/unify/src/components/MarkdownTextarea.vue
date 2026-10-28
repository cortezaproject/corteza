<template>
  <MarkdownText
    v-if="disabled"
    :source="modelValue"
    :html="html"
    class="text-sm text-color leading-relaxed"
    :data-test-id="previewTestId"
  />
  <CMarkdownEditor
    v-else
    v-bind="$attrs"
    :model-value="modelValue"
    :rows="rows"
    :placeholder="placeholder"
    @update:model-value="$emit('update:modelValue', $event)"
  />
</template>

<script setup>
import { computed, useAttrs } from 'vue'
import { components } from '@planetcrust/human-vue'
import MarkdownText from './MarkdownText.vue'

// A long text kept as Markdown: written formatted, with a toolbar, while it
// can be edited, and shown rendered when it cannot. Attributes go to the
// editing area.
defineOptions({ inheritAttrs: false })

defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  rows: { type: [Number, String], default: 3 },
  placeholder: { type: String, default: '' },
  html: { type: Boolean, default: true },
})

defineEmits(['update:modelValue'])

const { CMarkdownEditor } = components

const attrs = useAttrs()
const previewTestId = computed(() => `${attrs['data-test-id'] || 'markdown'}-preview`)
</script>
