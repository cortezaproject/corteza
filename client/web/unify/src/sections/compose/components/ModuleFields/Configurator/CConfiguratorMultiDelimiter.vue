<template>
  <div v-if="field.isMulti" class="flex flex-col gap-2">
    <CInputChoices
      :model-value="delimiterType"
      :label="$t('field.options.multiDelimiter.label')"
      input-id="delim"
      :options="[
        { value: 'comma', label: $t('field.options.multiDelimiter.comma') },
        { value: 'newline', label: $t('field.options.multiDelimiter.newline') },
        { value: 'custom', label: $t('field.options.multiDelimiter.custom') },
      ]"
      @update:model-value="pickDelimiter"
    />
    <InputText
      v-if="delimiterType === 'custom'"
      v-model="customDelimiter"
      :placeholder="$t('field.options.multiDelimiter.customPlaceholder')"
      class="w-full md:w-1/2"
      size="small"
      @update:model-value="field.options.multiDelimiter = $event"
    />
  </div>
</template>

<script setup>
import { computed, inject, ref, onMounted } from 'vue'

const field = inject('fieldDraft')

const customDelimiter = ref('')

const delimiterType = computed(() => {
  const d = field.value.options?.multiDelimiter
  if (!d || d === ', ') return 'comma'
  if (d === '\n') return 'newline'
  return 'custom'
})

function setDelimiter(val) {
  if (!field.value.options) field.value.options = {}
  field.value.options.multiDelimiter = val
  if (delimiterType.value === 'custom') {
    customDelimiter.value = val
  }
}

// The delimiter each radio choice stands for.
function pickDelimiter(type) {
  if (type === 'comma') setDelimiter(', ')
  else if (type === 'newline') setDelimiter('\n')
  else setDelimiter(customDelimiter.value || ' ')
}

onMounted(() => {
  const d = field.value.options?.multiDelimiter
  if (d && d !== ', ' && d !== '\n') {
    customDelimiter.value = d
  }
})
</script>
