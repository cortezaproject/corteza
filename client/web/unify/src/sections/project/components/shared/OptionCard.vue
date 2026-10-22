<template>
  <div
    class="flex items-center gap-3 px-3.5 py-3 rounded-lg border transition-colors"
    :class="on ? ON : 'bg-surface border-surface'"
    :data-state="on ? 'on' : 'off'"
  >
    <Checkbox
      v-if="type === 'checkbox'"
      :model-value="on"
      binary
      :input-id="inputId"
      :disabled="disabled"
      class="shrink-0"
      @update:model-value="$emit('change', $event)"
    />
    <RadioButton
      v-else
      :model-value="on ? inputId : ''"
      :value="inputId"
      :input-id="inputId"
      :name="name"
      :disabled="disabled"
      class="shrink-0"
      @update:model-value="$emit('change', true)"
    />
    <label
      :for="inputId"
      class="flex-1 min-w-0 flex flex-col gap-0.5"
      :class="disabled ? '' : 'cursor-pointer'"
    >
      <span
        class="text-sm font-semibold text-color whitespace-normal break-words"
        :data-test-id="labelTestId || undefined"
      >
        {{ label }}
      </span>
      <span v-if="meta" class="text-xs text-muted-color whitespace-normal break-words">
        {{ meta }}
      </span>
      <slot name="note" />
    </label>
    <slot />
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'

// One choice of a list as a bordered card: a checkbox or a radio, its name
// and a line under it, tinted while chosen. The default slot holds what sits
// at its end (a tag, a button); `note` a further line under the name.
defineProps({
  type: { type: String, default: 'checkbox' },
  on: { type: Boolean, default: false },
  disabled: { type: Boolean, default: false },
  inputId: { type: String, required: true },
  name: { type: String, default: '' },
  label: { type: String, required: true },
  meta: { type: String, default: '' },
  labelTestId: { type: String, default: '' },
})

defineEmits(['change'])

const ON = [hue('purple').bg, hue('purple').border].join(' ')
</script>
