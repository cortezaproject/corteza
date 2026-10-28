<template>
  <CSegmented
    :model-value="modelValue"
    :options="options"
    option-value="key"
    test-id="dashboard-range"
    @update:model-value="$emit('update:modelValue', $event)"
  />
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { RANGES } from './useSystemStats'

const { CSegmented } = components

defineProps({ modelValue: { type: String, default: '30d' } })
defineEmits(['update:modelValue'])

const { t } = useI18n()
const options = computed(() =>
  RANGES.map(r => ({ key: r.key, label: t(`dashboard.range.${r.key}`) })),
)
</script>
