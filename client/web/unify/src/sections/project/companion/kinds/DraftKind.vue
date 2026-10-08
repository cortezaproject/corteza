<template>
  <div class="flex flex-col gap-3">
    <div class="border border-surface rounded-lg overflow-hidden bg-surface">
      <div class="flex items-center gap-2.5 px-3 py-2.5 border-b border-surface" :class="HEAD">
        <span
          class="flex-1 min-w-0 whitespace-normal break-words text-sm font-semibold text-color"
          data-test-id="companion-draft-head"
        >
          {{ head }}
        </span>
        <span
          class="shrink-0 text-xs font-semibold"
          :class="ACCENT"
          data-test-id="companion-draft-meta"
        >
          {{ meta }}
        </span>
      </div>
      <Textarea
        :model-value="text"
        :aria-label="labels.text"
        rows="8"
        auto-resize
        class="w-full text-sm leading-relaxed"
        :pt="{ root: { class: 'border-0 rounded-none shadow-none' } }"
        data-test-id="companion-draft-text"
        @update:model-value="$emit('text', $event)"
      />
    </div>
    <p v-if="note" class="text-xs text-muted-color" data-test-id="companion-draft-note">
      {{ note }}
    </p>

    <div v-if="suggestions.length" class="flex flex-col gap-2">
      <span class="text-xs font-bold uppercase tracking-wider text-muted-color">
        {{ labels.suggestions }}
      </span>
      <div
        v-for="s in suggestions"
        :key="s.key"
        class="flex items-start gap-2.5 p-3 rounded-lg ring-1 ring-inset"
        :class="s.on ? ON : 'bg-surface ring-surface'"
        :data-test-id="`companion-suggestion-${s.key}`"
        :data-state="s.on ? 'on' : 'off'"
      >
        <span class="flex-1 min-w-0">
          <span class="block text-sm font-semibold text-color">{{ s.label }}</span>
          <span class="block text-xs text-muted-color mt-0.5">{{ s.note }}</span>
        </span>
        <button
          type="button"
          class="shrink-0 h-8 px-3 rounded-lg text-sm font-semibold ring-1 ring-inset"
          :class="s.on ? PLAIN : ADD"
          data-test-id="companion-suggestion-toggle"
          @click="$emit('toggle', s.key)"
        >
          {{ s.on ? labels.remove : labels.add }}
        </button>
      </div>
    </div>

    <label class="flex flex-col gap-2">
      <span class="text-xs font-bold uppercase tracking-wider text-muted-color">
        {{ labels.revise }}
      </span>
      <Textarea
        :model-value="revise"
        :placeholder="labels.revisePlaceholder"
        rows="2"
        auto-resize
        class="w-full text-sm"
        data-test-id="companion-revise"
        @update:model-value="$emit('revise', $event)"
      />
    </label>
    <div>
      <button
        type="button"
        class="inline-flex items-center gap-2 h-8 px-3 rounded-lg ring-1 ring-inset text-sm font-semibold"
        :class="ADD"
        data-test-id="companion-redraft"
        @click="$emit('redraft')"
      >
        <i class="pi pi-refresh text-xs" />
        {{ labels.redraft }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'

// Step kind `draft`: a drafted text under a head line, editable in place;
// suggestions beside it, each added or removed; and a revision that is
// folded into the brief before the text is drafted again.
defineProps({
  head: { type: String, default: '' },
  meta: { type: String, default: '' },
  text: { type: String, default: '' },
  note: { type: String, default: '' },
  // [{ key, label, note, on }]
  suggestions: { type: Array, default: () => [] },
  revise: { type: String, default: '' },
  // { text, suggestions, add, remove, revise, revisePlaceholder, redraft }
  labels: { type: Object, default: () => ({}) },
})

defineEmits(['text', 'toggle', 'revise', 'redraft'])

const HEAD = hue('purple').bg
const ACCENT = hue('purple').text
const ON = [hue('purple').bg, hue('purple').ring].join(' ')
const ADD = [hue('purple').bg, hue('purple').text, hue('purple').ring].join(' ')
const PLAIN = 'bg-surface ring-surface text-muted-color hover:text-color'
</script>
