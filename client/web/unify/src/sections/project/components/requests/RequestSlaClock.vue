<template>
  <span
    v-if="clock"
    class="inline-flex flex-col gap-1 min-w-0"
    :class="bar ? 'w-full' : ''"
    :data-test-id="testId"
    :data-state="clock.state"
  >
    <span class="inline-flex flex-wrap items-baseline gap-x-1.5 gap-y-1">
      <span v-if="!plain" class="text-xs font-bold uppercase tracking-wide text-muted-color">
        {{ clockName(request, clock, true) }}
      </span>
      <span
        class="text-xs font-semibold"
        :class="[
          SLA_TEXT[clock.state],
          plain ? 'whitespace-nowrap' : 'whitespace-normal break-words',
        ]"
        :title="plain ? [clockName(request, clock), hint].filter(Boolean).join(' · ') : undefined"
        :data-test-id="`${testId}-state`"
      >
        {{ stateText(request, clock) }}
      </span>
    </span>
    <span v-if="bar" class="h-1 rounded-full bg-emphasis overflow-hidden">
      <span
        class="block h-full rounded-full"
        :class="SLA_BAR[clock.state]"
        :style="{ width: `${Math.round(clock.pct * 100)}%` }"
      />
    </span>
  </span>
</template>

<script setup>
import { computed } from 'vue'
import { activeClock, SLA_BAR, SLA_TEXT, WARN } from '../../config/sla'
import { useSlaText } from './useSla'

// The clock a request runs now, in a line: its short name and where it
// stands in the state's colour, with its bar under it when `bar` is set;
// where it stands alone when `plain` is set.

const props = defineProps({
  request: { type: Object, required: true },
  now: { type: Number, required: true },
  // The share of a target that warns, as the desk sets it.
  warn: { type: Number, default: WARN },
  bar: { type: Boolean, default: false },
  plain: { type: Boolean, default: false },
  // More said in a plain clock's tooltip, after the clock's name.
  hint: { type: String, default: '' },
  testId: { type: String, required: true },
})

const { clockName, stateText } = useSlaText()
const clock = computed(() => activeClock(props.request, props.now, props.warn))
</script>
