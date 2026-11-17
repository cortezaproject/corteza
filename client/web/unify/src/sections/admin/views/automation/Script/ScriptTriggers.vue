<template>
  <div class="flex flex-col gap-1">
    <div
      v-for="(trigger, i) in triggerRows(script)"
      :key="`trigger-${i}`"
      class="flex items-center gap-1 flex-wrap"
    >
      <CTypeChip resource="automation:trigger" :label="trigger.label" />
      <CPill
        v-for="(constraint, j) in trigger.constraints"
        :key="`constraint-${j}`"
        variant="outline"
        tone="plain"
      >
        {{ constraint }}
      </CPill>
    </div>

    <div v-if="script.iterator" class="flex items-center gap-1 flex-wrap">
      <CTypeChip icon="pi pi-replay" :label="iteratorChip(script.iterator)" />
      <CPill
        v-for="(constraint, j) in iteratorFilterChips(script.iterator)"
        :key="`iterator-filter-${j}`"
        variant="outline"
        tone="plain"
      >
        {{ constraint }}
      </CPill>
    </div>

    <div v-if="script.security" class="flex items-center gap-1 flex-wrap">
      <CPill
        v-for="(chip, i) in securityChips(script.security)"
        :key="`security-${i}`"
        variant="outline"
        tone="indigo"
        icon="pi pi-shield"
      >
        {{ chip }}
      </CPill>
    </div>
  </div>
</template>

<script setup>
// A script's triggers with their constraints, its iterator and its security, as
// chips
import { useI18n } from 'vue-i18n'
import { components, constraintChips } from '@planetcrust/human-vue'
import { triggerRows } from './script-inventory'

const { CPill, CTypeChip } = components
const { t } = useI18n()

defineProps({ script: { type: Object, required: true } })

function iteratorChip(iterator) {
  const schedule = (iterator?.deferred || []).join(', ')
  const params = {
    eventType: iterator?.eventType || '',
    resourceType: iterator?.resourceType || '',
    action: iterator?.action || '',
    schedule,
  }

  return schedule
    ? t('automation.scripts.list.iterator.chipWithSchedule', params)
    : t('automation.scripts.list.iterator.chip', params)
}

// An iterator's filter names the records it walks, in the same shape a trigger
// constraint does.
function iteratorFilterChips(iterator) {
  const iteratorFilter = iterator?.filter || {}

  return constraintChips(
    Object.keys(iteratorFilter).map(name => ({ name, value: [String(iteratorFilter[name])] })),
  )
}

function securityChips(security) {
  const chips = []

  if (security?.runAs) {
    chips.push(t('automation.scripts.list.security.runAs', { runAs: security.runAs }))
  }
  if (security?.allow?.length) {
    chips.push(t('automation.scripts.list.security.allow', { roles: security.allow.join(', ') }))
  }
  if (security?.deny?.length) {
    chips.push(t('automation.scripts.list.security.deny', { roles: security.deny.join(', ') }))
  }

  return chips
}
</script>
