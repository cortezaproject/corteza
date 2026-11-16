<template>
  <div class="flex flex-col gap-3">
    <div v-if="cards.length" class="flex flex-col gap-2" role="radiogroup" :aria-label="cardsLabel">
      <button
        v-for="c in cards"
        :key="c.key"
        type="button"
        role="radio"
        :aria-checked="c.on"
        class="flex items-start gap-2.5 p-3 rounded-lg ring-1 ring-inset text-start transition-colors"
        :class="c.on ? ON : 'bg-surface ring-surface hover:bg-emphasis'"
        :data-test-id="`companion-preset-${c.key}`"
        :data-state="c.on ? 'on' : 'off'"
        @click="$emit('pick', c.key)"
      >
        <span
          class="w-4 h-4 mt-0.5 grid place-items-center shrink-0 rounded-full"
          :class="c.on ? BOX_ON : 'border border-surface bg-surface'"
        >
          <i v-if="c.on" class="pi pi-check text-xs" />
        </span>
        <span class="flex-1 min-w-0">
          <span class="block text-sm font-semibold text-color">{{ c.label }}</span>
          <span class="block text-xs text-muted-color mt-0.5">{{ c.note }}</span>
        </span>
        <CPill v-if="c.tag" class="shrink-0">{{ c.tag }}</CPill>
      </button>
    </div>
    <label class="flex flex-col gap-2">
      <span class="text-xs font-bold uppercase tracking-wider text-muted-color">{{ label }}</span>
      <Textarea
        :model-value="value"
        :placeholder="placeholder"
        rows="4"
        auto-resize
        class="w-full text-sm"
        data-test-id="companion-prompt"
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
        data-test-id="companion-prompt-chip"
        @click="$emit('idea', i.key)"
      >
        {{ i.label }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'

// Step kind `prompt`: a free-text brief under a label, and chips that fill it
// from somewhere else. With `cards` ({ key, label, note, tag, on }) one of
// several starting points is picked above it.
defineProps({
  value: { type: String, default: '' },
  label: { type: String, default: '' },
  placeholder: { type: String, default: '' },
  ideasLead: { type: String, default: '' },
  ideas: { type: Array, default: () => [] },
  cards: { type: Array, default: () => [] },
  cardsLabel: { type: String, default: '' },
})

defineEmits(['input', 'idea', 'pick'])

const { CPill } = components

const ON = [hue('purple').bg, hue('purple').ring].join(' ')
const BOX_ON = hue('purple').solid

const IDEA = [hue('purple').bg, hue('purple').text, hue('purple').ring].join(' ')
</script>
