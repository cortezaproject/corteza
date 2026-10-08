<template>
  <div>
    <span v-for="(v, index) in formattedValues" :key="index" :class="{ block: isNewlineDelimiter }">
      <span v-if="field.options.outputPlain || disableClick">
        {{ v.text }}{{ index !== formattedValues.length - 1 ? delimiter : '' }}
      </span>

      <a
        v-else
        :href="'mailto:' + v.raw"
        target="_blank"
        rel="noopener noreferrer"
        class="text-primary hover:underline"
        @click.stop
      >
        {{ v.text }}{{ index !== formattedValues.length - 1 ? delimiter : '' }}
      </a>
    </span>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { shownValues } from './shown'

const props = defineProps({
  field: {
    type: Object,
    required: true,
  },
  record: {
    type: Object,
    required: true,
  },
  namespace: {
    type: Object,
    default: () => ({}),
  },
  valueOnly: {
    type: Boolean,
    default: false,
  },
  extraOptions: {
    type: Object,
    default: () => ({}),
  },
  disableClick: {
    type: Boolean,
    default: false,
  },
})

const value = computed(() => {
  if (props.field.isSystem) {
    return props.record[props.field.name]
  }
  return props.record?.values?.[props.field.name]
})

const formattedValues = computed(() => shownValues(props.record, props.field).filter(v => v.raw))

const delimiter = computed(() => props.field.options?.multiDelimiter || ', ')

const isNewlineDelimiter = computed(() => delimiter.value === '\n')
</script>
