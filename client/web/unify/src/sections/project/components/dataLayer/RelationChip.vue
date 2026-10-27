<template>
  <CTypeChip
    v-tooltip.bottom="tooltip"
    icon="pi pi-link"
    hue="blue"
    filled
    :aria-label="tooltip"
    data-test-id="dl-relation-chip"
  >
    <span data-test-id="dl-relation-target">{{ target }}</span>
  </CTypeChip>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// A relation to another module, named once per module: a square chip filled
// blue with a link icon and the module's name, set apart from the bordered
// field chips, with the fields that make the link in its tooltip.
const props = defineProps({
  target: { type: String, required: true },
  // Labels of the fields that link to `target`.
  fields: { type: Array, default: () => [] },
})

const { CTypeChip } = components
const { t } = useI18n()

const tooltip = computed(() =>
  t(
    'project.console.dataLayer.relationTooltip',
    { target: props.target, fields: props.fields.join(', ') },
    props.fields.length,
  ),
)
</script>
