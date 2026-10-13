<template>
  <Select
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
import { inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

defineOptions({ inheritAttrs: false })

const { t } = useI18n()

defineProps({
  modelValue: {
    type: String,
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
      for (const t of d.outputTypes || []) types.add(t)
    }
    // Only output types the instance can actually produce (PDF appears only
    // when the Gotenberg driver is enabled).
    options.value = toOptions(types)
  } catch {
    // Fall back to the full known set if the drivers endpoint is unavailable.
    options.value = toOptions(ORDER)
  } finally {
    loading.value = false
  }
}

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
