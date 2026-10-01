<template>
  <InfoPill tone="plain" :icon="kindIcon(kind)" data-test-id="dl-kind-chip">
    {{ kindLabelKey(kind) ? $t(kindLabelKey(kind)) : kind }}
  </InfoPill>
</template>

<script setup>
import { kindIcon, kindLabelKey } from '../../config/dataLayer'
import InfoPill from '../shared/InfoPill.vue'

// A module field's kind as a bordered chip with its icon.
defineProps({
  kind: { type: String, required: true },
})
</script>
