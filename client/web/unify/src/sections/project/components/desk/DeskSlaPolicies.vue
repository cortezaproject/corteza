<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="desk-sla">
    <CPanel flush data-test-id="desk-sla-standard">
      <div class="flex flex-col gap-0.5 px-4 pt-3 pb-2 border-b border-surface">
        <span class="text-item-title">{{ $t(`${S}.standard`) }}</span>
        <span class="text-caption whitespace-normal break-words">
          {{ $t(`${S}.standardHint`) }}
        </span>
      </div>
      <div
        class="hidden md:flex items-center gap-4 px-4 py-2 border-b border-surface text-xs font-bold uppercase tracking-wide text-muted-color"
      >
        <span style="flex: 1 1 10rem">{{ $t(`${S}.priority`) }}</span>
        <span style="flex: 1 1 12rem">{{ $t(`${S}.respond`) }}</span>
        <span style="flex: 1 1 12rem">{{ $t(`${S}.resolve`) }}</span>
      </div>
      <div class="divide-y divide-surface">
        <div
          v-for="p in PRIORITIES"
          :key="p"
          class="flex flex-wrap items-start gap-x-4 gap-y-2 px-4 py-3"
          :data-test-id="`desk-sla-${p}`"
        >
          <span style="flex: 1 1 10rem">
            <CPill :tone="PRIORITY_TONE[p]">{{ $t(`${T}.priorities.${p}`) }}</CPill>
          </span>
          <span v-for="(clock, i) in CLOCKS" :key="clock" class="min-w-0" style="flex: 1 1 12rem">
            <CInputDuration
              v-if="editable"
              :model-value="minutesToDuration(sla.targets[p][i])"
              :presets="PRESETS[clock]"
              :units="['m', 'h', 'd']"
              :aria-label="
                $t(`${S}.targetOf`, {
                  priority: $t(`${T}.priorities.${p}`),
                  clock: $t(`${S}.${clock}`),
                })
              "
              :test-id="`desk-sla-${p}-${clock}`"
              @update:model-value="setTarget(p, i, $event)"
            />
            <span v-else class="text-sm" :data-test-id="`desk-sla-${p}-${clock}`">
              {{ duration(sla.targets[p][i]) }}
            </span>
          </span>
        </div>
      </div>
    </CPanel>

    <CPanel data-test-id="desk-sla-clock">
      <div class="flex flex-col gap-4">
        <CFormGroup
          input-id="desk-sla-warn"
          :label="$t(`${S}.warn`)"
          :description="$t(`${S}.warnHint`)"
        >
          <CInputSelect
            :model-value="sla.warnPct"
            input-id="desk-sla-warn"
            :options="warnOptions"
            option-label="label"
            option-value="value"
            :disabled="!editable"
            data-test-id="desk-sla-warn"
            @update:model-value="emit('update', { ...sla, warnPct: $event })"
          />
        </CFormGroup>
        <CInputToggleCard
          v-for="k in PAUSES"
          :key="k"
          :model-value="sla[k]"
          :label="$t(`${S}.${k}`)"
          :description="$t(`${S}.${k}Hint`)"
          :disabled="!editable"
          :data-test-id="`desk-sla-${k}`"
          @update:model-value="emit('update', { ...sla, [k]: $event })"
        />
        <CFormGroup
          input-id="desk-sla-escalate"
          :label="$t(`${S}.escalateTo`)"
          :description="$t(`${S}.escalateToHint`)"
        >
          <CInputUser
            v-if="editable"
            :model-value="sla.escalateTo"
            :placeholder="$t(`${S}.noEscalate`)"
            data-test-id="desk-sla-escalate"
            class="w-full"
            @update:model-value="emit('update', { ...sla, escalateTo: $event || '' })"
          />
          <CUserAvatar
            v-else-if="sla.escalateTo"
            :userID="sla.escalateTo"
            :name="store.userById(sla.escalateTo)?.name || sla.escalateTo"
            with-name
            data-test-id="desk-sla-escalate"
          />
          <span v-else class="text-sm text-muted-color" data-test-id="desk-sla-escalate">
            {{ $t(`${S}.noEscalate`) }}
          </span>
        </CFormGroup>
        <p class="text-caption whitespace-normal break-words" data-test-id="desk-sla-calendar">
          {{ $t(`${S}.calendar`) }}
        </p>
      </div>
    </CPanel>

    <CPanel flush data-test-id="desk-sla-fixed">
      <div class="flex items-center gap-2 px-4 pt-3 pb-2 border-b border-surface">
        <span class="text-item-title flex-1">{{ $t(`${S}.fixed`) }}</span>
        <CPill tone="neutral" icon="pi pi-lock">{{ $t(`${S}.locked`) }}</CPill>
      </div>
      <div class="divide-y divide-surface">
        <div
          v-for="f in FIXED"
          :key="f"
          class="flex flex-col gap-0.5 px-4 py-3"
          :data-test-id="`desk-sla-fixed-${f}`"
        >
          <span class="text-body font-semibold">
            {{ $t(`project.console.requests.serviceLevel.policies.${f}`) }}
          </span>
          <span class="text-caption whitespace-normal break-words">
            {{ $t(`${S}.fixedWhy.${f}`) }}
          </span>
        </div>
      </div>
    </CPanel>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PRIORITIES, PRIORITY_TONE } from '../../config/requests'
import { durationToMinutes, minutesToDuration } from '../../config/sla'
import { useConsoleStore } from '../../stores/console'
import { useSlaText } from '../requests/useSla'

// Desk settings › SLA policies: the standard policy's targets by priority,
// when a clock warns, which waits stop it and who a breach escalates to, as
// a draft the Save bar writes; the policies the law and each item set are shown, not edited.
const { CInputDuration, CInputSelect, CInputToggleCard, CInputUser, CPanel, CPill, CUserAvatar } =
  components

const props = defineProps({
  // The draft, every part set (`slaSettings`).
  sla: { type: Object, required: true },
  editable: { type: Boolean, default: false },
})
const emit = defineEmits(['update'])

const S = 'project.console.desk.settings.sla'
const T = 'project.console.requests'
const { t } = useI18n()
const store = useConsoleStore()
const { duration } = useSlaText()

const CLOCKS = ['respond', 'resolve']
const PRESETS = {
  respond: ['15m', '30m', '1h', '4h', '8h'],
  resolve: ['4h', '8h', '24h', '48h', '80h'],
}
const PAUSES = ['pauseCustomer', 'pauseThirdParty']
const FIXED = ['statutory_30d', 'statutory_72h', 'due_date']
const warnOptions = computed(() =>
  [50, 60, 70, 75, 80, 90].map(value => ({ value, label: t(`${S}.percent`, { n: value }) })),
)

const setTarget = (p, i, value) => {
  const mins = durationToMinutes(value)
  if (mins < 1) return
  const targets = { ...props.sla.targets, [p]: [...props.sla.targets[p]] }
  targets[p][i] = mins
  emit('update', { ...props.sla, targets })
}
</script>
