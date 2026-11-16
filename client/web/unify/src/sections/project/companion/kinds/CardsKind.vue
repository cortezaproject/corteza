<template>
  <div class="flex flex-col gap-3">
    <div
      v-if="head"
      class="flex items-center gap-2.5 pt-3 border-t border-surface"
      data-test-id="companion-cards-head"
    >
      <span class="shrink-0 text-xs font-bold uppercase tracking-wider" :class="ACCENT">
        {{ head.label }}
      </span>
      <span class="flex-1 min-w-0 text-xs text-muted-color">{{ head.note }}</span>
      <span class="shrink-0 text-xs text-muted-color" data-test-id="companion-cards-count">
        {{ head.count }}
      </span>
    </div>
    <div class="grid gap-2 md:grid-cols-2">
      <button
        v-for="c in cards"
        :key="c.key"
        type="button"
        role="checkbox"
        :aria-checked="c.on"
        :aria-disabled="c.locked"
        class="flex items-start gap-2.5 p-3 rounded-lg ring-1 ring-inset text-start transition-colors"
        :class="[c.on ? ON : 'bg-surface ring-surface', c.locked ? 'cursor-default' : '']"
        :data-test-id="`companion-card-${c.key}`"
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
        <CPill v-if="c.tag" class="shrink-0" :tone="TONES[c.tone] || c.tone">
          {{ c.tag }}
        </CPill>
      </button>
    </div>
    <AddRow
      v-if="add"
      :placeholder="add.placeholder"
      :label="add.label"
      test-id="companion-add"
      @add="$emit('add', $event)"
    />
    <p v-if="note" class="text-xs text-muted-color" data-test-id="companion-cards-note">
      {{ note }}
    </p>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import AddRow from './AddRow.vue'

// Step kind `cards`: ticked choices, each with a note and a tag; locked
// cards cannot be switched off. With `add` ({ placeholder, label }) a row
// under them names a choice of one's own. A tag's tone is `required`,
// `suggested`, `neutral` or a hue name. A `head` ({ label, note, count })
// names the group above them.
defineProps({
  cards: { type: Array, required: true },
  note: { type: String, default: '' },
  add: { type: Object, default: null },
  head: { type: Object, default: null },
})

defineEmits(['toggle', 'add'])

const { CPill } = components

const ON = [hue('purple').bg, hue('purple').ring].join(' ')
const BOX_ON = hue('purple').solid
const ACCENT = hue('purple').text

const TONES = { required: 'red', suggested: 'purple', neutral: 'neutral' }
</script>
