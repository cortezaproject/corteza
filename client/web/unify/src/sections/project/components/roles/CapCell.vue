<template>
  <button
    v-tooltip.bottom="label"
    type="button"
    role="switch"
    :aria-checked="on"
    :aria-label="label"
    class="w-20 h-7 rounded-md text-xs font-bold transition-colors"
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

// One capability cell of the role matrix: filled when held by the area's own
// rule, grey when held through the stage, pale when not held.
const props = defineProps({
  cap: { type: String, required: true },
  on: { type: Boolean, default: false },
  own: { type: Boolean, default: true },
  label: { type: String, default: '' },
  testId: { type: String, default: undefined },
})

defineEmits(['toggle'])

const state = computed(() => (!props.on ? 'off' : props.own ? 'own' : 'inherited'))

const classes = computed(
  () =>
    ({
      own: hue('slate').solid,
      inherited: hue('gray').solid,
      off: 'border border-surface bg-surface text-muted-color opacity-60 hover:opacity-100',
    })[state.value],
)
</script>
