<template>
  <section :class="card" data-test-id="request-service-level">
    <div class="flex flex-col gap-0.5">
      <PartHeading :title="$t(`${S}.title`)" />
      <span class="text-caption whitespace-normal break-words" data-test-id="request-sla-policy">
        {{ $t(`${S}.policies.${request.sla.policy}`) }}
      </span>
    </div>
    <p v-if="!clocks.length" class="text-sm text-muted-color" data-test-id="request-sla-none">
      {{ $t(`${S}.noDueDate`) }}
    </p>
    <div
      v-for="c in clocks"
      :key="c.which"
      class="flex flex-col gap-1.5"
      :data-test-id="`request-sla-${c.which}`"
    >
      <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
        <span class="text-item-title">{{ clockName(request, c) }}</span>
        <span
          v-if="c.targetMins"
          class="text-caption"
          :data-test-id="`request-sla-${c.which}-target`"
        >
          {{ $t(`${S}.target`, { time: duration(c.targetMins) }) }}
        </span>
        <CPill
          class="ml-auto"
          :tone="SLA_TONE[c.state]"
          :data-test-id="`request-sla-${c.which}-state`"
        >
          {{ stateText(request, c) }}
        </CPill>
      </div>
      <div class="h-1.5 rounded-full bg-emphasis overflow-hidden">
        <div
          class="h-full rounded-full transition-[width]"
          :class="SLA_BAR[c.state]"
          :style="{ width: `${Math.round(c.pct * 100)}%` }"
        />
      </div>
    </div>
  </section>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { SLA_BAR, SLA_TONE, slaClocks } from '../../config/sla'
import { useConsoleStore } from '../../stores/console'
import PartHeading from '../shared/PartHeading.vue'
import { useMinuteNow, useSlaText } from './useSla'

// A request's service level: its policy and where each of its clocks stands,
// read again every minute.
const { CPill } = components

const props = defineProps({
  // A request with `sla`, as requestFromApi reads it.
  request: { type: Object, required: true },
  card: { type: String, default: '' },
})

const S = 'project.console.requests.serviceLevel'
const { duration, clockName, stateText } = useSlaText()
const now = useMinuteNow()

const store = useConsoleStore()
const clocks = computed(() => slaClocks(props.request, now.value, store.deskWarn))
</script>
