<template>
  <CPill variant="outline" tone="plain" :icon="kindIcon(kind)" data-test-id="dl-kind-chip">
    {{ kindLabelKey(kind) ? $t(kindLabelKey(kind)) : kind }}
  </CPill>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { kindIcon, kindLabelKey } from '../../config/dataLayer'

// A module field's kind as a bordered chip with its icon.
defineProps({
  kind: { type: String, required: true },
})

const { CPill } = components
</script>
