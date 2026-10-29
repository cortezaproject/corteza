<template>
  <template v-for="g in groups" :key="g.key">
    <span :class="[LABEL, GROUP]" :data-test-id="`${idPrefix}-group-${g.key}`">
      {{ $t(`${T}.groups.${g.key}`) }}
    </span>
    <CFormGroup
      v-for="f in g.fields"
      :key="f.key"
      :input-id="`${idPrefix}-field-${f.key}`"
      :label="$t(`${T}.fields.${f.key}`)"
      :class="{ 'col-span-full': f.kind === 'longtext' }"
    >
      <CInputSelect
        v-if="f.options"
        :model-value="modelValue[f.key] || null"
        :input-id="`${idPrefix}-field-${f.key}`"
        :options="f.options.map(v => ({ value: v, label: $t(`${T}.values.${f.key}.${v}`) }))"
        option-label="label"
        option-value="value"
        :placeholder="$t(`${T}.record.notSet`)"
        show-clear
        :disabled="!editable"
        :data-test-id="`${idPrefix}-field-${f.key}`"
        @update:model-value="set(f.key, $event)"
      />
      <MarkdownTextarea
        v-else-if="f.kind === 'longtext'"
        :id="`${idPrefix}-field-${f.key}`"
        :model-value="modelValue[f.key] || ''"
        rows="3"
        auto-resize
        :disabled="!editable"
        :data-test-id="`${idPrefix}-field-${f.key}`"
        @update:model-value="set(f.key, $event)"
      />
      <InputText
        v-else
        :id="`${idPrefix}-field-${f.key}`"
        :model-value="modelValue[f.key] || ''"
        :type="f.kind === 'datetime' ? 'datetime-local' : 'text'"
        :disabled="!editable"
        :data-test-id="`${idPrefix}-field-${f.key}`"
        @update:model-value="set(f.key, $event)"
      />
    </CFormGroup>
  </template>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { fieldGroups } from '../../config/requests'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'

const { CInputSelect } = components

// The canonical fields a request type adds to the envelope, group by group,
// inside the caller's grid. Folded groups show once `showAll` is set, or while
// one of their fields is filled; `template` leaves out the fields a template
// cannot know, such as when something was detected.
const props = defineProps({
  type: { type: String, required: true },
  modelValue: { type: Object, default: () => ({}) },
  showAll: { type: Boolean, default: false },
  editable: { type: Boolean, default: false },
  template: { type: Boolean, default: false },
  idPrefix: { type: String, default: 'request' },
})

const emit = defineEmits(['update:modelValue'])

const T = 'project.console.requests'
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'
const GROUP = 'col-span-full border-t border-surface pt-3 first:border-t-0 first:pt-0'

const groups = computed(() =>
  fieldGroups(props.type, props.template).filter(
    g => !g.advanced || props.showAll || g.fields.some(f => props.modelValue[f.key]),
  ),
)

const set = (key, value) => {
  const fields = { ...props.modelValue }
  if (value) fields[key] = value
  else delete fields[key]
  emit('update:modelValue', fields)
}
</script>
