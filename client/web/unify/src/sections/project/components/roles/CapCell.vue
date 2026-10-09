<template>
  <button
    v-tooltip.bottom="label"
    type="button"
    role="switch"
    :aria-checked="on"
    :disabled="disabled"
    :aria-label="label"
    class="w-20 h-7 rounded-md text-xs font-bold transition-colors disabled:cursor-default"
    :class="classes"
    :data-test-id="testId"
    :data-state="state"
    @click="$emit('toggle')"
  >
    {{ CAP_ABBR[cap] }}
  </button>
</template>

<script setup>
import { computed } from 'vue'
import { hue } from '@planetcrust/human-vue'
import { CAP_ABBR } from '../../config/projectRoles'

// One capability cell of the role matrix: green when held by the area's own
// rule, pale green when held through the stage, pale grey when not held. A disabled cell
// only shows.
const props = defineProps({
  cap: { type: String, required: true },
  on: { type: Boolean, default: false },
  own: { type: Boolean, default: true },
  label: { type: String, default: '' },
  disabled: { type: Boolean, default: false },
  testId: { type: String, default: undefined },
})

defineEmits(['toggle'])

const state = computed(() => (!props.on ? 'off' : props.own ? 'own' : 'inherited'))

const classes = computed(
  () =>
    ({
      own: hue('green').solid,
      inherited: [hue('green').pill, 'ring-1 ring-inset', hue('green').ring],
      off: [
        'border border-surface bg-surface text-muted-color opacity-60',
        !props.disabled && 'hover:opacity-100',
      ],
    })[state.value],
)
</script>
