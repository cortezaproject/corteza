<template>
  <span
    class="inline-flex items-center gap-1.5 rounded-full border py-0.5 pl-0.5 pr-2.5 text-xs font-medium whitespace-normal break-words"
    :class="[tint.border, tint.bg, tint.text]"
    data-test-id="dl-relation-chip"
  >
    <span
      class="w-5 h-5 rounded-full grid place-items-center shrink-0 text-[0.65rem]"
      :class="tint.solid"
    >
      <i :class="identity.icon" />
    </span>
    <span v-if="field && field !== target" class="text-muted-color">{{ field }}</span>
    <i class="pi pi-arrow-right text-[0.6rem] opacity-70" />
    <span class="font-semibold" data-test-id="dl-relation-target">{{ target }}</span>
  </span>
</template>

<script setup>
import { computed } from 'vue'
import { hue, isHue } from '@planetcrust/human-vue'
import { moduleIdentity } from '../../config/dataLayer'

// A relation to another module: the target's icon tile in its colour and its
// name, preceded by the field's label when the two differ.
const props = defineProps({
  target: { type: String, required: true },
  // The target module; without it the chip is grey with the default icon.
  module: { type: Object, default: null },
  field: { type: String, default: '' },
})

const identity = computed(() =>
  props.module ? moduleIdentity(props.module, isHue) : moduleIdentity({ name: '' }),
)
const tint = computed(() => hue(props.module ? identity.value.hue : 'gray'))
</script>
