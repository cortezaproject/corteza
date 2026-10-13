<template>
  <div v-if="triggers.length" class="flex flex-col items-start gap-1">
    <CTypeChip
      v-for="trg in shown"
      :key="trg.triggerID"
      v-tooltip.bottom="triggerLabel(trg)"
      class="whitespace-nowrap"
      :icon="triggerIcon(trg)"
      :label="triggerShortLabel(trg)"
    />
    <span
      v-if="rest.length"
      v-tooltip.bottom="rest.map(triggerLabel).join('\n')"
      class="text-xs text-muted-color"
      data-test-id="trigger-chips-more"
    >
      +{{ rest.length }}
    </span>
  </div>
  <span v-else class="text-muted-color">-</span>
</template>

<script setup>
import { components, triggerLabel, triggerShortLabel } from '@planetcrust/human-vue'
import { computed } from 'vue'

// What starts an automation, as square chips one per line: the first `max`
// triggers and a count of the rest, each named in full on hover.
defineOptions({ name: 'TriggerChips' })

const props = defineProps({
  triggers: { type: Array, default: () => [] },
  max: { type: Number, default: 2 },
})

const { CTypeChip } = components

const shown = computed(() => props.triggers.slice(0, props.max))
const rest = computed(() => props.triggers.slice(props.max))

// A manual trigger plays, a scheduled one ticks, an event one fires.
function triggerIcon({ eventType = '' }) {
  if (eventType === 'onManual') return 'pi pi-play'
  if (eventType === 'onInterval' || eventType === 'onTimestamp') return 'pi pi-clock'
  return 'pi pi-bolt'
}
</script>
