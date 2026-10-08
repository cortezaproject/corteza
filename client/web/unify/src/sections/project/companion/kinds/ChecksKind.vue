<template>
  <div class="flex flex-col gap-2">
    <p v-if="!rows.length" class="text-sm text-muted-color" data-test-id="companion-checks-empty">
      {{ empty }}
    </p>
    <div
      v-for="r in rows"
      :key="r.key"
      class="flex items-start gap-3 p-3 rounded-lg ring-1 ring-inset bg-surface"
      :class="r.ok ? 'ring-surface' : WARN_RING"
      :data-test-id="`companion-check-${r.key}`"
      :data-state="r.ok ? 'on' : 'off'"
    >
      <span class="w-6 h-6 grid place-items-center shrink-0 rounded-md" :class="r.ok ? OK : WARN">
        <i class="pi text-xs" :class="r.ok ? 'pi-check' : 'pi-exclamation-triangle'" />
      </span>
      <span class="flex-1 min-w-0">
        <span class="block text-xs font-bold uppercase tracking-wider text-muted-color">
          {{ r.label }}
        </span>
        <span class="block text-sm font-semibold text-color" data-test-id="companion-check-value">
          {{ r.value }}
        </span>
        <span class="block text-xs text-muted-color mt-0.5" data-test-id="companion-check-note">
          {{ r.note }}
        </span>
      </span>
      <CPill v-if="r.tag" tone="teal" class="shrink-0" data-test-id="companion-check-tag">
        {{ r.tag }}
      </CPill>
      <Button
        v-if="r.toggle"
        :label="r.toggle"
        size="small"
        severity="secondary"
        variant="outlined"
        class="shrink-0"
        data-test-id="companion-check-toggle"
        @click="$emit('toggle', r.key)"
      />
    </div>
  </div>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'

// Step kind `checks`: one row per decision, marked as going ahead or not,
// with what it means, an optional tag and a button that turns it the other
// way.
defineProps({
  // [{ key, label, value, note, ok, tag, toggle }]
  rows: { type: Array, required: true },
  empty: { type: String, default: '' },
})

defineEmits(['toggle'])

const { CPill } = components

const OK = hue('green').pill
const WARN = hue('amber').pill
const WARN_RING = hue('amber').ring
</script>
