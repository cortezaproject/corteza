<template>
  <CPanel flush data-test-id="desk-approval-targets">
    <div class="flex flex-col gap-0.5 px-4 pt-3 pb-2 border-b border-surface">
      <span class="text-item-title">{{ $t(`${S}.title`) }}</span>
      <span class="text-caption whitespace-normal break-words">{{ $t(`${S}.lead`) }}</span>
    </div>
    <div class="flex flex-col gap-4 px-4 py-3">
      <div class="grid gap-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,14rem),1fr))]">
        <CFormGroup
          v-for="f in FIELDS"
          :key="f.key"
          :input-id="`desk-approval-${f.key}`"
          :label="$t(`${S}.${f.type}`)"
        >
          <CInputSelect
            :model-value="targets[f.key]"
            :input-id="`desk-approval-${f.key}`"
            :options="f.options.map(n => ({ value: n, label: f.label(n) }))"
            option-label="label"
            option-value="value"
            :disabled="!editable"
            :data-test-id="`desk-approval-${f.key}`"
            @update:model-value="emit('update', { ...targets, [f.key]: $event })"
          />
        </CFormGroup>
      </div>
      <div class="flex flex-col gap-2">
        <span class="text-xs font-bold uppercase tracking-wide text-muted-color">
          {{ $t(`${S}.types`) }}
        </span>
        <div
          v-for="type in CHANGE_TYPES"
          :key="type"
          class="flex flex-col gap-0.5 rounded-lg border border-surface px-3 py-2"
          :data-test-id="`desk-approval-type-${type}`"
        >
          <span class="text-item-title">{{ $t(`${G}.${type}.name`) }}</span>
          <span class="text-caption whitespace-normal break-words">
            {{ $t(`${S}.why.${type}`) }}
          </span>
        </div>
      </div>
    </div>
  </CPanel>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useChangeTypes } from '../../composables/useChangeTypes'
import { CHANGE_TYPES } from '../../config/approvals'
import { APPROVAL_EMERGENCY_HOURS, APPROVAL_NORMAL_DAYS, approvalTargets } from '../../config/sla'

// The decision target of each change type a gate request is raised as: a
// normal change in calendar days, an emergency in hours. Both are signed
// by the gate's own roles; the target is what differs.
const props = defineProps({
  approvals: { type: Object, default: () => ({}) },
  editable: { type: Boolean, default: false },
})
const emit = defineEmits(['update'])

const { CInputSelect, CPanel } = components

const S = 'project.console.desk.settings.approvals'
const G = 'project.console.gates.changeType'

const { days, hours } = useChangeTypes()

const FIELDS = [
  { key: 'normalDays', type: 'normal', options: APPROVAL_NORMAL_DAYS, label: days },
  { key: 'emergencyHours', type: 'emergency', options: APPROVAL_EMERGENCY_HOURS, label: hours },
]

const targets = computed(() => approvalTargets(props.approvals))
</script>
