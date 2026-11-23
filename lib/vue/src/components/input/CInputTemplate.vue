<template>
  <Select
    :aria-labelledby="groupLabel"
    :model-value="modelValue"
    @update:model-value="onSelect"
    :options="options"
    option-label="label"
    option-value="templateID"
    :placeholder="placeholder"
    :disabled="disabled"
    :loading="loading"
    class="w-full"
    filter
    :filter-fields="['label', 'handle', 'templateID']"
    fluid
    showClear
    @show="onShow"
    :pt="{ overlay: { class: 'max-w-lg' } }"
  >
    <template #option="{ option }">
      <div class="flex flex-col w-full min-w-0 whitespace-normal break-words">
        <span>{{ option.label }}</span>
        <small v-if="option.handle" class="text-muted-color">
          {{ option.handle }}
        </small>
      </div>
    </template>
  </Select>
</template>

<script setup>
import { useGroupLabel } from './formGroupLabel'
import { inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'

// The label of the form group this sits in, which names its dropdown.
const groupLabel = useGroupLabel()

defineOptions({ inheritAttrs: false })

const props = defineProps({
  modelValue: {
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

let cancelCurrentRequest = null

function getOptionLabel(template) {
  if (!template) return ''
  return template.meta?.short || template.handle || template.templateID
}

async function fetchTemplates() {
  if (cancelCurrentRequest) {
    cancelCurrentRequest()
    cancelCurrentRequest = null
  }

  loading.value = true
  try {
    const { response, cancel } = $SystemAPI.templateListCancellable({
      limit: 100,
      sort: 'handle ASC',
    })
    cancelCurrentRequest = cancel

    const result = await response()
    const templates = Array.isArray(result) ? result : result.set || []

    // Partials cannot be rendered on their own, so they are not offered.
    options.value = templates
      .filter(t => !t.partial)
      .map(t => ({ ...t, label: getOptionLabel(t) }))
      .sort((a, b) => (a.label || '').localeCompare(b.label || ''))

    if (props.modelValue && props.modelValue !== '0') {
      if (!options.value.some(t => t.templateID === props.modelValue)) {
        loadTemplateById(props.modelValue)
      }
    }
  } finally {
    loading.value = false
    cancelCurrentRequest = null
  }
}

function onShow() {
  if (options.value.length === 0) {
    fetchTemplates()
  }
}

function onSelect(templateID) {
  emit('update:modelValue', templateID || null)
}

async function loadTemplateById(templateID) {
  if (!templateID || templateID === '0' || !$SystemAPI) return
  loading.value = true
  try {
    const template = await $SystemAPI.templateRead({ templateID: String(templateID) })
    if (template) {
      template.label = getOptionLabel(template)
      if (!options.value.find(t => t.templateID === templateID)) {
        options.value = [...options.value, template]
      }
    }
  } catch {
    // Template not found or API error
  } finally {
    loading.value = false
  }
}

watch(
  () => props.modelValue,
  newVal => {
    if (newVal && newVal !== '0') {
      loadTemplateById(newVal)
    }
  },
  { immediate: true },
)

onMounted(() => {
  fetchTemplates()
  if (props.modelValue && props.modelValue !== '0') {
    loadTemplateById(props.modelValue)
  }
})

onBeforeUnmount(() => {
  if (cancelCurrentRequest) {
    cancelCurrentRequest()
  }
})
</script>
