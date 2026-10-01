<template>
  <div class="flex flex-col gap-3">
    <label class="flex flex-col gap-2">
      <span class="text-xs font-bold uppercase tracking-wider text-muted-color">{{ label }}</span>
      <Textarea
        :model-value="value"
        :placeholder="placeholder"
        rows="4"
        auto-resize
        class="w-full text-sm"
        data-test-id="copilot-prompt"
        @update:model-value="$emit('input', $event)"
      />
    </label>
    <div v-if="ideas.length" class="flex items-center gap-2 flex-wrap">
      <span class="text-xs text-muted-color">{{ ideasLead }}</span>
      <button
        v-for="i in ideas"
        :key="i.key"
        type="button"
        class="h-7 px-2.5 rounded-lg ring-1 ring-inset text-xs font-semibold"
        :class="IDEA"
        data-test-id="copilot-prompt-chip"
        @click="$emit('idea', i.key)"
      >
        {{ i.label }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'

// Step kind `prompt`: a free-text brief under a label, and chips that fill it
// from somewhere else.
defineProps({
  value: { type: String, default: '' },
  label: { type: String, default: '' },
  placeholder: { type: String, default: '' },
  ideasLead: { type: String, default: '' },
  ideas: { type: Array, default: () => [] },
})

defineEmits(['input', 'idea'])

const IDEA = [hue('purple').bg, hue('purple').text, hue('purple').ring].join(' ')
</script>
