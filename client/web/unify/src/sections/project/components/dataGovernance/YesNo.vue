<template>
  <ScopeSegment
    class="self-start"
    :model-value="value"
    :options="options"
    :disabled="disabled"
    :test-id="testId"
    @update:model-value="$event !== value && $emit('pick', $event)"
  />
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { KR_ANSWERS } from '../../config/knowledgeRegister'
import ScopeSegment from '../ScopeSegment.vue'

// A yes/no question of Data Governance, as the console's segmented switch;
// neither side is selected while the question is unanswered.
defineProps({
  value: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  testId: { type: String, required: true },
})

defineEmits(['pick'])

const { t } = useI18n()

const options = computed(() =>
  KR_ANSWERS.map(key => ({ key, label: t(`project.console.dataGovernance.answers.${key}`) })),
)
</script>
