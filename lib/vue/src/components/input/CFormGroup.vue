<template>
  <FormField v-if="name" :name="name" class="flex flex-col gap-2" v-slot="$field">
    <div v-if="label || $slots.label || $slots.actions" class="flex items-center gap-2">
      <label
        v-if="label || $slots.label"
        :id="labelId"
        :for="inputId || name"
        class="font-semibold text-muted-color text-sm uppercase tracking-wide"
      >
        <slot name="label">{{ label }}</slot>
        <span v-if="required" class="text-red-500">*</span>
      </label>
      <slot name="actions" />
    </div>
    <slot />
    <small v-if="description || $slots.description" class="text-muted-color">
      <slot name="description">{{ description }}</slot>
    </small>
    <CFieldMessage v-if="$field?.invalid">{{ $field.error?.message }}</CFieldMessage>
  </FormField>

  <div v-else class="flex flex-col gap-2">
    <div v-if="label || $slots.label || $slots.actions" class="flex items-center gap-2">
      <label
        v-if="label || $slots.label"
        :id="labelId"
        :for="inputId || undefined"
        class="font-semibold text-muted-color text-sm uppercase tracking-wide"
      >
        <slot name="label">{{ label }}</slot>
        <span v-if="required" class="text-red-500">*</span>
      </label>
      <slot name="actions" />
    </div>
    <slot />
    <small v-if="description || $slots.description" class="text-muted-color">
      <slot name="description">{{ description }}</slot>
    </small>
  </div>
</template>

<script setup>
import { computed, provide, useId, useSlots } from 'vue'
import CFieldMessage from './CFieldMessage.vue'
import { FORM_GROUP_LABEL } from './formGroupLabel'

const props = defineProps({
  name: { type: String, default: '' },
  label: { type: String, default: '' },
  description: { type: String, default: '' },
  required: { type: Boolean, default: false },
  inputId: { type: String, default: '' },
})

const slots = useSlots()
const uid = useId()

// the label's id, '<input id>-label', for a control a <label for> cannot name
const labelId = computed(() => `${props.inputId || props.name || uid}-label`)

// The id of the label a control inside this group is named by, undefined
// while the group shows no label. A dropdown reads it: a <label for> does not
// name one, and it would otherwise be announced by its placeholder.
provide(
  FORM_GROUP_LABEL,
  computed(() => (props.label || slots.label ? labelId.value : undefined)),
)
</script>
