<template>
  <CTypeChip :resource="runKindType(kind)" :label="$t(`automation.sessions.list.kind.${kind}`)" />
</template>

<script setup>
// The engine a run belongs to, as the square chip the runs screens show it with
import { components } from '@planetcrust/human-vue'
import { runKindType } from './runs'

const { CTypeChip } = components

defineProps({ kind: { type: String, required: true } })
</script>
