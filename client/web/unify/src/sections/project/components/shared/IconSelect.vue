<template>
  <Select v-bind="$attrs" :options="options" option-label="label" option-value="value">
    <template #option="{ option }">
      <IconLabel :icon="option.icon" :label="option.label" :count="option.count" />
    </template>
    <template #value="{ value, placeholder }">
      <IconLabel
        v-if="selected(value)"
        :icon="selected(value).icon"
        :label="selected(value).label"
      />
      <template v-else>{{ placeholder || '\u00a0' }}</template>
    </template>
  </Select>
</template>

<script setup>
import IconLabel from './IconLabel.vue'

// A Select whose options `{ value, label, icon?, count? }` show their icon in
// the list and in the chosen value.
defineOptions({ inheritAttrs: false })

const props = defineProps({
  options: { type: Array, default: () => [] },
})

const selected = value =>
  value === '' || value == null ? null : props.options.find(o => o.value === value)
</script>
