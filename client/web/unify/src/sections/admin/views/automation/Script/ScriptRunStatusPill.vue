<template>
  <CPill :tone="pillTone(scriptRunSeverity(status))" variant="outline">
    {{ $t(`automation.scripts.runs.status.${status}`) }}
  </CPill>
</template>

<script setup>
// How a script run ended, as a pill
import { pillTone } from '@/sections/admin/components/pillTone'
import { components } from '@planetcrust/human-vue'
import { scriptRunSeverity } from './script-runs'

const { CPill } = components

defineProps({ status: { type: String, required: true } })
</script>
