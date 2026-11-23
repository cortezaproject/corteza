<template>
  <Select
    :aria-labelledby="groupLabel"
    :model-value="modelValue"
    @update:model-value="onSelect"
    :options="options"
    option-label="label"
    option-value="value"
    :placeholder="placeholder"
    :disabled="disabled"
    :loading="loading"
    class="w-full"
    fluid
    showClear
    @show="onShow"
  />
</template>

<script setup>
import { useGroupLabel } from './formGroupLabel'
import { inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

// The label of the form group this sits in, which names its dropdown.
const groupLabel = useGroupLabel()

defineOptions({ inheritAttrs: false })

const { t } = useI18n()

const props = defineProps({
  modelValue: {
    type: String,
    default: null,
  },
  // The selected template's ID, resolved from the step's template field.
  templateId: {
    type: [String, Number],
    default: null,
  },
  placeholder: {
    type: String,
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue'])

const $SystemAPI = inject('$SystemAPI')

const options = ref([])
const loading = ref(false)
const templateType = ref('')

// Stable display order and label keys for the known output types.
const ORDER = ['text/html', 'application/pdf', 'text/plain']
const LABEL_KEYS = {
  'text/html': 'builder.documentType.html',
  'application/pdf': 'builder.documentType.pdf',
  'text/plain': 'builder.documentType.plain',
}

function toOptions(types) {
  return [...types]
    .sort((a, b) => ORDER.indexOf(a) - ORDER.indexOf(b))
    .map(ty => ({ value: ty, label: LABEL_KEYS[ty] ? t(LABEL_KEYS[ty]) : ty }))
}

async function fetchDrivers() {
  if (!$SystemAPI) return
  loading.value = true
  try {
    const result = await $SystemAPI.templateRenderDrivers()
    const drivers = result?.set || []
    const types = new Set()
    for (const d of drivers) {
      for (const ot of d.outputTypes || []) types.add(ot)
    }
    options.value = toOptions(types)
  } catch {
    // Only the always-available generic drivers; PDF needs Gotenberg, which we
    // can't confirm when the drivers call fails.
    options.value = toOptions(['text/html', 'text/plain'])
  } finally {
    loading.value = false
  }
}

async function loadTemplateType(id) {
  templateType.value = ''
  if (!id || id === '0' || !$SystemAPI) return
  try {
    const tpl = await $SystemAPI.templateRead({ templateID: String(id) })
    templateType.value = tpl?.type || ''
  } catch {
    // Template not readable — leave the choice to the user.
  }
  applyDefault()
}

// Auto-select the template's own type once the template and driver list are
// known and nothing has been chosen yet.
async function applyDefault() {
  if (props.modelValue) return
  if (!templateType.value) return
  if (options.value.length === 0) await fetchDrivers()
  // The template editor stores PDF templates as text/pdf; the renderer's output
  // type is application/pdf.
  const target = templateType.value === 'text/pdf' ? 'application/pdf' : templateType.value
  if (options.value.some(o => o.value === target)) {
    emit('update:modelValue', target)
  }
}

watch(() => props.templateId, loadTemplateType, { immediate: true })
watch(options, applyDefault)

function onShow() {
  if (options.value.length === 0) {
    fetchDrivers()
  }
}

function onSelect(value) {
  emit('update:modelValue', value || null)
}

onMounted(fetchDrivers)
</script>
