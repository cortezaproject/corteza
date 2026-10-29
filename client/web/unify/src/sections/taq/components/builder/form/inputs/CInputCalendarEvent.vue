<template>
  <div class="flex flex-col gap-1 w-full">
    <CInputSelect
      :model-value="modelValue"
      :options="events"
      option-label="label"
      option-value="value"
      :placeholder="loading ? t('builder.calendarEvent.loading') : t('builder.calendarEvent.pick')"
      :disabled="disabled"
      :loading="loading"
      :hide-search="false"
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
import { useCalendarEvents } from '@/sections/taq/composables/useCalendarEvents'

const { CInputSelect } = components

// DynamicInput's empty server `options` + generic placeholder would fall through
// and clobber our own fetched event list; keep them off the inner Select.
defineOptions({ inheritAttrs: false })

defineProps({
  modelValue: { type: [String, Number], default: null },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['update:modelValue'])
const { t } = useI18n()

const { events, loading, error } = useCalendarEvents()
</script>
