<template>
  <CPanel :data-test-id="`${testId}-gates`">
    <div class="flex items-center gap-2 flex-wrap">
      <span class="text-item-title flex-1 min-w-0">{{ $t(`${X}.goLive`) }}</span>
      <CPill
        :tone="open ? 'negative' : 'positive'"
        :data-test-id="`${testId}-gates-${open ? 'open' : 'ready'}`"
      >
        {{ open ? $t(`${X}.open`, { count: open }, open) : $t(`${X}.allMet`) }}
      </CPill>
    </div>
    <div class="grid gap-2 sm:grid-cols-2">
      <div
        v-for="g in gates"
        :key="g.key"
        class="flex items-start gap-2.5 rounded-lg border border-surface px-3 py-2.5"
        :data-test-id="`${testId}-gate-${g.key}-${g.met ? 'met' : 'open'}`"
      >
        <i
          class="pi mt-0.5 text-sm"
          :class="g.met ? `pi-check-circle ${MET}` : `pi-times-circle ${OPEN}`"
          aria-hidden="true"
        />
        <div class="min-w-0">
          <div class="text-item-title">{{ g.label }}</div>
          <div class="text-caption whitespace-normal break-words">{{ g.text }}</div>
        </div>
      </div>
    </div>
  </CPanel>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed } from 'vue'

// The four go-live requirements of an External Form or a Progressive web app
// as its pane holds it, each with the line saying where it stands, and how
// many are open.
const { CPanel, CPill } = components

const props = defineProps({
  // { key, met, label, text }
  gates: { type: Array, required: true },
  testId: { type: String, required: true },
})

const X = 'project.console.external'
const MET = hue('green').text
const OPEN = hue('red').text

const open = computed(() => props.gates.filter(g => !g.met).length)
</script>
