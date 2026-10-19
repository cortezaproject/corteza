<template>
  <CPill :tone="pillTone(runStatusSeverity(status))" variant="outline">
    {{ $t(`automation.sessions.list.status.${status}`) }}
  </CPill>
</template>

<script setup>
// A run's status, as the pill the runs screens show it with
import { pillTone } from '@/sections/admin/components/pillTone'
import { components } from '@planetcrust/human-vue'
import { runStatusSeverity } from './runs'

const { CPill } = components

defineProps({ status: { type: String, required: true } })
</script>
