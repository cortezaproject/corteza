<template>
  <div
    class="flex items-start rounded-lg border transition-colors min-w-0"
    :class="[
      on ? 'border-primary bg-highlight' : 'bg-surface border-surface',
      disabled ? 'opacity-60' : '',
    ]"
    :data-state="on ? 'on' : 'off'"
    data-choice-card
  >
    <label
      :for="id"
      class="flex-1 min-w-0 flex items-start gap-3 px-3.5 py-3"
      :class="disabled ? 'cursor-not-allowed' : 'cursor-pointer'"
    >
      <RadioButton
        v-if="type === 'radio'"
        :input-id="id"
        :name="name"
        :value="value"
        :model-value="modelValue"
        :disabled="disabled"
        class="shrink-0 mt-0.5"
        @update:model-value="emit('update:modelValue', $event)"
      />
      <Checkbox
        v-else
        :input-id="id"
        :value="value"
        :binary="value === undefined"
        :model-value="modelValue"
        :disabled="disabled"
        class="shrink-0 mt-0.5"
        @update:model-value="emit('update:modelValue', $event)"
      />
      <span class="flex-1 min-w-0 flex flex-col gap-0.5">
        <span class="text-sm font-semibold text-color whitespace-normal break-words">
          <slot>{{ label }}</slot>
        </span>
        <span v-if="hint" class="text-xs text-muted-color whitespace-normal break-words">
          {{ hint }}
        </span>
        <slot name="note" />
      </span>
    </label>
    <div v-if="$slots.end" class="flex items-center gap-2 self-center shrink-0 pr-3.5 py-2">
      <slot name="end" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, useId } from 'vue'

// One choice as a bordered card: a checkbox or a radio, its name and a line
// under it, outlined and tinted in the primary colour while chosen. The box
// and text are its label, so all but `#end` ticks it. A checkbox is bound to
// a boolean, or, given `value`, to an array it adds that value to; a radio is
// chosen when its model equals its `value`. `#end` holds what sits at its end
// (a pill, a button), `#note` a further line under the name. A list of them
// picking from one set of options is CInputChoices with `cards`.
defineOptions({ name: 'CChoiceCard' })

const props = withDefaults(
  defineProps<{
    modelValue?: unknown
    value?: unknown
    type?: 'checkbox' | 'radio'
    name?: string
    label?: string
    hint?: string
    disabled?: boolean
    inputId?: string
  }>(),
  { type: 'checkbox' },
)

const emit = defineEmits<{ 'update:modelValue': [value: unknown] }>()

const generated = useId()
const id = computed(() => props.inputId || generated)

const on = computed(() => {
  if (props.type === 'radio') return props.modelValue === props.value
  if (props.value === undefined) return Boolean(props.modelValue)
  return Array.isArray(props.modelValue) && props.modelValue.includes(props.value)
})
</script>
