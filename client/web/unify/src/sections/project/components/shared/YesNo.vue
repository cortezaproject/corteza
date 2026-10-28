<template>
  <CSegmented
    class="self-start"
    :model-value="value"
    :options="options"
    option-value="key"
    :disabled="disabled"
    :test-id="testId"
    @update:model-value="$emit('pick', $event)"
  />
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { KR_ANSWERS } from '../../config/knowledgeRegister'

// A yes/no question of Data Governance, as the console's segmented switch;
// neither side is selected while the question is unanswered.
const { CSegmented } = components

defineProps({
  value: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  testId: { type: String, required: true },
})

defineEmits(['pick'])

const { t } = useI18n()

const options = computed(() =>
  KR_ANSWERS.map(key => ({ key, label: t(`project.console.yesNo.${key}`) })),
)
</script>
