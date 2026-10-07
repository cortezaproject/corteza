<template>
  <div class="flex flex-col gap-1.5 min-w-0">
    <MarkdownText
      v-if="disabled"
      :source="modelValue"
      class="text-sm text-color leading-relaxed"
      :data-test-id="previewTestId"
    />

    <template v-else>
      <div class="flex flex-wrap gap-3">
        <div class="flex-1 basis-72 min-w-0 flex flex-col gap-1.5">
          <span class="text-sm font-semibold text-muted-color">{{ $t('markdown.write') }}</span>
          <Textarea
            v-bind="$attrs"
            :model-value="modelValue"
            :rows="rows"
            :placeholder="placeholder"
            auto-resize
            class="w-full"
            @update:model-value="$emit('update:modelValue', $event)"
          />
        </div>

        <div class="flex-1 basis-72 min-w-0 flex flex-col gap-1.5">
          <span class="text-sm font-semibold text-muted-color">{{ $t('markdown.preview') }}</span>
          <div
            class="flex-1 rounded-lg border border-surface p-3 min-h-16"
            :data-test-id="previewTestId"
          >
            <MarkdownText
              v-if="modelValue"
              :source="modelValue"
              class="text-sm text-color leading-relaxed"
            />
            <span v-else class="text-sm text-muted-color">{{ $t('markdown.empty') }}</span>
          </div>
        </div>
      </div>

      <span class="text-xs text-muted-color">{{ $t('markdown.hint') }}</span>
    </template>
  </div>
</template>

<script setup>
import { computed, useAttrs } from 'vue'
import MarkdownText from './MarkdownText.vue'

// A long text written in Markdown: while it can be edited, the text box with
// its rendered preview beside it, kept up as it is typed and under it where
// there is no room; the rendered text when it cannot. Attributes go to the
// text box.
defineOptions({ inheritAttrs: false })

defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  rows: { type: [Number, String], default: 3 },
  placeholder: { type: String, default: '' },
})

defineEmits(['update:modelValue'])

const attrs = useAttrs()

const baseTestId = computed(() => attrs['data-test-id'] || 'markdown')
const previewTestId = computed(() => `${baseTestId.value}-preview`)
</script>
