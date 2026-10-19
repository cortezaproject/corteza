<template>
  <CTypeChip :icon="runKindIcon(kind)" :label="$t(`automation.sessions.list.kind.${kind}`)" />
</template>

<script setup>
// The engine a run belongs to, as the square chip the runs screens show it with
import { components } from '@planetcrust/human-vue'
import { runKindIcon } from './runs'

const { CTypeChip } = components

defineProps({ kind: { type: String, required: true } })
</script>
