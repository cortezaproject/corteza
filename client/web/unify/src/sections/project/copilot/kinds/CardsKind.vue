<template>
  <div class="flex flex-col gap-3">
    <div class="grid gap-2 md:grid-cols-2">
      <button
        v-for="c in cards"
        :key="c.key"
        type="button"
        role="checkbox"
        :aria-checked="c.on"
        :aria-disabled="c.locked"
        class="flex items-start gap-2.5 p-3 rounded-lg ring-1 ring-inset text-left transition-colors"
        :class="[c.on ? ON : 'bg-surface ring-surface', c.locked ? 'cursor-default' : '']"
        :data-test-id="`copilot-card-${c.key}`"
        :data-state="c.on ? 'on' : 'off'"
        @click="!c.locked && $emit('toggle', c.key)"
      >
        <span
          class="w-4 h-4 mt-0.5 grid place-items-center shrink-0 rounded"
          :class="c.on ? BOX_ON : 'border border-surface bg-surface'"
        >
          <i v-if="c.on" class="pi pi-check text-xs" />
        </span>
        <span class="flex-1 min-w-0">
          <span class="block text-sm font-semibold text-color">{{ c.label }}</span>
          <span class="block text-xs text-muted-color mt-0.5">{{ c.note }}</span>
        </span>
        <span
          v-if="c.tag"
          class="shrink-0 rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap"
          :class="TAGS[c.tone] || TAGS.neutral"
        >
          {{ c.tag }}
        </span>
      </button>
    </div>
    <p v-if="note" class="text-xs text-muted-color" data-test-id="copilot-cards-note">
      {{ note }}
    </p>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'

// Step kind `cards`: ticked choices, each with a note and a tag; locked
// cards cannot be switched off.
defineProps({
  cards: { type: Array, required: true },
  note: { type: String, default: '' },
})

defineEmits(['toggle'])

const ON = [hue('purple').bg, hue('purple').ring].join(' ')
const BOX_ON = hue('purple').solid

const TAGS = {
  required: [hue('red').bg, hue('red').text].join(' '),
  suggested: [hue('purple').bg, hue('purple').text].join(' '),
  neutral: 'bg-emphasis text-muted-color',
}
</script>
