<template>
  <CFormGroup :label="t('general.resourceList.status.label')" input-id="resource-status-filter">
    <Select
      input-id="resource-status-filter"
      :model-value="status"
      :options="options"
      option-label="label"
      option-value="value"
      size="small"
      class="w-full"
      @update:model-value="$emit('update:filter', filterFor($event))"
    />
  </CFormGroup>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import CFormGroup from '../input/CFormGroup.vue'
import { statusFilter, statusOf } from '../../composables/useResourceStatus'

const props = defineProps({
  // The list's filter state; only the `states` keys are read
  filter: {
    type: Object,
    required: true,
  },
  // The lifecycle states this resource has, in menu order: deleted, suspended, archived, disabled
  states: {
    type: Array,
    required: true,
  },
  // Offers All too: every state included, nothing narrowed out
  all: {
    type: Boolean,
    default: false,
  },
})

defineEmits(['update:filter'])

const { t } = useI18n()

const includesEvery = computed(() => props.states.every(s => String(props.filter[s]) === '1'))

const status = computed(() =>
  props.all && includesEvery.value ? 'all' : statusOf(props.filter, props.states),
)

const options = computed(() =>
  [...(props.all ? ['all'] : []), 'active', ...props.states].map(value => ({
    value,
    label: t(`general.resourceList.state.${value}`),
  })),
)

function filterFor(value) {
  if (value === 'all') return Object.fromEntries(props.states.map(s => [s, '1']))
  return statusFilter(value, props.states)
}
</script>
