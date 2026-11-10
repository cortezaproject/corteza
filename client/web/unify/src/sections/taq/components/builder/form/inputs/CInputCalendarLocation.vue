<template>
  <div class="flex flex-col gap-1 w-full">
    <AutoComplete
      :model-value="modelValue"
      :suggestions="suggestions"
      option-label="label"
      :placeholder="t('builder.calendarLocation.pick')"
      :disabled="disabled"
      :loading="loading"
      fluid
      complete-on-focus
      @complete="onSearch"
      @update:model-value="onSelect"
    />
    <p v-if="error" class="text-xs text-red-500 m-0">{{ error }}</p>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useGeoSearchProvider } from '@planetcrust/human-vue'

// DynamicInput's fallthrough options/placeholder/complete-on-focus would
// override this component's own search behavior; keep them off the AutoComplete.
defineOptions({ inheritAttrs: false })

defineProps({
  modelValue: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])
const { t } = useI18n()

const provider = useGeoSearchProvider()
const suggestions = ref([])
const loading = ref(false)
const error = ref('')

async function onSearch(event) {
  const query = (event?.query || '').trim()
  if (!query) {
    suggestions.value = []
    return
  }
  loading.value = true
  error.value = ''
  try {
    const results = await provider.value.search({ query })
    suggestions.value = Array.isArray(results) ? results : []
  } catch {
    suggestions.value = []
    error.value = t('builder.calendarLocation.loadError')
  } finally {
    loading.value = false
  }
}

// AutoComplete emits the picked suggestion object or the free-typed string; the
// event location is stored as plain text either way (Google's location field).
function onSelect(value) {
  if (value && typeof value === 'object') {
    emit('update:modelValue', value.label ?? '')
  } else {
    emit('update:modelValue', value ?? '')
  }
}
</script>
