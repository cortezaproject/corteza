<template>
  <div
    class="flex flex-col gap-1.5 min-w-0"
    :class="{ 'rounded-lg border border-surface px-3 py-2.5': framed }"
    :data-test-id="testId"
  >
    <div class="flex items-center gap-1.5 text-sm font-semibold text-color">
      <i :class="[identity.icon, tone.text]" class="text-xs" aria-hidden="true" />
      <span class="whitespace-normal break-words">{{ module.name || module.handle }}</span>
    </div>
    <FieldChips
      :fields="fields"
      :max="max"
      :removable="removable"
      :test-id="testId"
      @remove="$emit('remove', $event)"
    />
  </div>
</template>

<script setup>
import { hue as hueOf, isHue } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { moduleIdentity } from '../../config/dataLayer'
import FieldChips from './FieldChips.vue'

// Some of a module's fields, wherever they are shown — a card, a list row, an
// editor: the module as a heading with its Build › Data Layer icon and hue,
// its fields as chips beneath, removable in an editor; framed, it sits in a
// bordered box like an inline list row.
const props = defineProps({
  module: { type: Object, required: true },
  fields: { type: Array, required: true },
  max: { type: Number, default: 99 },
  removable: { type: Boolean, default: false },
  framed: { type: Boolean, default: false },
  testId: { type: String, required: true },
})

defineEmits(['remove'])

const identity = computed(() => moduleIdentity(props.module, isHue))
const tone = computed(() => hueOf(identity.value.hue))
</script>
