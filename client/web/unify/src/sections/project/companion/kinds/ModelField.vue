<template>
  <div class="flex flex-col gap-1">
    <CInputSelect
      v-if="!typed"
      :model-value="modelValue || null"
      :options="options"
      :placeholder="placeholder"
      :loading="loading"
      :disabled="!providerId || loading"
      :input-id="inputId"
      :hide-search="false"
      fluid
      size="small"
      class="w-full"
      data-test-id="companion-field-model-select"
      @update:model-value="$emit('update:modelValue', $event || '')"
    />
    <InputText
      v-else
      :id="inputId"
      :model-value="modelValue"
      :placeholder="placeholder"
      size="small"
      class="w-full"
      data-test-id="companion-field-model-input"
      @update:model-value="$emit('update:modelValue', $event || '')"
    />
    <span
      v-if="typed"
      class="text-xs text-muted-color"
      data-test-id="companion-field-model-fallback"
    >
      {{ fallback }}
    </span>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'

const { CInputSelect } = components

// The model of an LLM provider: picked from the models the provider lists
// that can chat, or typed when that list cannot be read or is empty.
const props = defineProps({
  modelValue: { type: String, default: '' },
  providerId: { type: String, default: '' },
  placeholder: { type: String, default: '' },
  fallback: { type: String, default: '' },
  inputId: { type: String, default: undefined },
})

defineEmits(['update:modelValue'])

const $SystemAPI = inject('$SystemAPI', null)

const models = ref([])
const loading = ref(false)
const failed = ref(false)

const typed = computed(
  () => !!props.providerId && !loading.value && (failed.value || !models.value.length),
)

// The listed models, with the current one kept in view when the list lacks it.
const options = computed(() =>
  props.modelValue && !models.value.includes(props.modelValue)
    ? [props.modelValue, ...models.value]
    : models.value,
)

const modelName = m => (typeof m === 'string' ? m : m?.model || m?.name || m?.id || '')

let asked = 0

const load = async id => {
  const mine = ++asked
  models.value = []
  failed.value = false
  if (!id || !$SystemAPI) return
  loading.value = true
  try {
    const result = await $SystemAPI.llmProviderModels({ llmProviderID: id })
    const raw = Array.isArray(result) ? result : result?.models || result?.set || []
    if (mine === asked)
      models.value = raw
        .filter(m => !m?.notForAgents)
        .map(modelName)
        .filter(Boolean)
  } catch {
    if (mine === asked) failed.value = true
  } finally {
    if (mine === asked) loading.value = false
  }
}

watch(() => props.providerId, load, { immediate: true })
</script>
