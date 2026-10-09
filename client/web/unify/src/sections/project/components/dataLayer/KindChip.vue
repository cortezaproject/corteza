<template>
  <CTypeChip :icon="kindIcon(kind)" data-test-id="dl-kind-chip">
    {{ kindLabelKey(kind) ? $t(kindLabelKey(kind)) : kind }}
  </CTypeChip>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { kindIcon, kindLabelKey } from '../../config/dataLayer'

// A module field's kind as a type chip with its icon.
defineProps({
  kind: { type: String, required: true },
})

const { CTypeChip } = components
</script>
