<template>
  <div class="flex flex-col gap-1.5 min-w-0">
    <MarkdownText
      v-if="disabled"
      :source="modelValue"
      class="text-sm text-color leading-relaxed"
      :data-test-id="previewTestId"
    />

    <template v-else>
      <div class="flex flex-wrap items-center gap-2">
        <CMarkdownToolbar
          v-if="mode === 'write'"
          :model-value="modelValue"
          :target="textBox"
          @update:model-value="$emit('update:modelValue', $event)"
        />
        <div
          class="ml-auto flex items-center gap-1 rounded-lg bg-emphasis p-0.5"
          role="group"
          :aria-label="$t('markdown.mode')"
        >
          <button
            v-for="m in MODES"
            :key="m"
            type="button"
            class="px-3 py-1 rounded-md text-sm"
            :class="
              mode === m
                ? 'bg-surface font-semibold text-color shadow-sm'
                : 'text-muted-color hover:text-color'
            "
            :aria-pressed="mode === m ? 'true' : 'false'"
            :data-test-id="`${baseTestId}-mode-${m}`"
            @click="mode = m"
          >
            {{ $t(`markdown.${m}`) }}
          </button>
        </div>
      </div>

      <Textarea
        v-show="mode === 'write'"
        ref="textarea"
        v-bind="$attrs"
        :model-value="modelValue"
        :rows="rows"
        :placeholder="placeholder"
        auto-resize
        @update:model-value="$emit('update:modelValue', $event)"
      />

      <div
        v-if="mode === 'preview'"
        class="rounded-lg border border-surface p-3 min-h-16"
        :data-test-id="previewTestId"
      >
        <MarkdownText
          v-if="modelValue"
          :source="modelValue"
          class="text-sm text-color leading-relaxed"
        />
        <span v-else class="text-sm text-muted-color">{{ $t('markdown.empty') }}</span>
      </div>

      <span class="text-xs text-muted-color">{{ $t('markdown.hint') }}</span>
    </template>
  </div>
</template>

<script setup>
import { computed, ref, useAttrs, useTemplateRef } from 'vue'
import { components } from '@planetcrust/human-vue'
import MarkdownText from './MarkdownText.vue'

const { CMarkdownToolbar } = components

// A long text written in Markdown: a text box with a formatting toolbar and a
// Write and a Preview mode while it can be edited, the rendered text when it
// cannot. Attributes go to the text box.
defineOptions({ inheritAttrs: false })

defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  rows: { type: [Number, String], default: 3 },
  placeholder: { type: String, default: '' },
})

defineEmits(['update:modelValue'])

const MODES = ['write', 'preview']

const attrs = useAttrs()
const mode = ref('write')
const textarea = useTemplateRef('textarea')
const textBox = () => textarea.value?.$el

const baseTestId = computed(() => attrs['data-test-id'] || 'markdown')
const previewTestId = computed(() => `${baseTestId.value}-preview`)
</script>
