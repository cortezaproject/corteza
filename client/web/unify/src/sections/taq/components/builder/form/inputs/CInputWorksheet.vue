<template>
  <div class="flex flex-col gap-1">
    <CInputSelect
      :model-value="modelValue"
      :options="tabs"
      option-label="label"
      option-value="value"
      :placeholder="
        loading
          ? t('builder.worksheet.loading', 'Loading worksheets…')
          : t('builder.worksheet.pick', 'Select worksheet')
      "
      :disabled="disabled"
      :loading="loading"
      show-clear
      class="w-full"
      @update:model-value="emit('update:modelValue', $event)"
    />
    <p v-if="error" class="text-xs text-red-500 m-0">{{ error }}</p>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { useSheetTabs } from '@/sections/taq/composables/useSheetTabs'

const { CInputSelect } = components

defineProps({
  modelValue: { type: [String, Number], default: null },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])
const { t } = useI18n()

const { tabs, loading, error } = useSheetTabs()
</script>
