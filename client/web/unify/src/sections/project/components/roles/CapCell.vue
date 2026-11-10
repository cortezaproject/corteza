<template>
  <button
    v-tooltip.bottom="tooltip || label"
    type="button"
    role="switch"
    :aria-checked="on"
    :disabled="disabled"
    :aria-label="tooltip || label"
    class="inline-flex items-center justify-center shrink-0 rounded-md border transition-colors disabled:cursor-default"
    :class="[classes, small ? 'w-7 h-5 pointer-events-none' : 'w-32 h-9']"
    :data-test-id="testId"
    :data-state="state"
    @click="$emit('toggle')"
  >
    <span
      class="font-bold leading-none"
      :class="small ? 'text-[0.6rem]' : 'text-sm'"
      aria-hidden="true"
    >
      {{ CAP_ABBR[cap] }}
    </span>
  </button>
</template>

<script setup>
import { computed } from 'vue'
import { CAP_ABBR } from '../../config/projectRoles'

// One capability cell of the role matrix, as its capability's short form: filled in
// the theme's success colour when held by the area's own rule, tinted with it
// when held through the stage, pale grey when not held. A disabled cell
// only shows.
const props = defineProps({
  cap: { type: String, required: true },
  on: { type: Boolean, default: false },
  own: { type: Boolean, default: true },
  label: { type: String, default: '' },
  // A swatch for a legend: smaller, and only shows.
  small: { type: Boolean, default: false },
  // What the cell currently means, on hover; `label` when empty.
  tooltip: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  testId: { type: String, default: undefined },
})

defineEmits(['toggle'])

const state = computed(() => (!props.on ? 'off' : props.own ? 'own' : 'inherited'))

const classes = computed(
  () =>
    ({
      own: 'border-[var(--p-button-success-background)] bg-[var(--p-button-success-background)] text-[var(--p-button-success-color)]',
      inherited:
        'border-[color-mix(in_srgb,var(--p-button-success-background)_60%,transparent)] bg-[color-mix(in_srgb,var(--p-button-success-background)_22%,transparent)] text-[var(--p-button-success-hover-background)]',
      off: [
        'border-surface bg-surface text-muted-color opacity-60',
        !props.disabled && 'hover:opacity-100',
      ],
    })[state.value],
)
</script>
