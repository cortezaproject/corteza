<template>
  <span
    v-tooltip.bottom="tooltip"
    class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-semibold whitespace-normal break-words"
    :class="tint.pill"
    :aria-label="tooltip"
    data-test-id="dl-relation-chip"
  >
    <i class="pi pi-link text-[0.7rem]" aria-hidden="true" />
    <span data-test-id="dl-relation-target">{{ target }}</span>
  </span>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// A relation to another module, named once per module: a filled blue pill
// with a link icon and the module's name, set apart from the bordered field
// chips, with the fields that make the link in its tooltip.
const props = defineProps({
  target: { type: String, required: true },
  // Labels of the fields that link to `target`.
  fields: { type: Array, default: () => [] },
})

const { t } = useI18n()
const tint = hue('blue')

const tooltip = computed(() =>
  t(
    'project.console.dataLayer.relationTooltip',
    { target: props.target, fields: props.fields.join(', ') },
    props.fields.length,
  ),
)
</script>
