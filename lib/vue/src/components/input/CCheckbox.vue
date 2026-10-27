<template>
  <div
    class="flex items-start gap-2 min-w-0"
    :class="attrs.class"
    :style="attrs.style"
    data-checkbox
  >
    <Checkbox
      v-bind="controlAttrs"
      :input-id="id"
      :model-value="modelValue"
      :value="value"
      :binary="value === undefined"
      :disabled="disabled"
      class="shrink-0"
      @update:model-value="emit('update:modelValue', $event)"
    />
    <div v-if="label || $slots.default || hint || $slots.hint" class="flex flex-col min-w-0">
      <label
        :for="id"
        class="whitespace-normal break-words select-none"
        :class="disabled ? 'cursor-not-allowed text-muted-color' : 'cursor-pointer'"
      >
        <slot>{{ label }}</slot>
      </label>
      <small v-if="hint || $slots.hint" class="text-muted-color whitespace-normal break-words">
        <slot name="hint">{{ hint }}</slot>
      </small>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, useAttrs, useId } from 'vue'

// One option to tick: the box, its clickable label at body size and an
// optional hint under it. Bound to a boolean, or, given `value`, to an array
// it adds that value to. A setting that changes behaviour on its own is a
// CInputToggleCard instead; several options of one thing are a CInputChoices.
defineOptions({ name: 'CCheckbox', inheritAttrs: false })

const props = defineProps<{
  modelValue?: unknown
  value?: unknown
  label?: string
  hint?: string
  disabled?: boolean
  inputId?: string
}>()

const emit = defineEmits<{ 'update:modelValue': [value: unknown] }>()

const attrs = useAttrs()
const generated = useId()
const id = computed(() => props.inputId || generated)

// The wrapper takes the layout classes; the box takes the rest (test ids,
// true-value, invalid).
const controlAttrs = computed(() => {
  const { class: _c, style: _s, ...rest } = attrs
  return rest
})
</script>
