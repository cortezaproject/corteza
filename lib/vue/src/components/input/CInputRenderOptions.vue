<template>
  <CInputTaqInputMap
    v-if="isPdf"
    :model-value="modelValue"
    :fields="fields"
    :disabled="disabled"
    @update:model-value="$emit('update:modelValue', $event)"
    @toggle-row-reference="$emit('toggleRowReference', $event)"
  />
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import CInputTaqInputMap from './CInputTaqInputMap.vue'

defineOptions({ inheritAttrs: false })

const { t } = useI18n()

const props = defineProps({
  modelValue: {
    type: Object,
    default: () => ({}),
  },
  // Resolved from the Document Type field via the step's dependsOn context.
  documentType: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['update:modelValue', 'toggleRowReference'])

const isPdf = computed(() => props.documentType === 'application/pdf')

// Document sizes the Gotenberg renderer recognises; it lower-cases these, so the
// stored value is the canonical lower-case token and the label its display form.
const DOCUMENT_SIZES = [
  'a0',
  'a1',
  'a2',
  'a3',
  'a4',
  'a5',
  'a6',
  'a7',
  'a8',
  'a9',
  'a10',
  'b0',
  'b1',
  'b2',
  'b3',
  'b4',
  'b5',
  'b6',
  'b7',
  'b8',
  'b9',
  'b10',
  'c0',
  'c1',
  'c2',
  'c3',
  'c4',
  'c5',
  'c6',
  'c7',
  'c8',
  'c9',
  'c10',
  'ansi a',
  'ansi b',
  'ansi c',
  'ansi d',
  'ansi e',
  'junior legal',
  'letter',
  'legal',
  'tabloid',
]

function sizeLabel(v) {
  if (/^(ansi |[abc]\d)/.test(v)) return v.toUpperCase()
  return v.replace(/\b\w/g, c => c.toUpperCase())
}

// The curated option rows, mirroring the template preview's toolbar.
const fields = computed(() => [
  {
    field: 'documentSize',
    label: t('builder.renderOptions.documentSize'),
    placeholder: t('builder.renderOptions.value'),
    options: DOCUMENT_SIZES.map(v => ({ value: v, label: sizeLabel(v) })),
  },
  {
    field: 'orientation',
    label: t('builder.renderOptions.orientation'),
    placeholder: t('builder.renderOptions.value'),
    options: [
      { value: 'portrait', label: t('builder.renderOptions.portrait') },
      { value: 'landscape', label: t('builder.renderOptions.landscape') },
    ],
  },
  {
    field: 'margin',
    label: t('builder.renderOptions.margin'),
    placeholder: t('builder.renderOptions.marginExample'),
  },
  {
    field: 'contentScale',
    label: t('builder.renderOptions.contentScale'),
    placeholder: t('builder.renderOptions.contentScaleExample'),
  },
])
</script>
